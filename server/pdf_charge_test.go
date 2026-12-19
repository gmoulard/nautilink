package main

import "testing"

func TestPDFGarde(t *testing.T) {
	g := nouveauPDFGarde()
	g.garder("n1", "n1|1", []byte("a"))
	if d, ok := g.lire("n1|1"); !ok || string(d) != "a" {
		t.Fatal("PDF non gardé")
	}
	g.garder("n1", "n1|2", []byte("b")) // la navigation a changé
	if _, ok := g.lire("n1|1"); ok {
		t.Fatal("ancien PDF resservi")
	}
	g.effacer("n1")
	if _, ok := g.lire("n1|2"); ok {
		t.Fatal("PDF d'une navigation supprimée resservi")
	}
}

func TestPDFSimultanes(t *testing.T) {
	g := nouveauPDFGarde()
	for i := 0; i < pdfSimultanes; i++ {
		g.jetons <- struct{}{}
	}
	select {
	case g.jetons <- struct{}{}:
		t.Fatal("trop de PDF en même temps")
	default:
	}
	if errPDFOccupe.statut != 503 || errPDFOccupe.attente == 0 {
		t.Fatal("refus sans Retry-After")
	}
}
