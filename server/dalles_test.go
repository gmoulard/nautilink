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
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fauxServeurDalles : dalles du fond vertes et opaques ; balisage rouge
// sur un quart de dalle, transparent ailleurs, absent (404) une fois sur deux.
func fauxServeurDalles(t *testing.T) (*fournisseurDalles, *atomic.Int32, *atomic.Value) {
	t.Helper()
	var appels atomic.Int32
	var agent atomic.Value
	dalle := func(fond bool) []byte {
		img := image.NewRGBA(image.Rect(0, 0, tailleDalle, tailleDalle))
		if fond {
			draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{40, 160, 60, 255}}, image.Point{}, draw.Src)
		} else {
			draw.Draw(img, image.Rect(0, 0, 64, 64), &image.Uniform{color.RGBA{220, 30, 30, 255}}, image.Point{}, draw.Src)
		}
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	fond, balise := dalle(true), dalle(false)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appels.Add(1)
		agent.Store(r.Header.Get("User-Agent"))
		switch {
		case strings.HasPrefix(r.URL.Path, "/fond/"):
			w.Header().Set("Content-Type", "image/png")
			w.Write(fond)
		case strings.HasPrefix(r.URL.Path, "/balise/") && appels.Load()%2 == 0:
			w.Header().Set("Content-Type", "image/png")
			w.Write(balise)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	f := nouveauxDalles()
	f.fond, f.balise, f.client = srv.URL+"/fond", srv.URL+"/balise", srv.Client()
	return f, &appels, &agent
}

// TestComposerFond : D-180 : dalles téléchargées, assemblées à la taille
// de la carte, gardées (D-424) ; client identifié ; sans serveur, rien.
func TestComposerFond(t *testing.T) {
	f, appels, agent := fauxServeurDalles(t)
	c := carteDe(journalEssai(), false, nil, 499, 300, true, "fr")
	j := f.composer(context.Background(), c)
	img, err := jpeg.Decode(bytes.NewReader(j))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 499 || img.Bounds().Dy() != 300 {
		t.Fatalf("taille : %v", img.Bounds())
	}
	if r, g, _, _ := img.At(250, 150).RGBA(); g>>8 < 130 || r>>8 > 90 {
		t.Fatalf("fond non dessiné : %v", img.At(250, 150))
	}
	if n := int(appels.Load()); n != 2*len(c.Dalles) {
		t.Fatalf("%d téléchargements pour %d dalles", n, len(c.Dalles))
	}
	if a, _ := agent.Load().(string); !strings.HasPrefix(a, "NautiLink/") {
		t.Fatalf("client : %q", a)
	}
	f.composer(context.Background(), c)
	if n := int(appels.Load()); n != 2*len(c.Dalles) {
		t.Fatalf("dalles non gardées : %d téléchargements", n)
	}
	f.fond, f.balise, f.memoire = "http://127.0.0.1:1", "http://127.0.0.1:1", nil
	if f.composer(context.Background(), c) != nil {
		t.Fatal("serveur absent : fond attendu nil")
	}
}

// TestJpegSurBlanc : logo PNG transparent posé sur du blanc.
func TestJpegSurBlanc(t *testing.T) {
	logo, err := fichiersWeb.ReadFile("web/static/logo-nautilink.png")
	if err != nil {
		t.Fatal(err)
	}
	j, err := jpegSurBlanc(logo)
	if err != nil {
		t.Fatal(err)
	}
	if l, h, c, err := dimensionsJPEG(j); err != nil || l != 96 || h != 96 || c != 3 {
		t.Fatalf("logo : %d %d %d %v", l, h, c, err)
	}
}

