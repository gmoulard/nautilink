package main

// Polaire des vitesses d'un bateau (RG-NAV-51, RG-NAV-52, D-371, TODO-4.53) :
// calculée sur toutes les navigations de son log de nav, avec les droits du
// log de nav (logAvecJournal) ; vitesse et route du GPS de chaque position
// automatique, sinon vitesse et route sur le fond entre deux positions
// successives ; vent de Météo-France de chaque position (RG-NAV-55). Le
// dessin (dessinPolaire) sert au PDF du log de nav et au SVG de
// l'Application web.

import (
	"fmt"
	"html"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// forcesPolaire : forces de vent de la polaire, en nœuds (RG-NAV-52).
var forcesPolaire = []int{6, 8, 10, 12, 16, 20, 25}

const (
	casePolaire       = 10  // largeur d'une case d'angle, en degrés
	pointsMinPolaire  = 3   // points au moins pour dessiner une case
	centilePolaire    = 0.9 // valeur d'une case : 90e centile des vitesses
	nombreCasesAngles = 180 / casePolaire
)

// polaireJSON : polaire d'un bateau rendue par l'API (schéma Polaire).
type polaireJSON struct {
	BateauID     string          `json:"bateauId"`
	NombrePoints int             `json:"nombrePoints"`
	Courbes      []courbePolaire `json:"courbes"`
}

// courbePolaire : une courbe par force de vent qui a au moins une case.
type courbePolaire struct {
	ForceNoeuds int            `json:"forceNoeuds"`
	Points      []pointPolaire `json:"points"`
}

// pointPolaire : une case de 10° : angle du milieu de la case, 90e centile
// des vitesses et nombre de points.
type pointPolaire struct {
	AngleDegres   int     `json:"angleDegres"`
	VitesseNoeuds float64 `json:"vitesseNoeuds"`
	Nombre        int     `json:"nombre"`
}

// forcePolaire : force de la polaire retenue pour un vent de v nœuds : la
// plus proche, bornes à mi-chemin entre deux forces et d'un demi-écart
// au-delà des forces extrêmes (de 5 à 27,5 nœuds) ; 0 hors de ces bornes.
// Proposition non validée : Q-111.
func forcePolaire(v float64) int {
	for i, f := range forcesPolaire {
		var bas, haut float64
		switch {
		case i == 0:
			bas = float64(f) - float64(forcesPolaire[1]-f)/2
		default:
			bas = float64(forcesPolaire[i-1]+f) / 2
		}
		switch {
		case i == len(forcesPolaire)-1:
			haut = float64(f) + float64(f-forcesPolaire[i-1])/2
		default:
			haut = float64(f+forcesPolaire[i+1]) / 2
		}
		if v >= bas && v < haut {
			return f
		}
	}
	return 0
}

// routeEntre : route initiale de p vers q, en degrés (0 à 360).
func routeEntre(p, q positionJSON) float64 {
	rad := math.Pi / 180
	y := math.Sin((q.Longitude-p.Longitude)*rad) * math.Cos(q.Latitude*rad)
	x := math.Cos(p.Latitude*rad)*math.Sin(q.Latitude*rad) - math.Sin(p.Latitude*rad)*math.Cos(q.Latitude*rad)*math.Cos((q.Longitude-p.Longitude)*rad)
	return math.Mod(math.Atan2(y, x)/rad+360, 360)
}

// angleAuVent : angle entre la route du bateau et la direction d'où vient
// le vent réel, de 0° (vent debout) à 180° (vent arrière), bâbord et
// tribord confondus.
func angleAuVent(route, vent float64) float64 {
	d := math.Mod(math.Abs(route-vent), 360)
	if d > 180 {
		d = 360 - d
	}
	return d
}

// positionPourPolaire : position automatique retenue (RG-NAV-52) : ni
// masquée, ni « GPS non disponible » (RG-GPS-07), ni choisie sur la carte
// (RG-WEB-05).
func positionPourPolaire(e evenementJSON) bool {
	return e.Type == "position_automatique" && e.Position != nil && !e.Masque && !e.Position.ChoisieSurCarte &&
		(e.GpsDisponible == nil || *e.GpsDisponible)
}

// calculerPolaire : polaire des navigations données (RG-NAV-52).
func calculerPolaire(bateau string, navs []navigationExport) polaireJSON {
	vitesses := map[int]*[nombreCasesAngles][]float64{}
	total := 0
	for _, n := range navs {
		var precedente *positionJSON
		for _, e := range n.Evenements {
			if !positionPourPolaire(e) {
				continue
			}
			p := *e.Position
			prec := precedente
			precedente = &p
			if e.Vent == nil {
				continue
			}
			force := forcePolaire(e.Vent.VitesseNoeuds)
			if force == 0 {
				continue
			}
			var vitesse, route float64
			var avecVitesse, avecRoute bool
			if p.VitesseMetresSeconde != nil {
				vitesse, avecVitesse = *p.VitesseMetresSeconde*noeudsParMs, true
			}
			if p.RouteDegres != nil {
				route, avecRoute = *p.RouteDegres, true
			}
			if (!avecVitesse || !avecRoute) && prec != nil {
				// sur le fond, entre la position précédente et celle-ci (RG-NAV-51)
				dt := p.HeureAcquisition.Sub(prec.HeureAcquisition).Seconds()
				d := distance(*prec, p)
				if !avecVitesse && dt > 0 {
					vitesse, avecVitesse = d/dt*noeudsParMs, true
				}
				if !avecRoute && d > 0 {
					route, avecRoute = routeEntre(*prec, p), true
				}
			}
			if !avecVitesse || !avecRoute {
				continue
			}
			k := min(int(angleAuVent(route, float64(e.Vent.DirectionDegres))/casePolaire), nombreCasesAngles-1)
			if vitesses[force] == nil {
				vitesses[force] = &[nombreCasesAngles][]float64{}
			}
			vitesses[force][k] = append(vitesses[force][k], vitesse)
			total++
		}
	}
	r := polaireJSON{BateauID: bateau, NombrePoints: total, Courbes: []courbePolaire{}}
	for _, f := range forcesPolaire {
		cases := vitesses[f]
		if cases == nil {
			continue
		}
		c := courbePolaire{ForceNoeuds: f}
		for k, v := range cases {
			if len(v) < pointsMinPolaire {
				continue
			}
			c.Points = append(c.Points, pointPolaire{AngleDegres: k*casePolaire + casePolaire/2, VitesseNoeuds: *arrondiA(centile(v, centilePolaire), 1), Nombre: len(v)})
		}
		if len(c.Points) > 0 {
			r.Courbes = append(r.Courbes, c)
		}
	}
	return r
}

// centile : p-ième centile des valeurs, par le rang le plus proche.
func centile(v []float64, p float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	k := int(math.Ceil(p*float64(len(s)))) - 1
	return s[max(0, min(k, len(s)-1))]
}

// ------------------------------------------------------------------ dessin

// libellesPolaire : textes du dessin, dans la langue de la page.
type libellesPolaire struct {
	ventReel string
	allures  [7]string               // près serré … vent arrière
	vitesse  func(noeuds int) string // graduation d'un cercle : « 2 nds »
	force    func(noeuds int) string // légende d'une courbe : « 12 nœuds »
}

// angles des allures (RG-NAV-52), dans l'ordre de libellesPolaire.allures.
var anglesAllures = [7]int{40, 45, 55, 80, 90, 130, 180}

// libellesPolaireFr : textes français (PDF du log de nav).
var libellesPolaireFr = libellesPolaire{
	ventReel: "Vent réel",
	allures:  [7]string{"Près serré", "Près", "Bon plein", "Petit largue", "Vent de travers", "Grand largue", "Vent arrière"},
	vitesse: func(n int) string {
		if n == 1 {
			return "1 nd"
		}
		return strconv.Itoa(n) + " nds"
	},
	force: func(n int) string { return strconv.Itoa(n) + " nœuds" },
}

// couleursForces : une couleur par force de vent, du plus clair au plus
// soutenu.
var couleursForces = map[int][3]int{6: {79, 163, 217}, 8: {31, 111, 181}, 10: {46, 158, 106}, 12: {120, 170, 40},
	16: {224, 160, 48}, 20: {210, 96, 58}, 25: {160, 48, 112}}

var (
	couleurRayon  = [3]int{224, 123, 57}
	couleurCercle = [3]int{190, 196, 204}
	couleurAxe    = [3]int{40, 40, 40}
)

type textePolaire struct {
	X, Y   float64 // ligne de base
	Texte  string
	Ancre  string // start, middle, end
	Taille float64
	Gras   bool
}

type traitPolaire struct {
	Points    [][2]float64
	Couleur   [3]int
	Epaisseur float64
}

type pointDessine struct {
	X, Y    float64
	Couleur [3]int
}

type legendePolaire struct {
	X, Y    float64
	Couleur [3]int
	Texte   string
}

// dessinPolaire : dessin de la polaire (RG-NAV-52), comme l'exemple choisi
// par l'utilisateur : demi-cercle, vent réel en haut et vent arrière en
// bas, cercles de vitesse gradués en nœuds, rayons des allures nommés, une
// courbe par force de vent avec sa légende. Coordonnées : x vers la
// droite, y vers le bas.
type dessinPolaire struct {
	Largeur, Hauteur float64
	Traits           []traitPolaire // cercles, rayons, axe, flèche, courbes
	Points           []pointDessine // case isolée d'une courbe
	Textes           []textePolaire
	Legende          []legendePolaire
}

const (
	largeurPolaire = 420.0
	centreXPolaire = 52.0
	rayonPolaire   = 220.0
	hautAxePolaire = 44.0
)

// dessinerPolaire : dessin de la polaire p avec les libellés l.
func dessinerPolaire(p polaireJSON, l libellesPolaire) dessinPolaire {
	x0, y0, R := centreXPolaire, hautAxePolaire+10+rayonPolaire, rayonPolaire
	d := dessinPolaire{Largeur: largeurPolaire}
	en := func(angle, r float64) [2]float64 {
		a := angle * math.Pi / 180
		return [2]float64{x0 + r*math.Sin(a), y0 - r*math.Cos(a)}
	}
	// échelle : cercles toutes les 1, 2 ou 5 nœuds jusqu'au-dessus de la
	// plus grande vitesse (4 nœuds au moins)
	maxi := 4.0
	for _, c := range p.Courbes {
		for _, pt := range c.Points {
			maxi = math.Max(maxi, pt.VitesseNoeuds)
		}
	}
	pas := 1
	switch {
	case maxi > 12:
		pas = 5
	case maxi > 6:
		pas = 2
	}
	haut := int(math.Ceil(maxi/float64(pas))) * pas
	echelle := R / float64(haut)
	for s := pas; s <= haut; s += pas {
		var arc [][2]float64
		for a := 0; a <= 180; a += 5 {
			arc = append(arc, en(float64(a), float64(s)*echelle))
		}
		d.Traits = append(d.Traits, traitPolaire{arc, couleurCercle, 0.8})
		r := float64(s) * echelle
		d.Textes = append(d.Textes, textePolaire{x0 - 6, y0 - r + 4, l.vitesse(s), "end", 10, false},
			textePolaire{x0 - 6, y0 + r + 4, l.vitesse(s), "end", 10, false})
	}
	// rayons des allures et leurs noms
	for i, a := range anglesAllures {
		if a == 180 {
			continue // l'axe, nommé en bas
		}
		d.Traits = append(d.Traits, traitPolaire{[][2]float64{{x0, y0}, en(float64(a), R+4)}, couleurRayon, 0.9})
		q := en(float64(a), R+8)
		d.Textes = append(d.Textes, textePolaire{q[0] + 2, q[1] + 4, strconv.Itoa(a) + "° " + l.allures[i], "start", 11, false})
	}
	// axe du vent : vent réel en haut (flèche), vent arrière en bas
	bas := y0 + R + 10
	d.Traits = append(d.Traits, traitPolaire{[][2]float64{{x0, hautAxePolaire}, {x0, bas}}, couleurAxe, 1.4},
		traitPolaire{[][2]float64{{x0, 20}, {x0, hautAxePolaire - 2}}, couleurRayon, 2.4},
		traitPolaire{[][2]float64{{x0 - 6, hautAxePolaire - 10}, {x0, hautAxePolaire - 2}, {x0 + 6, hautAxePolaire - 10}}, couleurRayon, 2.4})
	d.Textes = append(d.Textes, textePolaire{x0, 14, l.ventReel, "middle", 12, true},
		textePolaire{x0, bas + 16, "180° " + l.allures[6], "start", 12, true})
	// une courbe par force, coupée là où une case manque
	for _, c := range p.Courbes {
		coul := couleursForces[c.ForceNoeuds]
		var morceau [][2]float64
		fin := func() {
			switch len(morceau) {
			case 0:
			case 1:
				d.Points = append(d.Points, pointDessine{morceau[0][0], morceau[0][1], coul})
			default:
				d.Traits = append(d.Traits, traitPolaire{morceau, coul, 2.2})
			}
			morceau = nil
		}
		precedent := -100
		for _, pt := range c.Points {
			if pt.AngleDegres-precedent > casePolaire {
				fin()
			}
			morceau = append(morceau, en(float64(pt.AngleDegres), pt.VitesseNoeuds*echelle))
			precedent = pt.AngleDegres
		}
		fin()
	}
	// légende : quatre forces par ligne
	y := bas + 40
	for i, c := range p.Courbes {
		d.Legende = append(d.Legende, legendePolaire{12 + float64(i%4)*100, y + float64(i/4)*18, couleursForces[c.ForceNoeuds], l.force(c.ForceNoeuds)})
	}
	d.Hauteur = y + 4
	if len(p.Courbes) > 0 {
		d.Hauteur = y + float64((len(p.Courbes)+3)/4)*18
	}
	return d
}

// dessinerPolairePDF : la polaire dans le PDF du log de nav, à l'échelle
// k, à partir de doc.y ; puis la mention de ses limites (RG-NAV-52).
func dessinerPolairePDF(doc *docPDF, p polaireJSON, k float64) {
	d := dessinerPolaire(p, libellesPolaireFr)
	doc.besoin(d.Hauteur*k + 40)
	x0, y0 := margePDF+(largeurA4-2*margePDF-d.Largeur*k)/2, doc.y+4
	pt := func(x, y float64) [2]float64 { return [2]float64{x0 + x*k, y0 + y*k} }
	for _, t := range d.Traits {
		var l [][2]float64
		for _, q := range t.Points {
			l = append(l, pt(q[0], q[1]))
		}
		doc.polyligne(l, t.Epaisseur*k, t.Couleur)
	}
	for _, q := range d.Points {
		c := pt(q.X, q.Y)
		doc.cercle(c[0], c[1], 3*k, q.Couleur)
	}
	for _, t := range d.Textes {
		c := pt(t.X, t.Y)
		w := largeurTexte(t.Texte, t.Taille*k, t.Gras)
		switch t.Ancre {
		case "end":
			c[0] -= w
		case "middle":
			c[0] -= w / 2
		}
		doc.texte(c[0], c[1], t.Taille*k, t.Gras, t.Texte)
	}
	for _, g := range d.Legende {
		c := pt(g.X, g.Y)
		doc.polyligne([][2]float64{{c[0], c[1] - 3*k}, {c[0] + 20*k, c[1] - 3*k}}, 2.2*k, g.Couleur)
		doc.texte(c[0]+24*k, c[1], 10*k, false, g.Texte)
	}
	doc.y = y0 + d.Hauteur*k
	doc.paragraphe(mentionPolaire, 8, false, 0)
}

// mentionPolaire : limites de la polaire, dites sous elle (RG-NAV-52).
const mentionPolaire = "Polaire calculée avec le vent prévu par Météo-France et la vitesse sur le fond, moteur compris."

// routesPolaire : GET /v1/bateaux/{bateauId}/polaire, avec les droits du
// log de nav (RG-NAV-52).
func (a *app) routesPolaire(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/bateaux/{bateauId}/polaire", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		l, err := a.logAvecJournal(r.Context(), s.utilisateur, r.PathValue("bateauId"))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, calculerPolaire(r.PathValue("bateauId"), l))
		return nil
	}))
}

