package main

import (
	"math"
	"regexp"
	"strings"
	"testing"
	"time"
)

// pointsDates : une position toutes les 30 secondes depuis t0, vent de
// 12 nœuds du nord, angles de 40 à 170°, des deux côtés.
func pointsDates(t0 time.Time, n int) []pointPolaire {
	var pts []pointPolaire
	for i := 0; i < n; i++ {
		a := 40 + float64((i*7)%130)
		pts = append(pts, pointPolaire{Angle: a, Tribord: i%2 == 0, Vent: 12, Vitesse: 3 + a/40, Heure: t0.Add(time.Duration(i) * 30 * time.Second), Direction: 0})
	}
	return pts
}

// TestSvgPolaireDirecte : RG-NAV-63 : polaire jusqu'au moment donné,
// traînée des 10 dernières minutes, point du moment, heure, échelle
// fixe sur toute la navigation.
func TestSvgPolaireDirecte(t *testing.T) {
	t0 := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	pts := pointsDates(t0, 120) // une heure
	tx := textesPolaireDe("fr")
	o := optionsPolaire{}

	a := t0.Add(30 * time.Minute)
	svg := svgPolaireDirecte(pts, a, o, tx, time.UTC, nil)
	// TODO-6.94 : échelle et centre pour les points du navigateur Internet.
	if !regexp.MustCompile(`<svg class="polaire" data-echelle="[0-9.]+" data-cx="380" data-cy="300" data-rayon="230"`).MatchString(svg) {
		t.Error("échelle du dessin absente")
	}
	// Sans point : cercle vide, centre et rayon quand même, échelle 0 (la
	// page prend celle de ses propres points).
	if vide := svgPolaireDirecte(nil, a, o, tx, time.UTC, nil); !strings.Contains(vide, `<svg class="polaire" data-echelle="0" data-cx="380" data-cy="300" data-rayon="230"`) {
		t.Errorf("cercle vide sans centre ni rayon : %.300s", vide)
	}
	trainee := regexp.MustCompile(`<g class="trainee">(.*?)</g>`).FindStringSubmatch(svg)
	if trainee == nil {
		t.Fatal("pas de traînée")
	}
	// Points de 20:30 (exclu, 10 minutes pile) à 30:00 : 20 points, dont
	// le dernier est le point du moment.
	if n := strings.Count(trainee[1], "<circle"); n != 19 {
		t.Errorf("traînée : %d points, 19 attendus", n)
	}
	if !strings.Contains(svg, `class="moment"`) || !strings.Contains(svg, ">10:30</text>") {
		t.Errorf("point du moment ou heure absents")
	}
	if !strings.Contains(svgPolaireDirecte(pts, a, o, tx, time.FixedZone("", 60*60), nil), ">11:30</text>") {
		t.Errorf("heure pas dans le fuseau de la navigation")
	}

	// Même échelle au début et à la fin : celle de toute la navigation.
	cercles := func(s string) string {
		return strings.Join(regexp.MustCompile(`r="[0-9.]+"/><text[^>]*>[^<]* nds<`).FindAllString(s, -1), "|")
	}
	debut := svgPolaireDirecte(pts, t0.Add(5*time.Minute), o, tx, time.UTC, nil)
	fin := svgPolaireDirecte(pts, t0.Add(time.Hour), o, tx, time.UTC, nil)
	if cercles(debut) == "" || cercles(debut) != cercles(fin) {
		t.Errorf("échelle changée :\n%s\n%s", cercles(debut), cercles(fin))
	}

	// Un point de la traînée plus rapide que l'échelle l'agrandit.
	vite := append(append([]pointPolaire{}, pts...), pointPolaire{Angle: 90, Tribord: true, Vent: 12, Vitesse: 40, Heure: t0.Add(61 * time.Minute)})
	if !strings.Contains(svgPolaireDirecte(vite, t0.Add(62*time.Minute), o, tx, time.UTC, nil), ">40 nds<") {
		t.Errorf("le point de 40 nœuds n'agrandit pas l'échelle")
	}

	// Sans point : cercle vide et heure, sans traînée.
	vide := svgPolaireDirecte(nil, a, o, tx, time.UTC, nil)
	if strings.Contains(vide, "trainee") || !strings.Contains(vide, ">10:30</text>") || !strings.Contains(vide, tx.Vide) {
		t.Errorf("polaire vide : %s", vide)
	}

	// En % du vent : valeurs en pour cent.
	if !strings.Contains(svgPolaireDirecte(pts, a, optionsPolaire{Pourcentage: true}, tx, time.UTC, nil), " %</text>") {
		t.Errorf("pas de graduation en %%")
	}
}

