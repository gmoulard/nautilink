package main

import (
	"math"
	"strings"
	"testing"
)

// pointsVMG : points à 10 nœuds de vent, tribord, une case sur deux
// largeurs, vitesse forte au portant.
func pointsVMG() []pointPolaire {
	var pts []pointPolaire
	for a := largeurCase / 2.0; a < 180; a += largeurCase {
		v := 4 + 3*math.Sin(a*math.Pi/180)
		if a >= 140 && a <= 160 {
			v += 3
		}
		pts = append(pts, pointPolaire{Angle: a, Tribord: true, Vent: 10, Vitesse: v})
	}
	return pts
}

func TestValeursOptimales(t *testing.T) {
	v := valeursOptimales(calculerPolaire(pointsVMG(), optionsPolaire{}), "fr")
	if v == nil || len(v.Forces) != 1 || len(v.Forces[0].Lignes) != nombreCases {
		t.Fatalf("tableau inattendu : %+v", v)
	}
	f := v.Forces[0]
	if f.Titre != "Vent de 10 nœuds" || f.Lignes[0].Tribord == "" || f.Lignes[0].Babord != "" {
		t.Errorf("lignes : %+v %q", f.Lignes[0], f.Titre)
	}
	if !strings.Contains(f.Remontee[0], "°") || f.Remontee[1] != "" || f.Descen[1] != "" {
		t.Errorf("remontée %q descente %q", f.Remontee, f.Descen)
	}
	if !strings.HasPrefix(f.Descen[0], "1") {
		t.Errorf("descente tribord %q", f.Descen[0])
	}
	if valeursOptimales(calculerPolaire(nil, optionsPolaire{}), "fr") != nil {
		t.Error("tableau sans point")
	}
}

func TestOptimauxVoisines(t *testing.T) {
	var v [nombreCases]float64
	for i := range v {
		v[i] = math.NaN()
	}
	v[3] = 8
	if o := optimauxDuCote(v); o.Remontee != nil || o.Descente != nil {
		t.Errorf("case isolée : %+v", o)
	}
	v[4] = 7
	if o := optimauxDuCote(v); o.Remontee == nil || o.Remontee.AngleDegres != 17.5 {
		t.Errorf("remontée %+v", o.Remontee)
	}
}

func TestPerformanceBateau(t *testing.T) {
	bateau := pointsVMG()
	pt := pointPolaire{Angle: 45, Tribord: true, Vent: 10, Vitesse: 3}
	ref := calculerPolaire(bateau, optionsPolaire{}).Courbes[0].Tribord[int(45/largeurCase)]
	pct, ok := performanceBateau(bateau, pt)
	if !ok || math.Abs(pct-100*3/ref) > 1e-9 {
		t.Errorf("performance %v %v (réf. %v)", pct, ok, ref)
	}
	if _, ok := performanceBateau(bateau, pointPolaire{Angle: 45, Vent: 10, Vitesse: 3}); ok {
		t.Error("côté sans valeur")
	}
	if _, ok := performanceBateau(nil, pt); ok {
		t.Error("sans polaire du bateau")
	}
}

func TestPageValeursOptimales(t *testing.T) {
	d := &donneesPage{Base: "/nautilink", Langue: "fr", D: donneesPolaireDe(pointsVMG(), optionsPolaire{}, "fr", "/x", "/x.pol")}
	var b strings.Builder
	if err := pagesDe("fr").ExecuteTemplate(&b, "polaire.html", d); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Valeurs optimales", "Vent de 10 nœuds", "Meilleur angle de remontée (VMG)", "Meilleur angle de descente (VMG)"} {
		if !strings.Contains(b.String(), s) {
			t.Errorf("page sans %q", s)
		}
	}
	b.Reset()
	v := &valeursDirectes{Performance: "Performance : 87 % de la polaire du bateau", Tableau: valeursOptimales(calculerPolaire(pointsVMG(), optionsPolaire{}), "fr")}
	if err := pagesDe("fr").ExecuteTemplate(&b, "valeurs-directes", v); err != nil || !strings.Contains(b.String(), "87 %") || !strings.Contains(b.String(), "Valeurs optimales") {
		t.Errorf("fragment direct : %v", err)
	}
}
