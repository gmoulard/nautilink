package main

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// Allures du bateau sur « Polaire en direct » (RG-NAV-71, D-451) : d'après
// la polaire du bateau (ses navigations terminées), même sans point mesuré,
// la vitesse optimale selon l'allure pour la force du vent du moment (sinon
// la force la mieux connue), et les meilleurs angles de remontée et de
// descente (meilleur VMG), à bâbord et à tribord.

// allures : vitesses en nœuds, NaN pour une case sans valeur.
type allures struct {
	Force              float64
	Vitesses           [nombreCases]float64
	Remontee, Descente float64 // angles du meilleur VMG ; 0 : inconnu
	// Destination connue (D-453) : meilleur VMG vers elle, tribord et
	// bâbord amures ; 0 : inconnu (descente vers le vent arrière).
	DescenteTribord, DescenteBabord float64
}

// alluresJSON : champ « allures » de GET …/polaire/points.
type alluresJSON struct {
	ForceNoeuds    float64    `json:"forceNoeuds"`
	Vitesses       []*float64 `json:"vitessesNoeuds"`
	RemonteeDegres float64    `json:"remonteeDegres"`
	DescenteDegres float64    `json:"descenteDegres"`
	// Destination connue (D-453) : angles du meilleur VMG vers elle ;
	// absents sans destination ou sans vent.
	DescenteTribordDegres float64 `json:"descenteTribordDegres,omitempty"`
	DescenteBabordDegres  float64 `json:"descenteBabordDegres,omitempty"`
}

func (al *allures) json() *alluresJSON {
	if al == nil {
		return nil
	}
	return &alluresJSON{ForceNoeuds: al.Force, Vitesses: casesAPI(al.Vitesses), RemonteeDegres: al.Remontee, DescenteDegres: al.Descente,
		DescenteTribordDegres: al.DescenteTribord, DescenteBabordDegres: al.DescenteBabord}
}

// calculerAllures : courbe de la force la plus proche du vent (vent ≤ 0 :
// celle qui a le plus de points), les deux côtés réunis (le plus rapide).
func calculerAllures(pts []pointPolaire, vent float64) *allures {
	p := calculerPolaire(pts, optionsPolaire{})
	if len(p.Courbes) == 0 {
		return nil
	}
	c := p.Courbes[0]
	for _, k := range p.Courbes[1:] {
		if (vent > 0 && math.Abs(k.Force-vent) < math.Abs(c.Force-vent)) || (vent <= 0 && k.Points > c.Points) {
			c = k
		}
	}
	al := &allures{Force: c.Force}
	haut, bas := 0.0, 0.0
	for i := range al.Vitesses {
		v := math.NaN()
		for _, x := range []float64{c.Tribord[i], c.Babord[i]} {
			if !math.IsNaN(x) && (math.IsNaN(v) || x > v) {
				v = x
			}
		}
		al.Vitesses[i] = v
		if math.IsNaN(v) {
			continue
		}
		a := float64(i*largeurCase) + largeurCase/2.0
		vmg := v * math.Cos(a*math.Pi/180)
		if vmg > haut {
			haut, al.Remontee = vmg, a
		}
		if -vmg > bas {
			bas, al.Descente = -vmg, a
		}
	}
	return al
}

// versDestination : meilleurs angles du vent réel pour progresser vers la
// destination (meilleur VMG vers elle), tribord et bâbord amures, le vent
// venant de direction et la destination au relèvement releve (D-453).
func (al *allures) versDestination(direction, releve float64) {
	for _, tri := range []bool{true, false} {
		meilleur, angle := 0.0, 0.0
		for i, v := range al.Vitesses {
			if math.IsNaN(v) {
				continue
			}
			a := float64(i*largeurCase) + largeurCase/2.0
			route := direction + a // bâbord amures : vent à gauche
			if tri {
				route = direction - a
			}
			if vmg := v * math.Cos((route-releve)*math.Pi/180); vmg > meilleur {
				meilleur, angle = vmg, a
			}
		}
		if tri {
			al.DescenteTribord = angle
		} else {
			al.DescenteBabord = angle
		}
	}
}

// descente : angle de la droite orange d'un côté (D-453).
func (al *allures) descente(tribord bool) float64 {
	if al.DescenteTribord > 0 || al.DescenteBabord > 0 {
		if tribord {
			return al.DescenteTribord
		}
		return al.DescenteBabord
	}
	return al.Descente
}

// maximum : plus grande vitesse, en nœuds ou en % de la force.
func (al *allures) maximum(pourcentage bool) float64 {
	m := 0.0
	for _, v := range al.Vitesses {
		if !math.IsNaN(v) {
			m = math.Max(m, al.valeur(v, pourcentage))
		}
	}
	return m
}

func (al *allures) valeur(v float64, pourcentage bool) float64 {
	if pourcentage {
		return 100 * v / al.Force
	}
	return v
}

// svgAllures : courbe des vitesses optimales en pointillé, droites de
// remontée (vert) et de descente (orange) des deux côtés.
func svgAllures(al *allures, echelle float64, pourcentage bool) string {
	if al == nil || echelle <= 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<g class="allures">`)
	for _, tri := range []bool{true, false} {
		var pts []string
		for i, v := range al.Vitesses {
			if math.IsNaN(v) {
				continue
			}
			x, y := xyPolaire(float64(i*largeurCase)+largeurCase/2.0, al.valeur(v, pourcentage), echelle, tri)
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
		}
		if len(pts) > 1 {
			fmt.Fprintf(&b, `<polyline fill="none" stroke="#5b6b7a" stroke-width="2" stroke-dasharray="6 4" points="%s"/>`, strings.Join(pts, " "))
		}
		for _, d := range []struct {
			angle   float64
			couleur string
		}{{al.Remontee, "#1e9e5a"}, {al.descente(tri), "#e08a00"}} {
			if d.angle > 0 {
				x, y := xyPolaire(d.angle, echelle, echelle, tri)
				fmt.Fprintf(&b, `<line x1="%g" y1="%g" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="2.5"/>`, cxPolaire, cyPolaire, x, y, d.couleur)
			}
		}
	}
	b.WriteString(`</g>`)
	return b.String()
}

// alluresNavigation : allures du bateau de la navigation, pour le vent du
// dernier point, et la destination si elle est connue (D-453) ; nil sans
// polaire du bateau.
func (a *app) alluresNavigation(ctx context.Context, n navLigne, pts []pointPolaire) *allures {
	bateau, err := a.pointsPolaireBateau(ctx, n.navigateur, n.bateau)
	if err != nil {
		return nil
	}
	vent := -1
	for i := len(pts) - 1; i >= 0; i-- {
		if pts[i].Vent > 0 {
			vent = i
			break
		}
	}
	if vent < 0 {
		return calculerAllures(bateau, 0)
	}
	al := calculerAllures(bateau, pts[vent].Vent)
	if d := n.destination; al != nil && d != nil && d.Position != nil {
		p := pts[vent]
		al.versDestination(p.Direction, cap(positionJSON{Latitude: p.Latitude, Longitude: p.Longitude}, *d.Position))
	}
	return al
}
