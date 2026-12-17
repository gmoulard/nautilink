package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Vent affiché pendant la navigation (RG-NAV-56, TODO-6.59) : texte du
// dernier vent reçu dans les cinq langues.
func TestVentEnCoursDans(t *testing.T) {
	r := 18.0
	brut, _ := json.Marshal(ventJSON{VitesseNoeuds: 12.4, RafalesNoeuds: &r, DirectionDegres: 250,
		HeurePrevision: time.Date(2026, 12, 17, 10, 30, 0, 0, time.UTC), Source: "Météo-France", Modele: "AROME"})
	for l, attendu := range map[string][]string{
		"fr": {"Vent 12 nœuds, rafales 18 nœuds, 250°", "d'ouest-sud-ouest", "prévision de ", "Météo-France"},
		"en": {"Wind 12 knots, gusts 18 knots, 250°", "from the west-south-west", "forecast for "},
		"es": {"Viento 12 nudos, rachas 18 nudos", "del oestesudoeste", "previsión de las "},
		"it": {"Vento 12 nodi, raffiche 18 nodi", "da ovest-sudovest", "previsione delle "},
		"de": {"Wind 12 Knoten, Böen 18 Knoten", "aus Westsüdwest", "Vorhersage für "},
	} {
		s := ventEnCoursDans(l, brut, nil, heureWeb)
		for _, a := range attendu {
			if !strings.Contains(s, a) {
				t.Errorf("%s : %q ne contient pas %q", l, s, a)
			}
		}
		if !strings.Contains(s, "10:30") {
			t.Errorf("%s : heure de la prévision absente : %q", l, s)
		}
	}
	if s := ventEnCoursDans("fr", nil, nil, heureWeb); s != "" {
		t.Errorf("sans vent : %q", s)
	}
	sans, _ := json.Marshal(ventJSON{VitesseNoeuds: 5, DirectionDegres: 0, HeurePrevision: time.Now(), Source: "Météo-France"})
	if s := ventEnCoursDans("fr", sans, nil, heureWeb); strings.Contains(s, "rafales") || !strings.Contains(s, "du nord") {
		t.Errorf("sans rafales : %q", s)
	}
}
