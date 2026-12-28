package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestMeteoInstant : RG-NAV-83 : température de l'air et pression des 3
// dernières heures ; ce que Météo-France ne donne pas est absent.
func TestMeteoInstant(t *testing.T) {
	maintenant := time.Date(2026, 12, 22, 15, 10, 0, 0, time.UTC)
	f := &fauxMeteoFrance{runPublie: "2026-12-22T12.00.00Z", valeur: func(c string, h time.Time) (float64, bool) {
		if strings.HasPrefix(c, "TEMPERATURE") {
			return 273.15 + 18.4, true
		}
		return 101600 - 100*float64(15-h.Hour()), true
	}}
	r := meteoEssai(t, f).meteoInstant(t.Context(), 47.62, -3.5, maintenant)
	if r.TemperatureAirCelsius == nil || *r.TemperatureAirCelsius != 18.5 {
		t.Errorf("température : %v", *r.TemperatureAirCelsius)
	}
	if len(r.Pressions) != 4 || r.Pressions[0].PressionHpa != 1013 || r.Pressions[3].PressionHpa != 1016 {
		t.Errorf("pressions : %+v", r.Pressions)
	}
	rien := meteoEssai(t, &fauxMeteoFrance{refuser: true}).meteoInstant(t.Context(), 47.62, -3.5, maintenant)
	if rien.TemperatureAirCelsius != nil || len(rien.Pressions) != 0 {
		t.Errorf("panne : %+v", rien)
	}
}

// TestMeteoInstantRoute : réservée au navigateur d'une navigation en cours.
func TestMeteoInstantRoute(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	autre := e.compte("autre@exemple.org", "Autre")
	id, _, _ := e.naviguer(nav, bateau, tel, time.Now().UTC().Add(-time.Minute), nil)
	chemin := "/navigations/" + id + "/meteo-instant?latitude=47.6&longitude=-3.5"
	code, r := e.appel("GET", chemin, nav, nil)
	if p, ok := r["pressions"].([]any); code != 200 || !ok || len(p) != 0 {
		t.Errorf("sans code Météo-France : %d %v", code, r)
	}
	faux := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"current":{"time":%d,"sea_surface_temperature":14.24}}`, time.Now().Unix())
	}))
	defer faux.Close()
	e.a.eau = nouveauServiceEau(config{OpenMeteo: faux.URL})
	if code, r := e.appel("GET", chemin, nav, nil); code != 200 || r["temperatureEauCelsius"] != 14.2 || r["sourceEau"] != "Open-Meteo" || r["heureEau"] == nil {
		t.Errorf("température de l'eau : %d %v", code, r)
	}
	if code, _ := e.appel("GET", chemin, autre, nil); code == 200 {
		t.Error("autre compte : accès")
	}
	if code, _ := e.appel("GET", "/navigations/"+id+"/meteo-instant?latitude=200&longitude=NaN", nav, nil); code != 400 {
		t.Errorf("position invalide : %d", code)
	}
}

// TestMeteoInstantVentVagues : RG-NAV-83 : vent (force, rafales, direction)
// et vagues avec leurs modèles ; sans rafales ni point en mer, omis.
func TestMeteoInstantVentVagues(t *testing.T) {
	maintenant := time.Date(2026, 11, 26, 23, 0, 0, 0, time.UTC)
	m := meteoEssai(t, &fauxMeteoFrance{runPublie: "2026-11-26T18.00.00Z"})
	r := m.meteoInstant(t.Context(), 47.55, -3.55, maintenant)
	if r.VentVitesseNoeuds == nil || *r.VentVitesseNoeuds != 6.1 || r.VentRafalesNoeuds == nil || *r.VentRafalesNoeuds != 9.7 ||
		r.VentDirectionDegres == nil || *r.VentDirectionDegres != 72 || r.ModeleVent != "AROME" || r.HeurePrevision == nil {
		t.Errorf("vent : %+v", r)
	}
	if r.HauteurVaguesMetres == nil || r.EtatMer == "" || r.ModeleVagues != "MFWAM" {
		t.Errorf("vagues : %+v", r)
	}
	// Sans rafales dans le modèle : omises, le reste gardé.
	sans := meteoEssai(t, &fauxMeteoFrance{runPublie: "2026-11-26T18.00.00Z", valeur: func(c string, _ time.Time) (float64, bool) {
		return -3, !strings.HasPrefix(c, "WIND_SPEED_GUST")
	}}).meteoInstant(t.Context(), 47.55, -3.55, maintenant)
	b, _ := json.Marshal(sans)
	if sans.VentVitesseNoeuds == nil || strings.Contains(string(b), "ventRafalesNoeuds") {
		t.Errorf("sans rafales : %s", b)
	}
	rien := meteoEssai(t, &fauxMeteoFrance{refuser: true}).meteoInstant(t.Context(), 47.55, -3.55, maintenant)
	b, _ = json.Marshal(rien)
	for _, c := range []string{"vent", "Vagues", "etatMer", "heurePrevision"} {
		if strings.Contains(string(b), c) {
			t.Errorf("panne : %s", b)
		}
	}
}
