package main

import (
	"strings"
	"testing"
	"time"
)

func TestRayonRetardKm(t *testing.T) {
	for _, c := range []struct {
		m    float64
		d    time.Duration
		veut float64
	}{{0, 0, 2}, {5000, time.Hour, 5}, {1000, time.Hour, 2}, {90000, 2 * time.Hour, 20}, {9000, time.Hour, 9}} {
		if g := rayonRetardKm(c.m, c.d); g != c.veut {
			t.Errorf("%v %v : %v, attendu %v", c.m, c.d, g, c.veut)
		}
	}
}

func TestParagrapheReseauRetard(t *testing.T) {
	c, _ := chargerCouvertures(fauxDossierCouverture(t))
	r := &reseauMail{c: c.couvertureDe("20801", 43.0995, 5.9015, 0.001)}
	txt := strings.Join(r.paragrapheRetard("fr"), "\n")
	for _, veut := range []string{"Réseau mobile au dernier point connu", "Orange, d'après la carte théorique de l'Arcep (2026 T2) :",
		"- Internet (positions) : bonne couverture", "- Appels et SMS : bonne couverture", "Dans un rayon de 0 km", "https://monreseaumobile.arcep.fr", "ne garantit rien"} {
		if !strings.Contains(txt, veut) {
			t.Errorf("manque %q dans\n%s", veut, txt)
		}
	}
	if g := r.phrasePush("fr"); g != "Réseau Orange au dernier point : bonne couverture." {
		t.Errorf("push : %q", g)
	}
	if g := r.ligneSos("fr"); !strings.Contains(g, "Réseau Orange au point du SOS (carte théorique de l'Arcep (2026 T2)") && !strings.Contains(g, "Internet bonne couverture, appels et SMS bonne couverture") {
		t.Errorf("sos : %q", g)
	}
	// Opérateur inconnu : une ligne par réseau.
	inconnu := &reseauMail{c: c.couvertureDe("", 43.0995, 5.9015, 0)}
	l := inconnu.paragrapheRetard("fr")
	if n := strings.Count(strings.Join(l, "\n"), "zone inconnue de l'Arcep"); n < 3 {
		t.Errorf("trois réseaux sans carte attendus : %v", l)
	}
	r.sortie = true
	sx := strings.Join(r.paragrapheRetard("fr"), "\n")
	if !strings.Contains(sx, "Internet (points)") || !strings.Contains(sx, "conduite à tenir ci-dessus") || strings.Contains(sx, "procédure") {
		t.Errorf("mots de Roadlink :\n%s", sx)
	}
	var nul *reseauMail
	if nul.paragrapheRetard("fr") != nil || nul.phrasePush("fr") != "" || nul.ligneSos("fr") != "" {
		t.Error("nul : rien attendu")
	}
}
