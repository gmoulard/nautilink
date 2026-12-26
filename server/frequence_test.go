package main

import (
	"strings"
	"testing"
	"time"
)

// TestFrequenceFixe : RG-NAV-05 : toutes les navigations envoient une
// position toutes les 5 minutes ; une autre fréquence demandée par une
// application est acceptée et sans effet ; aucun choix sur le Web.
func TestFrequenceFixe(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	if code, p := e.appel("PATCH", "/parametres", nav, map[string]any{"frequenceParDefaut": 720}); code != 200 || p["frequenceParDefaut"] != 5.0 {
		t.Fatalf("paramètres : %d %v", code, p)
	}
	d := demarrage(bateau, tel, time.Now().Add(-time.Minute), 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["frequenceSecondes"] = 45
	id := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 || r["frequenceMinutes"] != 5.0 || r["frequenceSecondes"] != 300.0 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	web := e.webConnecte("nav@exemple.org")
	if code, r := e.appel("PATCH", "/navigations/"+id, nav, map[string]any{"frequenceSecondes": 60, "frequenceMinutes": 30}); code != 200 || r["frequenceSecondes"] != 300.0 || r["frequenceMinutes"] != 5.0 {
		t.Fatalf("paramètres de la navigation : %d %v", code, r)
	}
	for _, page := range []string{"/nautilink/parametres", "/nautilink/demarrer", "/nautilink/navigations/" + id} {
		if corps := web.envoyer("GET", page, nil).Body.String(); strings.Contains(corps, `name="frequence`) || strings.Contains(corps, `name="positionsAutomatiques"`) {
			t.Errorf("%s : choix de la fréquence", page)
		}
	}
	// Position automatique : au journal, sans e-mail de trace ; la position
	// envoyée à la main garde le sien.
	e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	avant := e.courrier.nombre()
	p := position(uuid(t), time.Now(), 2, 47.1, -3.1)
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
		t.Fatalf("position : %d %v", code, r)
	}
	if n := e.courrier.nombre() - avant; n != 0 {
		t.Errorf("position automatique : %d e-mail", n)
	}
	p = position(uuid(t), time.Now(), 3, 47.1, -3.1)
	p["type"] = "position_manuelle"
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
		t.Fatalf("position : %d %v", code, r)
	}
	if n := e.courrier.nombre() - avant; n != 1 {
		t.Errorf("position envoyée à la main : %d e-mail, 1 attendu", n)
	}
}
