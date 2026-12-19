package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Polaire des vitesses (RG-NAV-51 à RG-NAV-54, D-371, D-372) : vitesse du
// bateau selon l'angle du vent réel, par côté (tribord et bâbord amures) et
// par force de vent. Calcul pur, sans base, pour le serveur, l'API, la page
// du Web, le PDF et l'export des logiciels de routage.

// pointPolaire : une position retenue (RG-NAV-52).
type pointPolaire struct {
	Angle   float64 // angle du vent réel, de 0 à 180°
	Tribord bool    // vent reçu à tribord (tribord amures)
	Vent    float64 // force du vent réel, en nœuds
	Vitesse float64 // vitesse du bateau, en nœuds
	Voilure string  // voiles envoyées, « » si inconnues
	// Heure de la position et direction d'où vient le vent, pour la
	// polaire en direct (RG-NAV-63) ; zéro dans les essais qui n'en ont pas
	// besoin.
	Heure     time.Time
	Direction float64
	// Position du point, pour viser la destination (RG-NAV-71, D-453).
	Latitude, Longitude float64
}

// angleVentReel : angle entre la direction d'où vient le vent et la route du
// bateau, de 0 à 180°, et son côté (RG-NAV-51).
func angleVentReel(directionVent, route float64) (angle float64, tribord bool) {
	d := math.Mod(directionVent-route, 360)
	if d < 0 {
		d += 360
	}
	if d <= 180 {
		return d, true
	}
	return 360 - d, false
}

// Forces classiques (RG-NAV-52), en nœuds.
var forcesClassiques = []float64{6, 8, 10, 12, 16, 20, 25}

const (
	largeurCase      = 5  // degrés (D-462, qui remplace les cases de 10°)
	nombreCases      = 36 // de 0 à 180°
	pointsMinParCase = 1
	centilePolaire   = 0.9
)

// courbePolaire : valeur de chaque case de 5° pour une force de vent ;
// NaN quand la case a aucun point (D-393).
type courbePolaire struct {
	Force   float64
	Tribord [nombreCases]float64
	Babord  [nombreCases]float64
	Points  int
}

// polaire : résultat du calcul.
type polaire struct {
	Pourcentage bool // valeurs en % de la vitesse du vent, sinon en nœuds
	Courbes     []courbePolaire
	Points      int // points retenus
}

// optionsPolaire : les trois choix de RG-NAV-52.
type optionsPolaire struct {
	Pourcentage      bool
	ForcesNavigation bool   // forces rencontrées, arrondies au nœud pair
	Voilure          string // « » : toutes les voilures
	// Echelle : valeur du cercle extérieur, fixée pour que l'échelle ne
	// change pas pendant l'animation de la polaire ; 0 : selon les valeurs.
	Echelle float64
	// AlluresDirectes : allures de « Polaire en direct » (RG-NAV-71,
	// D-453) au lieu des rayons de RG-NAV-52.
	AlluresDirectes bool
}

// forcePolaire : force à laquelle va un point.
func forcePolaire(vent float64, forcesNavigation bool) float64 {
	if forcesNavigation {
		f := 2 * math.Round(vent/2)
		if f < 2 {
			f = 2
		}
		return f
	}
	meilleure, ecart := forcesClassiques[0], math.Inf(1)
	for _, f := range forcesClassiques {
		if e := math.Abs(vent - f); e < ecart {
			meilleure, ecart = f, e
		}
	}
	return meilleure
}

// centile : centile p (0 à 1) par interpolation linéaire, valeurs triées.
func centile(triees []float64, p float64) float64 {
	if len(triees) == 0 {
		return math.NaN()
	}
	r := p * float64(len(triees)-1)
	i := int(math.Floor(r))
	if i >= len(triees)-1 {
		return triees[len(triees)-1]
	}
	return triees[i] + (r-float64(i))*(triees[i+1]-triees[i])
}

