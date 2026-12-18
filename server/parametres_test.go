package main

import (
	"strings"
	"testing"
)

func TestLibelleFrequence(t *testing.T) {
	for m, attendu := range map[int]string{15: "15 minutes", 60: "1 heure", 360: "6 heures", 1440: "1 jour", 14400: "10 jours"} {
		if got := libelleFrequence(m); got != attendu {
			t.Errorf("%d : %q", m, got)
		}
	}
}

func TestParametres(t *testing.T) {
	e := nouvelEssai(t)
	j := e.compte("nav@exemple.org", "Navigateur")
	// Nouveau compte : SMS activés, types cochés sauf position à la main,
	// note, photo et note vocale, photo en MMS, 5 minutes (RG-PRM-06, D-148,
	// D-304, TS-PRM-06).
	_, p0 := e.appel("GET", "/parametres", j, nil)
	if p0["smsActifs"] != true || p0["photoEnMms"] != false || p0["frequenceParDefaut"] != 5.0 || p0["version"].(float64) != 0 {
		t.Fatalf("paramètres initiaux : %v", p0)
	}
	for nom, v := range p0["smsParType"].(map[string]any) {
		aActiver := nom == "positionsManuelles" || nom == "notes" || nom == "photos" || nom == "notesVocales"
		if v != !aActiver {
			t.Fatalf("type %s pour un nouveau compte : %v", nom, p0)
		}
	}
	// Modification sur le Web, puis sur le téléphone (hors connexion, reçue ensuite) :
	// champ par champ, la dernière reçue l'emporte (RG-COM-04).
	web := e.navigateur()
	web.envoyer("POST", "/nautilink/connexion", map[string]string{"email": "nav@exemple.org", "motdepasse": "essai-nautilink"})
	rec := web.envoyer("POST", "/nautilink/parametres", map[string]string{"smsActifs": "on", "debut": "on", "fin": "on",
		"notes": "on"})
	if rec.Code != 303 {
		t.Fatalf("Web : %d %s", rec.Code, rec.Body.String())
	}
	// Le téléphone relit au lancement : il voit la modification du Web (RG-PRM-02).
	_, p := e.appel("GET", "/parametres", j, nil)
	types := p["smsParType"].(map[string]any)
	if p["smsActifs"] != true || p["frequenceParDefaut"] != 5.0 || types["debut"] != true || types["photos"] != false || p["version"].(float64) != 1 {
		t.Fatalf("lu par le téléphone : %v", p)
	}
	_, p = e.appel("PATCH", "/parametres", j, map[string]any{"smsParType": map[string]bool{"photos": true}})
	types = p["smsParType"].(map[string]any)
	if types["photos"] != true || types["debut"] != true || p["smsActifs"] != true {
		t.Fatalf("modification du téléphone : %v", p)
	}
	// Le Web voit la modification du téléphone.
	page := web.envoyer("GET", "/nautilink/parametres", nil).Body.String()
	if !strings.Contains(page, `name="photos" checked`) {
		t.Fatalf("page Web : %s", page)
	}
	// Chaque compte a ses paramètres.
	autre := e.compte("autre@exemple.org", "Autre")
	if _, p := e.appel("GET", "/parametres", autre, nil); p["frequenceParDefaut"] != 5.0 {
		t.Fatal("paramètres partagés entre comptes")
	}
	// Compte créé avant RG-PRM-06, jamais réglé : inchangé (null).
	if _, err := e.a.b.pool.Exec(t.Context(), "DELETE FROM parametres WHERE utilisateur_id = $1", e.id(autre)); err != nil {
		t.Fatal(err)
	}
	if _, p := e.appel("GET", "/parametres", autre, nil); p["smsActifs"] != nil || p["frequenceParDefaut"] != nil {
		t.Fatalf("compte existant : %v", p)
	}
}
