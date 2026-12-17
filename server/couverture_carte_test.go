package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestCarteCouverturePublique : page « Couverture réseau » (RG-NAV-64,
// D-408), ouverte sans compte, en français et en anglais, avec le choix de
// l'opérateur (Orange au départ), des trous de réseau et le lien du menu.
func TestCarteCouverturePublique(t *testing.T) {
	h := nouveauRouteur(config{Chemin: "/nautilink"}, &base{})
	page := func(langue string) string {
		r := httptest.NewRequest("GET", "/nautilink/couverture", nil)
		r.Header.Set("Accept-Language", langue)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s : %d %s", langue, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	fr := page("fr-FR")
	for _, attendu := range []string{`id="carte-couverture"`, `data-base="/nautilink"`, `<option value="orange" selected>Orange</option>`,
		`<option value="sfr">SFR</option>`, `id="trous" name="trous" value="1" checked`, `/nautilink/static/couverture.js`,
		`href="/nautilink/couverture" aria-current="page">Couverture réseau</a>`, "Réseau souvent absent (positions des utilisateurs)"} {
		if !strings.Contains(fr, attendu) {
			t.Errorf("%q absent de la page", attendu)
		}
	}
	if en := page("en"); !strings.Contains(en, "Mobile network coverage") || !strings.Contains(en, ">Network coverage</a>") ||
		strings.Contains(en, "Trous de réseau vécus") {
		t.Errorf("page anglaise : %s", en)
	}
}