// calculerPolaire : RG-NAV-52. Les points sans vent ou sans vitesse sont
// écartés par l'appelant ; ici, un vent nul est écarté (pas de pourcentage).
func calculerPolaire(points []pointPolaire, o optionsPolaire) polaire {
	type cle struct {
		force   float64
		tribord bool
		cas     int
	}
	valeurs := map[cle][]float64{}
	parForce := map[float64]int{}
	p := polaire{Pourcentage: o.Pourcentage}
	for _, pt := range points {
		if o.Voilure != "" && pt.Voilure != o.Voilure {
			continue
		}
		if pt.Vent <= 0 || pt.Vitesse < 0 || math.IsNaN(pt.Angle) {
			continue
		}
		c := int(pt.Angle / largeurCase)
		if c >= nombreCases {
			c = nombreCases - 1
		}
		v := pt.Vitesse
		if o.Pourcentage {
			v = 100 * pt.Vitesse / pt.Vent
		}
		f := forcePolaire(pt.Vent, o.ForcesNavigation)
		k := cle{f, pt.Tribord, c}
		valeurs[k] = append(valeurs[k], v)
		parForce[f]++
		p.Points++
	}
	forces := make([]float64, 0, len(parForce))
	for f := range parForce {
		forces = append(forces, f)
	}
	// Forces de la navigation : 8 courbes au plus, celles qui ont le plus
	// de points (palette de 8 couleurs, jamais recyclée ; choix technique).
	if o.ForcesNavigation && len(forces) > len(couleursPolaire) {
		sort.Slice(forces, func(i, j int) bool {
			if parForce[forces[i]] != parForce[forces[j]] {
				return parForce[forces[i]] > parForce[forces[j]]
			}
			return forces[i] < forces[j]
		})
		forces = forces[:len(couleursPolaire)]
	}
	sort.Float64s(forces)
	for _, f := range forces {
		cb := courbePolaire{Force: f, Points: parForce[f]}
		for c := 0; c < nombreCases; c++ {
			cb.Tribord[c] = valeurCase(valeurs[cle{f, true, c}])
			cb.Babord[c] = valeurCase(valeurs[cle{f, false, c}])
		}
		p.Courbes = append(p.Courbes, cb)
	}
	return p
}

func valeurCase(v []float64) float64 {
	if len(v) < pointsMinParCase {
		return math.NaN()
	}
	t := append([]float64(nil), v...)
	sort.Float64s(t)
	return centile(t, centilePolaire)
}

// maximum : plus grande valeur de la polaire, 0 si vide.
func (p polaire) maximum() float64 {
	m := 0.0
	for _, c := range p.Courbes {
		for i := 0; i < nombreCases; i++ {
			if !math.IsNaN(c.Tribord[i]) && c.Tribord[i] > m {
				m = c.Tribord[i]
			}
			if !math.IsNaN(c.Babord[i]) && c.Babord[i] > m {
				m = c.Babord[i]
			}
		}
	}
	return m
}

// textePolaireRoutage : RG-NAV-54. Tableau angle × force, séparé par des
// tabulations, en nœuds, forces classiques, deux côtés réunis (centile des
// points des deux côtés), lu par qtVlm et OpenCPN. Une case vide vaut 0.
func textePolaireRoutage(points []pointPolaire) string {
	reunis := make([]pointPolaire, len(points))
	for i, pt := range points {
		pt.Tribord = true
		reunis[i] = pt
	}
	p := calculerPolaire(reunis, optionsPolaire{})
	var b strings.Builder
	b.WriteString("TWA\\TWS")
	for _, f := range forcesClassiques {
		b.WriteString("\t" + strconv.FormatFloat(f, 'f', -1, 64))
	}
	b.WriteString("\r\n")
	parForce := map[float64]courbePolaire{}
	for _, c := range p.Courbes {
		parForce[c.Force] = c
	}
	b.WriteString("0")
	for range forcesClassiques {
		b.WriteString("\t0")
	}
	b.WriteString("\r\n")
	for c := 0; c < nombreCases; c++ {
		b.WriteString(strconv.FormatFloat(float64(c*largeurCase)+largeurCase/2.0, 'f', -1, 64))
		for _, f := range forcesClassiques {
			v := 0.0
			if cb, ok := parForce[f]; ok && !math.IsNaN(cb.Tribord[c]) {
				v = cb.Tribord[c]
			}
			b.WriteString("\t" + strconv.FormatFloat(math.Round(v*10)/10, 'f', 1, 64))
		}
		b.WriteString("\r\n")
	}
	b.WriteString(texteOptimales(p))
	return b.String()
}

