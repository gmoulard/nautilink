package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// Dalles de couverture dessinées à la demande (D-22dec26-06:14-106) : une dalle
// est un simple rééchantillonnage de la grille de l'opérateur (256 × 256
// points, quelques millisecondes). Seules les grilles sont préparées à
// l'avance (TODO-4.57) ; aucune dalle n'est écrite sur disque, le cache
// HTTP long de la route suffit.

// couleursNiveaux : mêmes couleurs que outils/couverture-grille.py.
var couleursNiveaux = map[int]color.NRGBA{
	niveauLimite:  {R: 255, G: 193, B: 7, A: 150},
	niveauBon:     {R: 76, G: 175, B: 80, A: 150},
	niveauTresBon: {R: 27, G: 94, B: 32, A: 170},
}

// niveauMax : niveau le plus haut des grilles du réseau et de l'usage au point ;
// niveauPasDeCarte si aucune ne couvre le point.
func (c *couvertures) niveauMax(grilles []*grilleCouverture, lat, lon float64) int {
	res := niveauPasDeCarte
	for _, g := range grilles {
		if n := g.niveau(lat, lon); n > res {
			res = n
		}
	}
	return res
}

// Cache mémoire borné des dalles dessinées (TODO-22dec26-06:25-808), vidé
// quand les grilles sont relues (couvertures.relire). Éviction dans l'ordre d'arrivée.
const dallesEnCacheMax = 400

type cacheDallesCouv struct {
	mu      sync.Mutex
	dalles  map[string][]byte
	ordre   []string
	dessins int // dalles réellement dessinées (essais)
}

func (k *cacheDallesCouv) vider() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.dalles, k.ordre = nil, nil
}

// dalleCouverture : dalle PNG, dessinée une seule fois tant qu'elle reste en cache.
func (c *couvertures) dalleCouverture(reseau, usage string, z, x, y int) ([]byte, error) {
	if c == nil {
		return dessinerDalle(nil, reseau, usage, z, x, y)
	}
	// Grilles gardées jusqu'à la mise en cache : ni libérées en cours de
	// dessin, ni ancienne dalle rangée dans le cache d'un nouveau trimestre.
	c.mu.RLock()
	defer c.mu.RUnlock()
	cle := fmt.Sprintf("%s/%s/%d/%d/%d", reseau, usage, z, x, y)
	c.cache.mu.Lock()
	b, ok := c.cache.dalles[cle]
	c.cache.mu.Unlock()
	if ok {
		return b, nil
	}
	b, err := dessinerDalle(c, reseau, usage, z, x, y)
	if err != nil {
		return nil, err
	}
	c.cache.mu.Lock()
	defer c.cache.mu.Unlock()
	c.cache.dessins++
	if c.cache.dalles == nil {
		c.cache.dalles = map[string][]byte{}
	}
	if _, deja := c.cache.dalles[cle]; !deja {
		if len(c.cache.ordre) >= dallesEnCacheMax {
			delete(c.cache.dalles, c.cache.ordre[0])
			c.cache.ordre = c.cache.ordre[1:]
		}
		c.cache.ordre = append(c.cache.ordre, cle)
	}
	c.cache.dalles[cle] = b
	return b, nil
}

// dessinerDalle : dalle PNG transparente (256 × 256) du réseau et de
// l'usage ; transparente aussi sans grille pour cette zone (RG-NAV-64 :
// « transparent : zone inconnue de l'Arcep »).
func dessinerDalle(c *couvertures, reseau, usage string, z, x, y int) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	if c != nil {
		if grilles := c.grilles[cleCouverture(reseau, usage)]; len(grilles) > 0 {
			sud, nord, ouest, est := degresDalle(z, x, y)
			if dalleToucheGrilles(grilles, sud, nord, ouest, est) {
				n := math.Pow(2, float64(z))
				lons := make([]float64, 256)
				for px := range lons {
					lons[px] = (float64(x)+(float64(px)+.5)/256)/n*360 - 180
				}
				for py := 0; py < 256; py++ {
					t := (float64(y) + (float64(py)+.5)/256) / n
					lat := math.Atan(math.Sinh(math.Pi*(1-2*t))) * 180 / math.Pi
					for px, lon := range lons {
						if col, ok := couleursNiveaux[c.niveauMax(grilles, lat, lon)]; ok {
							img.SetNRGBA(px, py, col)
						}
					}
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

// dalleToucheGrilles : vrai si le cadre de la dalle rencontre le cadre d'une
// des grilles (évite de parcourir 65 000 points pour rien).
func dalleToucheGrilles(grilles []*grilleCouverture, sud, nord, ouest, est float64) bool {
	for _, g := range grilles {
		gNord, gSud := g.lat0, g.lat0-float64(g.lignes)*g.pasLat
		gOuest, gEst := g.lon0, g.lon0+float64(g.colonnes)*g.pasLon
		if sud < gNord && nord > gSud && ouest < gEst && est > gOuest {
			return true
		}
	}
	return false
}

// routeDallesCouverture : GET <racine>/couverture/{operateur}/{usage}/{z}/{x}/{y}.png,
// lecture publique (cartes, e-mails), cache long : les grilles changent au
// plus chaque trimestre.
func (a *app) routeDallesCouverture(w http.ResponseWriter, r *http.Request) {
	if a.couv.sansCarte() {
		http.NotFound(w, r)
		return
	}
	op, us := r.PathValue("operateur"), r.PathValue("usage")
	var n [3]int
	for i, k := range []string{r.PathValue("z"), r.PathValue("x"), strings.TrimSuffix(r.PathValue("y"), ".png")} {
		v, err := strconv.Atoi(k)
		if err != nil || v < 0 {
			http.NotFound(w, r)
			return
		}
		n[i] = v
	}
	if n[0] > 22 || n[1] >= 1<<n[0] || n[2] >= 1<<n[0] ||
		nomsReseaux[op] == "" || (us != usageInternet && us != usageSms) {
		http.NotFound(w, r)
		return
	}
	// ETag lié au trimestre : une dalle ne change que si les grilles changent.
	etag := fmt.Sprintf("\"%s-%s-%s\"", strings.ReplaceAll(a.couv.trimestreServi(), " ", ""), op+"-"+us, strings.Join([]string{r.PathValue("z"), r.PathValue("x"), strings.TrimSuffix(r.PathValue("y"), ".png")}, "-"))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=2592000") // changent au plus chaque trimestre
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	b, err := a.couv.dalleCouverture(op, us, n[0], n[1], n[2])
	if err != nil {
		http.Error(w, "erreur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(b)
}
