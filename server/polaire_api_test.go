package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

// positionGPS : position automatique avec la vitesse et la route du GPS
// (RG-NAV-51).
func positionGPS(id string, h time.Time, ordre int, lat, lon, vitesse, route float64) map[string]any {
	p := position(id, h, ordre, lat, lon)
	pos := p["position"].(map[string]any)
	pos["vitesseNoeuds"], pos["routeDegres"] = vitesse, route
	return p
}

// TestPolaireAPI : RG-NAV-05, RG-NAV-51 à RG-NAV-54, RG-BAT-01, RG-PRM-12,
// D-372 : fréquence en secondes, voiles de la fiche, « Moteur »,
// « Voilure » et « Vent » au journal, polaire de la navigation et du
// bateau, droits des amis, export « Polaire ».
func TestPolaireAPI(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")

	// Paramètres : fréquence par défaut 5 minutes, réglable (RG-PRM-12).
	if code, p := e.appel("GET", "/parametres", nav, nil); code != 200 || p["frequenceSecondes"] != 300.0 {
		t.Fatalf("paramètres : %d %v", code, p)
	}
	if code, p := e.appel("PATCH", "/parametres", nav, map[string]any{"frequenceSecondes": 30}); code != 200 || p["frequenceSecondes"] != 30.0 {
		t.Fatalf("fréquence 30 s : %d %v", code, p)
	}
	if code, _ := e.appel("PATCH", "/parametres", nav, map[string]any{"frequenceSecondes": 45}); code != 422 {
		t.Fatalf("fréquence 45 s acceptée : %d", code)
	}

	// Voiles de la fiche bateau (RG-BAT-01).
	if code, b := e.appel("PATCH", "/bateaux/"+bateau, nav, map[string]any{"voiles": []string{" Grand-voile ", "Génois", "génois", "", "Spi"}}); code != 200 ||
		len(b["voiles"].([]any)) != 3 {
		t.Fatalf("voiles : %d %v", code, b)
	}
	if code, _ := e.appel("PATCH", "/bateaux/"+bateau, nav, map[string]any{"voiles": []string{"Grand-voile, Génois"}}); code != 422 {
		t.Fatalf("voile avec une virgule acceptée : %d", code)
	}

	// Démarrage à 30 secondes ; frequenceMinutes rendue pour les anciennes applications.
	t0 := time.Now().Add(-3 * time.Hour).Truncate(time.Hour)
	id := uuid(t)
	d := demarrage(bateau, tel, t0, 47.70, -3.36)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["frequenceSecondes"] = 30
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 || r["frequenceSecondes"] != 30.0 || r["frequenceMinutes"] != 1.0 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	if code, r := e.appel("PATCH", "/navigations/"+id+"/parametres", nav, map[string]any{"frequenceSecondes": 120}); code != 200 || r["frequenceSecondes"] != 120.0 {
		t.Fatalf("fréquence pendant la navigation : %d %v", code, r)
	}

	// Une heure de navigation : vent de Météo-France 12 nœuds du nord
	// (relevé simulé), route 090 (vent à 90°, reçu à bâbord), 6 nœuds ;
	// voilure posée ; puis moteur en marche (points écartés) ; puis vent
	// saisi 20 nœuds du sud.
	envoyer := func(p map[string]any) {
		t.Helper()
		if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
			t.Fatalf("position : %d %v", code, r)
		}
	}
	// Les changements du PATCH portent l'heure du serveur : on règle l'horloge.
	e.a.maintenant = func() time.Time { return t0.Add(time.Minute) }
	if code, r := e.appel("PATCH", "/navigations/"+id+"/parametres", nav, map[string]any{"voilure": []string{"Grand-voile", "Génois"}}); code != 200 {
		t.Fatalf("voilure : %d %v", code, r)
	}
	ordre := 2
	for i := 0; i < 6; i++ {
		envoyer(positionGPS(uuid(t), t0.Add(time.Duration(5+i)*time.Minute), ordre, 47.70, -3.36+float64(i)*0.001, 6, 90))
		ordre++
	}
	if _, err := e.a.b.pool.Exec(t.Context(), `INSERT INTO vents_navigation (navigation_id, heure, vitesse_noeuds, direction_degres)
		VALUES ($1, $2, 12, 0), ($1, $3, 12, 0)`, id, t0, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	e.a.maintenant = func() time.Time { return t0.Add(20 * time.Minute) }
	if code, r := e.appel("PATCH", "/navigations/"+id+"/parametres", nav, map[string]any{"moteur": true}); code != 200 {
		t.Fatalf("moteur : %d %v", code, r)
	}
	for i := 0; i < 3; i++ {
		envoyer(positionGPS(uuid(t), t0.Add(time.Duration(21+i)*time.Minute), ordre, 47.70, -3.35, 5, 90))
		ordre++
	}
	e.a.maintenant = func() time.Time { return t0.Add(30 * time.Minute) }
	if code, r := e.appel("PATCH", "/navigations/"+id+"/parametres", nav, map[string]any{"moteur": false, "vent": map[string]any{"vitesseNoeuds": 20, "directionDegres": 180}}); code != 200 {
		t.Fatalf("moteur arrêté, vent saisi : %d %v", code, r)
	}
	for i := 0; i < 3; i++ {
		envoyer(positionGPS(uuid(t), t0.Add(time.Duration(31+i)*time.Minute), ordre, 47.70, -3.34, 7, 90))
		ordre++
	}
	// Le journal porte les changements, avec l'état.
	_, journal := e.appel("GET", "/navigations/"+id+"/evenements", nav, nil)
	var textes []string
	for _, x := range journal["evenements"].([]any) {
		ev := x.(map[string]any)
		if ev["type"] == "parametres" && ev["etat"] != nil {
			textes = append(textes, ev["texte"].(string))
		}
	}
	if strings.Join(textes, " | ") != "Voilure : aucune voile → Grand-voile, Génois | Moteur : arrêt → marche | Moteur : marche → arrêt | Vent : Météo-France → 20 nœuds du 180°" {
		t.Errorf("journal : %q", textes)
	}

	// Pas de polaire pendant la navigation.
	if code, p := e.appel("GET", "/navigations/"+id+"/polaire", nav, nil); code != 200 || p["points"] != 0.0 {
		t.Fatalf("polaire en cours : %d %v", code, p)
	}
	fin := map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(t0.Add(40 * time.Minute)), "numeroOrdre": ordre,
		"position": map[string]any{"latitude": 47.70, "longitude": -3.34, "heureAcquisition": heure(t0.Add(40 * time.Minute))}}
	e.a.maintenant = time.Now
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}

	// Polaire de la navigation : 6 points à 12 nœuds (bâbord, 90°), 3 à
	// 20 nœuds (vent saisi du sud, route 090 : reçu à tribord, 90°) ;
	// rien au moteur.
	code, p := e.appel("GET", "/navigations/"+id+"/polaire", nav, nil)
	if code != 200 || p["points"] != 9.0 || len(p["courbes"].([]any)) != 2 {
		t.Fatalf("polaire : %d %v", code, p)
	}
	c12 := p["courbes"].([]any)[0].(map[string]any)
	if c12["forceNoeuds"] != 12.0 || c12["babord"].([]any)[9] != 6.0 || c12["tribord"].([]any)[9] != nil {
		t.Errorf("courbe 12 nœuds : %v", c12)
	}
	c20 := p["courbes"].([]any)[1].(map[string]any)
	if c20["forceNoeuds"] != 20.0 || c20["tribord"].([]any)[9] != 7.0 {
		t.Errorf("courbe 20 nœuds : %v", c20)
	}
	if v := p["voilures"].([]any); len(v) != 1 || v[0] != "Grand-voile, Génois" {
		t.Errorf("voilures : %v", v)
	}
	// En % du vent : 6 / 12 = 50 %.
	if _, p := e.appel("GET", "/navigations/"+id+"/polaire?unite=pourcentage", nav, nil); math.Abs(p["courbes"].([]any)[0].(map[string]any)["babord"].([]any)[9].(float64)-50) > 1e-9 {
		t.Errorf("polaire en %% : %v", p)
	}
	// Autre voilure : vide.
	if _, p := e.appel("GET", "/navigations/"+id+"/polaire?voilure=Spi", nav, nil); p["points"] != 0.0 {
		t.Errorf("voilure Spi : %v", p)
	}

	// Polaire du bateau et export « Polaire » (RG-NAV-54).
	if code, p := e.appel("GET", "/bateaux/"+bateau+"/polaire", nav, nil); code != 200 || p["points"] != 9.0 {
		t.Fatalf("polaire du bateau : %d %v", code, p)
	}
	for _, chemin := range []string{"/bateaux/" + bateau + "/polaire.pol", "/navigations/" + id + "/polaire.pol"} {
		code, corps := e.appelBrut("GET", chemin, nav, nil)
		if code != 200 || !strings.HasPrefix(string(corps), "TWA\\TWS\t6\t8\t10\t12\t16\t20\t25") || !strings.Contains(string(corps), "95\t0.0\t0.0\t0.0\t6.0\t0.0\t7.0\t0.0") {
			t.Errorf("%s : %d %q", chemin, code, corps)
		}
	}
	// Un inconnu n'y a pas accès.
	autre, _, _ := e.marin("autre@exemple.org", "Autre", "Brise")
	if code, _ := e.appel("GET", "/navigations/"+id+"/polaire", autre, nil); code != 404 {
		t.Errorf("polaire vue d'un inconnu : %d", code)
	}

	// Navigation suivante du bateau : elle reprend la voilure (RG-NAV-53).
	id2 := uuid(t)
	d2 := demarrage(bateau, tel, time.Now().Add(-time.Minute), 47.70, -3.36)
	d2["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id2, nav, d2); code != 201 {
		t.Fatalf("deuxième démarrage : %d %v", code, r)
	}
	_, journal = e.appel("GET", "/navigations/"+id2+"/evenements", nav, nil)
	trouve := false
	for _, x := range journal["evenements"].([]any) {
		if ev := x.(map[string]any); ev["etat"] != nil && ev["texte"] == "Voilure : Grand-voile, Génois" {
			trouve = true
		}
	}
	if !trouve {
		t.Errorf("voilure non reprise : %v", journal["evenements"])
	}
}

