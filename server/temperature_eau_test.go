package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// TestTemperatureEau : RG-NAV-83 : mesure HTMNET proche et récente, sinon
// Open-Meteo, sinon rien. Faux services : formats réels non vérifiés.
func TestTemperatureEau(t *testing.T) {
	maintenant := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	htmnet, om, omCode := "", "", 200
	var appelsOM []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/htmnet" {
			fmt.Fprintf(w, `{"table":{"columnNames":["time","latitude","longitude","sea_water_temperature"],"rows":[%s]}}`, htmnet)
			return
		}
		appelsOM = append(appelsOM, r.URL.RawQuery)
		w.WriteHeader(omCode)
		fmt.Fprint(w, om)
	}))
	defer srv.Close()
	service := func() *serviceEau {
		return nouveauServiceEau(config{HTMNET: srv.URL + "/htmnet", OpenMeteo: srv.URL + "/om?apikey=x",
			HTMNETDistanceKm: 5, HTMNETAgeHeures: 3})
	}
	om = fmt.Sprintf(`{"current":{"time":%d,"sea_surface_temperature":14.2}}`, maintenant.Unix())

	htmnet = `["2026-12-28T10:00:00Z",43.29,5.36,13.1],["2026-12-28T11:00:00Z",43.29,5.36,13.4],["2026-12-28T11:30:00Z",43.31,5.36,12.0],["2026-12-28T11:00:00Z",43.29,5.36,null]`
	r := service().temperature(t.Context(), 43.29, 5.36, maintenant)
	if r == nil || r.celsius != 13.4 || r.source != "HTMNET" || r.heure.Hour() != 11 || len(appelsOM) != 0 {
		t.Fatalf("HTMNET proche : %+v %v", r, appelsOM)
	}
	for cas, lignes := range map[string]string{
		"trop loin":   `["2026-12-28T11:00:00Z",43.40,5.36,13.4]`,
		"trop vieux":  `["2026-12-28T08:00:00Z",43.29,5.36,13.4]`,
		"aberrante":   `["2026-12-28T11:00:00Z",43.29,5.36,-999]`,
		"sans mesure": ``,
	} {
		htmnet = lignes
		r := service().temperature(t.Context(), 43.29, 5.36, maintenant)
		if r == nil || r.celsius != 14.2 || r.source != "Open-Meteo" || !r.heure.Equal(maintenant) {
			t.Errorf("%s : %+v", cas, r)
		}
	}
	q := appelsOM[len(appelsOM)-1]
	for _, p := range []string{"apikey=x", "latitude=43.30", "longitude=5.35", "current=sea_surface_temperature", "timeformat=unixtime"} {
		if !strings.Contains(q, p) {
			t.Errorf("demande à Open-Meteo sans %s : %s", p, q)
		}
	}
	// Gardée une heure : pas de second appel.
	s, n := service(), len(appelsOM)
	s.temperature(t.Context(), 43.29, 5.36, maintenant)
	s.temperature(t.Context(), 43.29, 5.36, maintenant.Add(30*time.Minute))
	if len(appelsOM) != n+1 {
		t.Errorf("cache : %d appels", len(appelsOM)-n)
	}
	for cas, rep := range map[string]string{
		"à terre":    `{"current":{"time":1,"sea_surface_temperature":null}}`,
		"illisible":  `<html>`,
		"sans champ": `{"error":true}`,
	} {
		om = rep
		if r := service().temperature(t.Context(), 43.29, 5.36, maintenant); r != nil {
			t.Errorf("%s : %+v", cas, r)
		}
	}
	omCode = 500
	if r := service().temperature(t.Context(), 43.29, 5.36, maintenant); r != nil {
		t.Errorf("panne : %+v", r)
	}
	// HTMNET sans réponse : Open-Meteo répond quand même.
	om, omCode = fmt.Sprintf(`{"current":{"time":%d,"sea_surface_temperature":14.2}}`, maintenant.Unix()), 200
	fin := make(chan struct{})
	lent := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-fin }))
	defer lent.Close()
	defer close(fin)
	s = service()
	s.htmnetURL, s.delai = lent.URL, 200*time.Millisecond
	if r := s.temperature(t.Context(), 43.29, 5.36, maintenant); r == nil || r.source != "Open-Meteo" {
		t.Errorf("HTMNET sans réponse : %+v", r)
	}
	// L'abandon d'un appelant n'est pas gardé comme un échec.
	abandonne, annuler := context.WithCancel(t.Context())
	annuler()
	s = service()
	s.temperature(abandonne, 43.29, 5.36, maintenant)
	if r := s.temperature(t.Context(), 43.29, 5.36, maintenant); r == nil {
		t.Error("après un abandon : rien")
	}
	// Services non réglés : aucun appel, rien.
	n = len(appelsOM)
	if r := nouveauServiceEau(config{}).temperature(t.Context(), 43.29, 5.36, maintenant); r != nil || len(appelsOM) != n {
		t.Errorf("éteint : %+v", r)
	}
}

// Le navigateur ne juge pas « vide » un relevé qui ne porte que l'eau.
func TestReleveEauSeuleSurLeWeb(t *testing.T) {
	js, err := os.ReadFile("web/static/instruments.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, ligne := range strings.Split(string(js), "\n") {
		if strings.Contains(ligne, `new Error("vide")`) {
			if !strings.Contains(ligne, "r.temperatureEauCelsius") {
				t.Errorf("eau oubliée : %s", ligne)
			}
			return
		}
	}
	t.Error("contrôle du relevé vide introuvable")
}
