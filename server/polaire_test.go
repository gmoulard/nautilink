package main

import (
	"math"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestForcePolaire(t *testing.T) {
	for v, f := range map[float64]int{4.9: 0, 5: 6, 6.9: 6, 7: 8, 9: 10, 11: 12, 13.9: 12, 14: 16, 18: 20, 22.4: 20, 22.5: 25, 27.4: 25, 27.5: 0} {
		if got := forcePolaire(v); got != f {
			t.Errorf("forcePolaire(%v) = %d, attendu %d", v, got, f)
		}
	}
	for _, c := range []struct{ route, vent, angle float64 }{{90, 0, 90}, {270, 0, 90}, {10, 350, 20}, {180, 0, 180}, {0, 0, 0}, {200, 10, 170}} {
		if got := angleAuVent(c.route, c.vent); math.Abs(got-c.angle) > 1e-9 {
			t.Errorf("angleAuVent(%v, %v) = %v, attendu %v", c.route, c.vent, got, c.angle)
		}
	}
}

// evtPolaire : position automatique au point (lat, lon), à l'heure h,
// vitesse (m/s) et route du GPS facultatives, vent de 12 nœuds du nord.
func evtPolaire(h time.Time, lat, lon float64, vitesse, route *float64, vent float64) evenementJSON {
	return evenementJSON{Type: "position_automatique", HeureAcquisition: h,
		Position: &positionJSON{Latitude: lat, Longitude: lon, HeureAcquisition: h, VitesseMetresSeconde: vitesse, RouteDegres: route},
		Vent:     &ventJSON{VitesseNoeuds: vent, DirectionDegres: 0}}
}

func f64(v float64) *float64 { return &v }

// TestCalculerPolaire : RG-NAV-51, RG-NAV-52 (TS-NAV-63) : cases de 10°,
// bâbord et tribord confondus, 90e centile, 3 points au moins ; vitesse et
// route sur le fond calculées entre deux positions sans GPS ; positions
// masquées, « GPS non disponible », choisies sur la carte, sans vent ou hors
// des forces écartées.
func TestCalculerPolaire(t *testing.T) {
	h := time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)
	var evts []evenementJSON
	// travers : route 90° tribord, 270° bâbord, vent du nord de 12 nœuds
	for i, c := range []struct{ v, r float64 }{{2.5, 90}, {3, 270}, {3.5, 95}} {
		evts = append(evts, evtPolaire(h.Add(time.Duration(i)*5*time.Minute), 47, -3, f64(c.v), f64(c.r), 12))
	}
	// deux points seulement au près : pas de case
	evts = append(evts, evtPolaire(h.Add(20*time.Minute), 47, -3, f64(2), f64(45), 12), evtPolaire(h.Add(25*time.Minute), 47, -3, f64(2), f64(315), 12))
	// écartées : masquée, GPS non disponible, choisie sur la carte, sans
	// vent, vent de 30 nœuds
	non := false
	m := evtPolaire(h.Add(30*time.Minute), 47, -3, f64(9), f64(90), 12)
	m.Masque = true
	g := evtPolaire(h.Add(31*time.Minute), 47, -3, f64(9), f64(90), 12)
	g.GpsDisponible = &non
	c := evtPolaire(h.Add(32*time.Minute), 47, -3, f64(9), f64(90), 12)
	c.Position.ChoisieSurCarte = true
	s := evtPolaire(h.Add(33*time.Minute), 47, -3, f64(9), f64(90), 12)
	s.Vent = nil
	evts = append(evts, m, g, c, s, evtPolaire(h.Add(34*time.Minute), 47, -3, f64(9), f64(90), 30))
	// navigation enregistrée avant : sans vitesse ni route du GPS, vent de 8
	// nœuds ; cap à l'est, 1 mille toutes les 10 minutes (6 nœuds)
	var avant []evenementJSON
	mille := 1852.0 / (6371000 * math.Cos(47*math.Pi/180)) * 180 / math.Pi
	for i := 0; i < 5; i++ {
		avant = append(avant, evtPolaire(h.Add(time.Duration(i)*10*time.Minute), 47, -3+float64(i)*mille, nil, nil, 8))
	}
	p := calculerPolaire("b", []navigationExport{{Evenements: evts}, {Evenements: avant}})
	if len(p.Courbes) != 2 || p.Courbes[0].ForceNoeuds != 8 || p.Courbes[1].ForceNoeuds != 12 {
		t.Fatalf("courbes : %+v", p.Courbes)
	}
	// 12 nœuds : une case, 90-100°, 90e centile de 4,9, 5,8 et 6,8 nœuds
	if pts := p.Courbes[1].Points; len(pts) != 1 || pts[0].AngleDegres != 95 || pts[0].Nombre != 3 || pts[0].VitesseNoeuds != 6.8 {
		t.Errorf("12 nœuds : %+v", pts)
	}
	// 8 nœuds : quatre vitesses sur le fond (la première position n'a pas
	// de précédente), de 6 nœuds, vent de travers
	if pts := p.Courbes[0].Points; len(pts) != 1 || pts[0].AngleDegres != 95 && pts[0].AngleDegres != 85 || pts[0].Nombre != 4 || math.Abs(pts[0].VitesseNoeuds-6) > 0.1 {
		t.Errorf("8 nœuds : %+v", pts)
	}
	if p.NombrePoints != 9 {
		t.Errorf("%d points, 9 attendus", p.NombrePoints)
	}
	// dessin : demi-cercle, allures nommées, une courbe par force, légende
	d := dessinerPolaire(p, libellesPolaireFr)
	var textes []string
	for _, x := range d.Textes {
		textes = append(textes, x.Texte)
	}
	tout := strings.Join(textes, "|")
	for _, attendu := range []string{"Vent réel", "40° Près serré", "45° Près", "55° Bon plein", "80° Petit largue", "90° Vent de travers", "130° Grand largue", "180° Vent arrière", "2 nds"} {
		if !strings.Contains(tout, attendu) {
			t.Errorf("dessin : %q absent de %s", attendu, tout)
		}
	}
	if len(d.Legende) != 2 || d.Legende[0].Texte != "8 nœuds" || d.Legende[1].Texte != "12 nœuds" || len(d.Points) != 2 {
		t.Errorf("légende ou cases isolées : %+v %+v", d.Legende, d.Points)
	}
	if v := calculerPolaire("b", nil); len(v.Courbes) != 0 || v.NombrePoints != 0 {
		t.Errorf("sans navigation : %+v", v)
	}
}

