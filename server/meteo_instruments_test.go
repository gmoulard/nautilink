package main

import (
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
	if code, _ := e.appel("GET", chemin, autre, nil); code == 200 {
		t.Error("autre compte : accès")
	}
	if code, _ := e.appel("GET", "/navigations/"+id+"/meteo-instant?latitude=200&longitude=NaN", nav, nil); code != 400 {
		t.Errorf("position invalide : %d", code)
	}
}
