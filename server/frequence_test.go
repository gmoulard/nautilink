package main

import (
	"strings"
	"testing"
	"time"
)

// TestDelaiDesPositions : RG-NAV-05, RG-PRM-14 : le délai réglé dans
// « Paramètres » (profils ou barre « Personnalisé ») sert aux navigations
// démarrées ensuite ; il ne se change pas pendant la navigation.
func TestDelaiDesPositions(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	web := e.webConnecte("nav@exemple.org")
	page := web.envoyer("GET", "/nautilink/parametres", nil).Body.String()
	for _, attendu := range []string{`name="profilGps" value="300" checked`, `name="cranGps" min="0" max="14" step="1" value="8"`, "delai-gps.js"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("paramètres : %q absent", attendu)
		}
	}
	lu := func() any { _, p := e.appel("GET", "/parametres", nav, nil); return p["frequenceSecondes"] }
	for _, c := range []struct {
		profil, cran string
		secondes     float64
	}{{"10", "0", 10}, {"perso", "0", 1}, {"perso", "14", 3600}, {"900", "3", 900}, {"perso", "99", 900}} {
		web.envoyer("POST", "/nautilink/parametres", map[string]string{"profilGps": c.profil, "cranGps": c.cran})
		if s := lu(); s != c.secondes {
			t.Fatalf("profil %s, cran %s : %v, attendu %v", c.profil, c.cran, s, c.secondes)
		}
	}
	d := demarrage(bateau, tel, time.Now().Add(-time.Minute), 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["frequenceSecondes"] = 7200 // hors bornes : 5 minutes
	id := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 || r["frequenceMinutes"] != 5.0 || r["frequenceSecondes"] != 300.0 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	if code, r := e.appel("PATCH", "/navigations/"+id, nav, map[string]any{"frequenceSecondes": 60, "frequenceMinutes": 30}); code != 200 || r["frequenceSecondes"] != 300.0 || r["frequenceMinutes"] != 5.0 {
		t.Fatalf("paramètres de la navigation : %d %v", code, r)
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
