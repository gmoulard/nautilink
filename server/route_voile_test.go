package main

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Route à la voile (RG-NAV-89) : calcul, côtes, service Overpass factice.

func cotesEssai(but vec, segs ...[2]vec) *cotesLocales {
	marge := math.Max(3, but.norme()/2)
	return nouvellesCotesLocales(segs, but, vec{math.Min(0, but.X) - marge, math.Min(0, but.Y) - marge},
		vec{math.Max(0, but.X) + marge, math.Max(0, but.Y) + marge})
}

func routeEssai(t *testing.T, vent float64, but vec, segs ...[2]vec) ([]vec, *manoeuvre, *cotesLocales) {
	t.Helper()
	m := nouvelleManoeuvre(vitessesPolaireType(12), vent)
	c := cotesEssai(but, segs...)
	return calculerRoute(m, c, but, c.mini, c.maxi), m, c
}

// verifier : arrivée au but, jamais à travers la terre.
func verifier(t *testing.T, r []vec, c *cotesLocales, but vec) {
	t.Helper()
	if len(r) < 2 || r[len(r)-1].moins(but).norme() > 1e-6 {
		t.Fatalf("route : %v", r)
	}
	for i := 1; i < len(r); i++ {
		for _, s := range c.segs {
			if seCroisent(r[i-1], r[i], s[0], s[1]) {
				t.Fatalf("la terre est traversée entre %v et %v", r[i-1], r[i])
			}
		}
	}
}

func TestRouteVoileBords(t *testing.T) {
	// Travers : ligne droite.
	r, m, c := routeEssai(t, 0, vec{5, 0})
	verifier(t, r, c, vec{5, 0})
	if len(r) != 2 {
		t.Errorf("travers : %v", r)
	}
	// Face au vent (du nord) : au moins un virement, jamais à moins de 35°.
	for _, but := range []vec{{0, 5}, {0, -5}} {
		r, m, c = routeEssai(t, 0, but)
		verifier(t, r, c, but)
		milles, heures, virements := bilanRoute(m, 0, r)
		if but.Y > 0 {
			if virements != 1 || len(r) != 3 {
				t.Errorf("près : %v, %d virements", r, virements)
			}
			for i := 1; i < len(r); i++ {
				if a, _ := angleVentReel(0, capVec(r[i].moins(r[i-1]))); a < 35 || a > 60 {
					t.Errorf("angle du bord : %v", a)
				}
			}
			if milles < 6 || milles > 9 || heures < 1 || heures > 2 {
				t.Errorf("bilan : %v milles, %v h", milles, heures)
			}
		}
	}
}

func TestRouteVoileCote(t *testing.T) {
	// Une côte nord-sud de 4 milles entre le départ et l'arrivée.
	but := vec{5, 0}
	mur := [2]vec{{2.5, -2}, {2.5, 2}}
	r, _, c := routeEssai(t, 0, but, mur)
	verifier(t, r, c, but)
	if len(r) < 3 {
		t.Fatalf("pas de détour : %v", r)
	}
	// Au près le long d'un chenal étroit : bords raccourcis, jamais à terre.
	but = vec{0, 4}
	r, m, c := routeEssai(t, 0, but, [2]vec{{-0.6, -1}, {-0.6, 5}}, [2]vec{{0.6, -1}, {0.6, 5}},
		[2]vec{{-0.6, -1}, {0.6, -1}}, [2]vec{{-0.6, 5}, {0.6, 5}})
	verifier(t, r, c, but)
	if _, _, v := bilanRoute(m, 0, r); v < 3 {
		t.Errorf("chenal : %d virements %v", v, r)
	}
	// But enfermé : pas de route inventée.
	but = vec{5, 0}
	r, _, _ = routeEssai(t, 0, but, [2]vec{{4, -1}, {6, -1}}, [2]vec{{6, -1}, {6, 1}}, [2]vec{{6, 1}, {4, 1}}, [2]vec{{4, 1}, {4, -1}})
	if r != nil {
		t.Errorf("enfermé : %v", r)
	}
}

