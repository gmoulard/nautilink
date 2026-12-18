package main

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestLienSms : lien « sms: » prérempli et page de suite gardée dans
// l'Application web (D-411).
func TestLienSms(t *testing.T) {
	if l := lienSms("+33611111111", "SOS Alizé\nà 10:00"); l != "sms:+33611111111?&body=SOS%20Aliz%C3%A9%0A%C3%A0%2010%3A00" {
		t.Errorf("lienSms : %s", l)
	}
	for suite, attendu := range map[string]string{"/nautilink/navigations/x": "/nautilink/navigations/x", "https://ailleurs.org": "/d",
		"//ailleurs.org": "/d", "/nautilink/\\x": "/d"} {
		if s := suiteSms("/nautilink", suite, "/d"); s != attendu {
			t.Errorf("suiteSms(%q) = %q", suite, s)
		}
	}
}

// TestSmsPreremplisWeb : avec PostgreSQL : TODO-6.80 : démarrage depuis un
// téléphone (declareSms) : page des SMS préremplis avec le lien vers la
// navigation ; SMS ouvert déclaré, puis plus envoyé par le serveur ; ami
// décoché « SMS » absent ; depuis un ordinateur : pas de page.
func TestSmsPreremplisWeb(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, _ := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	ids := map[string]string{}
	for _, c := range []map[string]any{{"nom": "Léa", "telephone": "+33 6 11 11 11 11", "inviter": false},
		{"nom": "Paul", "telephone": "06 22 22 22 22", "inviter": false}} {
		code, r := e.appel("POST", "/contacts", nav, c)
		if code != 201 {
			t.Fatalf("ami : %d %v", code, r)
		}
		ids[c["nom"].(string)] = r["id"].(string)
	}
	web := e.webConnecte("nav@exemple.org")
	rec := web.envoyer("POST", "/nautilink/demarrer", map[string]string{"bateauId": bateau, "personnesABord": "2", "declareSms": "1",
		"ami": ids["Léa"], "avecTelephone": ids["Léa"], "sms": ids["Léa"]})
	if rec.Code != 303 || !strings.Contains(rec.Header().Get("Location"), "/sms?") {
		t.Fatalf("démarrage depuis un téléphone : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	loc := rec.Header().Get("Location")
	id := strings.TrimPrefix(loc[:strings.Index(loc, "/sms?")], "/nautilink/navigations/")
	page := web.envoyer("GET", loc, nil).Body.String()
	if !strings.Contains(page, "sms:&#43;33611111111?&amp;body=NautiLink") || !strings.Contains(page, "Suivre%20la%20navigation%20%3A%20https") ||
		!strings.Contains(page, "static/sms.js") || !strings.Contains(page, `href="/nautilink/navigations/`+id+`?ok=demarree"`) {
		t.Fatalf("page des SMS : %s", page)
	}
	if !strings.Contains(page, "sms:&#43;33622222222") {
		t.Error("ami sans case (coché par défaut) absent de la page")
	}
	if rec := web.envoyer("POST", "/nautilink/navigations/"+id+"/sms", map[string]string{"type": "debut", "telephone": "+33611111111"}); rec.Code != 204 {
		t.Fatalf("déclaration : %d", rec.Code)
	}
	var n int
	e.a.b.pool.QueryRow(t.Context(), "SELECT count(*) FROM sms_declares WHERE navigation_id = $1 AND statut = 'accepte_pour_envoi'", id).Scan(&n)
	if n != 1 {
		t.Errorf("SMS déclarés : %d", n)
	}
	// Depuis un ordinateur : pas de page des SMS.
	if rec := web.envoyer("POST", "/nautilink/navigations/"+id+"/fin", map[string]string{"confirmation": "1"}); rec.Code != 303 || strings.Contains(rec.Header().Get("Location"), "/sms") {
		t.Fatalf("fin depuis un ordinateur : %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

// TestCasesSmsDemarrageWeb : case « SMS » de chaque ami qui a un numéro
// (RG-NAV-25, D-411).
func TestCasesSmsDemarrageWeb(t *testing.T) {
	a, b := "11111111-0000-4000-8000-000000000001", "11111111-0000-4000-8000-000000000002"
	d := demarrageWeb(formulaireEssai(url.Values{"ami": {a, b}, "avecTelephone": {a, b}, "sms": {a}}), "Paul", time.Now())
	c := *d.CasesAmis
	if len(c) != 2 || c[0].Sms == nil || !*c[0].Sms || c[1].Sms == nil || *c[1].Sms {
		t.Errorf("cases SMS : %+v", c)
	}
	d = demarrageWeb(formulaireEssai(url.Values{"ami": {a}}), "Paul", time.Now())
	if (*d.CasesAmis)[0].Sms != nil {
		t.Error("ami sans numéro : case SMS non nulle")
	}
}