// libellesPolaireDans : textes du dessin dans la langue l de la page
// (TODO-6.58) ; en français, ceux du PDF.
func libellesPolaireDans(l string) libellesPolaire {
	if l == "fr" || l == "" {
		return libellesPolaireFr
	}
	var x libellesPolaire
	x.ventReel = traduire(l, "Vent réel")
	for i, a := range libellesPolaireFr.allures {
		x.allures[i] = traduire(l, a)
	}
	x.vitesse = func(n int) string {
		if n == 1 {
			return traduire(l, "%d nd", n)
		}
		return traduire(l, "%d nds", n)
	}
	x.force = func(n int) string { return traduire(l, "%d nœuds", n) }
	return x
}

// svgPolaire : la polaire en SVG, sans bibliothèque, pour le log de nav de
// l'Application web (RG-NAV-52, TODO-6.58) ; même dessin que le PDF.
func svgPolaire(p polaireJSON, l libellesPolaire) []byte {
	d := dessinerPolaire(p, l)
	var b strings.Builder
	coul := func(c [3]int) string { return fmt.Sprintf("rgb(%d,%d,%d)", c[0], c[1], c[2]) }
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" font-family="sans-serif">`,
		d.Largeur, d.Hauteur, d.Largeur, d.Hauteur)
	b.WriteString(`<rect width="100%" height="100%" fill="white"/>`)
	for _, t := range d.Traits {
		var pts []string
		for _, q := range t.Points {
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", q[0], q[1]))
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="%.1f" stroke-linejoin="round" stroke-linecap="round"/>`,
			strings.Join(pts, " "), coul(t.Couleur), t.Epaisseur)
	}
	for _, q := range d.Points {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3" fill="%s"/>`, q.X, q.Y, coul(q.Couleur))
	}
	for _, t := range d.Textes {
		poids := ""
		if t.Gras {
			poids = ` font-weight="bold"`
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="%s" font-size="%.0f"%s>%s</text>`, t.X, t.Y, t.Ancre, t.Taille, poids, html.EscapeString(t.Texte))
	}
	for _, g := range d.Legende {
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="2.2"/>`, g.X, g.Y-3, g.X+20, g.Y-3, coul(g.Couleur))
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="10">%s</text>`, g.X+24, g.Y, html.EscapeString(g.Texte))
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

// routesPolaireWeb : GET /log/{bateau}/polaire.svg, image de la polaire
// sous chaque « Log de nav de <navigateur> sur <bateau> » (TODO-6.58),
// avec les droits du log de nav.
func (a *app) routesPolaireWeb(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/log/{bateau}/polaire.svg", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		l, err := a.logAvecJournal(r.Context(), s.utilisateur, r.PathValue("bateau"))
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "private, no-cache")
		_, err = w.Write(svgPolaire(calculerPolaire(r.PathValue("bateau"), l), libellesPolaireDans(d.langue())))
		return err
	}))
}