// TestPointsVitesseCalculee : sans vitesse du GPS, vitesse fond calculée
// entre deux positions (RG-NAV-51).
func TestPointsVitesseCalculee(t *testing.T) {
	h := time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)
	// 1 mille vers le nord en 10 minutes : 6 nœuds, route 000 ; vent d'est.
	p1 := positionJSON{Latitude: 47, Longitude: -3, HeureAcquisition: h}
	p2 := positionJSON{Latitude: 47 + 1.0/60, Longitude: -3, HeureAcquisition: h.Add(10 * time.Minute)}
	evts := []evenementJSON{
		{Type: "position_automatique", HeureAcquisition: p1.HeureAcquisition, Position: &p1},
		{Type: "position_automatique", HeureAcquisition: p2.HeureAcquisition, Position: &p2},
	}
	pts := pointsDeNavigation(evts, map[int64]ventHeure{h.Unix(): {10, 90}}, nil)
	if len(pts) != 1 || math.Abs(pts[0].Vitesse-6) > 0.05 || math.Abs(pts[0].Angle-90) > 0.5 || !pts[0].Tribord {
		t.Fatalf("points : %+v", pts)
	}
	// Position choisie sur la carte ou sans GPS : écartée.
	p2.ChoisieSurCarte = true
	if pts := pointsDeNavigation(evts, map[int64]ventHeure{h.Unix(): {10, 90}}, nil); len(pts) != 0 {
		t.Errorf("position choisie sur la carte retenue : %+v", pts)
	}
}

