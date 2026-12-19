package main

import (
	"bytes"
	"math"
	"math/rand"
	"os"
	"strings"
	"testing"
)

func TestAngleVentReel(t *testing.T) {
	cas := []struct {
		vent, route, angle float64
		tribord            bool
	}{
		{0, 0, 0, true},      // vent debout
		{90, 0, 90, true},    // vent d'est, cap au nord : reçu à tribord
		{270, 0, 90, false},  // vent d'ouest, cap au nord : bâbord
		{10, 350, 20, true},  // passage par le nord
		{350, 10, 20, false}, // passage par le nord, autre côté
		{180, 0, 180, true},  // vent arrière
	}
	for _, c := range cas {
		a, tri := angleVentReel(c.vent, c.route)
		if math.Abs(a-c.angle) > 1e-9 || tri != c.tribord {
			t.Errorf("angleVentReel(%g, %g) = %g, %v ; attendu %g, %v", c.vent, c.route, a, tri, c.angle, c.tribord)
		}
	}
}

func TestForcePolaire(t *testing.T) {
	for vent, attendu := range map[float64]float64{3: 6, 7.1: 8, 14: 12, 14.1: 16, 40: 25} {
		if f := forcePolaire(vent, false); f != attendu {
			t.Errorf("forcePolaire(%g) classique = %g, attendu %g", vent, f, attendu)
		}
	}
	for vent, attendu := range map[float64]float64{0.4: 2, 6.9: 6, 7.1: 8, 13: 14} {
		if f := forcePolaire(vent, true); f != attendu {
			t.Errorf("forcePolaire(%g) navigation = %g, attendu %g", vent, f, attendu)
		}
	}
}

func TestCalculerPolaireCentileEtMinimum(t *testing.T) {
	var pts []pointPolaire
	// Case 45-50°, tribord, 12 nœuds : dix points de 1 à 10 nœuds.
	for v := 1.0; v <= 10; v++ {
		pts = append(pts, pointPolaire{Angle: 45, Tribord: true, Vent: 12, Vitesse: v})
	}
	// Case 95-100°, bâbord : deux points, la case est dessinée dès 1 point (D-393).
	pts = append(pts, pointPolaire{Angle: 95, Vent: 12, Vitesse: 6}, pointPolaire{Angle: 95, Vent: 12, Vitesse: 6})
	p := calculerPolaire(pts, optionsPolaire{})
	if len(p.Courbes) != 1 || p.Courbes[0].Force != 12 || p.Points != 12 {
		t.Fatalf("polaire = %+v", p)
	}
	if v := p.Courbes[0].Tribord[9]; math.Abs(v-9.1) > 1e-9 {
		t.Errorf("90e centile = %g, attendu 9,1", v)
	}
	if v := p.Courbes[0].Babord[19]; v != 6 {
		t.Errorf("case de 2 points = %g, attendu 6", v)
	}
	if v := p.Courbes[0].Tribord[19]; !math.IsNaN(v) {
		t.Errorf("tribord 90° = %g, attendu vide (côtés séparés)", v)
	}
}

func TestCalculerPolairePourcentageEtVoilure(t *testing.T) {
	pts := []pointPolaire{
		{Angle: 90, Tribord: true, Vent: 10, Vitesse: 5, Voilure: "Grand-voile, Génois"},
		{Angle: 90, Tribord: true, Vent: 10, Vitesse: 5, Voilure: "Grand-voile, Génois"},
		{Angle: 90, Tribord: true, Vent: 10, Vitesse: 5, Voilure: "Grand-voile, Génois"},
		{Angle: 90, Tribord: true, Vent: 10, Vitesse: 7, Voilure: "Grand-voile, Spi"},
		{Angle: 90, Tribord: true, Vent: 0, Vitesse: 7}, // sans vent : écarté
	}
	p := calculerPolaire(pts, optionsPolaire{Pourcentage: true, Voilure: "Grand-voile, Génois"})
	if p.Points != 3 || math.Abs(p.Courbes[0].Tribord[9]-50) > 1e-9 {
		t.Errorf("polaire en %% = %+v", p)
	}
}

