package main

import (
	"testing"
	"time"
)

// RG-NAV-56, TODO-6.59 : dernier vent reçu sur la page de la navigation.
func TestDernierVentDans(t *testing.T) {
	h := func(t time.Time, _ *int) string { return t.UTC().Format("15:04") }
	brut := []byte(`{"vitesseNoeuds":12.4,"rafalesNoeuds":17.6,"directionDegres":250,"heurePrevision":"2026-12-17T10:25:00Z","source":"Météo-France","modele":"AROME","releveLe":"2026-12-17T10:26:00Z"}`)
	if got, want := dernierVentDans("fr", brut, h, nil), "Dernier vent reçu : Vent 12 nœuds, rafales 18 nœuds, 250° (OSO), prévision de 10:25 — Météo-France"; got != want {
		t.Errorf("fr : %q, attendu %q", got, want)
	}
	if got, want := dernierVentDans("en", brut, h, nil), "Latest wind received: Wind 12 knots, gusts 18 knots, 250° (WSW), forecast for 10:25 — Météo-France"; got != want {
		t.Errorf("en : %q, attendu %q", got, want)
	}
	if got := dernierVentDans("de", brut, h, nil); got != "Zuletzt empfangener Wind: Wind 12 Knoten, Böen 18 Knoten, 250° (WSW), Vorhersage für 10:25 — Météo-France" {
		t.Errorf("de : %q", got)
	}
	if got := dernierVentDans("fr", nil, h, nil); got != "" {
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
