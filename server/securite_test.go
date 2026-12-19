package main

import (
	"testing"
	"time"
)

// TODO-4.77 : blocage doublé à chaque série d'échecs, oublié après 24 heures
// sans blocage, remis à zéro par une connexion réussie.
func TestBlocageProgressif(t *testing.T) {
	h := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	l := nouveauLimiteurBlocage(3, 15*time.Minute, time.Minute)
	l.maint = func() time.Time { return h }
	serie := func() time.Duration {
		for i := 0; i < 3; i++ {
			l.noter("c")
		}
		return l.bloque("c")
	}
	for _, attendu := range []time.Duration{time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 16 * time.Minute, 32 * time.Minute} {
		if d := serie(); d != attendu {
			t.Fatalf("blocage %v, attendu %v", d, attendu)
		}
		h = h.Add(attendu - time.Second)
		if l.bloque("c") <= 0 {
			t.Fatal("blocage levé trop tôt")
		}
		h = h.Add(time.Second)
		if l.bloque("c") != 0 {
			t.Fatal("blocage non levé")
		}
	}
	h = h.Add(25 * time.Hour)
	if d := serie(); d != time.Minute {
		t.Fatalf("après 24 heures : %v", d)
	}
	h = h.Add(time.Minute)
	l.bloque("c")
	l.oublier("c")
	if d := serie(); d != time.Minute {
		t.Fatalf("après une connexion réussie : %v", d)
	}
}

func TestMotDePasseCourant(t *testing.T) {
	for _, m := range []string{"Azertyuiop", "motdepasse", "12345678"} {
		if validerMotDePasse(m) == nil {
			t.Error("mot de passe courant accepté :", m)
		}
	}
	if validerMotDePasse("essai-nautilink") != nil {
		t.Error("mot de passe refusé")
	}
}
