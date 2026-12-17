package main

import (
	"context"
	"math"
	"strconv"
	"strings"
)

// Polaire des vitesses dans le PDF du log de nav (RG-NAV-52, D-371,
// D-372) : polaire du bateau, en nœuds, forces classiques, toutes
// voilures, dessinée avec les traits du petit rédacteur de PDF.

// pointsPolaireExport : points des navigations terminées du log exporté.
func (a *app) pointsPolaireExport(ctx context.Context, navs []navigationExport) []pointPolaire {
	var pts []pointPolaire
	for _, n := range navs {
		if n.Etat == "en_cours" {
			continue
		}
		vents, err := a.ventsDe(ctx, n.ID)
		if err != nil {
			continue // polaire sans le vent de Météo-France de cette navigation
		}
		grib, _ := a.ventsFichiersBateau(ctx, n.Bateau.ID)
		pts = append(pts, pointsDeNavigation(n.Evenements, vents, grib)...)
	}
	return pts
}

// rgb : « #257de0 » → {37, 125, 224}.
func rgb(hexa string) [3]int {
	v, _ := strconv.ParseUint(strings.TrimPrefix(hexa, "#"), 16, 32)
	return [3]int{int(v >> 16 & 0xff), int(v >> 8 & 0xff), int(v & 0xff)}
}

// lisser : points de la courbe de Catmull-Rom qui passe par [pts] (la
// même que cheminLisse), 8 par intervalle.
func lisser(pts [][2]float64) [][2]float64 {
	if len(pts) < 2 {
		return pts
	}
	res := [][2]float64{pts[0]}
	for i := 0; i+1 < len(pts); i++ {
		p0, p1, p2, p3 := pts[max(i-1, 0)], pts[i], pts[i+1], pts[min(i+2, len(pts)-1)]
		c1 := [2]float64{p1[0] + (p2[0]-p0[0])/6, p1[1] + (p2[1]-p0[1])/6}
		c2 := [2]float64{p2[0] - (p3[0]-p1[0])/6, p2[1] - (p3[1]-p1[1])/6}
		for k := 1; k <= 8; k++ {
			t := float64(k) / 8
			u := 1 - t
			res = append(res, [2]float64{
				u*u*u*p1[0] + 3*u*u*t*c1[0] + 3*u*t*t*c2[0] + t*t*t*p2[0],
				u*u*u*p1[1] + 3*u*u*t*c1[1] + 3*u*t*t*c2[1] + t*t*t*p2[1]})
		}
	}
	return res
}

// polairePDF : section « Polaire des vitesses » du PDF du log de nav.
func polairePDF(doc *docPDF, pts []pointPolaire) {
	const rayon = 170.0
	o := optionsPolaire{}
	p := calculerPolaire(pts, o)
	t := textesPolaireDe("fr")
	doc.besoin(2*rayon + 130)
	doc.espace(14)
	doc.paragraphe("Polaire des vitesses du bateau", 13, true, 0)
	max := p.maximum()
	if max <= 0 {
		doc.paragraphe(t.Vide, 10, false, 0)
		return
	}
	filet := [3]int{214, 230, 242}
	cx, cy := largeurA4/2, doc.y+rayon+26
	pas := pasGraduation(max, false)
	echelle := pas * math.Ceil(max/pas)
	r := func(v float64) float64 { return v / echelle * rayon }
	xy := func(angle, v float64, tribord bool) [2]float64 {
		a := angle * math.Pi / 180
		x := r(v) * math.Sin(a)
		if !tribord {
			x = -x
		}
		return [2]float64{cx + x, cy - r(v)*math.Cos(a)}
	}
	for v := pas; v <= echelle+1e-9; v += pas {
		var cercle [][2]float64
		for k := 0; k <= 72; k++ {
			cercle = append(cercle, xy(float64(k)*5, v, true))
		}
		doc.polyligne(cercle, 0.5, filet)
		doc.texte(cx+2, cy-r(v)-2, 7, false, graduationPolaire(v, false, t.Unite))
	}
	for i, a := range anglesAllures {
		for _, tri := range []bool{true, false} {
			doc.polyligne([][2]float64{{cx, cy}, xy(a, echelle, tri)}, 0.4, [3]int{184, 202, 219})
		}
		if a == 45 || a == 180 {
			continue
		}
		q := xy(a, echelle*1.04, true)
		doc.texte(q[0], q[1]+3, 7, false, t.Allures[i]+" "+strconv.FormatFloat(a, 'f', -1, 64)+"°")
	}
	haut := t.VentReel
	doc.texte(cx-largeurTexte(haut, 9, true)/2, cy-rayon-14, 9, true, haut)
	doc.texte(cx-largeurTexte(t.VentArriere, 8, false)/2, cy+rayon+14, 8, false, t.VentArriere)
	doc.texte(margePDF, cy-rayon-14, 8, false, "< "+t.Babord)
	doc.texte(largeurA4-margePDF-largeurTexte(t.Tribord+" >", 8, false), cy-rayon-14, 8, false, t.Tribord+" >")
	for rang, c := range p.Courbes {
		coul := rgb(couleurForce(c.Force, rang, false))
		for _, tri := range []bool{true, false} {
			vals := c.Tribord
			if !tri {
				vals = c.Babord
			}
			for _, m := range morceaux(vals) {
				var q [][2]float64
				for _, k := range m {
					q = append(q, xy(float64(k*largeurCase+largeurCase/2), vals[k], tri))
				}
				doc.polyligne(lisser(q), 1.5, coul)
				for _, x := range q {
					doc.cercle(x[0], x[1], 2.5, coul)
				}
			}
		}
	}
	doc.y = cy + rayon + 30
	x := margePDF
	for rang, c := range p.Courbes {
		titre := strconv.FormatFloat(c.Force, 'f', -1, 64) + " nds"
		doc.polyligne([][2]float64{{x, doc.y - 3}, {x + 14, doc.y - 3}}, 2.5, rgb(couleurForce(c.Force, rang, false)))
		doc.texte(x+18, doc.y, 8, false, titre)
		x += 62
	}
	doc.espace(8)
	doc.paragraphe("Vent prévu par Météo-France, sauf vent saisi à bord ou fichier météo importé, et vitesse sur le fond (le courant compte) ; moments au moteur écartés ; 90e centile par tranche de 10° ; "+
		strconv.Itoa(p.Points)+" points. Choix des forces, voilure et pourcentage du vent : sur l'Application web.", 8, false, 0)
}
