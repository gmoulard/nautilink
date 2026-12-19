package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Fond de carte du PDF (TODO-6.18, D-180, RG-NAV-29) : le serveur télécharge
// les dalles d'OpenStreetMap et le balisage d'OpenSeaMap de la carte, les
// assemble en une seule image (JPEG) sous le tracé. Adresses remplacées dans
// les essais.
//
// Règles d'usage des serveurs de dalles (D-424,
// https://operations.osmfoundation.org/policies/tiles/) :
//   - client identifié (User-Agent stable avec l'adresse du dépôt) ;
//   - cache : chaque dalle gardée au moins 7 jours, plus si Cache-Control ou
//     Expires le permettent ; en base (table dalles_carte), donc gardée après
//     un redémarrage ; sans base (essais), en mémoire, 64 Mo au plus ;
//   - dalle périmée : redemandée sous condition (If-None-Match,
//     If-Modified-Since), jamais avec « no-cache » ;
//   - une même dalle demandée par plusieurs PDF à la fois : un seul
//     téléchargement ;
//   - plafond par serveur de dalles : 60 téléchargements par minute et
//     2 000 par jour (choix technique, modifiable), 4 à la fois en tout ;
//   - refus du serveur de dalles (429, 403, 418, erreur 5xx) : plus aucune
//     demande à ce serveur pendant une pause (Retry-After, sinon 10 minutes ;
//     6 heures pour 403 et 418, signes d'un blocage).
// Plafond atteint ou pause en cours : la dalle gardée, même périmée, sert ;
// sinon le PDF garde le fond uni de la mer à sa place.

type fournisseurDalles struct {
	fond, balise string // adresses de base, sans « / » final
	client       *http.Client
	agent        string
	cache        cacheDalles
	jetons       chan struct{} // téléchargements simultanés, tous serveurs confondus

	mu       sync.Mutex
	enCours  map[string]*appelDalle
	sources  map[string]*sourceDalles
	memoire  *cacheDallesMemoire // cache par défaut, sans base
	refusees int                 // dalles non demandées (plafond, pause) depuis le dernier journal
}

// dalleGardee : copie gardée d'une dalle (contenu compressé tel que reçu ;
// nil : dalle absente, 404), avec de quoi la redemander sous condition.
type dalleGardee struct {
	contenu  []byte
	etag     string
	modifiee string    // Last-Modified reçu
	expire   time.Time // fraîche jusqu'à cette heure
	le       time.Time // reçue ou confirmée (304) à cette heure
}

type cacheDalles interface {
	lire(ctx context.Context, adresse string) (dalleGardee, bool, error)
	ecrire(ctx context.Context, adresse string, d dalleGardee) error
	purger(ctx context.Context, avant time.Time) (int64, error)
}

const (
	dureeMinDalles   = 7 * 24 * time.Hour  // garde minimale (règle d'usage)
	dureeGardeDalles = 30 * 24 * time.Hour // copie périmée effacée après 30 jours sans usage
	memoireDalles    = 64 << 20            // cache en mémoire, sans base
	dallesParMinute  = 60
	dallesParJour    = 2000
	pauseRefus       = 10 * time.Minute
	pauseBlocage     = 6 * time.Hour
)

var errDalleRefusee = errors.New("dalle non demandée : plafond atteint ou serveur de dalles en pause")

func nouveauxDalles() *fournisseurDalles {
	return &fournisseurDalles{fond: adresseOSM, balise: adresseOSea, client: &http.Client{Timeout: 10 * time.Second},
		agent: "NautiLink/" + version + " (+" + depot + ")", jetons: make(chan struct{}, 4),
		enCours: map[string]*appelDalle{}, sources: map[string]*sourceDalles{}}
}