func TestForcesNavigationHuitAuPlus(t *testing.T) {
	p := calculerPolaire(pointsSimules(3), optionsPolaire{ForcesNavigation: true})
	if len(p.Courbes) != len(couleursPolaire) {
		t.Fatalf("%d courbes, attendu %d", len(p.Courbes), len(couleursPolaire))
	}
	for i := 1; i < len(p.Courbes); i++ {
		if p.Courbes[i].Force <= p.Courbes[i-1].Force {
			t.Errorf("forces non rangées : %g puis %g", p.Courbes[i-1].Force, p.Courbes[i].Force)
		}
	}
}

func TestTextePolaireRoutage(t *testing.T) {
	var pts []pointPolaire
	for i := 0; i < 3; i++ {
		pts = append(pts, pointPolaire{Angle: 92, Tribord: i%2 == 0, Vent: 12, Vitesse: 6.2})
	}
	txt := textePolaireRoutage(pts)
	lignes := strings.Split(strings.TrimRight(txt, "\r\n"), "\r\n")
	if lignes[0] != "TWA\\TWS\t6\t8\t10\t12\t16\t20\t25" || len(lignes) != 2+nombreCases {
		t.Fatalf("en-tête ou lignes : %q", txt)
	}
	if lignes[20] != "92.5\t0.0\t0.0\t0.0\t6.2\t0.0\t0.0\t0.0" {
		t.Errorf("ligne 95° = %q (deux côtés réunis attendus)", lignes[20])
	}
}

var textesEssai = textesPolaire{VentReel: "Vent réel", VentArriere: "Vent arrière", Tribord: "Tribord amures", Babord: "Bâbord amures", Unite: "nds", Vide: "Pas encore assez de points",
	Allures: [7]string{"Près serré", "Près", "Bon plein", "Petit largue", "Vent de travers", "Grand largue", "Vent arrière"}}

