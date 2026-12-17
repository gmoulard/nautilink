package main

import (
	"errors"
	"math"
	"sort"
	"sync"
	"time"
)

// Fichier météo GRIB2 importé (RG-NAV-61, D-383) : vent à 10 m lu dans
// chaque champ, par heure ; vent en un point et à une heure au point de
// grille le plus proche, entre les deux heures du fichier qui l'entourent.

// Réglages en attendant Q-117.
const (
	tailleMaxFichierMeteo = 80 << 20      // 80 Mo (D-385)
	ecartMaxHeuresMeteo   = 6 * time.Hour // entre deux heures du fichier
)

var (
	errMeteoSansVent = errors.New("Le fichier ne contient pas de vent à 10 m (composantes U et V, ou force et direction) avec son heure.")
	errMeteoGRIB     = errors.New("Le fichier n'est pas un GRIB2 que NautiLink sait lire (grille régulière en latitude et longitude, compression simple ou CCSDS, comme les fichiers de Météo-France).")
)

// pasVent : le vent d'une heure du fichier, en m/s (composantes vers l'est
// et vers le nord).
type pasVent struct {
	Heure time.Time
	U, V  champGRIB
}

// ventFichier : le vent d'un fichier, heures croissantes.
type ventFichier struct {
	Pas                            []pasVent
	Vagues                         []champGRIB // hauteur significative des vagues (10.0.3), heures croissantes (D-390)
	Reference                      time.Time   // calcul le plus récent du fichier
	LatMin, LatMax, LonMin, LonMax float64
}

func (f *ventFichier) debut() time.Time { return f.Pas[0].Heure }
func (f *ventFichier) fin() time.Time   { return f.Pas[len(f.Pas)-1].Heure }

// lireVentFichier : vent à 10 m d'un fichier GRIB2 ; U et V (paramètres
// 0.2.2 et 0.2.3), sinon force et direction (0.2.1 et 0.2.0), à 10 m
// au-dessus du sol (surface 103), ou sans niveau donné.
func lireVentFichier(b []byte) (*ventFichier, error) {
	// Seul le vent est décodé : un fichier AROME de 57 Mo porte aussi
	// température, pluie, rafales, etc.
	champs, err := lireGRIB2Filtre(b, func(d, c, n int) bool { return (d == 0 && c == 2 && n <= 3) || (d == 10 && c == 0 && n == 3) })
	if err != nil {
		return nil, errMeteoGRIB
	}
	type quatre struct{ u, v, force, dir *champGRIB }
	parHeure := map[time.Time]*quatre{}
	var vagues []champGRIB
	for i := range champs {
		c := &champs[i]
		if c.Discipline == 10 && c.Categorie == 0 && c.Parametre == 3 && !c.Heure.IsZero() {
			vagues = append(vagues, *c)
			continue
		}
		if c.Discipline != 0 || c.Categorie != 2 || c.Heure.IsZero() {
			continue
		}
		if c.TypeNiveau != 255 && !(c.TypeNiveau == 103 && math.Abs(c.ValeurNiveau-10) < 0.01) {
			continue
		}
		q := parHeure[c.Heure]
		if q == nil {
			q = &quatre{}
			parHeure[c.Heure] = q
		}
		switch c.Parametre {
		case 2:
			q.u = c
		case 3:
			q.v = c
		case 1:
			q.force = c
		case 0:
			q.dir = c
		}
	}
	f := &ventFichier{LatMin: 90, LatMax: -90, LonMin: 360, LonMax: -360}
	for h, q := range parHeure {
		var p pasVent
		switch {
		case q.u != nil && q.v != nil && memeGrille(*q.u, *q.v):
			p = pasVent{Heure: h, U: *q.u, V: *q.v}
		case q.force != nil && q.dir != nil && memeGrille(*q.force, *q.dir):
			p = pasVent{Heure: h, U: *q.force, V: *q.dir}
			p.U.Valeurs = make([]float64, len(q.force.Valeurs))
			p.V.Valeurs = make([]float64, len(q.force.Valeurs))
			for k, s := range q.force.Valeurs {
				a := q.dir.Valeurs[k] * math.Pi / 180 // d'où vient le vent
				p.U.Valeurs[k], p.V.Valeurs[k] = -s*math.Sin(a), -s*math.Cos(a)
			}
		default:
			continue
		}
		f.Pas = append(f.Pas, p)
		if p.U.Reference.After(f.Reference) {
			f.Reference = p.U.Reference
		}
		la0, lo0, la1, lo1 := etendue(p.U)
		f.LatMin, f.LatMax = math.Min(f.LatMin, la0), math.Max(f.LatMax, la1)
		f.LonMin, f.LonMax = math.Min(f.LonMin, lo0), math.Max(f.LonMax, lo1)
	}
	if len(f.Pas) == 0 {
		return nil, errMeteoSansVent
	}
	sort.Slice(f.Pas, func(i, j int) bool { return f.Pas[i].Heure.Before(f.Pas[j].Heure) })
	sort.Slice(vagues, func(i, j int) bool { return vagues[i].Heure.Before(vagues[j].Heure) })
	f.Vagues = vagues
	return f, nil
}

func memeGrille(a, b champGRIB) bool {
	return a.Ni == b.Ni && a.Nj == b.Nj && a.La1 == b.La1 && a.Lo1 == b.Lo1 && a.Di == b.Di && a.Dj == b.Dj && a.Balayage == b.Balayage
}