func (f *fournisseurDalles) leCache() cacheDalles {
	if f.cache != nil {
		return f.cache
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.memoire == nil {
		f.memoire = &cacheDallesMemoire{m: map[string]dalleGardee{}, max: memoireDalles}
	}
	return f.memoire
}

// sourceDalles : plafond et pause d'un serveur de dalles.
type sourceDalles struct {
	minute      time.Time
	parMinute   int
	jour        string
	parJour     int
	pauseJusqua time.Time
}

// autoriser : vrai si un téléchargement de plus est permis vers cet hôte ;
// le compte alors.
func (f *fournisseurDalles) autoriser(hote string, now time.Time) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.sources[hote]
	if s == nil {
		s = &sourceDalles{}
		f.sources[hote] = s
	}
	if now.Before(s.pauseJusqua) {
		f.refusees++
		return false
	}
	if now.Sub(s.minute) >= time.Minute {
		s.minute, s.parMinute = now, 0
	}
	if j := now.UTC().Format("2006-01-02"); j != s.jour {
		s.jour, s.parJour = j, 0
	}
	if s.parMinute >= dallesParMinute || s.parJour >= dallesParJour {
		f.refusees++
		return false
	}
	s.parMinute++
	s.parJour++
	return true
}

// suspendre : plus de demande à cet hôte pendant d.
func (f *fournisseurDalles) suspendre(hote string, d time.Duration, now time.Time, motif string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.sources[hote]
	if s == nil {
		s = &sourceDalles{}
		f.sources[hote] = s
	}
	if fin := now.Add(d); fin.After(s.pauseJusqua) {
		s.pauseJusqua = fin
		log.Printf("dalles : %s répond %s, plus de demande pendant %s (D-424)", hote, motif, d)
	}
}

type appelDalle struct {
	fini    chan struct{}
	contenu []byte
	err     error
}

// dalle : image d'une dalle, nil si le serveur n'en a pas (404) ; erreur si
// elle n'a pu être obtenue (ni copie gardée, ni téléchargement).
func (f *fournisseurDalles) dalle(ctx context.Context, adresse string) (image.Image, error) {
	b, err := f.octets(ctx, adresse)
	if err != nil {
		return nil, err
	}
	return decoderDalle(b)
}

// octets : contenu de la dalle tel que reçu (PNG), nil si le serveur n'en a
// pas (404) ; sert au relais des dalles (dalles_relais.go, D-446).
func (f *fournisseurDalles) octets(ctx context.Context, adresse string) ([]byte, error) {
	now := time.Now()
	c := f.leCache()
	g, garde, err := c.lire(ctx, adresse)
	if err != nil {
		log.Printf("dalles : cache : %v", err)
	}
	if garde && now.Before(g.expire) {
		return g.contenu, nil
	}
	f.mu.Lock()
	if a, ok := f.enCours[adresse]; ok {
		f.mu.Unlock()
		select {
		case <-a.fini:
			return a.contenu, a.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	a := &appelDalle{fini: make(chan struct{})}
	f.enCours[adresse] = a
	f.mu.Unlock()
	a.contenu, a.err = f.telecharger(ctx, adresse, g, garde, now)
	f.mu.Lock()
	delete(f.enCours, adresse)
	f.mu.Unlock()
	close(a.fini)
	return a.contenu, a.err
}

// telecharger : demande la dalle (sous condition si une copie est gardée),
// dans les limites du plafond ; la copie gardée sert si la demande n'est pas
// permise ou échoue.
func (f *fournisseurDalles) telecharger(ctx context.Context, adresse string, g dalleGardee, garde bool, now time.Time) ([]byte, error) {
	copie := func(err error) ([]byte, error) {
		if garde {
			return g.contenu, nil
		}
		return nil, err
	}
	u, err := url.Parse(adresse)
	if err != nil {
		return nil, err
	}
	if !f.autoriser(u.Host, now) {
		return copie(errDalleRefusee)
	}
	select {
	case f.jetons <- struct{}{}:
	case <-ctx.Done():
		return copie(ctx.Err())
	}
	defer func() { <-f.jetons }()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresse, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", f.agent)
	if garde {
		if g.etag != "" {
			req.Header.Set("If-None-Match", g.etag)
		}
		if g.modifiee != "" {
			req.Header.Set("If-Modified-Since", g.modifiee)
		}
	}
	rep, err := f.client.Do(req)
	if err != nil {
		return copie(err)
	}
	defer rep.Body.Close()
	nouvelle := dalleGardee{etag: rep.Header.Get("ETag"), modifiee: rep.Header.Get("Last-Modified"),
		expire: fraicheurDalle(rep.Header, now), le: now}
	switch {
	case rep.StatusCode == http.StatusNotModified && garde:
		nouvelle.contenu = g.contenu
		if nouvelle.etag == "" {
			nouvelle.etag = g.etag
		}
		if nouvelle.modifiee == "" {
			nouvelle.modifiee = g.modifiee
		}
	case rep.StatusCode == http.StatusOK:
		corps, err := io.ReadAll(io.LimitReader(rep.Body, 1<<20))
		if err != nil {
			return copie(err)
		}
		if _, err := decoderDalle(corps); err != nil {
			return copie(err)
		}
		nouvelle.contenu = corps
	case rep.StatusCode == http.StatusNotFound: // pas de balisage sur cette dalle
	case rep.StatusCode == http.StatusTooManyRequests || rep.StatusCode >= 500:
		d := pauseRefus
		if s, err := strconv.Atoi(rep.Header.Get("Retry-After")); err == nil && s > 0 {
			d = time.Duration(s) * time.Second
		}
		f.suspendre(u.Host, d, now, rep.Status)
		return copie(fmt.Errorf("dalle %s : %s", adresse, rep.Status))
	case rep.StatusCode == http.StatusForbidden || rep.StatusCode == http.StatusTeapot:
		f.suspendre(u.Host, pauseBlocage, now, rep.Status)
		return copie(fmt.Errorf("dalle %s : %s", adresse, rep.Status))
	default:
		return copie(fmt.Errorf("dalle %s : %s", adresse, rep.Status))
	}
	if err := f.leCache().ecrire(ctx, adresse, nouvelle); err != nil {
		log.Printf("dalles : cache : %v", err)
	}
	return nouvelle.contenu, nil
}

// fraicheurDalle : fin de validité d'une dalle reçue : au moins 7 jours,
// plus si Cache-Control (max-age) ou Expires le disent.
func fraicheurDalle(h http.Header, now time.Time) time.Time {
	fin := now.Add(dureeMinDalles)
	for _, p := range strings.Split(h.Get("Cache-Control"), ",") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(strings.ToLower(p)), "max-age="); ok {
			if s, err := strconv.ParseInt(v, 10, 64); err == nil {
				if t := now.Add(time.Duration(s) * time.Second); t.After(fin) {
					fin = t
				}
			}
			return fin
		}
	}
	if e, err := http.ParseTime(h.Get("Expires")); err == nil && e.After(fin) {
		fin = e
	}
	return fin
}