// TestPolaireDirecteAPI : RG-NAV-63 : points pendant la navigation, avec
// leur heure et leur vent, droits du log de nav ; page et image de
// l'Application web ; liens depuis la page de la navigation.
func TestPolaireDirecteAPI(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	autre, _, _ := e.marin("autre@exemple.org", "Autre", "Mistral")
	t0 := time.Now().Add(-time.Hour).Truncate(time.Minute)
	id := uuid(t)
	d := demarrage(bateau, tel, t0, 47.70, -3.36)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	for i := 0; i < 8; i++ {
		p := positionGPS(uuid(t), t0.Add(time.Duration(1+i)*time.Minute), 2+i, 47.70, -3.36+float64(i)*0.001, 6, 90)
		if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
			t.Fatalf("position : %d %v", code, r)
		}
	}
	e.ventDesPositions(t, id, 12, 0)

	code, r := e.appel("GET", "/navigations/"+id+"/polaire/points", nav, nil)
	if code != 200 || r["enCours"] != true {
		t.Fatalf("points : %d %v", code, r)
	}
	pts := r["points"].([]any)
	if len(pts) != 8 {
		t.Fatalf("%d points, 8 attendus : %v", len(pts), r)
	}
	p0 := pts[0].(map[string]any)
	if p0["angleDegres"] != 90.0 || p0["tribord"] != false || p0["ventNoeuds"] != 12.0 || p0["directionVentDegres"] != 0.0 || p0["vitesseNoeuds"] != 6.0 {
		t.Errorf("point : %v", p0)
	}
	if h, err := time.Parse(time.RFC3339, p0["heure"].(string)); err != nil || !h.Equal(t0.Add(time.Minute)) {
		t.Errorf("heure du point : %v (%v)", p0["heure"], err)
	}
	if code, _ := e.appel("GET", "/navigations/"+id+"/polaire/points", autre, nil); code != 404 {
		t.Errorf("points vus par un inconnu : %d", code)
	}

	web := e.webConnecte("nav@exemple.org")
	page := "/nautilink/navigations/" + id
	corps := web.envoyer("GET", page, nil).Body.String()
	// « Polaire en direct » dans « Instruments » (RG-NAV-73).
	if !strings.Contains(corps, `id="ouvrir-instruments"`) || !strings.Contains(corps, "/polaire-direct?instrument=1") {
		t.Errorf("pas de « Polaire en direct » dans « Instruments » sur la navigation en cours")
	}
	// Polaire en direct sur la page même (RG-NAV-63).
	for _, m := range []string{`id="polaire-en-direct"`, `data-polaire-direct`, `data-encours="true"`, `<svg class="polaire"`, `/polaire-direct.svg"`, "polaire-direct.js"} {
		if !strings.Contains(corps, m) {
			t.Errorf("navigation en cours : page sans %q", m)
		}
	}
	rec := web.envoyer("GET", page+"/polaire-direct", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Polaire en direct") || !strings.Contains(rec.Body.String(), `<svg class="polaire"`) ||
		!strings.Contains(rec.Body.String(), `data-encours="true"`) || !strings.Contains(rec.Body.String(), "polaire-direct.js") {
		t.Fatalf("page : %d %s", rec.Code, rec.Body.String())
	}
	rec = web.envoyer("GET", page+"/polaire-direct.svg?unite=pourcentage&a="+t0.Add(3*time.Minute).UTC().Format(time.RFC3339), nil)
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/svg+xml") || !strings.Contains(rec.Body.String(), " %</text>") {
		t.Fatalf("image : %d %s %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	if n := strings.Count(regexp.MustCompile(`<g class="trainee">(.*?)</g>`).FindString(rec.Body.String()), "<circle"); n != 2 {
		t.Errorf("traînée à +3 min : %d points, 2 attendus", n)
	}
	if rec := e.webConnecte("autre@exemple.org").envoyer("GET", page+"/polaire-direct", nil); rec.Code == 200 {
		t.Errorf("page vue par un inconnu : %d", rec.Code)
	}

	// Navigation terminée : « Polaire de la navigation » et « Rejouer la
	// polaire » sur la page même, plus de polaire en direct (RG-NAV-63).
	if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(time.Now())}); code != 200 {
		t.Fatalf("fin : %d", code)
	}
	corps = web.envoyer("GET", page, nil).Body.String()
	for _, m := range []string{`id="polaire"`, `data-polaire-direct`, `data-encours="false"`, `id="rejouer-la-polaire" data-rejouer>`, "polaire-direct.js"} {
		if !strings.Contains(corps, m) {
			t.Errorf("navigation terminée : page sans %q", m)
		}
	}
	if strings.Contains(corps, `id="polaire-en-direct"`) || strings.Contains(corps, `href="`+page+`/polaire-direct"`) {
		t.Error("navigation terminée : polaire en direct ou lien vers la page « Polaire en direct »")
	}
}

