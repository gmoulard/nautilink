package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Tracé des côtes d'OpenStreetMap (natural=coastline) pour la route à la
// voile (RG-NAV-89), pris au service Overpass (NAUTILINK_OVERPASS) par
// cellules de 0,25°, gardées en base 30 jours (au-delà, redemandées ; la
// copie sert encore si Overpass ne répond pas). Conditions d'usage du
// service public : client identifié, une requête à la fois, pause après un
// refus, plafond par jour. Convention d'OpenStreetMap : terre à gauche du
// tracé, eau à droite.

const (
	celluleCotes  = 0.25
	gardeCotes    = 30 * 24 * time.Hour
	reponseMaxMo  = 64
	appelsMaxJour = 2000
)

var errCotesIndisponibles = errors.New("côtes indisponibles")

// segment : deux points [latitude, longitude], dans le sens du tracé.
type segmentCote [4]float32

type cacheCotes interface {
	lire(ctx context.Context, cle string) (contenu []byte, le time.Time, ok bool, err error)
	ecrire(ctx context.Context, cle string, contenu []byte, le time.Time) error
}

type cacheCotesMemoire struct {
	mu sync.Mutex
	m  map[string]struct {
		b []byte
		t time.Time
	}
}

func (c *cacheCotesMemoire) lire(_ context.Context, cle string) ([]byte, time.Time, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[cle]
	return e.b, e.t, ok, nil
}

func (c *cacheCotesMemoire) ecrire(_ context.Context, cle string, b []byte, t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]struct {
			b []byte
			t time.Time
		}{}
	}
	c.m[cle] = struct {
		b []byte
		t time.Time
	}{b, t}
	return nil
}

type cacheCotesBase struct{ b *base }

func (c cacheCotesBase) lire(ctx context.Context, cle string) ([]byte, time.Time, bool, error) {
	var b []byte
	var t time.Time
	err := c.b.pool.QueryRow(ctx, "SELECT contenu, demande_le FROM cache_cotes WHERE cellule = $1", cle).Scan(&b, &t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, t, false, nil
	}
	return b, t, err == nil, err
}

func (c cacheCotesBase) ecrire(ctx context.Context, cle string, b []byte, t time.Time) error {
	_, err := c.b.pool.Exec(ctx, `INSERT INTO cache_cotes (cellule, contenu, demande_le) VALUES ($1, $2, $3)
		ON CONFLICT (cellule) DO UPDATE SET contenu = $2, demande_le = $3`, cle, b, t)
	return err
}

type serviceCotes struct {
	adresse, agent string
	client         *http.Client
	cache          cacheCotes

	mu          sync.Mutex // une requête à la fois
	pauseJusqua time.Time
	jour        string
	appels      int
}

func nouvellesCotes(adresse string, cache cacheCotes) *serviceCotes {
	return &serviceCotes{adresse: adresse, cache: cache, client: &http.Client{Timeout: 30 * time.Second},
		agent: "NautiLink/" + version + " (+" + depot + ")"}
}

type cellule struct{ i, j int } // latitude, longitude, en pas de celluleCotes

func (c cellule) cle() string { return fmt.Sprintf("%d_%d", c.i, c.j) }

func pasCellule(v float64) int { return int(math.Floor(v / celluleCotes)) }

// segments : côtes des cellules qui couvrent le rectangle.
func (s *serviceCotes) segments(ctx context.Context, sud, ouest, nord, est float64, maintenant time.Time) ([]segmentCote, error) {
	var tous []segmentCote
	var manquantes []cellule
	perimees := map[cellule][]segmentCote{}
	for i := pasCellule(sud); i <= pasCellule(nord); i++ {
		for j := pasCellule(ouest); j <= pasCellule(est); j++ {
			c := cellule{i, j}
			b, le, ok, err := s.cache.lire(ctx, c.cle())
			if err != nil {
				return nil, err
			}
			if !ok {
				manquantes = append(manquantes, c)
				continue
			}
			l, err := decompacter(b)
			if err != nil {
				return nil, err
			}
			if maintenant.Sub(le) > gardeCotes {
				manquantes = append(manquantes, c)
				perimees[c] = l
				continue
			}
			tous = append(tous, l...)
		}
	}
	if len(manquantes) == 0 {
		return tous, nil
	}
	neuves, err := s.demander(ctx, manquantes, maintenant)
	if err != nil {
		for _, c := range manquantes {
			l, ok := perimees[c]
			if !ok {
				return nil, err
			}
			tous = append(tous, l...)
		}
		return tous, nil
	}
	for _, c := range manquantes {
		if err := s.cache.ecrire(ctx, c.cle(), compacter(neuves[c]), maintenant); err != nil {
			return nil, err
		}
		tous = append(tous, neuves[c]...)
	}
	return tous, nil
}

