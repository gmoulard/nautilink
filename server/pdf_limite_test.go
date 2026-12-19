package main

import (
	"errors"
	"testing"
	"time"
)

func TestCachePDF(t *testing.T) {
	var c cachePDF
	c.garder("n1", "a", []byte("x"))
	if d, ok := c.lire("n1", "a"); !ok || string(d) != "x" {
		t.Fatal("PDF gardé attendu")
	}
	if _, ok := c.lire("n1", "b"); ok {
		t.Fatal("signature changée : pas de PDF")
	}
	c.oublier("n1")
	if _, ok := c.lire("n1", "a"); ok {
		t.Fatal("PDF oublié attendu")
	}
	for i := 0; i < pdfCacheMax+3; i++ {
		c.garder(string(rune('a'+i)), "s", []byte("y"))
	}
	if len(c.entrees) != pdfCacheMax {
		t.Fatalf("cache non borné : %d", len(c.entrees))
	}
}

func TestPDFOccupe(t *testing.T) {
	var e *erreurAPI
	if !errors.As(errPDFOccupe, &e) || e.statut != 503 || e.attente != 30*time.Second {
		t.Fatalf("503 avec Retry-After 30 s attendu : %+v", errPDFOccupe)
	}
}