func TestRouteVoileTerre(t *testing.T) {
	// Tracé vers le nord : terre à gauche, à l'ouest.
	c := cotesEssai(vec{3, 0}, [2]vec{{1, -2}, {1, 0}}, [2]vec{{1, 0}, {1, 2}})
	if !c.aTerre(vec{}) || c.aTerre(vec{3, 0}) {
		t.Error("côté de la côte")
	}
}

func TestRouteVoilePolaire(t *testing.T) {
	if _, o := vitessesRoute(nil, 12); o != "type" {
		t.Error("sans points : polaire type")
	}
	var pts []pointPolaire
	for i := 0; i < 130; i++ {
		pts = append(pts, pointPolaire{Angle: float64(45 + i%10*14), Vent: 12, Vitesse: 7})
	}
	v, o := vitessesRoute(pts, 12)
	if o != "bateau" || vitesseAngle(v, 90) != 7 || vitesseAngle(v, 20) != 0 {
		t.Errorf("polaire du bateau : %s %v", o, v)
	}
	if _, o := vitessesRoute(pts[:50], 12); o != "type" {
		t.Error("trop peu de points : polaire type")
	}
}

// fauxOverpass : une côte nord-sud à la longitude -3,45, terre à l'ouest ou
// à l'est selon le sens ; compte les requêtes.
func fauxOverpass(t *testing.T, reponse string) (*httptest.Server, *atomic.Int32) {
	var n atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		if !strings.HasPrefix(r.UserAgent(), "NautiLink/") || !strings.Contains(r.FormValue("data"), "coastline") {
			t.Errorf("requête : %q %q", r.UserAgent(), r.FormValue("data"))
		}
		fmt.Fprint(w, reponse)
	}))
	t.Cleanup(s.Close)
	return s, &n
}

const coteNordSud = `{"elements":[{"type":"way","geometry":[{"lat":47.55,"lon":-3.45},{"lat":47.65,"lon":-3.45}]}]}`

func TestRouteVoileDemande(t *testing.T) {
	s, n := fauxOverpass(t, coteNordSud)
	a := &app{maintenant: time.Now, cotes: nouvellesCotes(s.URL, &cacheCotesMemoire{})}
	vent := &ventRouteJSON{Noeuds: 12, DirectionDegres: 0}
	ctx := context.Background()
	// Tracé vers le nord : terre à l'ouest. Les deux points à l'est : en mer.
	depart, arrivee := positionJSON{Latitude: 47.6, Longitude: -3.40}, positionJSON{Latitude: 47.6, Longitude: -3.30}
	r, err := a.demanderRoute(ctx, depart, arrivee, nil, vent)
	if err != nil || r.Statut != "ok" || len(r.Points) < 2 || r.Polaire != "type" || r.Minutes <= 0 || len(r.Vitesses) != 18 {
		t.Fatalf("route : %v %+v", err, r)
	}
	// Cache : pas de seconde requête.
	if r, _ = a.demanderRoute(ctx, depart, arrivee, nil, vent); r.Statut != "ok" || n.Load() != 1 {
		t.Errorf("cache : %d requêtes", n.Load())
	}
	for statut, cas := range map[string]struct {
		d, f positionJSON
		v    *ventRouteJSON
	}{
		"sans_vent":       {depart, arrivee, nil},
		"vent_faible":     {depart, arrivee, &ventRouteJSON{Noeuds: 1}},
		"trop_loin":       {depart, positionJSON{Latitude: 49, Longitude: -3.3}, vent},
		"depart_a_terre":  {positionJSON{Latitude: 47.6, Longitude: -3.5}, arrivee, vent},
		"arrivee_a_terre": {depart, positionJSON{Latitude: 47.6, Longitude: -3.5}, vent},
	} {
		if r, _ := a.demanderRoute(ctx, cas.d, cas.f, nil, cas.v); r.Statut != statut || r.Points != nil {
			t.Errorf("%s : %+v", statut, r)
		}
	}
}