// demander : une seule requête pour le rectangle des cellules manquantes.
func (s *serviceCotes) demander(ctx context.Context, cellules []cellule, maintenant time.Time) (map[cellule][]segmentCote, error) {
	if s.adresse == "" || s.adresse == "non" {
		return nil, errCotesIndisponibles
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if jour := maintenant.UTC().Format("2006-01-02"); jour != s.jour {
		s.jour, s.appels = jour, 0
	}
	if maintenant.Before(s.pauseJusqua) || s.appels >= appelsMaxJour {
		return nil, errCotesIndisponibles
	}
	mini, maxi := cellules[0], cellules[0]
	for _, c := range cellules {
		mini = cellule{min(mini.i, c.i), min(mini.j, c.j)}
		maxi = cellule{max(maxi.i, c.i), max(maxi.j, c.j)}
	}
	q := fmt.Sprintf(`[out:json][timeout:25][maxsize:%d];way["natural"="coastline"](%g,%g,%g,%g);out geom qt;`, reponseMaxMo<<20,
		float64(mini.i)*celluleCotes, float64(mini.j)*celluleCotes, float64(maxi.i+1)*celluleCotes, float64(maxi.j+1)*celluleCotes)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.adresse, strings.NewReader(url.Values{"data": {q}}.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", s.agent)
	s.appels++
	refus := func(d time.Duration, motif string) (map[cellule][]segmentCote, error) {
		s.pauseJusqua = maintenant.Add(d)
		log.Printf("côtes : Overpass, %s ; pause de %s", motif, d)
		return nil, errCotesIndisponibles
	}
	rep, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, errCotesIndisponibles
		}
		return refus(time.Minute, err.Error())
	}
	defer rep.Body.Close()
	if rep.StatusCode != http.StatusOK {
		d := time.Minute
		if rep.StatusCode == http.StatusTooManyRequests || rep.StatusCode == http.StatusForbidden {
			d = 10 * time.Minute
		}
		return refus(d, rep.Status)
	}
	b, err := io.ReadAll(io.LimitReader(rep.Body, reponseMaxMo<<20+1))
	if err != nil || len(b) > reponseMaxMo<<20 {
		return refus(time.Minute, "réponse incomplète ou trop grosse")
	}
	var r struct {
		Remark   string `json:"remark"`
		Elements *[]struct {
			Geometry []struct{ Lat, Lon float64 } `json:"geometry"`
		} `json:"elements"`
	}
	// « remark » : résultat partiel (délai ou mémoire dépassés).
	if err := json.Unmarshal(b, &r); err != nil || r.Elements == nil || r.Remark != "" {
		return refus(time.Minute, "réponse inutilisable "+r.Remark)
	}
	voulues := map[cellule]bool{}
	for _, c := range cellules {
		voulues[c] = true
	}
	res := map[cellule][]segmentCote{}
	for _, e := range *r.Elements {
		for k := 1; k < len(e.Geometry); k++ {
			a, z := e.Geometry[k-1], e.Geometry[k]
			g := segmentCote{float32(a.Lat), float32(a.Lon), float32(z.Lat), float32(z.Lon)}
			for i := pasCellule(math.Min(a.Lat, z.Lat)); i <= pasCellule(math.Max(a.Lat, z.Lat)); i++ {
				for j := pasCellule(math.Min(a.Lon, z.Lon)); j <= pasCellule(math.Max(a.Lon, z.Lon)); j++ {
					if c := (cellule{i, j}); voulues[c] {
						res[c] = append(res[c], g)
					}
				}
			}
		}
	}
	return res, nil
}

func compacter(l []segmentCote) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	_ = json.NewEncoder(z).Encode(l)
	_ = z.Close()
	return b.Bytes()
}

func decompacter(b []byte) ([]segmentCote, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	var l []segmentCote
	err = json.NewDecoder(z).Decode(&l)
	return l, err
}

// cotesLocales : côtes projetées autour du départ, rangées par carreaux.
type cotesLocales struct {
	segs     [][2]vec
	carreaux map[[2]int][]int32
	bouts    [2]vec
	mini     vec
	maxi     vec
}

const carreauMilles = 0.5

func carreau(v float64) int { return int(math.Floor(v / carreauMilles)) }

func nouvellesCotesLocales(segs [][2]vec, but, mini, maxi vec) *cotesLocales {
	c := &cotesLocales{carreaux: map[[2]int][]int32{}, bouts: [2]vec{{}, but}, mini: mini, maxi: maxi}
	for _, s := range segs {
		if math.Max(s[0].X, s[1].X) < mini.X-1 || math.Min(s[0].X, s[1].X) > maxi.X+1 ||
			math.Max(s[0].Y, s[1].Y) < mini.Y-1 || math.Min(s[0].Y, s[1].Y) > maxi.Y+1 {
			continue
		}
		n := int32(len(c.segs))
		c.segs = append(c.segs, s)
		for i := carreau(math.Min(s[0].X, s[1].X)); i <= carreau(math.Max(s[0].X, s[1].X)); i++ {
			for j := carreau(math.Min(s[0].Y, s[1].Y)); j <= carreau(math.Max(s[0].Y, s[1].Y)); j++ {
				c.carreaux[[2]int{i, j}] = append(c.carreaux[[2]int{i, j}], n)
			}
		}
	}
	return c
}

