package main

import (
	"container/heap"
	"math"
	"sort"
)

// Route à la voile jusqu'au point de destination de « Carte » (RG-NAV-89).
// Vent supposé le même partout : le temps d'une ligne droite est celui de la
// polaire « convexifiée » (bords tirés compris), le plus court chemin autour
// des obstacles se cherche donc avec ce seul coût (A* sur une grille, puis
// raccourcis), et chaque branche est ensuite découpée en bords. Calcul pur ;
// le même est fait sur le téléphone hors ligne (app/lib/reel/route_voile.dart).
//
// Toutes les valeurs ci-dessous sont des hypothèses à confirmer.
const (
	margeCoteMilles      = 0.1  // distance gardée aux côtes
	rayonSansMarge       = 0.3  // sauf autour du départ et de l'arrivée
	ventMinimalNoeuds    = 2.0  // en dessous : pas de route
	angleMinimalPres     = 30   // jamais plus près du vent, quelle que soit la polaire
	pointsPolaireAssez   = 100  // polaire du bateau : au moins ces points,
	casesPolaireAssez    = 6    // et ces cases de 10° renseignées,
	anglePresAssez       = 65   // dont une au près
	anglePortantAssez    = 120  // et une au portant
	distanceMaxMilles    = 30.0 // destination plus loin : pas de route
	noeudsMaxGrille      = 120000
	vitesseMinimaleRoute = 0.3
)

// typeAngles, typeVitesses : polaire type d'un voilier de croisière à 12
// nœuds de vent, et facteur selon la force du vent (hypothèse à confirmer).
var (
	typeAngles    = []float64{40, 52, 60, 75, 90, 110, 120, 135, 150, 165, 180}
	typeVitesses  = []float64{4.6, 5.4, 5.7, 6.0, 6.1, 6.2, 6.1, 5.6, 4.9, 4.3, 4.0}
	typeForces    = []float64{2, 4, 6, 8, 12, 16, 20, 25, 40}
	typeFacteurs  = []float64{0.2, 0.4, 0.62, 0.78, 1.0, 1.1, 1.15, 1.18, 1.18}
	originePol    = "type"
	originePolBat = "bateau"
)

func interpoler(x []float64, y []float64, v float64) float64 {
	if v <= x[0] {
		return y[0]
	}
	for i := 1; i < len(x); i++ {
		if v <= x[i] {
			return y[i-1] + (v-x[i-1])/(x[i]-x[i-1])*(y[i]-y[i-1])
		}
	}
	return y[len(y)-1]
}

// vitessesPolaireType : polaire type, une valeur par case de 10°.
func vitessesPolaireType(vent float64) [nombreCases]float64 {
	var v [nombreCases]float64
	f := interpoler(typeForces, typeFacteurs, vent)
	for i := range v {
		a := float64(i*largeurCase) + largeurCase/2.0
		if a < typeAngles[0] {
			v[i] = math.NaN()
			continue
		}
		v[i] = math.Round(interpoler(typeAngles, typeVitesses, a)*f*100) / 100
	}
	return v
}

// vitessesRoute : polaire du bateau si elle a assez de points, sinon la
// polaire type ; origine « bateau » ou « type ».
func vitessesRoute(pts []pointPolaire, vent float64) ([nombreCases]float64, string) {
	al := calculerAllures(pts, vent)
	if al != nil {
		n, cases, mini, maxi := 0, 0, 180.0, 0.0
		for _, p := range pts {
			if p.Vent > 0 && forcePolaire(p.Vent, false) == al.Force {
				n++
			}
		}
		for i, v := range al.Vitesses {
			if !math.IsNaN(v) && v >= vitesseMinimaleRoute {
				a := float64(i*largeurCase) + largeurCase/2.0
				cases++
				mini, maxi = math.Min(mini, a), math.Max(maxi, a)
			}
		}
		if n >= pointsPolaireAssez && cases >= casesPolaireAssez && mini <= anglePresAssez && maxi >= anglePortantAssez {
			return al.Vitesses, originePolBat
		}
	}
	return vitessesPolaireType(vent), originePol
}

// vitesseAngle : vitesse à l'angle du vent réel a (0 à 180°), interpolée
// entre les cases connues ; 0 plus près du vent que la première.
func vitesseAngle(v [nombreCases]float64, a float64) float64 {
	var x, y []float64
	for i, s := range v {
		if !math.IsNaN(s) {
			x, y = append(x, float64(i*largeurCase)+largeurCase/2.0), append(y, s)
		}
	}
	if len(x) == 0 || a < angleMinimalPres || a < x[0]-largeurCase/2.0 {
		return 0
	}
	return interpoler(x, y, a)
}

type vec struct{ X, Y float64 } // milles, X vers l'est, Y vers le nord

