package main

import (
	"bytes"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

// grandeGrille : 20 × 20 cases de 0,01° (environ 1 km) au nord-ouest de Toulon,
// niveau « bon » partout sauf la case du coin nord-ouest (« très bon »).
func grandeGrille() *grilleCouverture {
	g := &grilleCouverture{lat0: 43.2, lon0: 5.8, pasLat: 0.01, pasLon: 0.01, lignes: 20, colonnes: 20, cases: make([]byte, 400)}
	for i := range g.cases {
		g.cases[i] = niveauBon
	}
	g.cases[0] = niveauTresBon
	return g
}

func tuileDe(lat, lon float64, z int) (x, y int) {
	px, py := pixelMercator(lat, lon, z)
	return int(px / 256), int(py / 256)
}

func TestDalleCouvertureDessinee(t *testing.T) {
	c := &couvertures{grilles: map[string][]*grilleCouverture{cleCouverture("orange", usageInternet): {grandeGrille()}}}
	x, y := tuileDe(43.1, 5.9, 10) // milieu de la grille
	b, err := c.dalleCouverture("orange", usageInternet, 10, x, y)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil || img.Bounds().Dx() != 256 || img.Bounds().Dy() != 256 {
		t.Fatalf("dalle illisible ou de mauvaise taille : %v", err)
	}
	// Pixel du point (43,1 ; 5,9) : niveau « bon ».
	px, py := pixelMercator(43.1, 5.9, 10)
	r, g, bl, a := img.At(int(px)-x*256, int(py)-y*256).RGBA()
	want := couleursNiveaux[niveauBon]
	if uint8(r>>8) == 0 && uint8(g>>8) == 0 && uint8(bl>>8) == 0 || a == 0 {
		t.Fatalf("pixel transparent au milieu de la grille")
	}
	if math.Abs(float64(a>>8)-float64(want.A)) > 1 {
		t.Errorf("alpha %d, attendu %d", a>>8, want.A)
	}
	// Un autre usage ou un autre réseau sans grille : dalle transparente.
	for _, rs := range []string{"sfr", "orange"} {
		us := usageInternet
		if rs == "orange" {
			us = usageSms
		}
		b, _ := c.dalleCouverture(rs, us, 10, x, y)
		img, _ := png.Decode(bytes.NewReader(b))
		if _, _, _, a := img.At(128, 128).RGBA(); a != 0 {
			t.Errorf("%s/%s : dalle non transparente sans grille", rs, us)
		}
	}
	// Dalle loin de la grille (Paris) : transparente.
	xp, yp := tuileDe(48.85, 2.35, 10)
	b, _ = c.dalleCouverture("orange", usageInternet, 10, xp, yp)
	img, _ = png.Decode(bytes.NewReader(b))
	for _, p := range [][2]int{{0, 0}, {128, 128}, {255, 255}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("dalle de Paris non transparente en %v", p)
		}
	}
}

func TestRouteDallesCouverture(t *testing.T) {
	a := &app{couv: &couvertures{grilles: map[string][]*grilleCouverture{cleCouverture("orange", usageInternet): {grandeGrille()}}}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /couverture/{operateur}/{usage}/{z}/{x}/{y}", a.routeDallesCouverture)
	for url, code := range map[string]int{
		"/couverture/orange/internet/10/528/373.png":  http.StatusOK,
		"/couverture/orange/sms/10/528/373.png":       http.StatusOK, // sans grille : transparente
		"/couverture/inconnu/internet/10/528/373.png": http.StatusNotFound,
		"/couverture/orange/video/10/528/373.png":     http.StatusNotFound,
		"/couverture/orange/internet/10/9999/373.png": http.StatusNotFound,
		"/couverture/orange/internet/23/1/1.png":      http.StatusNotFound,
		"/couverture/orange/internet/a/1/1.png":       http.StatusNotFound,
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if w.Code != code {
			t.Errorf("%s : %d, attendu %d", url, w.Code, code)
		}
	}
	// Sans carte (dossier vide) : 404 comme avant.
	a.couv = nil
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/couverture/orange/internet/10/528/373.png", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("sans carte : %d", w.Code)
	}
}

// TODO-22dec26-06:25-808 : une dalle n'est dessinée qu'une fois ; ETag et 304.
func TestDalleCouvertureCacheEtEtag(t *testing.T) {
	c := &couvertures{trimestre: "2026 T3", grilles: map[string][]*grilleCouverture{cleCouverture("orange", usageInternet): {grandeGrille()}}}
	a := &app{couv: c}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /couverture/{operateur}/{usage}/{z}/{x}/{y}", a.routeDallesCouverture)
	url := "/couverture/orange/internet/10/528/373.png"
	var etag string
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("demande %d : %d", i, w.Code)
		}
		etag = w.Header().Get("ETag")
	}
	if c.cache.dessins != 1 {
		t.Errorf("%d dessins pour deux demandes de la même dalle", c.cache.dessins)
	}
	r := httptest.NewRequest("GET", url, nil)
	r.Header.Set("If-None-Match", etag)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if etag == "" || w.Code != http.StatusNotModified || w.Body.Len() != 0 {
		t.Errorf("demande conditionnelle : %d, ETag %q", w.Code, etag)
	}
	// Cache borné.
	for i := 0; i < dallesEnCacheMax+10; i++ {
		c.dalleCouverture("orange", usageInternet, 22, i, 0)
	}
	if len(c.cache.dalles) > dallesEnCacheMax {
		t.Errorf("cache non borné : %d", len(c.cache.dalles))
	}
}
