package main

import (
	"strings"
	"testing"
)

// TestSmsInvitationWeb : TODO-4.64, RG-PAR-04, D-411 : invitation par
// téléphone faite sur l'Application web : SMS du serveur pour un abonné,
// ligne « sans abonnement » sinon ; rien pour une invitation de l'API
// (application mobile, qui envoie le SMS elle-même).
func TestSmsInvitationWeb(t *testing.T) {
	e := nouvelEssai(t)
	o := avecOctopush(t, e)
	nav, _, _ := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	ami := func(nom, tel string) string {
		code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": nom, "telephone": tel, "inviter": false})
		if code != 201 {
			t.Fatalf("ami : %d %v", code, r)
		}
		return r["id"].(string)
	}
	web := e.webConnecte("nav@exemple.org")
	lea := ami("Léa", "06 11 11 11 11")
	if rec := web.envoyer("POST", "/nautilink/contacts/"+lea+"/acces", nil); rec.Code != 303 {
		t.Fatalf("invitation sans abonnement : %d", rec.Code)
	}
	if n := e.compter("SELECT count(*) FROM sms_serveur WHERE type = 'invitation' AND statut = 'sans_abonnement'"); n != 1 {
		t.Errorf("sans abonnement : %d ligne(s)", n)
	}
	e.abonner("nav@exemple.org")
	if code, r := e.appel("POST", "/invitations", nav, map[string]any{"contactId": ami("Paul", "06 22 22 22 22"),
		"canal": "telephone", "perimetre": "navigateur"}); code != 201 {
		t.Fatalf("invitation de l'API : %d %v", code, r)
	}
	tom := ami("Tom", "06 33 33 33 33")
	if rec := web.envoyer("POST", "/nautilink/contacts/"+tom+"/acces", nil); rec.Code != 303 {
		t.Fatalf("invitation de l'abonné : %d", rec.Code)
	}
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	if l := o.pour("+33622222222"); len(l) != 0 {
		t.Errorf("invitation de l'API : SMS du serveur %q", l)
	}
	l := o.pour("+33633333333")
	if len(l) != 1 || !strings.HasPrefix(l[0], "Navigateur vous invite à suivre ses navigations sur NautiLink : ") || !strings.Contains(l[0], "invitation") {
		t.Errorf("SMS d'invitation : %q", l)
	}
	if l := o.pour("+33611111111"); len(l) != 0 {
		t.Errorf("sans abonnement : SMS parti %q", l)
	}
}