func decoderDalle(b []byte) (image.Image, error) {
	if b == nil {
		return nil, nil
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	return img, err
}

// purger : copies inutilisées depuis 30 jours effacées ; dalles non
// demandées (plafond, pause) écrites dans le journal.
func (f *fournisseurDalles) purger(ctx context.Context, now time.Time) error {
	if f == nil {
		return nil
	}
	f.mu.Lock()
	n := f.refusees
	f.refusees = 0
	f.mu.Unlock()
	if n > 0 {
		log.Printf("dalles : %d dalles non demandées (plafond atteint ou serveur en pause, D-424)", n)
	}
	_, err := f.leCache().purger(ctx, now.Add(-dureeGardeDalles))
	return err
}

// cacheDallesMemoire : cache sans base, borné en octets (les plus anciennes
// sortent d'abord).
type cacheDallesMemoire struct {
	mu     sync.Mutex
	m      map[string]dalleGardee
	octets int
	max    int
}

func (c *cacheDallesMemoire) lire(_ context.Context, adresse string) (dalleGardee, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	d, ok := c.m[adresse]
	return d, ok, nil
}

func (c *cacheDallesMemoire) ecrire(_ context.Context, adresse string, d dalleGardee) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if old, ok := c.m[adresse]; ok {
		c.octets -= len(old.contenu)
	}
	c.m[adresse] = d
	c.octets += len(d.contenu)
	for c.octets > c.max && len(c.m) > 1 {
		var plusVieille string
		var le time.Time
		for k, g := range c.m {
			if k != adresse && (plusVieille == "" || g.le.Before(le)) {
				plusVieille, le = k, g.le
			}
		}
		c.octets -= len(c.m[plusVieille].contenu)
		delete(c.m, plusVieille)
	}
	return nil
}

func (c *cacheDallesMemoire) purger(_ context.Context, avant time.Time) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var n int64
	for k, g := range c.m {
		if g.le.Before(avant) {
			c.octets -= len(g.contenu)
			delete(c.m, k)
			n++
		}
	}
	return n, nil
}