func (a vec) plus(b vec) vec     { return vec{a.X + b.X, a.Y + b.Y} }
func (a vec) moins(b vec) vec    { return vec{a.X - b.X, a.Y - b.Y} }
func (a vec) fois(k float64) vec { return vec{a.X * k, a.Y * k} }
func (a vec) norme() float64     { return math.Hypot(a.X, a.Y) }
func croix(a, b vec) float64     { return a.X*b.Y - a.Y*b.X }
func scalaire(a, b vec) float64  { return a.X*b.X + a.Y*b.Y }
func capVec(v vec) float64       { return math.Mod(math.Atan2(v.X, v.Y)*180/math.Pi+360, 360) }
func unitaire(cap float64) vec   { s, c := math.Sincos(cap * math.Pi / 180); return vec{s, c} }

// manoeuvre : polaire orientée par le vent, pour toutes les routes au
// demi-degré : vitesse utile (bords compris) et les deux caps à tenir.
type manoeuvre struct {
	vitesse [720]float64
	caps    [720][2]vec // vecteurs vitesse des deux bords ; égaux : route directe
}

// nouvelleManoeuvre : enveloppe convexe des vitesses ; vent : d'où il vient.
func nouvelleManoeuvre(v [nombreCases]float64, vent float64) *manoeuvre {
	var pts []vec
	for cap := 0; cap < 360; cap++ {
		a, _ := angleVentReel(vent, float64(cap))
		if s := vitesseAngle(v, a); s >= vitesseMinimaleRoute {
			pts = append(pts, unitaire(float64(cap)).fois(s))
		}
	}
	env := enveloppe(pts)
	m := &manoeuvre{}
	for i := range m.vitesse {
		u := unitaire(float64(i) / 2)
		for j := range env {
			p, q := env[j], env[(j+1)%len(env)]
			d := croix(u, q.moins(p))
			if math.Abs(d) < 1e-12 {
				continue
			}
			s := croix(p, q.moins(p)) / d // distance le long de u
			l := croix(p, u) / d          // position sur le côté pq
			if s <= m.vitesse[i] || l < -1e-9 || l > 1+1e-9 {
				continue
			}
			m.vitesse[i], m.caps[i] = s, [2]vec{p, q}
		}
		if s := m.vitesse[i]; s > 0 {
			a, _ := angleVentReel(vent, float64(i)/2)
			p, q := m.caps[i][0], m.caps[i][1]
			// Route directe quand elle vaut l'enveloppe, ou que les deux
			// caps se touchent presque.
			if vitesseAngle(v, a) >= 0.99*s || scalaire(p, q) >= math.Cos(8*math.Pi/180)*p.norme()*q.norme() {
				m.caps[i] = [2]vec{u.fois(s), u.fois(s)}
			}
		}
	}
	return m
}

// enveloppe convexe (chaîne monotone), sens trigonométrique.
func enveloppe(p []vec) []vec {
	if len(p) < 3 {
		return nil
	}
	sort.Slice(p, func(i, j int) bool { return p[i].X < p[j].X || p[i].X == p[j].X && p[i].Y < p[j].Y })
	var h []vec
	for tour := 0; tour < 2; tour++ {
		debut := len(h)
		for _, q := range p {
			for len(h) >= debut+2 && croix(h[len(h)-1].moins(h[len(h)-2]), q.moins(h[len(h)-2])) <= 0 {
				h = h[:len(h)-1]
			}
			h = append(h, q)
		}
		h = h[:len(h)-1]
		for i, j := 0, len(p)-1; i < j; i, j = i+1, j-1 {
			p[i], p[j] = p[j], p[i]
		}
	}
	return h
}

func (m *manoeuvre) indice(d vec) int { return int(math.Round(capVec(d)*2)) % 720 }

// duree : heures pour aller en ligne droite de d, bords compris.
func (m *manoeuvre) duree(d vec) float64 {
	s := m.vitesse[m.indice(d)]
	if s <= 0 {
		return math.Inf(1)
	}
	return d.norme() / s
}

// obstacles : ce que la route ne traverse pas. libre : le segment reste à
// l'eau, et à [marge] milles de la terre hors des disques de rayon
// [rayonSansMarge] autour des deux bouts.
type obstacles interface {
	libre(a, b vec) bool
}

type noeudRoute struct {
	cout  float64
	ordre float64
	i, j  int
}
type fileRoute []noeudRoute

func (f fileRoute) Len() int           { return len(f) }
func (f fileRoute) Less(i, j int) bool { return f[i].ordre < f[j].ordre }
func (f fileRoute) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }
func (f *fileRoute) Push(x any)        { *f = append(*f, x.(noeudRoute)) }
func (f *fileRoute) Pop() any          { o := *f; n := o[len(o)-1]; *f = o[:len(o)-1]; return n }

var voisinsRoute = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	{2, 1}, {2, -1}, {-2, 1}, {-2, -1}, {1, 2}, {1, -2}, {-1, 2}, {-1, -2}}

