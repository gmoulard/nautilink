package main

import (
	"strings"
	"testing"
)

// Case « Mignon » (RG-NAV-77) : cochée par défaut, gardée pour le compte,
// la même sur le Web et le téléphone ; décochée, aucun mignon.
func TestMignon(t *testing.T) {
	e := nouvelEssai(t)
	j := e.compte("nav@exemple.org", "Navigateur")
	if _, p := e.appel("GET", "/parametres", j, nil); p["mignon"] != true {
		t.Fatalf("coché par défaut : %v", p)
	}
	web := e.navigateur()
	web.envoyer("POST", "/nautilink/connexion", map[string]string{"email": "nav@exemple.org", "motdepasse": "essai-nautilink"})
	const script = "/static/mignon.js"
	for _, page := range []string{"/nautilink/", "/nautilink/parametres", "/nautilink/couverture"} {
		if !strings.Contains(web.envoyer("GET", page, nil).Body.String(), script) {
			t.Fatalf("mignon absent de %s", page)
		}
	}
	if strings.Contains(web.envoyer("GET", "/nautilink/couverture?app=roadlink", nil).Body.String(), script) {
		t.Fatal("mignon de NautiLink sur la page de Roadlink")
	}
	if _, p := e.appel("PATCH", "/parametres", j, map[string]any{"mignon": false}); p["mignon"] != false {
		t.Fatalf("décoché par le téléphone : %v", p)
	}
	page := web.envoyer("GET", "/nautilink/parametres", nil).Body.String()
	if strings.Contains(page, script) || !strings.Contains(page, `name="mignon" >`) {
		t.Fatalf("Web après décochage : %s", page)
	}
	// Un autre réglage ne recoche rien.
	if _, p := e.appel("PATCH", "/parametres", j, map[string]any{"smsActifs": true}); p["mignon"] != false {
		t.Fatalf("recoché : %v", p)
	}
	if rec := web.envoyer("POST", "/nautilink/parametres", map[string]string{"mignon": "on"}); rec.Code != 303 {
		t.Fatalf("Web : %d", rec.Code)
	}
	if _, p := e.appel("GET", "/parametres", j, nil); p["mignon"] != true {
		t.Fatalf("recoché sur le Web : %v", p)
	}
	for _, f := range []string{"mignon.js", "mignons/poulpe.svg", "mignons/plongeur.svg"} {
		if rec := web.envoyer("GET", "/nautilink/static/"+f, nil); rec.Code != 200 {
			t.Fatalf("%s : %d", f, rec.Code)
		}
	}
}