func TestSvgPolaire(t *testing.T) {
	if s := svgPolaire(polaire{}, optionsPolaire{}, textesEssai); !strings.Contains(s, "Pas encore assez de points") {
		t.Errorf("polaire vide sans message : %s", s)
	}
	pts := pointsSimules(1)
	o := optionsPolaire{}
	s := svgPolaire(calculerPolaire(pts, o), o, textesEssai)
	for _, attendu := range []string{"<svg", "Vent réel", "Bon plein 55°", "Tribord amures", "12 nds", `stroke-linejoin="round"`} {
		if !strings.Contains(s, attendu) {
			t.Errorf("SVG sans %q", attendu)
		}
	}
	// Aperçu pour l'œil : POLAIRE_APERCU=<dossier> go test -run TestSvgPolaire
	if dossier := os.Getenv("POLAIRE_APERCU"); dossier != "" {
		uneNav := pointsSimulesNavigation(2)
		for nom, o := range map[string]optionsPolaire{"noeuds": {}, "pourcentage": {Pourcentage: true}, "forces-navigation": {ForcesNavigation: true}} {
			source := pts
			if o.ForcesNavigation {
				source = uneNav
			}
			if err := os.WriteFile(dossier+"/polaire-"+nom+".svg", []byte(svgPolaire(calculerPolaire(source, o), o, textesEssai)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// pointsSimules : navigation simulée d'un voilier de 30 pieds (essais et
// aperçu seulement) : vitesse cible d'une polaire type, bruit, deux côtés.
func pointsSimules(graine int64) []pointPolaire { return simuler(graine, 4000, 5, 22) }

// pointsSimulesNavigation : une seule navigation simulée, vent de 9 à 15 nœuds.
func pointsSimulesNavigation(graine int64) []pointPolaire { return simuler(graine, 900, 9, 6) }

func simuler(graine int64, n int, ventMin, etendue float64) []pointPolaire {
	r := rand.New(rand.NewSource(graine))
	var pts []pointPolaire
	for i := 0; i < n; i++ {
		vent := ventMin + r.Float64()*etendue
		angle := 35 + r.Float64()*145
		a := angle * math.Pi / 180
		cible := math.Min(7.2, 1.9*math.Sqrt(vent)) * (0.55 + 0.45*math.Sin(math.Min(a*1.15, math.Pi/2))) * (1 - 0.12*math.Max(0, math.Cos(a)))
		if angle < 40 {
			cible *= (angle - 30) / 10
		}
		pts = append(pts, pointPolaire{Angle: angle, Tribord: r.Intn(2) == 0, Vent: vent, Vitesse: math.Max(0, cible*(0.8+0.25*r.Float64()))})
	}
	return pts
}

// TestPolairePDF : section « Polaire des vitesses » du PDF du log de nav
// (RG-NAV-52, D-371) ; aperçu avec POLAIRE_APERCU=<dossier>.
func TestPolairePDF(t *testing.T) {
	for _, pts := range [][]pointPolaire{nil, pointsSimules(1)} {
		doc := nouveauPDF(nil)
		polairePDF(doc, pts)
		b := doc.octets()
		if !bytes.HasPrefix(b, []byte("%PDF-")) {
			t.Fatalf("pas un PDF : %.20q", b)
		}
		if pts != nil {
			if dossier := os.Getenv("POLAIRE_APERCU"); dossier != "" {
				if err := os.WriteFile(dossier+"/polaire.pdf", b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if c := rgb("#257de0"); c != [3]int{37, 125, 224} {
		t.Errorf("rgb : %v", c)
	}
	if l := lisser([][2]float64{{0, 0}, {10, 0}, {20, 10}}); len(l) != 17 || l[16] != [2]float64{20, 10} {
		t.Errorf("lisser : %d %v", len(l), l[len(l)-1])
	}
}

func TestOptimalesPolaire(t *testing.T) {
	var pts []pointPolaire
	// Tribord, 12 nœuds : cases de 5° autour de 45° (près) et 140° (portant),
	// plus une case isolée à 60° sans voisine (aucune valeur, D-462).
	for _, a := range []float64{42, 47, 52} {
		pts = append(pts, pointPolaire{Angle: a, Tribord: true, Vent: 12, Vitesse: 5})
	}
	pts = append(pts, pointPolaire{Angle: 47, Tribord: true, Vent: 12, Vitesse: 6})
	for _, a := range []float64{137, 142} {
		pts = append(pts, pointPolaire{Angle: a, Tribord: true, Vent: 12, Vitesse: 7})
	}
	pts = append(pts, pointPolaire{Angle: 62, Tribord: true, Vent: 12, Vitesse: 9})
	pts = append(pts, pointPolaire{Angle: 100, Vent: 12, Vitesse: 4}) // bâbord, case seule
	p := calculerPolaire(pts, optionsPolaire{})
	o := p.Courbes[0].optimales()
	if o.Tribord.Remontee == nil || o.Tribord.Remontee.AngleDegres != 47.5 {
		t.Fatalf("remontée tribord : %+v", o.Tribord.Remontee)
	}
	if v := o.Tribord.Remontee; math.Abs(v.VMG-5.9*math.Cos(47.5*math.Pi/180)) > 0.01 || v.Vitesse != 5.9 {
		t.Errorf("valeurs de la remontée : %+v", v)
	}
	if o.Tribord.Descente == nil || o.Tribord.Descente.AngleDegres != 142.5 {
		t.Errorf("descente tribord : %+v", o.Tribord.Descente)
	}
	if o.Babord.Remontee != nil || o.Babord.Descente != nil {
		t.Errorf("case isolée : pas de valeur attendue, %+v", o.Babord)
	}
	if r := reponsePolaire(pts, optionsPolaire{}); r.LargeurCaseDegres != 5 || len(r.Courbes[0].Tribord) != 36 || r.Courbes[0].Optimales.Tribord.Remontee == nil {
		t.Errorf("réponse API : %+v", r)
	}
	if txt := textePolaireRoutage(pts); !strings.Contains(txt, "# 12 nds remontee 47.5 deg") {
		t.Errorf("export sans valeurs optimales : %q", txt)
	}
}