// cacheDallesBase : cache en base (table dalles_carte, migration 63).
type cacheDallesBase struct{ b *base }

func (c cacheDallesBase) lire(ctx context.Context, adresse string) (dalleGardee, bool, error) {
	var d dalleGardee
	err := c.b.pool.QueryRow(ctx, `SELECT contenu, etag, modifiee, expire, le FROM dalles_carte WHERE adresse = $1`,
		adresse).Scan(&d.contenu, &d.etag, &d.modifiee, &d.expire, &d.le)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, false, nil
	}
	return d, err == nil, err
}

func (c cacheDallesBase) ecrire(ctx context.Context, adresse string, d dalleGardee) error {
	_, err := c.b.pool.Exec(ctx, `INSERT INTO dalles_carte (adresse, contenu, etag, modifiee, expire, le)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (adresse) DO UPDATE SET contenu = EXCLUDED.contenu, etag = EXCLUDED.etag,
			modifiee = EXCLUDED.modifiee, expire = EXCLUDED.expire, le = EXCLUDED.le`,
		adresse, d.contenu, d.etag, d.modifiee, d.expire, d.le)
	return err
}

func (c cacheDallesBase) purger(ctx context.Context, avant time.Time) (int64, error) {
	ct, err := c.b.pool.Exec(ctx, "DELETE FROM dalles_carte WHERE le < $1", avant)
	return ct.RowsAffected(), err
}

// composer : fond de la carte c en JPEG, nil si aucune dalle du fond n'a pu
// être téléchargée (le PDF garde alors le fond uni).
func (f *fournisseurDalles) composer(ctx context.Context, c *carte) []byte {
	if f == nil || c == nil || len(c.Dalles) == 0 {
		return nil
	}
	ctx, fin := context.WithTimeout(ctx, 20*time.Second)
	defer fin()
	l, h := int(c.Largeur), int(c.Hauteur)
	toile := image.NewRGBA(image.Rect(0, 0, l, h))
	draw.Draw(toile, toile.Bounds(), &image.Uniform{color.RGBA{0xAA, 0xD3, 0xDF, 0xFF}}, image.Point{}, draw.Src)
	fonds := make([]image.Image, len(c.Dalles))
	balises := make([]image.Image, len(c.Dalles))
	var attente sync.WaitGroup
	var mu sync.Mutex
	recues := 0
	for i, d := range c.Dalles {
		for _, x := range []struct {
			adresse string
			dest    []image.Image
			fond    bool
		}{{f.fond + d.Chemin, fonds, true}, {f.balise + d.Chemin, balises, false}} {
			attente.Add(1)
			go func(i int, adresse string, dest []image.Image, fond bool) {
				defer attente.Done()
				img, err := f.dalle(ctx, adresse)
				if err != nil {
					if !errors.Is(err, errDalleRefusee) {
						log.Printf("carte du PDF : %v", err)
					}
					return
				}
				dest[i] = img
				if fond && img != nil {
					mu.Lock()
					recues++
					mu.Unlock()
				}
			}(i, x.adresse, x.dest, x.fond)
		}
	}
	attente.Wait()
	if recues == 0 {
		return nil
	}
	for _, couche := range [][]image.Image{fonds, balises} {
		for i, img := range couche {
			if img == nil {
				continue
			}
			d := c.Dalles[i]
			p := image.Pt(int(d.X+0.5), int(d.Y+0.5))
			draw.Draw(toile, image.Rectangle{Min: p, Max: p.Add(img.Bounds().Size())}, img, img.Bounds().Min, draw.Over)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, toile, &jpeg.Options{Quality: 85}); err != nil {
		return nil
	}
	return b.Bytes()
}

// jpegSurBlanc : image PNG (le logo) posée sur du blanc et codée en JPEG, le
// seul format d'image du PDF (pdf.go).
func jpegSurBlanc(pngOctets []byte) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(pngOctets))
	if err != nil {
		return nil, err
	}
	toile := image.NewRGBA(img.Bounds())
	draw.Draw(toile, toile.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(toile, toile.Bounds(), img, img.Bounds().Min, draw.Over)
	var b bytes.Buffer
	if err := jpeg.Encode(&b, toile, &jpeg.Options{Quality: 92}); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func logDalle(err error) { log.Printf("relais des dalles : %v", err) }
