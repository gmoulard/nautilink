package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"strconv"
	"strings"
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

// dalleCouverture : dalle PNG transparente (256 × 256) du réseau et de
// l'usage ; transparente aussi sans grille pour cette zone (RG-NAV-64 :
// « transparent : zone inconnue de l'Arcep »).
func (c *couvertures) dalleCouverture(reseau, usage string, z, x, y int) ([]byte, error) {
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
	if a.couv == nil {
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
	b, err := a.couv.dalleCouverture(op, us, n[0], n[1], n[2])
	if err != nil {
		http.Error(w, "erreur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=2592000") // changent au plus chaque trimestre
	w.Write(b)
}
