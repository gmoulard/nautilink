package main

import (
	"strings"
	"testing"
	"time"
)

// TestGPX : RG-DON-02 : une trace par navigation, un point par événement
// qui porte une position, événements masqués et sans position exclus.
func TestGPX(t *testing.T) {
	h := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	p := func(lat, lon float64) *positionJSON {
		return &positionJSON{Latitude: lat, Longitude: lon, HeureAcquisition: h}
	}
	n := navigationExport{navigationJSON: navigationJSON{Nom: "Glénan & retour"}, Evenements: []evenementJSON{
		{Type: "debut", Position: p(47.7, -3.36)},
		{Type: "note"},
		{Type: "position", Position: p(47.8, -3.4), Masque: true},
		{Type: "fin", Position: p(47.72, -3.9)},
	}}
	doc := string(gpx([]navigationExport{n}))
	for _, attendu := range []string{`<gpx version="1.1" creator="NautiLink"`, "<name>Glénan &amp; retour</name>",
		`<trkpt lat="47.700000" lon="-3.360000"><time>2026-12-16T10:00:00Z</time></trkpt>`, `lat="47.720000" lon="-3.900000"`, "</gpx>"} {
		if !strings.Contains(doc, attendu) {
			t.Errorf("GPX : %q absent :\n%s", attendu, doc)
		}
	}
	if strings.Count(doc, "<trkpt") != 2 {
		t.Errorf("GPX : 2 points attendus :\n%s", doc)
	}
}

// TestRenduCompteExports : « Mon compte » porte les deux exports.
func TestRenduCompteExports(t *testing.T) {
	page := rendu(t, "compte.html", &donneesPage{Base: "/nautilink", Connecte: true, EmailVerifie: true, D: profilJSON{}})
	for _, attendu := range []string{`href="/nautilink/compte/export.json" download>Exporter mes données (JSON)`,
		`href="/nautilink/compte/traces.gpx" download>Exporter mes traces (GPX)`} {
		if !strings.Contains(page, attendu) {
			t.Errorf("Mon compte : %q absent", attendu)
		}
	}
}