// chercherChemin : plus court chemin (en temps) de l'origine à but, dans le
// rectangle [mini, maxi] ; nil : inatteignable.
func chercherChemin(m *manoeuvre, o obstacles, but, mini, maxi vec) []vec {
	depart := vec{}
	if o.libre(depart, but) {
		return []vec{depart, but}
	}
	pas := math.Max(0.06, math.Min(0.25, but.norme()/150))
	l, h := maxi.X-mini.X, maxi.Y-mini.Y
	pas = math.Max(pas, math.Sqrt(l*h/noeudsMaxGrille))
	type etat struct {
		cout   float64
		pere   [2]int
		ferme  bool
		ouvert bool
	}
	vus := map[[2]int]*etat{{0, 0}: {ouvert: true}}
	pos := func(k [2]int) vec { return vec{float64(k[0]) * pas, float64(k[1]) * pas} }
	f := &fileRoute{{ordre: m.duree(but)}}
	meilleur, fin, trouve := math.Inf(1), [2]int{}, false
	for f.Len() > 0 {
		n := heap.Pop(f).(noeudRoute)
		if n.ordre >= meilleur {
			break
		}
		k := [2]int{n.i, n.j}
		e := vus[k]
		if e.ferme {
			continue
		}
		e.ferme = true
		p := pos(k)
		if reste := but.moins(p); reste.norme() <= 3*pas {
			if t := e.cout + m.duree(reste); t < meilleur && o.libre(p, but) {
				meilleur, fin, trouve = t, k, true
			}
		}
		for _, d := range voisinsRoute {
			v := [2]int{k[0] + d[0], k[1] + d[1]}
			q := pos(v)
			if q.X < mini.X || q.Y < mini.Y || q.X > maxi.X || q.Y > maxi.Y {
				continue
			}
			c := e.cout + m.duree(q.moins(p))
			ev := vus[v]
			if (ev != nil && (ev.ferme || ev.cout <= c)) || math.IsInf(c, 1) || !o.libre(p, q) {
				continue
			}
			vus[v] = &etat{cout: c, pere: k}
			heap.Push(f, noeudRoute{cout: c, ordre: c + m.duree(but.moins(q)), i: v[0], j: v[1]})
		}
	}
	if !trouve {
		return nil
	}
	var chemin []vec
	for k := fin; k != [2]int{}; k = vus[k].pere {
		chemin = append(chemin, pos(k))
	}
	chemin = append(chemin, depart)
	for i, j := 0, len(chemin)-1; i < j; i, j = i+1, j-1 {
		chemin[i], chemin[j] = chemin[j], chemin[i]
	}
	chemin = append(chemin, but)
	// Raccourcis : la ligne droite n'est jamais plus longue.
	court := []vec{depart}
	for i := 0; i < len(chemin)-1; {
		j := len(chemin) - 1
		for j > i+1 && !o.libre(chemin[i], chemin[j]) {
			j--
		}
		court = append(court, chemin[j])
		i = j
	}
	return court
}

// bords : points à suivre de a (exclu) à b, en tirant le moins de bords qui
// restent à l'eau ; nil : impossible.
func bords(m *manoeuvre, o obstacles, a, b vec) []vec {
	d := b.moins(a)
	i := m.indice(d)
	p, q := m.caps[i][0], m.caps[i][1]
	if p == q {
		return []vec{b}
	}
	// d = T (l p + (1-l) q)
	den := croix(p, q)
	if math.Abs(den) < 1e-12 {
		return []vec{b}
	}
	tp, tq := croix(d, q)/den, croix(p, d)/den
	if tp <= 1e-9 || tq <= 1e-9 {
		return []vec{b}
	}
	for n := 1; n <= 64; n *= 2 {
		if n > 1 && math.Min(tp*p.norme(), tq*q.norme())/float64(n) < 0.02 {
			break
		}
		for _, premier := range []vec{p.fois(tp), q.fois(tq)} {
			var r []vec
			de, ok := a, true
			for k := 0; k < n && ok; k++ {
				milieu := a.plus(d.fois(float64(k) / float64(n))).plus(premier.fois(1 / float64(n)))
				vers := a.plus(d.fois(float64(k+1) / float64(n)))
				if k == n-1 {
					vers = b
				}
				ok = o.libre(de, milieu) && o.libre(milieu, vers)
				r, de = append(r, milieu, vers), vers
			}
			if ok {
				return r
			}
		}
	}
	return nil
}

// calculerRoute : points de la route de l'origine à but ; nil : inatteignable.
func calculerRoute(m *manoeuvre, o obstacles, but, mini, maxi vec) []vec {
	chemin := chercherChemin(m, o, but, mini, maxi)
	if chemin == nil {
		return nil
	}
	r := []vec{chemin[0]}
	for i := 1; i < len(chemin); i++ {
		s := bords(m, o, chemin[i-1], chemin[i])
		if s == nil {
			return nil
		}
		r = append(r, s...)
	}
	return r
}

// bilanRoute : milles, heures et virements (changements d'amure).
func bilanRoute(m *manoeuvre, vent float64, r []vec) (milles, heures float64, virements int) {
	cote := 0.0
	for i := 1; i < len(r); i++ {
		d := r[i].moins(r[i-1])
		if d.norme() < 1e-6 {
			continue
		}
		milles += d.norme()
		heures += m.duree(d)
		s := math.Sin((capVec(d) - vent) * math.Pi / 180)
		if math.Abs(s) < 0.02 {
			continue
		}
		if cote != 0 && s*cote < 0 {
			virements++
		}
		cote = s
	}
	return milles, heures, virements
}