func (c *cotesLocales) dans(p vec) bool {
	return p.X >= c.mini.X && p.X <= c.maxi.X && p.Y >= c.mini.Y && p.Y <= c.maxi.Y
}

func distancePoint(p, a, b vec) float64 {
	d := b.moins(a)
	t := 0.0
	if n := scalaire(d, d); n > 0 {
		t = math.Max(0, math.Min(1, scalaire(p.moins(a), d)/n))
	}
	return p.moins(a.plus(d.fois(t))).norme()
}

func seCroisent(a, b, c, d vec) bool {
	d1, d2 := croix(b.moins(a), c.moins(a)), croix(b.moins(a), d.moins(a))
	d3, d4 := croix(d.moins(c), a.moins(c)), croix(d.moins(c), b.moins(c))
	return d1*d2 <= 0 && d3*d4 <= 0 && (d1 != 0 || d2 != 0)
}

func distanceSegments(a, b, c, d vec) float64 {
	if seCroisent(a, b, c, d) {
		return 0
	}
	return math.Min(math.Min(distancePoint(a, c, d), distancePoint(b, c, d)),
		math.Min(distancePoint(c, a, b), distancePoint(d, a, b)))
}

// horsDisques : morceaux du segment à plus de rayon des deux bouts.
func horsDisques(a, b vec, bouts [2]vec, rayon float64) [][2]vec {
	restes := [][2]float64{{0, 1}}
	d := b.moins(a)
	n := scalaire(d, d)
	for _, centre := range bouts {
		f := a.moins(centre)
		delta := math.Pow(scalaire(f, d), 2) - n*(scalaire(f, f)-rayon*rayon)
		if n == 0 || delta <= 0 {
			if n == 0 && f.norme() <= rayon {
				return nil
			}
			continue
		}
		t1, t2 := (-scalaire(f, d)-math.Sqrt(delta))/n, (-scalaire(f, d)+math.Sqrt(delta))/n
		var r [][2]float64
		for _, s := range restes {
			if t1 > s[0] {
				r = append(r, [2]float64{s[0], math.Min(s[1], t1)})
			}
			if t2 < s[1] {
				r = append(r, [2]float64{math.Max(s[0], t2), s[1]})
			}
		}
		restes = r
	}
	var r [][2]vec
	for _, s := range restes {
		if s[1] > s[0] {
			r = append(r, [2]vec{a.plus(d.fois(s[0])), a.plus(d.fois(s[1]))})
		}
	}
	return r
}

func (c *cotesLocales) libre(a, b vec) bool {
	if !c.dans(a) || !c.dans(b) {
		return false
	}
	dehors := horsDisques(a, b, c.bouts, rayonSansMarge)
	d := b.moins(a)
	n := int(d.norme()/carreauMilles) + 1
	vus := map[int32]bool{}
	for k := 0; k < n; k++ {
		p, q := a.plus(d.fois(float64(k)/float64(n))), a.plus(d.fois(float64(k+1)/float64(n)))
		for i := carreau(math.Min(p.X, q.X) - margeCoteMilles); i <= carreau(math.Max(p.X, q.X)+margeCoteMilles); i++ {
			for j := carreau(math.Min(p.Y, q.Y) - margeCoteMilles); j <= carreau(math.Max(p.Y, q.Y)+margeCoteMilles); j++ {
				for _, x := range c.carreaux[[2]int{i, j}] {
					if vus[x] {
						continue
					}
					vus[x] = true
					s := c.segs[x]
					if seCroisent(a, b, s[0], s[1]) {
						return false
					}
					for _, m := range dehors {
						if distanceSegments(m[0], m[1], s[0], s[1]) < margeCoteMilles {
							return false
						}
					}
				}
			}
		}
	}
	return true
}

// aTerre : le segment de côte le plus proche a la terre à gauche ; à un
// sommet partagé, celui dont le point est le plus franchement d'un côté.
func (c *cotesLocales) aTerre(p vec) bool {
	proche, franc, terre := math.Inf(1), 0.0, false
	for _, s := range c.segs {
		d := distancePoint(p, s[0], s[1])
		if d > proche+1e-7 {
			continue
		}
		u := s[1].moins(s[0])
		if u.norme() == 0 {
			continue
		}
		cote := croix(u, p.moins(s[0])) / u.norme()
		if d < proche-1e-7 || math.Abs(cote) > franc {
			franc, terre = math.Abs(cote), cote > 0
		}
		proche = math.Min(proche, d)
	}
	return terre
}
