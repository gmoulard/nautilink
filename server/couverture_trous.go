package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Carte des trous de réseau vécus (RG-NAV-60, RG-DON-04, RG-PRM-11, D-382,
// TODO-4.61) : le serveur découpe la carte en cases de 100 m et marque une
// case quand au moins 5 navigations de 3 comptes différents y ont eu une
// position arrivée en retard (RG-NAV-59), sorties de Roadlink comprises.
// Seules comptent les positions des comptes qui n'ont pas refusé
// (utilisateurs.trous_reseau). La table ne garde, par case marquée, que le
// nombre de navigations et de comptes : ni heure, ni identifiant ; une case
// sous le seuil n'y est jamais écrite.

const (
	pasCaseDegres        = 0.0009 // 100 m en latitude (0,0009° × 111,32 km/°)
	seuilTrousNavigation = 5
	seuilTrousComptes    = 3
	periodeTrous         = time.Hour
)

// caseTrou : case de 100 m ; la largeur en longitude suit la latitude.
func caseTrou(lat, lon float64) (ligne, colonne int) {
	ligne = int(math.Floor(lat / pasCaseDegres))
	return ligne, int(math.Floor(lon / pasLonCase(ligne)))
}

func pasLonCase(ligne int) float64 {
	return pasCaseDegres / math.Cos((float64(ligne)+0.5)*pasCaseDegres*math.Pi/180)
}

// recompterTrous : tâche de l'heure : recompte les cases d'après les
// positions gardées (RG-DON-02) et remplace la table.
func (a *app) recompterTrous(ctx context.Context) error {
	t := a.maintenant()
	if !a.trousLe.IsZero() && t.Sub(a.trousLe) < periodeTrous {
		return nil
	}
	a.trousLe = t
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "DELETE FROM trous_reseau"); err != nil {
		return err
	}
	// ligne = floor(lat / pas) ; colonne = floor(lon / pas en longitude de la ligne).
	if _, err := tx.Exec(ctx, `INSERT INTO trous_reseau (ligne, colonne, navigations, comptes)
		SELECT c.ligne, floor(e.longitude / ($1 / cos(radians((c.ligne + 0.5) * $1))))::int,
			count(DISTINCT e.navigation_id), count(DISTINCT n.navigateur_id)
		FROM evenements e
		JOIN navigations n ON n.id = e.navigation_id
		JOIN utilisateurs u ON u.id = n.navigateur_id AND u.trous_reseau
		CROSS JOIN LATERAL (SELECT floor(e.latitude / $1)::int AS ligne) c
		WHERE e.latitude IS NOT NULL AND e.longitude IS NOT NULL AND e.supprime_le IS NULL
		AND e.recu_le - e.heure_acquisition > make_interval(secs => $2)
		GROUP BY 1, 2
		HAVING count(DISTINCT e.navigation_id) >= $3 AND count(DISTINCT n.navigateur_id) >= $4`,
		pasCaseDegres, seuilPositionEnRetard.Seconds(), seuilTrousNavigation, seuilTrousComptes); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// casesTrous : cases marquées dans le rectangle (latitudes et longitudes en degrés).
func (a *app) casesTrous(ctx context.Context, sud, nord, ouest, est float64) ([][2]int, error) {
	l0, l1 := int(math.Floor(sud/pasCaseDegres)), int(math.Floor(nord/pasCaseDegres))
	lignes, err := a.b.pool.Query(ctx, "SELECT ligne, colonne FROM trous_reseau WHERE ligne BETWEEN $1 AND $2", l0, l1)
	if err != nil {
		return nil, err
	}
	defer lignes.Close()
	var out [][2]int
	for lignes.Next() {
		var l, c int
		if err := lignes.Scan(&l, &c); err != nil {
			return nil, err
		}
		pas := pasLonCase(l)
		if float64(c+1)*pas >= ouest && float64(c)*pas <= est {
			out = append(out, [2]int{l, c})
		}
	}
	return out, lignes.Err()
}

// pixelMercator : position en pixels (dalle de 256) d'un point à un zoom.
func pixelMercator(lat, lon float64, z int) (float64, float64) {
	n := math.Pow(2, float64(z)) * 256
	x := (lon + 180) / 360 * n
	r := lat * math.Pi / 180
	y := (1 - math.Log(math.Tan(r)+1/math.Cos(r))/math.Pi) / 2 * n
	return x, y
}

func degresDalle(z, x, y int) (sud, nord, ouest, est float64) {
	n := math.Pow(2, float64(z))
	lat := func(ty float64) float64 { return math.Atan(math.Sinh(math.Pi*(1-2*ty/n))) * 180 / math.Pi }
	return lat(float64(y + 1)), lat(float64(y)), float64(x)/n*360 - 180, float64(x+1)/n*360 - 180
}

var couleurTrou = color.NRGBA{R: 214, G: 40, B: 40, A: 150}

// dalleTrous : dalle PNG transparente des cases marquées ; vide sous le zoom 8.
func (a *app) dalleTrous(ctx context.Context, z, x, y int) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	if z >= 8 {
		sud, nord, ouest, est := degresDalle(z, x, y)
		cases, err := a.casesTrous(ctx, sud, nord, ouest, est)
		if err != nil {
			return nil, err
		}
		for _, c := range cases {
			pas := pasLonCase(c[0])
			x0, y1 := pixelMercator(float64(c[0])*pasCaseDegres, float64(c[1])*pas, z)
			x1, y0 := pixelMercator(float64(c[0]+1)*pasCaseDegres, float64(c[1]+1)*pas, z)
			ix0, iy0 := int(math.Floor(x0))-x*256, int(math.Floor(y0))-y*256
			ix1, iy1 := max(ix0, int(math.Ceil(x1))-x*256-1), max(iy0, int(math.Ceil(y1))-y*256-1)
			for py := max(iy0, 0); py <= min(iy1, 255); py++ {
				for px := max(ix0, 0); px <= min(ix1, 255); px++ {
					img.SetNRGBA(px, py, couleurTrou)
				}
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (a *app) routesTrousReseau(mux *http.ServeMux, racine string) {
	mux.HandleFunc("GET "+racine+"/couverture/trous/{z}/{x}/{y}", func(w http.ResponseWriter, r *http.Request) {
		var n [3]int
		for i, k := range []string{r.PathValue("z"), r.PathValue("x"), strings.TrimSuffix(r.PathValue("y"), ".png")} {
			v, err := strconv.Atoi(k)
			if err != nil || v < 0 {
				http.NotFound(w, r)
				return
			}
			n[i] = v
		}
		if n[0] > 22 || n[1] >= 1<<n[0] || n[2] >= 1<<n[0] || !a.b.prete() {
			http.NotFound(w, r)
			return
		}
		b, err := a.dalleTrous(r.Context(), n[0], n[1], n[2])
		if err != nil {
			http.Error(w, "erreur", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=3600") // recomptées chaque heure
		w.Write(b)
	})
}
