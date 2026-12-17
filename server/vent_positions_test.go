package main

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

// ventEssai : faux Météo-France dont le vent tourne de l'est (10 h) au
// nord (11 h) : U = -3 m/s puis 0, V = 0 puis -3 m/s ; rafales de 5 puis 9
// m/s ; sansRafales : couverture des rafales absente.
func ventEssai(f *fauxMeteoFrance, h0 time.Time, sansRafales bool) {
	f.valeur = func(c string, h time.Time) (float64, bool) {
		var k float64
		switch {
		case h.Equal(h0):
		case h.Equal(h0.Add(time.Hour)):
			k = 1
		default:
			return 0, false
		}
		switch c {
		case couvertureU:
			return -3 + 3*k, true
		case couvertureV:
			return -3 * k, true
		case couvertureRafales:
			return 5 + 4*k, !sansRafales
		}
		return 0, false
	}
}

// TestReleverVent : RG-NAV-55 : vent calculé entre les deux prévisions
// horaires qui entourent l'heure de la position (composantes et rafales au
// prorata) ; une seule demande pour la même valeur (cache, D-374).
func TestReleverVent(t *testing.T) {
	h0 := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	f := &fauxMeteoFrance{runPublie: "2026-11-26T06.00.00Z"}
	ventEssai(f, h0, false)
	m := meteoEssai(t, f)
	ctx := context.Background()
	v, err := m.releverVent(ctx, 47.55, -3.55, h0.Add(15*time.Minute), h0.Add(20*time.Minute))
	if err != nil {
		t.Fatalf("vent : %v %v", err, f.appels)
	}
	// u = -2,25, v = -0,75 m/s : 2,37 m/s (4,6 nœuds), d'où vient : 72°
	if math.Abs(v.VitesseNoeuds-4.6) > 0.05 || v.DirectionDegres != 72 || v.RafalesNoeuds == nil || math.Abs(*v.RafalesNoeuds-11.7) > 0.05 {
		t.Errorf("vent à 10 h 15 : %+v rafales %v", v, v.RafalesNoeuds)
	}
	if !v.HeurePrevision.Equal(h0.Add(15*time.Minute)) || v.Source != "Météo-France" || v.Modele != "AROME" {
		t.Errorf("heure, source ou modèle : %+v", v)
	}
	// position suivante, même morceau, même heure : aucun appel
	n := len(f.appels)
	if v, err := m.releverVent(ctx, 47.56, -3.54, h0.Add(20*time.Minute), h0.Add(25*time.Minute)); err != nil || len(f.appels) != n {
		t.Errorf("position suivante : %v, %d appels : %v", err, len(f.appels)-n, f.appels[n:])
	} else if v.DirectionDegres >= 72 || v.VitesseNoeuds <= 0 { // le vent tourne vers le nord
		t.Errorf("position suivante : %+v", v)
	}
	// à l'heure ronde : la prévision de cette heure seule
	if v, err := m.releverVent(ctx, 47.55, -3.55, h0, h0); err != nil || v.DirectionDegres != 90 || math.Abs(v.VitesseNoeuds-5.8) > 0.05 {
		t.Errorf("à 10 h : %+v %v", v, err)
	}
	// rafales absentes du modèle : vent sans rafales
	f2 := &fauxMeteoFrance{runPublie: "2026-11-26T06.00.00Z"}
	ventEssai(f2, h0, true)
	if v, err := meteoEssai(t, f2).releverVent(ctx, 47.55, -3.55, h0.Add(30*time.Minute), h0.Add(31*time.Minute)); err != nil || v.RafalesNoeuds != nil || v.VitesseNoeuds == 0 {
		t.Errorf("sans rafales : %+v %v", v, err)
	}
	// heure que Météo-France ne donne plus : introuvable
	if _, err := m.releverVent(ctx, 47.55, -3.55, h0.Add(-5*time.Hour), h0); err != errMeteoIntrouvable {
		t.Errorf("heure absente : %v", err)
	}
}