// TestVentsPolaire : RG-NAV-51 : vent de Météo-France relevé pour chaque
// heure de la navigation, au point du bateau, une seule fois ; Météo-France
// en panne : nouvel essai, puis l'heure est notée indisponible.
func TestVentsPolaire(t *testing.T) {
	e := nouvelEssai(t)
	f := &fauxMeteoFrance{}
	e.a.meteo = meteoEssai(t, f)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	t0 := time.Now().UTC().Truncate(time.Hour).Add(-2 * time.Hour)
	f.runPublie = t0.Truncate(3 * time.Hour).Add(-3 * time.Hour).Format("2006-01-02T15.04.05Z")
	horloge(e, t0.Add(time.Minute))
	id, code, _ := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	for i, m := range []int{55, 65, 125} {
		p := position(uuid(t), t0.Add(time.Duration(m)*time.Minute), 2+i, 47.62, -3.5)
		if c, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); c != 201 {
			t.Fatalf("position : %d %v", c, r)
		}
	}
	horloge(e, t0.Add(2*time.Hour+10*time.Minute))
	if err := e.a.ventsPolaire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM vents_navigation WHERE navigation_id = $1 AND NOT indisponible AND vitesse_noeuds IS NOT NULL", id); n != 3 {
		t.Fatalf("%d heures relevées, 3 attendues (t0, t0+1 h, t0+2 h) ; appels : %v", n, f.appels)
	}
	avant := len(f.appels)
	if err := e.a.ventsPolaire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(f.appels) != avant {
		t.Errorf("vent relevé deux fois : %d appels de plus", len(f.appels)-avant)
	}
	// Heure suivante, Météo-France en panne : rien, puis indisponible après 6 heures.
	f.refuser = true
	p := position(uuid(t), t0.Add(3*time.Hour), 9, 47.62, -3.5)
	e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p)
	horloge(e, t0.Add(3*time.Hour+time.Minute))
	e.a.ventsPolaire(t.Context())
	if n := e.compter("SELECT count(*) FROM vents_navigation WHERE navigation_id = $1", id); n != 3 {
		t.Errorf("heure en panne écrite trop tôt : %d", n)
	}
	horloge(e, t0.Add(9*time.Hour+time.Minute))
	e.a.ventsPolaire(t.Context())
	if n := e.compter("SELECT count(*) FROM vents_navigation WHERE navigation_id = $1 AND indisponible", id); n != 1 {
		t.Errorf("heure en panne non notée indisponible : %d", n)
	}
}
