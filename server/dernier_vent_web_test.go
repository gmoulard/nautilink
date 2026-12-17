package main

import (
	"testing"
	"time"
)

// RG-NAV-56, D-401 : dernier vent reçu sur la page de la navigation, sur
// deux lignes, avec le modèle et la date courte.
func TestDernierVentDans(t *testing.T) {
	brut := []byte(`{"vitesseNoeuds":12.4,"rafalesNoeuds":17.6,"directionDegres":250,"heurePrevision":"2026-12-17T10:25:00Z","source":"Météo-France","modele":"AROME","releveLe":"2026-12-17T10:26:00Z"}`)
	paris := 60
	if got, want := dernierVentDans("fr", brut, &paris), "Vent 12 nœuds, rafales 18 nœuds, 250° (OSO)\nprévision de Météo-France Arome 17déc 11:25"; got != want {
		t.Errorf("fr : %q, attendu %q", got, want)
	}
	if got, want := dernierVentDans("en", brut, nil), "Wind 12 knots, gusts 18 knots, 250° (WSW)\nforecast from Météo-France Arome 17dec 10:25 UTC"; got != want {
		t.Errorf("en : %q, attendu %q", got, want)
	}
	if got := dernierVentDans("de", brut, &paris); got != "Wind 12 Knoten, Böen 18 Knoten, 250° (WSW)\nVorhersage von Météo-France Arome 17Dez 11:25" {
		t.Errorf("de : %q", got)
	}
	arpege := []byte(`{"vitesseNoeuds":12,"directionDegres":250,"heurePrevision":"2026-12-17T10:25:00Z","source":"Météo-France","modele":"ARPEGE Europe"}`)
	if got, want := dernierVentDans("fr", arpege, &paris), "Vent 12 nœuds, 250° (OSO)\nprévision de Météo-France Arpège Europe 17déc 11:25"; got != want {
		t.Errorf("ARPEGE : %q, attendu %q", got, want)
	}
	if got := dernierVentDans("fr", nil, &paris); got != "" {
		t.Errorf("sans vent : %q", got)
	}
}

// TestVentReelDans : vent donné à l'angle du vent réel de « Vitesse & cap »
// (RG-NAV-44, D-394).
func TestVentReelDans(t *testing.T) {
	h := func(t time.Time, _ *int) string { return t.UTC().Format("15:04") }
	brut := []byte(`{"vitesseNoeuds":12.4,"rafalesNoeuds":17.6,"directionDegres":250,"heurePrevision":"2026-12-17T10:25:00Z","source":"Météo-France"}`)
	v := ventReelDans("fr", brut, h, nil)
	if v == nil || v.Direction != 250 || v.Detail != "Vent 12 nœuds, rafales 18 nœuds, 250° — Météo-France, 10:25" {
		t.Errorf("fr : %+v", v)
	}
	if v := ventReelDans("fr", nil, h, nil); v != nil {
		t.Errorf("sans vent : %+v", v)
	}
}