// etendue : latitudes et longitudes extrêmes de la grille.
func etendue(c champGRIB) (latMin, lonMin, latMax, lonMax float64) {
	la2 := c.La1 - float64(c.Nj-1)*c.Dj
	if c.Balayage&0x40 != 0 {
		la2 = c.La1 + float64(c.Nj-1)*c.Dj
	}
	lo2 := c.Lo1 + float64(c.Ni-1)*c.Di
	if c.Balayage&0x80 != 0 {
		lo2 = c.Lo1 - float64(c.Ni-1)*c.Di
	}
	lo1 := c.Lo1
	if lo1 > 180 {
		lo1, lo2 = lo1-360, lo2-360
	}
	return math.Min(c.La1, la2), math.Min(lo1, lo2), math.Max(c.La1, la2), math.Max(lo1, lo2)
}

// ventPrevu : vent du fichier en un point et à une heure ; heure : celle
// du fichier la plus proche.
type ventPrevu struct {
	VitesseNoeuds, DirectionDegres float64
	Heure                          time.Time
	// HauteurVaguesM : hauteur significative des vagues en mètres, si le
	// fichier en contient à ce point et à cette heure (D-390).
	HauteurVaguesM float64
	AVagues        bool
}

// ventAu : vent au point de grille le plus proche (à un pas au plus),
// calculé entre les deux heures du fichier qui entourent t (6 heures au
// plus l'une de l'autre) ; false hors du fichier.
func (f *ventFichier) ventAu(lat, lon float64, t time.Time) (ventPrevu, bool) {
	i := sort.Search(len(f.Pas), func(k int) bool { return !f.Pas[k].Heure.Before(t) })
	var avant, apres *pasVent
	switch {
	case i < len(f.Pas) && f.Pas[i].Heure.Equal(t):
		avant, apres = &f.Pas[i], &f.Pas[i]
	case i == 0 || i == len(f.Pas):
		return ventPrevu{}, false
	default:
		avant, apres = &f.Pas[i-1], &f.Pas[i]
		if apres.Heure.Sub(avant.Heure) > ecartMaxHeuresMeteo {
			return ventPrevu{}, false
		}
	}
	u0, ok1 := avant.U.valeurPres(lat, lon, 1)
	v0, ok2 := avant.V.valeurPres(lat, lon, 1)
	u1, ok3 := apres.U.valeurPres(lat, lon, 1)
	v1, ok4 := apres.V.valeurPres(lat, lon, 1)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return ventPrevu{}, false
	}
	x, proche := 0.0, avant.Heure
	if d := apres.Heure.Sub(avant.Heure); d > 0 {
		x = float64(t.Sub(avant.Heure)) / float64(d)
		if x >= 0.5 {
			proche = apres.Heure
		}
	}
	u, v := u0+(u1-u0)*x, v0+(v1-v0)*x
	dir := math.Mod(math.Atan2(-u, -v)*180/math.Pi+360, 360)
	h, aVagues := f.vaguesAu(lat, lon, t)
	return ventPrevu{
		VitesseNoeuds:   math.Round(math.Hypot(u, v)*msEnNoeuds*10) / 10,
		DirectionDegres: math.Round(dir),
		Heure:           proche,
		HauteurVaguesM:  h,
		AVagues:         aVagues,
	}, true
}

// vaguesAu : hauteur significative des vagues (m, au dixième) au point de
// grille le plus proche, entre les deux heures qui entourent t ; false si
// le fichier n'en a pas ou ne couvre pas ce point (D-390).
func (f *ventFichier) vaguesAu(lat, lon float64, t time.Time) (float64, bool) {
	l := f.Vagues
	i := sort.Search(len(l), func(k int) bool { return !l[k].Heure.Before(t) })
	var a, b *champGRIB
	switch {
	case i < len(l) && l[i].Heure.Equal(t):
		a, b = &l[i], &l[i]
	case i == 0 || i == len(l):
		return 0, false
	default:
		a, b = &l[i-1], &l[i]
		if b.Heure.Sub(a.Heure) > ecartMaxHeuresMeteo {
			return 0, false
		}
	}
	h0, ok1 := a.valeurPres(lat, lon, 1)
	h1, ok2 := b.valeurPres(lat, lon, 1)
	if !ok1 || !ok2 || h0 < 0 || h1 < 0 || h0 > 100 || h1 > 100 {
		return 0, false
	}
	x := 0.0
	if d := b.Heure.Sub(a.Heure); d > 0 {
		x = float64(t.Sub(a.Heure)) / float64(d)
	}
	return math.Round((h0+(h1-h0)*x)*10) / 10, true
}

const msEnNoeuds = 3600.0 / 1852

// Vent des fichiers lus, gardé en mémoire (lire un fichier de 80 Mo prend
// du temps) ; les plus anciens sortent au-delà de 4.
var cacheVentsFichiers = struct {
	sync.Mutex
	f     map[string]*ventFichier
	ordre []string
}{f: map[string]*ventFichier{}}

func ventFichierEnCache(id string, lire func() ([]byte, error)) (*ventFichier, error) {
	c := &cacheVentsFichiers
	c.Lock()
	if f, ok := c.f[id]; ok {
		c.Unlock()
		return f, nil
	}
	c.Unlock()
	b, err := lire()
	if err != nil {
		return nil, err
	}
	f, err := lireVentFichier(b)
	if err != nil {
		return nil, err
	}
	c.Lock()
	defer c.Unlock()
	if _, ok := c.f[id]; !ok {
		c.f[id] = f
		c.ordre = append(c.ordre, id)
		if len(c.ordre) > 4 {
			delete(c.f, c.ordre[0])
			c.ordre = c.ordre[1:]
		}
	}
	return f, nil
}

func oublierVentFichier(id string) {
	c := &cacheVentsFichiers
	c.Lock()
	defer c.Unlock()
	delete(c.f, id)
	for i, x := range c.ordre {
		if x == id {
			c.ordre = append(c.ordre[:i], c.ordre[i+1:]...)
			break
		}
	}
}
