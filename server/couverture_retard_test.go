package main

import (
	"testing"
	"time"
)

func TestPositionEnRetard(t *testing.T) {
	h := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	cas := []struct {
		pos  bool
		recu time.Duration
		veut bool
	}{
		{true, 5 * time.Minute, false},
		{true, 10 * time.Minute, false},
		{true, 11 * time.Minute, true},
		{false, time.Hour, false},
	}
	for _, c := range cas {
		if g := positionEnRetard(c.pos, h, h.Add(c.recu)); g != c.veut {
			t.Errorf("pos=%v recu=%v : %v, attendu %v", c.pos, c.recu, g, c.veut)
		}
	}
}