// TestVentsDesPositionsBase : RG-NAV-55, RG-NAV-56 (TS-NAV-60 à TS-NAV-62) :
// vent de chaque position automatique gardé avec elle, rendu par l'API
// (journal, dernier vent de la navigation, « depuis ») ; position arrivée
// plus tard ; Météo-France sans réponse : position gardée sans vent, nouvel
// essai pendant 1 heure ; positions des navigations enregistrées avant ;
// exports CSV, YAML et PDF ; aucun SMS ni e-mail de plus.
func TestVentsDesPositionsBase(t *testing.T) {
	e := nouvelEssai(t)
	ctx := t.Context()
	f := &fauxMeteoFrance{}
	e.a.meteo = meteoEssai(t, f)
	e.a.meteo.cache = cacheMeteoBase{e.a.b}
	maintenant := time.Now().UTC().Truncate(time.Minute)
	h0 := maintenant.Add(-time.Hour).Truncate(time.Hour)
	f.runPublie = h0.Add(-3 * time.Hour).Truncate(3 * time.Hour).Format("2006-01-02T15.04.05Z")
	ventEssai(f, h0, false)
	horloge(e, maintenant)

	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	id, code, _ := e.naviguer(nav, bateau, tel, h0.Add(10*time.Minute), nil)
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	envoyer := func(h time.Time, lat, lon float64) string {
		pid := uuid(t)
		if c, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+pid, nav, position(pid, h, 2, lat, lon)); c != 201 {
			t.Fatalf("position : %d %v", c, r)
		}
		return pid
	}
	p1 := envoyer(h0.Add(15*time.Minute), 47.55, -3.55)
	_, j := e.appel("GET", "/navigations/"+id+"/evenements", nav, nil)
	curseur, _ := j["curseur"].(string)
	courriers := e.courrier.nombre()

	if err := e.a.ventsDesPositions(ctx); err != nil {
		t.Fatal(err)
	}
	var brut []byte
	if err := e.a.b.pool.QueryRow(ctx, "SELECT vent FROM evenements WHERE id = $1", p1).Scan(&brut); err != nil || brut == nil {
		t.Fatalf("vent non gardé : %v %v", err, f.appels)
	}
	var v ventJSON
	json.Unmarshal(brut, &v)
	if v.DirectionDegres != 72 || math.Abs(v.VitesseNoeuds-4.6) > 0.05 || v.RafalesNoeuds == nil {
		t.Errorf("vent gardé : %s", brut)
	}
	// API : journal (aussi avec « depuis »), dernier vent de la navigation
	_, j = e.appel("GET", "/navigations/"+id+"/evenements?depuis="+curseur, nav, nil)
	trouve := false
	for _, x := range j["evenements"].([]any) {
		if ev := x.(map[string]any); ev["id"] == p1 {
			vent, _ := ev["vent"].(map[string]any)
			trouve = vent != nil && vent["directionDegres"] == 72.0 && vent["source"] == "Météo-France"
		}
	}
	if !trouve {
		t.Errorf("journal depuis %v : vent absent : %v", curseur, j["evenements"])
	}
	_, r := e.appel("GET", "/navigations/"+id, nav, nil)
	if dv, _ := r["dernierVent"].(map[string]any); dv == nil || dv["directionDegres"] != 72.0 {
		t.Errorf("dernierVent : %v", r["dernierVent"])
	}
	if e.courrier.nombre() != courriers {
		t.Error("e-mail envoyé avec le vent des positions")
	}
	// Page de la navigation en cours (RG-NAV-56, TODO-6.59) : dernier vent reçu,
	// aussi dans la partie relue toutes les 30 secondes.
	webNav := e.webConnecte("nav@exemple.org")
	for _, adresse := range []string{"/nautilink/navigations/" + id, "/nautilink/navigations/" + id + "/direct"} {
		rec := webNav.envoyer("GET", adresse, nil)
		if p := rec.Body.String(); rec.Code != 200 || !strings.Contains(p, `id="vent-en-cours"`) || !strings.Contains(p, "72°") ||
			!strings.Contains(p, "Météo-France") {
			t.Errorf("%s : vent absent : %d %s", adresse, rec.Code, p)
		}
	}

	// position arrivée plus tard (acquise sans réseau) : vent relevé à son
	// arrivée ; Météo-France sans réponse : gardée sans vent, nouvel essai
	f.mu.Lock()
	f.refuser = true
	f.mu.Unlock()
	p2 := envoyer(h0.Add(45*time.Minute), 47.65, -3.45)
	if err := e.a.ventsDesPositions(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM evenements WHERE id = $1 AND vent IS NULL AND vent_cherche_le IS NULL", p2); n != 1 {
		t.Error("Météo-France sans réponse : position marquée sans nouvel essai")
	}
	f.mu.Lock()
	f.refuser = false
	f.mu.Unlock()
	if err := e.a.ventsDesPositions(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM evenements WHERE id = $1 AND vent IS NOT NULL", p2); n != 1 {
		t.Errorf("position arrivée plus tard sans vent : %v", f.appels)
	}
	_, r = e.appel("GET", "/navigations/"+id, nav, nil)
	if dv, _ := r["dernierVent"].(map[string]any); dv == nil || dv["directionDegres"].(float64) >= 72 {
		t.Errorf("dernierVent après la seconde position : %v", r["dernierVent"])
	}

	// sans réponse pendant 1 heure : position gardée sans vent
	f.mu.Lock()
	f.refuser = true
	f.mu.Unlock()
	p3 := envoyer(h0.Add(50*time.Minute), 47.85, -3.25) // morceau pas encore dans le cache
	horloge(e, maintenant.Add(61*time.Minute))
	if err := e.a.ventsDesPositions(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM evenements WHERE id = $1 AND vent IS NULL AND vent_cherche_le IS NOT NULL", p3); n != 1 {
		t.Error("après 1 heure sans réponse : position pas gardée sans vent")
	}
	f.mu.Lock()
	f.refuser = false
	f.mu.Unlock()

	// navigation enregistrée avant : vent relevé si Météo-France donne
	// encore ces heures-là, sinon position gardée sans vent
	if _, err := e.a.b.pool.Exec(ctx, "UPDATE evenements SET vent = NULL, vent_cherche_le = NULL WHERE id = $1", p1); err != nil {
		t.Fatal(err)
	}
	ancienne := envoyer(h0.Add(-3*time.Hour), 47.55, -3.55) // heure que le faux service ne donne pas
	if err := e.a.ventsDesPositions(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM evenements WHERE id = $1 AND vent IS NOT NULL", p1); n != 1 {
		t.Error("position d'avant : vent non relevé")
	}
	if n := e.compter("SELECT count(*) FROM evenements WHERE id = $1 AND vent IS NULL AND vent_cherche_le IS NOT NULL", ancienne); n != 1 {
		t.Error("heure que Météo-France ne donne plus : position pas gardée sans vent")
	}

	// exports CSV et YAML de la navigation : vent de la position
	web := e.webConnecte("nav@exemple.org")
	csv := web.envoyer("GET", "/nautilink/navigations/"+id+"/csv", nil).Body.String()
	if !strings.Contains(csv, ";Vent (nœuds);Rafales (nœuds);Direction du vent (°)") || !strings.Contains(csv, ";4.6;11.7;72") {
		t.Errorf("CSV : %s", csv)
	}
	yml := web.envoyer("GET", "/nautilink/navigations/"+id+"/yaml", nil).Body.String()
	if !strings.Contains(yml, "    vent:\n      vitesseNoeuds: 4.6\n      rafalesNoeuds: 11.7\n      directionDegres: 72\n") {
		t.Errorf("YAML : %s", yml)
	}
	pdf := textePDF(t, web.envoyer("GET", "/nautilink/navigations/"+id+"/pdf", nil).Body.Bytes())
	// RG-NAV-57, D-377 : le PDF n'écrit plus le vent sur chaque position, seulement sur les éléments « Météo »
	if strings.Contains(pdf, string(winAnsi("Vent 5 nœuds, rafales 12 nœuds"))) {
		t.Error("PDF : vent écrit sur une position du journal")
	}
	if e.courrier.nombre() != courriers {
		t.Error("e-mail envoyé avec le vent des positions")
	}
}
