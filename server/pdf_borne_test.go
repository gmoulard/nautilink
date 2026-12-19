package main

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

// TestLimitePDF : D-454 : au-delà des PDF simultanés, 503 avec Retry-After.
func TestLimitePDF(t *testing.T) {
	l := &limitePDF{places: make(chan struct{}, 2), attente: 20 * time.Millisecond}
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := l.prendre(ctx); err != nil {
			t.Fatal(err)
		}
	}
	err := l.prendre(ctx)
	var e *erreurAPI
	if !errors.As(err, &e) || e.statut != http.StatusServiceUnavailable || e.attente != pdfRetryApres {
		t.Fatalf("attendu 503 avec Retry-After, obtenu %v", err)
	}
	l.rendre()
	if err := l.prendre(ctx); err != nil {
		t.Fatalf("place libérée refusée : %v", err)
	}
}

func TestGardePDF(t *testing.T) {
	g := &gardePDF{entree: map[string]pdfGarde{}}
	g.ecrire("a", "c1", []byte("x"))
	if d, ok := g.lire("a", "c1"); !ok || string(d) != "x" {
		t.Fatal("PDF gardé non resservi")
	}
	if _, ok := g.lire("a", "c2"); ok {
		t.Fatal("navigation modifiée : PDF à refaire")
	}
	for i := 0; i < pdfGardesMax+5; i++ {
		g.ecrire(string(rune('A'+i)), "c", []byte("y"))
	}
	if len(g.entree) != pdfGardesMax {
		t.Fatalf("%d PDF gardés, attendu %d", len(g.entree), pdfGardesMax)
	}
	g.ecrire("gros", "c", make([]byte, pdfGardesOctets+1))
	if _, ok := g.lire("gros", "c"); ok {
		t.Fatal("PDF trop gros gardé")
	}
}

func TestSignaturePDF(t *testing.T) {
	var nav donneesNavigation
	a := signaturePDF(navLigne{version: 1}, nav, nil)
	if a != signaturePDF(navLigne{version: 1}, nav, nil) {
		t.Fatal("signature instable")
	}
	if a == signaturePDF(navLigne{version: 2}, nav, nil) || a == signaturePDF(navLigne{version: 1}, nav, []evenementJSON{{ID: "e"}}) {
		t.Fatal("signature inchangée après modification")
	}
}
