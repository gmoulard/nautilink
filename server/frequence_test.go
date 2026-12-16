package main

import (
	"strings"
	"testing"
	"time"
)

// TestFrequenceFixe : RG-NAV-05, D-342 : 5 minutes pour tous, sans choix ;
// une ancienne application garde sa fréquence, 30 minutes au plus.
func TestFrequenceFixe(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	if code, p := e.appel("PATCH", "/parametres", nav, map[string]any{"frequenceParDefaut": 720}); code != 200 || p["frequenceParDefaut"] != 5.0 {
		t.Fatalf("paramètres : %d %v", code, p)
	}
	for demandee, attendue := range map[int]int{0: 5, 1: 5, 5: 5, 15: 15, 30: 30, 60: 30, 14400: 30} {
		if f := frequenceAdmise(demandee); f != attendue {
			t.Errorf("%d : %d, attendu %d", demandee, f, attendue)
		}
	}
	d := demarrage(bateau, tel, time.Now().Add(-time.Minute), 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	delete(d, "frequenceMinutes")
	id := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 || r["frequenceMinutes"] != 5.0 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	web := e.webConnecte("nav@exemple.org")
	for _, page := range []string{"/nautilink/parametres", "/nautilink/demarrer", "/nautilink/navigations/" + id} {
		if corps := web.envoyer("GET", page, nil).Body.String(); strings.Contains(corps, `name="frequence`) || strings.Contains(corps, `name="positionsAutomatiques"`) {
			t.Errorf("%s : fréquence encore à choisir", page)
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