// Allures du bateau (RG-NAV-71) : vitesse optimale, meilleurs angles de
// remontée et de descente, dessinés même sans point.
func TestAlluresPolaireDirecte(t *testing.T) {
	t0 := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	var pts []pointPolaire
	for a := 5.0; a < 180; a += 10 {
		v := 6 * math.Sin(a*math.Pi/180) // lent près du vent et au vent arrière
		if a < 30 {
			v = 0.5
		}
		pts = append(pts, pointPolaire{Heure: t0, Angle: a, Tribord: true, Vent: 12, Vitesse: v})
	}
	al := calculerAllures(pts, 11)
	if al == nil || al.Force != 12 {
		t.Fatalf("allures : %+v", al)
	}
	if al.Remontee != 45 || al.Descente != 135 {
		t.Fatalf("remontée %v, descente %v", al.Remontee, al.Descente)
	}
	svg := svgPolaireDirecte(nil, t0, optionsPolaire{}, textesPolaireDe("fr"), time.UTC, al)
	if !strings.Contains(svg, `class="allures"`) || strings.Count(svg, "<line x1=") != 4 {
		t.Fatalf("allures non dessinées : %s", svg)
	}
	if !strings.Contains(svg, "Près 30–45°") || !strings.Contains(svg, "Bout au vent 0°") || !strings.Contains(svg, "Grand largue 140–160°") {
		t.Fatalf("noms des allures (D-453) absents : %s", svg)
	}
	// Destination (D-453) : vent du nord, destination au sud : vent arrière.
	al.versDestination(0, 180)
	if al.DescenteTribord != 135 || al.DescenteBabord != 135 {
		t.Fatalf("destination au sud : %+v", al)
	}
	// Destination à l'est : bâbord amures seulement, au travers.
	al.versDestination(0, 90)
	if al.DescenteTribord != 0 || al.DescenteBabord != 85 || al.descente(true) != 0 || al.json().DescenteBabordDegres != 85 {
		t.Fatalf("destination à l'est : %+v", al)
	}
	if calculerAllures(nil, 10) != nil {
		t.Fatal("sans polaire du bateau : pas d'allures")
	}
}
