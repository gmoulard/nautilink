package main

import (
	"testing"
	"time"
)

// TS-NAV-66 : une position reçue plus de 10 minutes après son acquisition
// est marquée (RG-NAV-59).
func TestArriveeEnRetard(t *testing.T) {
	h := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		recu time.Duration
		veut bool
	}{{0, false}, {10 * time.Minute, false}, {10*time.Minute + time.Second, true}, {40 * time.Minute, true}} {
		if r := arriveeEnRetard(h, h.Add(c.recu)); r != c.veut {
			t.Errorf("retard %v : %v, attendu %v", c.recu, r, c.veut)
		}
	}
}
