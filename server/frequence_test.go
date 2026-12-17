package main

import (
	"strings"
	"testing"
	"time"
)

// TestFrequenceFixe : RG-NAV-05, D-342 : l'ancien champ en minutes reste à
// 5 minutes ; une ancienne application garde sa fréquence, 30 minutes au
// plus. Depuis D-372, la fréquence se choisit en secondes (30 s, 1, 2 ou
// 5 minutes) dans « Paramètres navigation » ; plus dans « Paramètres »,
// 5 minutes par défaut pour tous (D-409).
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
	for page, choix := range map[string]bool{"/nautilink/parametres": false, "/nautilink/demarrer": false, "/nautilink/navigations/" + id: true} {
		corps := web.envoyer("GET", page, nil).Body.String()
		if strings.Contains(corps, `name="frequenceMinutes"`) || strings.Contains(corps, `name="positionsAutomatiques"`) {
			t.Errorf("%s : ancien choix de fréquence", page)
		}
		if strings.Contains(corps, `name="frequenceSecondes"`) != choix || choix && !strings.Contains(corps, `<option value="30"`) {
			t.Errorf("%s : choix de la fréquence en secondes %v attendu", page, choix)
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
