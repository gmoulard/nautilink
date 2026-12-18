package main

import "testing"

// RG-NAV-56, D-401 : dernier vent reçu sur la page de la navigation, sur
// deux lignes, avec le modèle et la date courte.
func TestDernierVentDans(t *testing.T) {
	brut := []byte(`{"vitesseNoeuds":12.4,"rafalesNoeuds":17.6,"directionDegres":250,"heurePrevision":"2026-12-17T10:25:00Z","source":"Météo-France","modele":"AROME","releveLe":"2026-12-17T10:26:00Z"}`)
	paris := 60
	if got, want := dernierVentDans("fr", brut, &paris).String(), "Vent 12 nœuds, rafales 18 nœuds, 250° (ouest-sud-ouest)\nMétéo-France Arome 17 déc 11:25"; got != want {
		t.Errorf("fr : %q, attendu %q", got, want)
	}
	if got, want := dernierVentDans("en", brut, nil).String(), "Wind 12 knots, gusts 18 knots, 250° (west-southwest)\nMétéo-France Arome 17 dec 10:25 UTC"; got != want {
		t.Errorf("en : %q, attendu %q", got, want)
	}
	if got := dernierVentDans("de", brut, &paris).String(); got != "Wind 12 Knoten, Böen 18 Knoten, 250° (Westsüdwest)\nMétéo-France Arome 17 Dez 11:25" {
		t.Errorf("de : %q", got)
	}
	arpege := []byte(`{"vitesseNoeuds":12,"directionDegres":250,"heurePrevision":"2026-12-17T10:25:00Z","source":"Météo-France","modele":"ARPEGE Europe"}`)
	if got, want := dernierVentDans("fr", arpege, &paris).String(), "Vent 12 nœuds, 250° (ouest-sud-ouest)\nMétéo-France Arpège Europe 17 déc 11:25"; got != want {
		t.Errorf("ARPEGE : %q, attendu %q", got, want)
	}
	if got := dernierVentDans("fr", nil, &paris); got != nil {
		t.Errorf("sans vent : %q", got)
	}
	v := dernierVentDans("fr", brut, &paris)
	if v.Abrege != "Vent 12 nœuds, rafales 18 nœuds, 250° (OSO)" || v.Court != "Vent 12 nd, rafales 18 nd, 250° (OSO)" {
		t.Errorf("formes courtes : %q, %q", v.Abrege, v.Court)
	}
	if v := dernierVentDans("de", brut, &paris); v.Court != "Wind 12 kn, Böen 18 kn, 250° (WSW)" {
		t.Errorf("de : %q", v.Court)
	}
}

// TestVentReelDans : direction de la flèche « Vent prévu » de « Vitesse & cap »
// (RG-NAV-44, D-420).
func TestVentReelDans(t *testing.T) {
	brut := []byte(`{"vitesseNoeuds":12.4,"rafalesNoeuds":17.6,"directionDegres":250,"heurePrevision":"2026-12-17T10:25:00Z","source":"Météo-France"}`)
	if v := ventReelDans(brut); v == nil || v.Direction != 250 {
		t.Errorf("direction : %+v", v)
	}
	if v := ventReelDans(nil); v != nil {
		t.Errorf("sans vent : %+v", v)
	}
}