func TestRouteVoileSansCotes(t *testing.T) {
	ctx := context.Background()
	depart, arrivee := positionJSON{Latitude: 47.6, Longitude: -3.40}, positionJSON{Latitude: 47.6, Longitude: -3.30}
	vent := &ventRouteJSON{Noeuds: 12}
	// Résultat partiel d'Overpass : jamais pris pour « pas de côte ».
	s, _ := fauxOverpass(t, `{"elements":[],"remark":"runtime error: Query timed out"}`)
	a := &app{maintenant: time.Now, cotes: nouvellesCotes(s.URL, &cacheCotesMemoire{})}
	if r, _ := a.demanderRoute(ctx, depart, arrivee, nil, vent); r.Statut != "sans_cotes" {
		t.Errorf("partiel : %+v", r)
	}
	// Aucune côte dans la zone : la carte doit montrer de l'eau.
	vide, _ := fauxOverpass(t, `{"elements":[]}`)
	a = &app{maintenant: time.Now, cotes: nouvellesCotes(vide.URL, &cacheCotesMemoire{})}
	if r, _ := a.demanderRoute(ctx, depart, arrivee, nil, vent); r.Statut != "sans_cotes" {
		t.Errorf("sans dalle : %+v", r)
	}
	for couleur, statut := range map[[3]uint8]string{{170, 211, 223}: "ok", {242, 239, 233}: "depart_a_terre"} {
		a.dalles = serveurDallesUni(t, couleur)
		if r, _ := a.demanderRoute(ctx, depart, arrivee, nil, vent); r.Statut != statut {
			t.Errorf("%v : %+v", couleur, r)
		}
	}
}

// serveurDallesUni : fond de carte d'une seule couleur.
func serveurDallesUni(t *testing.T, c [3]uint8) *fournisseurDalles {
	img := image.NewRGBA(image.Rect(0, 0, tailleDalle, tailleDalle))
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:], []uint8{c[0], c[1], c[2], 255})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_ = png.Encode(w, img)
	}))
	t.Cleanup(srv.Close)
	f := nouveauxDalles()
	f.fond = srv.URL
	return f
}

// TestRouteVoileRoute : réservée au navigateur d'une navigation en cours ;
// côtes gardées en base.
func TestRouteVoileRoute(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	autre := e.compte("autre@exemple.org", "Autre")
	id, _, _ := e.naviguer(nav, bateau, tel, time.Now().UTC().Add(-time.Minute), nil)
	chemin := "/navigations/" + id + "/route-voile?latitude=47.6&longitude=-3.4&versLatitude=47.6&versLongitude=-3.3"
	if code, r := e.appel("GET", chemin, nav, nil); code != 200 || r["statut"] != "sans_vent" {
		t.Errorf("sans code Météo-France : %d %v", code, r)
	}
	if code, _ := e.appel("GET", chemin, autre, nil); code == 200 {
		t.Error("autre compte : accès")
	}
	if code, _ := e.appel("GET", strings.Replace(chemin, "47.6", "200", 1), nav, nil); code != 400 {
		t.Errorf("position invalide : %d", code)
	}
}

func TestRouteVoileCacheBase(t *testing.T) {
	e := nouvelEssai(t)
	c := cacheCotesBase{e.a.b}
	ctx, le := context.Background(), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, v := range [][]byte{compacter(nil), compacter([]segmentCote{{1, 2, 3, 4}})} {
		if err := c.ecrire(ctx, "1_2", v, le); err != nil {
			t.Fatal(err)
		}
	}
	b, t2, ok, err := c.lire(ctx, "1_2")
	l, _ := decompacter(b)
	if err != nil || !ok || !t2.Equal(le) || len(l) != 1 {
		t.Errorf("cache en base : %v %v %v", ok, l, err)
	}
}