// textesPolaire : textes du dessin, dans la langue de l'utilisateur.
type textesPolaire struct {
	VentReel, VentArriere, Tribord, Babord, Unite, Vide string
	Allures                                             [7]string // près serré, près, bon plein, petit largue, vent de travers, grand largue, vent arrière
	// AlluresDirectes : bout au vent, près, bon plein, travers, largue,
	// grand largue, vent arrière (RG-NAV-71, D-453).
	AlluresDirectes [7]string
}

// Couleurs des forces de vent : palette catégorielle validée (dataviz,
// ordre fixe, jamais recyclée) ; la couleur suit la force, pas son rang.
var couleursPolaire = []string{"#257de0", "#f47230", "#00b894", "#f2a600", "#ee7fac", "#008a17", "#6a4ce2", "#ec4647"}

// couleurForce : forces classiques, une couleur fixe par force ; forces de
// la navigation (8 au plus), dans l'ordre des forces.
func couleurForce(f float64, rang int, forcesNavigation bool) string {
	if !forcesNavigation {
		for i, fc := range forcesClassiques {
			if fc == f {
				return couleursPolaire[i]
			}
		}
	}
	return couleursPolaire[rang%len(couleursPolaire)]
}

// Rayons des allures nommés (RG-NAV-52), angles de l'exemple.
var anglesAllures = [7]float64{40, 45, 55, 80, 90, 130, 180}

// Allures de « Polaire en direct » (RG-NAV-71, D-453) : limites des
// secteurs, puis noms (sauf bout au vent et vent arrière, sur l'axe) au
// milieu de leur secteur.
var (
	limitesAlluresDirectes = []float64{30, 45, 60, 90, 110, 140, 160}
	alluresDirectes        = []struct {
		angle float64
		texte string
	}{{37.5, "30–45°"}, {52.5, "45–60°"}, {90, "90°"}, {125, "110–140°"}, {150, "140–160°"}}
)

// pasGraduation : pas « rond » des cercles de vitesse.
func pasGraduation(max float64, pourcentage bool) float64 {
	pas := []float64{1, 2, 5}
	if pourcentage {
		pas = []float64{10, 20, 25, 50}
	}
	for _, p := range pas {
		if max/p <= 6 {
			return p
		}
	}
	return pas[len(pas)-1] * math.Ceil(max/(6*pas[len(pas)-1]))
}

// svgPolaire : dessin de RG-NAV-52, cercle entier, vent réel en haut,
// tribord amures à droite, bâbord amures à gauche. SVG autonome, sans
// bibliothèque ni JavaScript, comme les cartes.
// Dimensions du dessin de la polaire, aussi utilisées par la polaire en
// direct pour placer la traînée (RG-NAV-63).
const (
	largeurPolaire, hauteurPolaire = 760.0, 600.0
	cxPolaire, cyPolaire           = 380.0, 300.0
	rayonPolaire                   = 230.0
)

// echelleDessin : valeur du cercle extérieur quand la plus grande valeur
// dessinée est max : un nombre entier de pas de graduation.
func echelleDessin(max float64, pourcentage bool) float64 {
	pas := pasGraduation(max, pourcentage)
	return pas * math.Ceil(max/pas)
}

// xyPolaire : place d'une valeur v à l'angle donné, pour une échelle.
func xyPolaire(angle, v, echelle float64, tribord bool) (float64, float64) {
	a := angle * math.Pi / 180
	r := v / echelle * rayonPolaire
	x := r * math.Sin(a)
	if !tribord {
		x = -x
	}
	return cxPolaire + x, cyPolaire - r*math.Cos(a)
}

