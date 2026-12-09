package main

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestCasesAmisWeb : écran de démarrage de l'Application web : case
// « E-mail » de chaque ami listé, sans case « Alerte seulement » ni SMS
// (RG-NAV-25, RG-WEB-01, D-298).
func TestCasesAmisWeb(t *testing.T) {
	h := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	a, b := "11111111-0000-4000-8000-000000000001", "11111111-0000-4000-8000-000000000002"
	d := demarrageWeb(formulaireEssai(url.Values{"ami": {a, b}, "email": {b}}), "Paul", h)
	if d.CasesAmis == nil || len(*d.CasesAmis) != 2 {
		t.Fatalf("cases : %+v", d.CasesAmis)
	}
	ca, cb := (*d.CasesAmis)[0], (*d.CasesAmis)[1]
	if *ca.Email || ca.Sms != nil || !*cb.Email {
		t.Fatalf("cases : %+v %+v", ca, cb)
	}
	dd := donneesDemarrage{Bateaux: []bateauJSON{{ID: "b1", Nom: "Alizé"}}, Personnes: []personneAlertee{{ID: "c1", Nom: "Léa", Cochee: true}, {ID: "c2", Nom: "Marc", Cochee: true}}}
	page := rendu(t, "demarrer.html", &donneesPage{Base: "/nautilink", Connecte: true, EmailVerifie: true, D: dd})
	for _, attendu := range []string{`name="ami" value="c1"`, `name="email" value="c1" checked`, "Amis alertés"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("démarrage : %q absent", attendu)
		}
	}
	if strings.Contains(page, `name="alerteSeulement"`) || strings.Contains(page, "Alerte seulement") || strings.Contains(page, `name="sms"`) {
		t.Error("démarrage : case « Alerte seulement » ou case SMS")
	}
}

// TestCasesAmis : cases gardées par le serveur et rendues au navigateur
// (RG-NAV-25, D-298, TS-NAV-27) : « E-mail » absente : cochée ;
// « alerteSeulement » toujours vraie, quelle que soit la valeur reçue ; sans personnesAlertees, les amis cochés « E-mail » ;
// navigation démarrée sans cases : aucune case rendue (toutes cochées).
func TestCasesAmis(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	_, k1 := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	_, k2 := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Marc", "email": "marc@exemple.org", "inviter": false})
	c1, c2 := k1["id"].(string), k2["id"].(string)
	id := uuid(t)
	d := demarrage(bateau, tel, time.Now(), 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["casesAmis"] = []map[string]any{{"contactId": c1, "sms": true}, {"contactId": c2, "alerteSeulement": false, "email": false, "sms": false}}
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	_, r := e.appel("GET", "/navigations/"+id, nav, nil)
	cases, _ := r["casesAmis"].([]any)
	if len(cases) != 2 {
		t.Fatalf("cases rendues : %v", r["casesAmis"])
	}
	x1, x2 := cases[0].(map[string]any), cases[1].(map[string]any)
	if x1["alerteSeulement"] != true || x1["email"] != true || x1["sms"] != true ||
		x2["alerteSeulement"] != true || x2["email"] != false || x2["sms"] != false {
		t.Fatalf("cases : %v %v", x1, x2)
	}
	if n := e.compter("SELECT count(*) FROM navigations WHERE id = $1 AND personnes_alertees = ARRAY[$2::uuid]", id, c1); n != 1 {
		t.Fatal("personnes alertées : les amis cochés « E-mail » attendus")
	}
	// Envoi répété du même démarrage : reconnu (même empreinte).
	if code, _ := e.appel("PUT", "/navigations/"+id, nav, d); code != 200 {
		t.Fatalf("démarrage répété : %d", code)
	}
	if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(time.Now())}); code != 200 {
		t.Fatalf("fin : %d", code)
	}
	// Contact invalide : refusé.
	d2 := demarrage(bateau, tel, time.Now(), 47, -3)
	d2["debut"].(map[string]any)["id"] = uuid(t)
	d2["casesAmis"] = []map[string]any{{"contactId": "pas-un-uuid"}}
	if code, _ := e.appel("PUT", "/navigations/"+uuid(t), nav, d2); code != 422 {
		t.Fatalf("case invalide : %d", code)
	}
	// Sans cases : rien de rendu.
	sans, _, _ := e.naviguer(nav, bateau, tel, time.Now(), nil)
	if _, r := e.appel("GET", "/navigations/"+sans, nav, nil); r["casesAmis"] != nil {
		t.Fatalf("navigation sans cases : %v", r["casesAmis"])
	}
}
