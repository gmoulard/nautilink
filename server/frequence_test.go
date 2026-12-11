package main

import (
	"strings"
	"testing"
	"time"
)

// TestFrequenceUneMinute : 1 minute est retirée des fréquences ; une
// ancienne application qui l'envoie obtient 15 minutes (RG-NAV-05, D-310).
func TestFrequenceUneMinute(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	if _, p := e.appel("GET", "/parametres", nav, nil); p["frequenceParDefaut"] != float64(60) {
		t.Fatalf("défaut d'un nouveau compte : %v", p["frequenceParDefaut"])
	}
	if code, p := e.appel("PATCH", "/parametres", nav, map[string]any{"frequenceParDefaut": 1}); code != 200 || p["frequenceParDefaut"] != float64(15) {
		t.Fatalf("paramètres à 1 minute : %d %v", code, p)
	}
	if code, r := e.appel("PATCH", "/parametres", nav, map[string]any{"frequenceParDefaut": 5}); code != 422 || !strings.Contains(r["message"].(string), ": 15, 30") {
		t.Fatalf("fréquence hors liste : %d %v", code, r)
	}
	d := demarrage(bateau, tel, time.Now().Add(-time.Minute), 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["frequenceMinutes"] = 1
	id := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 || r["frequenceMinutes"] != float64(15) {
		t.Fatalf("démarrage à 1 minute : %d %v", code, r)
	}
	// Application web : plus proposée au démarrage ni dans les paramètres.
	web := e.webConnecte("nav@exemple.org")
	for _, page := range []string{"/nautilink/parametres", "/nautilink/navigations/" + id} {
		if corps := web.envoyer("GET", page, nil).Body.String(); strings.Contains(corps, ">1 minute</option>") {
			t.Fatalf("%s : « 1 minute » encore proposée", page)
		}
	}
}
