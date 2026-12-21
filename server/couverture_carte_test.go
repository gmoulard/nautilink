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
	page := func(langue string, q ...string) string {
		r := httptest.NewRequest("GET", "/nautilink/couverture"+strings.Join(q, ""), nil)
		r.Header.Set("Accept-Language", langue)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s : %d %s", langue, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	fr := page("fr-FR")
	for _, attendu := range []string{`id="carte-couverture"`, `data-base="/nautilink"`, `data-op="orange" data-couleur="#FF7900" data-texte="#0E2A47" aria-pressed="true"`,
		`data-op="sfr" data-couleur="#E2001A" data-texte="#FFFFFF" aria-pressed="false"`, `data-op="trous" data-couleur="#3C4043" data-texte="#FFFFFF" aria-pressed="true"`, `/nautilink/static/couverture.js`,
		`href="/nautilink/couverture" aria-current="page">Couverture réseau</a>`, "Réseau souvent absent (positions des utilisateurs)"} {
		if !strings.Contains(fr, attendu) {
			t.Errorf("%q absent de la page", attendu)
		}
	}
	// Pastilles des seuls réseaux de la zone affichée (D-21dec26-09:32-534) :
	// cadre de chaque territoire donné au script ; Orange aussi à La Réunion
	// et à Mayotte, Orange Caraïbe aux Antilles et en Guyane.
	for _, attendu := range []string{`data-op="orange" data-couleur="#FF7900" data-texte="#0E2A47" aria-pressed="true" data-zone="-5.5,41.2,9.8,51.2;55.2,-21.4,55.9,-20.85;44.95,-13.05,45.35,-12.6"`,
		`data-op="orca" data-couleur="#FF7900" data-texte="#0E2A47" aria-pressed="false" data-zone="-61.9,15.8,-60.9,16.6;`, `data-op="zeop" data-couleur="#2E7D6B" data-texte="#FFFFFF" aria-pressed="false" data-zone="55.2,-21.4,55.9,-20.85"`} {
		if !strings.Contains(fr, attendu) {
			t.Errorf("%q absent de la page", attendu)
		}
	}
	for _, r := range reseauxCouverture {
		if zoneReseau(r) == "" {
			t.Errorf("réseau %s sans territoire", r)
		}
	}
	if en := page("en"); !strings.Contains(en, "Mobile network coverage") || !strings.Contains(en, ">Network coverage</a>") ||
		!strings.Contains(en, ">Network gaps</button>") {
		t.Errorf("page anglaise : %s", en)
	}
	if strings.Contains(fr, "roadlink.css") || strings.Contains(fr, `<select`) {
		t.Error("page NautiLink : style Roadlink ou ancien choix")
	}
	// Opérateur du téléphone donné par l'application, style de Roadlink.
	rl := page("fr", "?operateur=20810&app=roadlink")
	if !strings.Contains(rl, `data-op="sfr" data-couleur="#E2001A" data-texte="#FFFFFF" aria-pressed="true"`) ||
		!strings.Contains(rl, `data-op="orange" data-couleur="#FF7900" data-texte="#0E2A47" aria-pressed="false"`) ||
		!strings.Contains(rl, `/nautilink/static/roadlink.css`) {
		t.Errorf("page Roadlink : %s", rl)
	}
}
