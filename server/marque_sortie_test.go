package main

import (
	"strings"
	"testing"
)

func TestMarqueSortie(t *testing.T) {
	m := messageNL{langue: "fr", gras: []string{"Bonjour"}, lien: "https://x/y"}
	s, r := marqueSortie(true, "Nautilink COPIE - Balade - SOS SOS SOS", m)
	if s != "Roadlink COPIE - Balade - SOS SOS SOS" {
		t.Fatalf("sujet : %q", s)
	}
	for _, x := range []string{r.texte(), r.html()} {
		if strings.Contains(x, "NautiLink") || strings.Contains(x, "navigation") {
			t.Fatalf("reste de NautiLink : %s", x)
		}
	}
	s, r = marqueSortie(false, "Nautilink - Bateau", m)
	if s != "Nautilink - Bateau" || !strings.Contains(r.texte(), "NautiLink") {
		t.Fatalf("navigation modifiée : %q", s)
	}
}
