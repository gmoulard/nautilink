package main

import (
	"testing"
	"time"
)

// API commune avec Fil de Route (A1) : champ « application » sur le bateau,
// la navigation et l'appareil ; sans filtre, une application NautiLink déjà
// installée ne voit rien de Fil de Route (RG-APP-05, RG-APP-08).
func TestApplicationFilDeRoute(t *testing.T) {
	e := nouvelEssai(t)
	j, bateauNL, telNL := e.marin("voyageur@exemple.org", "Voyageur", "Alizé")
	_, bNL := e.appel("GET", "/bateaux/"+bateauNL, j, nil)
	if _, ok := bNL["application"]; ok {
		t.Fatalf("champ application dans une réponse NautiLink : %v", bNL)
	}
	if code, _ := e.appel("POST", "/bateaux", j, map[string]any{"nom": "X", "type": "voilier", "application": "autre"}); code != 422 {
		t.Fatalf("application inconnue : %d", code)
	}
	code, b := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Balade", "type": "moteur", "application": "fil_de_route"})
	if code != 201 || b["application"] != "fil_de_route" {
		t.Fatalf("bateau Fil de Route : %d %v", code, b)
	}
	bateauFR := b["id"].(string)
	telFR := uuid(t)
	if code, ap := e.appel("PUT", "/appareils/"+telFR, j, map[string]any{"plateforme": "ios", "application": "fil_de_route"}); code != 200 ||
		ap["application"] != "fil_de_route" {
		t.Fatalf("appareil Fil de Route : %d %v", code, ap)
	}
	if code, _ := e.appel("PUT", "/bateaux/"+bateauFR+"/telephone", j, map[string]any{"appareilId": telFR}); code != 200 {
		t.Fatalf("association : %d", code)
	}
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	navNL, sortie := uuid(t), uuid(t)
	d1, d2 := demarrage(bateauNL, telNL, t0, 47, -3), demarrage(bateauFR, telFR, t0, 45, 6)
	d1["debut"].(map[string]any)["id"], d2["debut"].(map[string]any)["id"] = uuid(t), uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+navNL, j, d1); code != 201 {
		t.Fatalf("navigation : %d %v", code, r)
	}
	if code, _ := e.appel("PUT", "/navigations/"+sortie, j, d2); code != 201 {
		t.Fatalf("sortie : %d", code)
	}

	// Sans filtre : seulement NautiLink, comme avant.
	if _, l := e.liste("GET", "/bateaux", j, nil); len(l) != 1 || l[0]["id"] != bateauNL {
		t.Fatalf("bateaux sans filtre : %v", l)
	}
	_, r := e.appel("GET", "/navigations", j, nil)
	if l := r["navigations"].([]any); len(l) != 1 || l[0].(map[string]any)["id"] != navNL {
		t.Fatalf("navigations sans filtre : %v", l)
	}
	// Avec le filtre : seulement Fil de Route.
	if _, l := e.liste("GET", "/bateaux?application=fil_de_route", j, nil); len(l) != 1 || l[0]["id"] != bateauFR {
		t.Fatalf("bateaux Fil de Route : %v", l)
	}
	_, r = e.appel("GET", "/navigations?application=fil_de_route", j, nil)
	if l := r["navigations"].([]any); len(l) != 1 || l[0].(map[string]any)["id"] != sortie {
		t.Fatalf("navigations Fil de Route : %v", l)
	}
	if code, _ := e.appel("GET", "/navigations?application=autre", j, nil); code != 422 {
		t.Fatalf("filtre inconnu : %d", code)
	}
}