// TestPolaireAPI : avec PostgreSQL : RG-NAV-51, RG-NAV-52 (TS-NAV-63,
// TS-NAV-64) : vitesse et route du GPS gardées avec la position
// automatique (valeur que le GPS ne donne pas ignorée) ; polaire du bateau
// par l'API avec les droits du log de nav ; polaire dans le PDF du log de
// nav, avec la mention de ses limites.
func TestPolaireAPI(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Paul", "Petit Pingouin")
	t0 := time.Now().Add(-3 * time.Hour).Truncate(time.Minute)
	id, code, _ := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	for i, v := range []float64{2.5, 3, 3.5, -1} {
		pid := uuid(t)
		p := position(pid, t0.Add(time.Duration(i+1)*5*time.Minute), i+2, 47.5, -3.5)
		p["position"].(map[string]any)["vitesseMetresSeconde"] = v
		p["position"].(map[string]any)["routeDegres"] = 90.0
		if c, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+pid, nav, p); c != 201 {
			t.Fatalf("position : %d %v", c, r)
		}
	}
	if n := e.compter("SELECT count(*) FROM evenements WHERE navigation_id = $1 AND vitesse_ms IS NOT NULL AND route_degres = 90", id); n != 3 {
		t.Errorf("%d vitesses gardées, 3 attendues (-1 ignorée)", n)
	}
	_, j := e.appel("GET", "/navigations/"+id+"/evenements", nav, nil)
	trouve := false
	for _, x := range j["evenements"].([]any) {
		if p, _ := x.(map[string]any)["position"].(map[string]any); p != nil && p["vitesseMetresSeconde"] == 3.0 && p["routeDegres"] == 90.0 {
			trouve = true
		}
	}
	if !trouve {
		t.Errorf("journal : vitesse et route absentes : %v", j["evenements"])
	}
	// vent du nord de 12 nœuds relevé pour chaque position (RG-NAV-55)
	if _, err := e.a.b.pool.Exec(t.Context(), `UPDATE evenements SET vent = '{"vitesseNoeuds":12,"directionDegres":0,"source":"Météo-France","modele":"AROME"}', vent_cherche_le = now()
		WHERE navigation_id = $1 AND type = 'position_automatique'`, id); err != nil {
		t.Fatal(err)
	}
	code, p := e.appel("GET", "/bateaux/"+bateau+"/polaire", nav, nil)
	courbes, _ := p["courbes"].([]any)
	if code != 200 || len(courbes) != 1 {
		t.Fatalf("polaire : %d %v", code, p)
	}
	c := courbes[0].(map[string]any)
	pts := c["points"].([]any)
	if c["forceNoeuds"] != 12.0 || len(pts) != 1 || pts[0].(map[string]any)["angleDegres"] != 95.0 || pts[0].(map[string]any)["vitesseNoeuds"] != 6.8 {
		t.Errorf("polaire : %v", p)
	}
	// ami qui suit le navigateur : même polaire ; autre compte : introuvable
	ami := e.compte("ami@exemple.org", "Léa")
	e.confirmerEmail("ami@exemple.org")
	e.suivre(nav, ami, "ami@exemple.org", "navigateur", "")
	if code, p := e.appel("GET", "/bateaux/"+bateau+"/polaire", ami, nil); code != 200 || len(p["courbes"].([]any)) != 1 {
		t.Errorf("polaire de l'ami : %d %v", code, p)
	}
	autre, _, _ := e.marin("autre@exemple.org", "Autre", "Mistral")
	if code, _ := e.appel("GET", "/bateaux/"+bateau+"/polaire", autre, nil); code != http.StatusNotFound {
		t.Errorf("polaire d'un autre bateau : %d", code)
	}
	// Application web (TODO-6.58) : polaire sous le log de nav, SVG du
	// serveur, pour le navigateur et l'ami ; textes dans la langue de la page
	page := e.webConnecte("nav@exemple.org").envoyer("GET", "/nautilink/", nil).Body.String()
	for _, attendu := range []string{`/log/` + bateau + `/polaire.svg"`, "Polaire des vitesses", "moteur compris."} {
		if !strings.Contains(page, attendu) {
			t.Errorf("log de nav du Web : %q absent", attendu)
		}
	}
	for _, email := range []string{"nav@exemple.org", "ami@exemple.org"} {
		rec := e.webConnecte(email).envoyer("GET", "/nautilink/log/"+bateau+"/polaire.svg", nil)
		svg := rec.Body.String()
		if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/svg+xml") || !strings.HasPrefix(svg, "<svg") ||
			!strings.Contains(svg, "Vent réel") || !strings.Contains(svg, "Près serré") || !strings.Contains(svg, "12 nœuds") {
			t.Errorf("polaire SVG pour %s : %d %s", email, rec.Code, svg)
		}
	}
	if rec := e.webConnecte("autre@exemple.org").envoyer("GET", "/nautilink/log/"+bateau+"/polaire.svg", nil); rec.Code == 200 {
		t.Errorf("polaire SVG d'un autre bateau : %d", rec.Code)
	}
	// PDF du log de nav : polaire et mention de ses limites
	_, doc := e.appelBrut("GET", "/bateaux/"+bateau+"/log.pdf", nav, nil)
	texte := textePDF(t, doc)
	for _, attendu := range []string{"Polaire des vitesses", "Vent r\xe9el", "Pr\xe8s serr\xe9", "12 n\x9cuds", "moteur compris."} {
		if !strings.Contains(texte, attendu) {
			t.Errorf("PDF du log de nav : %q absent", attendu)
		}
	}
}

// TestSVGPolaire : dessin SVG sans bibliothèque, textes échappés et
// traduits (TODO-6.58).
func TestSVGPolaire(t *testing.T) {
	p := polaireJSON{Courbes: []courbePolaire{{ForceNoeuds: 12, Points: []pointPolaire{{AngleDegres: 45, VitesseNoeuds: 5, Nombre: 3}, {AngleDegres: 55, VitesseNoeuds: 6, Nombre: 3}}}}}
	svg := string(svgPolaire(p, libellesPolaireDans("en")))
	for _, attendu := range []string{`<svg xmlns="http://www.w3.org/2000/svg"`, "True wind", "Hard on the wind", "Running", "12 knots", "6 kn", "<polyline", "</svg>"} {
		if !strings.Contains(svg, attendu) {
			t.Errorf("SVG : %q absent", attendu)
		}
	}
	for l, attendu := range map[string]string{"fr": "Près serré", "es": "Ceñida cerrada", "it": "Bolina stretta", "de": "Hoch am Wind"} {
		if !strings.Contains(string(svgPolaire(p, libellesPolaireDans(l))), attendu) {
			t.Errorf("SVG en %s : %q absent", l, attendu)
		}
	}
}