func svgPolaire(p polaire, o optionsPolaire, t textesPolaire) string {
	const (
		largeur, hauteur = largeurPolaire, hauteurPolaire
		cx, cy           = cxPolaire, cyPolaire
		rayon            = rayonPolaire
	)
	var b strings.Builder
	// Attributs de présentation plutôt qu'une feuille de style : la page
	// n'accepte pas de style dans le document (Content-Security-Policy).
	fmt.Fprintf(&b, `<svg class="polaire" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" role="img" aria-label="%s" font-family="Inter, Arial, sans-serif" font-size="12" fill="#0E2A47">`, largeur, hauteur, echapperXML(t.VentReel))
	fmt.Fprintf(&b, `<rect width="%g" height="%g" fill="#ffffff"/>`, largeur, hauteur)
	max := math.Max(p.maximum(), o.Echelle)
	if max <= 0 {
		fmt.Fprintf(&b, `<circle fill="none" stroke="#d6e6f2" cx="%g" cy="%g" r="%g"/><text x="%g" y="%g" text-anchor="middle" fill="#5b6b7a">%s</text></svg>`, cx, cy, rayon, cx, cy, echapperXML(t.Vide))
		return b.String()
	}
	pas := pasGraduation(max, p.Pourcentage)
	echelle := echelleDessin(max, p.Pourcentage)
	r := func(v float64) float64 { return v / echelle * rayon }
	xy := func(angle, v float64, tribord bool) (float64, float64) { return xyPolaire(angle, v, echelle, tribord) }
	// Cercles de vitesse gradués.
	for v := pas; v <= echelle+1e-9; v += pas {
		fmt.Fprintf(&b, `<circle fill="none" stroke="#d6e6f2" cx="%g" cy="%g" r="%.1f"/>`, cx, cy, r(v))
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#5b6b7a" text-anchor="middle">%s</text>`, cx, cy-r(v)-3, graduationPolaire(v, p.Pourcentage, t.Unite))
	}
	haut := t.VentReel
	if o.AlluresDirectes {
		haut += " · " + t.AlluresDirectes[0] + " 0°"
		for _, a := range limitesAlluresDirectes {
			for _, tri := range []bool{true, false} {
				x, y := xy(a, echelle, tri)
				fmt.Fprintf(&b, `<line stroke="#b8cadb" stroke-dasharray="3 3" x1="%g" y1="%g" x2="%.1f" y2="%.1f"/>`, cx, cy, x, y)
			}
		}
		for i, al := range alluresDirectes {
			x, y := xy(al.angle, echelle*1.04, true)
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="start" font-size="11" fill="#5b6b7a">%s %s</text>`, x, y+4, echapperXML(t.AlluresDirectes[i+1]), al.texte)
		}
	} else {
		// Rayons des allures, des deux côtés ; noms du côté tribord.
		for i, a := range anglesAllures {
			for _, tri := range []bool{true, false} {
				x, y := xy(a, echelle, tri)
				fmt.Fprintf(&b, `<line stroke="#b8cadb" x1="%g" y1="%g" x2="%.1f" y2="%.1f"/>`, cx, cy, x, y)
			}
			if a == 45 || a == 180 { // trop proches de leurs voisins, ou en bas
				continue
			}
			x, y := xy(a, echelle*1.04, true)
			ancre := "start"
			if a > 175 {
				ancre = "middle"
			}
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="%s" fill="#5b6b7a">%s %g°</text>`, x, y+4, ancre, echapperXML(t.Allures[i]), a)
		}
	}
	fmt.Fprintf(&b, `<text x="%g" y="%g" text-anchor="middle" font-weight="600">▼ %s</text>`, cx, cy-rayon-28, echapperXML(haut))
	fmt.Fprintf(&b, `<text x="%g" y="%g" text-anchor="middle" fill="#5b6b7a">%s</text>`, cx, cy+rayon+24, echapperXML(t.VentArriere))
	fmt.Fprintf(&b, `<text x="%g" y="%g" text-anchor="end" fill="#5b6b7a">%s</text>`, largeur-12, 20.0, echapperXML(t.Tribord)+" →")
	fmt.Fprintf(&b, `<text x="12" y="20" fill="#5b6b7a">← %s</text>`, echapperXML(t.Babord))
	// Courbes : une par force, coupée là où les cases manquent, lissée.
	for rang, c := range p.Courbes {
		coul := couleurForce(c.Force, rang, o.ForcesNavigation)
		titre := strconv.FormatFloat(c.Force, 'f', -1, 64) + " nds"
		for _, tri := range []bool{true, false} {
			vals := c.Tribord
			if !tri {
				vals = c.Babord
			}
			for _, morceau := range morceaux(vals) {
				pts := make([][2]float64, len(morceau))
				for i, k := range morceau {
					x, y := xy(float64(k*largeurCase+largeurCase/2), vals[k], tri)
					pts[i] = [2]float64{x, y}
				}
				fmt.Fprintf(&b, `<path fill="none" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" stroke="%s" d="%s"><title>%s</title></path>`, coul, cheminLisse(pts), titre)
				for i, k := range morceau {
					fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s" stroke="#ffffff" stroke-width="2"><title>%s, %d°–%d° : %s</title></circle>`,
						pts[i][0], pts[i][1], coul, titre, k*largeurCase, (k+1)*largeurCase, valeurTexte(vals[k], p.Pourcentage, t.Unite))
				}
			}
		}
	}
	// Légende.
	y := hauteur - 18.0
	x := 12.0
	for rang, c := range p.Courbes {
		coul := couleurForce(c.Force, rang, o.ForcesNavigation)
		titre := strconv.FormatFloat(c.Force, 'f', -1, 64) + " nds"
		fmt.Fprintf(&b, `<line x1="%g" y1="%g" x2="%g" y2="%g" stroke="%s" stroke-width="3" stroke-linecap="round"/><text x="%g" y="%g">%s</text>`, x, y-4, x+18, y-4, coul, x+24, y, titre)
		x += 74
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func graduationPolaire(v float64, pourcentage bool, unite string) string {
	if pourcentage {
		return strconv.FormatFloat(v, 'f', -1, 64) + " %"
	}
	return strconv.FormatFloat(v, 'f', -1, 64) + " " + echapperXML(unite)
}

func valeurTexte(v float64, pourcentage bool, unite string) string {
	if pourcentage {
		return strconv.Itoa(int(math.Round(v))) + " %"
	}
	return strings.Replace(strconv.FormatFloat(v, 'f', 1, 64), ".", ",", 1) + " " + unite
}

// morceaux : suites de cases consécutives qui ont une valeur.
func morceaux(vals [nombreCases]float64) [][]int {
	var res [][]int
	var cour []int
	for i, v := range vals {
		if math.IsNaN(v) {
			if len(cour) > 0 {
				res = append(res, cour)
			}
			cour = nil
			continue
		}
		cour = append(cour, i)
	}
	if len(cour) > 0 {
		res = append(res, cour)
	}
	return res
}

// cheminLisse : courbe de Catmull-Rom passant par les points, en Bézier
// cubiques (courbe lissée entre les cases, RG-NAV-52).
func cheminLisse(pts [][2]float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "M%.1f,%.1f", pts[0][0], pts[0][1])
	for i := 0; i+1 < len(pts); i++ {
		p0, p1, p2, p3 := pts[max(i-1, 0)], pts[i], pts[i+1], pts[min(i+2, len(pts)-1)]
		c1 := [2]float64{p1[0] + (p2[0]-p0[0])/6, p1[1] + (p2[1]-p0[1])/6}
		c2 := [2]float64{p2[0] - (p3[0]-p1[0])/6, p2[1] - (p3[1]-p1[1])/6}
		fmt.Fprintf(&b, " C%.1f,%.1f %.1f,%.1f %.1f,%.1f", c1[0], c1[1], c2[0], c2[1], p2[0], p2[1])
	}
	return b.String()
}

func echapperXML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
