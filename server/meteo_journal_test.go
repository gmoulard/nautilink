package main

import "testing"

// TestMeteoChange : RG-NAV-57 (TS-NAV-65) : élément « Météo » écrit au
// premier relevé, puis seulement si la force ou les rafales arrondies au
// nœud, ou la direction arrondie à 10°, changent.
func TestMeteoChange(t *testing.T) {
	r := func(x float64) *float64 { return &x }
	base := ventJSON{VitesseNoeuds: 12.2, RafalesNoeuds: r(17.6), DirectionDegres: 251}
	cas := []struct {
		nom     string
		nouveau ventJSON
		change  bool
	}{
		{"mêmes valeurs affichées", ventJSON{VitesseNoeuds: 11.6, RafalesNoeuds: r(18.4), DirectionDegres: 254}, false},
		{"force", ventJSON{VitesseNoeuds: 12.6, RafalesNoeuds: r(17.6), DirectionDegres: 251}, true},
		{"rafales", ventJSON{VitesseNoeuds: 12.2, RafalesNoeuds: r(19), DirectionDegres: 251}, true},
		{"rafales absentes", ventJSON{VitesseNoeuds: 12.2, DirectionDegres: 251}, true},
		{"direction", ventJSON{VitesseNoeuds: 12.2, RafalesNoeuds: r(17.6), DirectionDegres: 256}, true},
	}
	for _, c := range cas {
		if got := meteoChange(&base, &c.nouveau); got != c.change {
			t.Errorf("%s : %v, attendu %v", c.nom, got, c.change)
		}
	}
	if !meteoChange(nil, &base) {
		t.Error("premier relevé : doit être écrit")
	}
	// 356° et 4° : tous deux nord (0°)
	if meteoChange(&ventJSON{DirectionDegres: 356}, &ventJSON{DirectionDegres: 4}) {
		t.Error("356° et 4° : même direction affichée")
	}
}