// pngDalle : petite dalle PNG d'essai.
func pngDalle(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestDalleConditionnelle : D-424 : dalle périmée redemandée avec
// If-None-Match ; 304 : copie gardée, prolongée d'au moins 7 jours.
func TestDalleConditionnelle(t *testing.T) {
	contenu := pngDalle(t)
	var pleines, conditions atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"v1"` {
			conditions.Add(1)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		if r.Header.Get("Cache-Control") == "no-cache" {
			t.Error("no-cache envoyé")
		}
		pleines.Add(1)
		w.Header().Set("ETag", `"v1"`)
		w.Write(contenu)
	}))
	defer srv.Close()
	f := nouveauxDalles()
	f.client = srv.Client()
	ctx, adresse := context.Background(), srv.URL+"/fond/1/0/0.png"
	if img, err := f.dalle(ctx, adresse); err != nil || img == nil {
		t.Fatalf("première demande : %v %v", img, err)
	}
	if _, err := f.dalle(ctx, adresse); err != nil || pleines.Load() != 1 {
		t.Fatalf("dalle fraîche redemandée : %d, %v", pleines.Load(), err)
	}
	g, _, _ := f.leCache().lire(ctx, adresse)
	g.expire = time.Now().Add(-time.Minute)
	f.leCache().ecrire(ctx, adresse, g)
	if img, err := f.dalle(ctx, adresse); err != nil || img == nil || conditions.Load() != 1 || pleines.Load() != 1 {
		t.Fatalf("dalle périmée : %v %v, %d conditionnelles, %d pleines", img, err, conditions.Load(), pleines.Load())
	}
	g, _, _ = f.leCache().lire(ctx, adresse)
	if time.Until(g.expire) < dureeMinDalles-time.Minute || !bytes.Equal(g.contenu, contenu) || g.etag != `"v1"` {
		t.Fatalf("copie après 304 : %+v", g)
	}
}

// TestPlafondDalles : D-424 : 60 téléchargements par minute et 2 000 par
// jour et par serveur de dalles ; un autre serveur a son propre compte.
func TestPlafondDalles(t *testing.T) {
	f := nouveauxDalles()
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	for i := 0; i < dallesParMinute; i++ {
		if !f.autoriser("a", now) {
			t.Fatalf("refus au %de", i+1)
		}
	}
	if f.autoriser("a", now.Add(30*time.Second)) {
		t.Fatal("61e téléchargement de la minute permis")
	}
	if !f.autoriser("b", now) {
		t.Fatal("autre serveur refusé")
	}
	n := dallesParMinute
	for m := 1; n < dallesParJour; m++ {
		for i := 0; i < dallesParMinute && n < dallesParJour; i++ {
			if !f.autoriser("a", now.Add(time.Duration(m)*time.Minute)) {
				t.Fatalf("refus avant le plafond du jour : %d", n)
			}
			n++
		}
	}
	if f.autoriser("a", now.Add(10*time.Hour)) {
		t.Fatal("plafond du jour dépassé")
	}
	if !f.autoriser("a", now.Add(24*time.Hour)) {
		t.Fatal("nouveau jour refusé")
	}
}

// TestPauseDalles : D-424 : 429 avec Retry-After : plus aucune demande à
// ce serveur pendant la pause ; la copie gardée, même périmée, sert.
func TestPauseDalles(t *testing.T) {
	contenu := pngDalle(t)
	var appels atomic.Int32
	var refuser atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appels.Add(1)
		if refuser.Load() {
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write(contenu)
	}))
	defer srv.Close()
	f := nouveauxDalles()
	f.client = srv.Client()
	ctx := context.Background()
	gardee := srv.URL + "/fond/1/0/0.png"
	if _, err := f.dalle(ctx, gardee); err != nil {
		t.Fatal(err)
	}
	refuser.Store(true)
	if _, err := f.dalle(ctx, srv.URL+"/fond/1/1/0.png"); err == nil {
		t.Fatal("429 : erreur attendue")
	}
	if _, err := f.dalle(ctx, srv.URL+"/fond/1/1/1.png"); !errors.Is(err, errDalleRefusee) || appels.Load() != 2 {
		t.Fatalf("pause non respectée : %v, %d appels", err, appels.Load())
	}
	g, _, _ := f.leCache().lire(ctx, gardee)
	g.expire = time.Now().Add(-time.Minute)
	f.leCache().ecrire(ctx, gardee, g)
	if img, err := f.dalle(ctx, gardee); err != nil || img == nil || appels.Load() != 2 {
		t.Fatalf("copie périmée pendant la pause : %v %v, %d appels", img, err, appels.Load())
	}
	f.mu.Lock()
	fin := f.sources[strings.TrimPrefix(srv.URL, "http://")].pauseJusqua
	f.mu.Unlock()
	if d := time.Until(fin); d < 110*time.Second || d > 120*time.Second {
		t.Fatalf("pause de %s, 120 s attendues", d)
	}
}

// TestUnSeulTelechargement : D-424 : une même dalle demandée plusieurs
// fois à la fois n'est téléchargée qu'une fois.
func TestUnSeulTelechargement(t *testing.T) {
	contenu := pngDalle(t)
	var appels atomic.Int32
	lacher := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appels.Add(1)
		<-lacher
		w.Write(contenu)
	}))
	defer srv.Close()
	f := nouveauxDalles()
	f.client = srv.Client()
	var attente sync.WaitGroup
	erreurs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		attente.Add(1)
		go func() {
			defer attente.Done()
			if img, err := f.dalle(context.Background(), srv.URL+"/fond/1/0/0.png"); err != nil || img == nil {
				erreurs <- fmt.Errorf("%v %v", img, err)
			}
		}()
	}
	time.Sleep(200 * time.Millisecond)
	close(lacher)
	attente.Wait()
	close(erreurs)
	for err := range erreurs {
		t.Error(err)
	}
	if n := appels.Load(); n != 1 {
		t.Fatalf("%d téléchargements", n)
	}
}

// TestFraicheurDalle : au moins 7 jours ; plus si Cache-Control ou Expires.
func TestFraicheurDalle(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	cas := []struct {
		entetes map[string]string
		attendu time.Duration
	}{
		{nil, dureeMinDalles},
		{map[string]string{"Cache-Control": "max-age=3600"}, dureeMinDalles},
		{map[string]string{"Cache-Control": "public, max-age=2592000"}, 30 * 24 * time.Hour},
		{map[string]string{"Expires": now.Add(10 * 24 * time.Hour).Format(http.TimeFormat)}, 10 * 24 * time.Hour},
		{map[string]string{"Cache-Control": "max-age=60", "Expires": now.Add(10 * 24 * time.Hour).Format(http.TimeFormat)}, dureeMinDalles},
	}
	for _, c := range cas {
		h := http.Header{}
		for k, v := range c.entetes {
			h.Set(k, v)
		}
		if d := fraicheurDalle(h, now).Sub(now); d != c.attendu {
			t.Errorf("%v : %s, %s attendu", c.entetes, d, c.attendu)
		}
	}
}

// TestCacheMemoireBorne : sans base, cache borné en octets, les plus
// anciennes sortent d'abord ; purge des copies inutilisées.
func TestCacheMemoireBorne(t *testing.T) {
	c := &cacheDallesMemoire{m: map[string]dalleGardee{}, max: 25}
	ctx, now := context.Background(), time.Now()
	for i, k := range []string{"a", "b", "c"} {
		c.ecrire(ctx, k, dalleGardee{contenu: make([]byte, 10), le: now.Add(time.Duration(i) * time.Second)})
	}
	if _, ok, _ := c.lire(ctx, "a"); ok || c.octets != 20 || len(c.m) != 2 {
		t.Fatalf("la plus ancienne devait sortir : %d octets, %d dalles", c.octets, len(c.m))
	}
	if n, _ := c.purger(ctx, now.Add(2*time.Second)); n != 1 || c.octets != 10 {
		t.Fatalf("purge : %d, %d octets", n, c.octets)
	}
}

// TestCacheDallesBase : D-424 : dalles gardées en base (migration 63),
// dalle absente (404) comprise, gardées après un redémarrage ; purge des
// copies inutilisées depuis 30 jours.
func TestCacheDallesBase(t *testing.T) {
	e := nouvelEssai(t)
	ctx, c := t.Context(), cacheDallesBase{e.a.b}
	now := time.Now().UTC().Truncate(time.Microsecond)
	d := dalleGardee{contenu: pngDalle(t), etag: `"v1"`, modifiee: "Fri, 18 Dec 2026 10:00:00 GMT", expire: now.Add(dureeMinDalles), le: now}
	if err := c.ecrire(ctx, "https://a/1/0/0.png", d); err != nil {
		t.Fatal(err)
	}
	if err := c.ecrire(ctx, "https://a/1/0/1.png", dalleGardee{expire: now, le: now.Add(-31 * 24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	g, ok, err := c.lire(ctx, "https://a/1/0/0.png")
	if err != nil || !ok || !bytes.Equal(g.contenu, d.contenu) || g.etag != d.etag || g.modifiee != d.modifiee || !g.expire.Equal(d.expire) {
		t.Fatalf("lecture : %v %v %+v", ok, err, g)
	}
	d.etag = `"v2"`
	if err := c.ecrire(ctx, "https://a/1/0/0.png", d); err != nil {
		t.Fatal(err)
	}
	if g, _, _ := c.lire(ctx, "https://a/1/0/0.png"); g.etag != `"v2"` {
		t.Fatalf("mise à jour : %q", g.etag)
	}
	if g, ok, err := c.lire(ctx, "https://a/1/0/1.png"); err != nil || !ok || g.contenu != nil {
		t.Fatalf("dalle absente : %v %v %v", ok, err, g.contenu)
	}
	if _, ok, err := c.lire(ctx, "https://a/9/9/9.png"); ok || err != nil {
		t.Fatalf("dalle inconnue : %v %v", ok, err)
	}
	if n, err := c.purger(ctx, now.Add(-dureeGardeDalles)); err != nil || n != 1 {
		t.Fatalf("purge : %d %v", n, err)
	}
}
