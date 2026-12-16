package main

import (
	"strings"
	"testing"
	"time"
)

// TestEmailsFin : l'e-mail de fin part avec les règles de l'e-mail de début
// (RG-NOT-02, RG-NOT-03, RG-NOT-05, D-366) : amis cochés au démarrage et non
// désinscrits, ami sans compte à l'adresse de sa fiche, copie au navigateur ;
// pas de second envoi quand la fin est rejouée.
func TestEmailsFin(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	code, k := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Secours", "telephone": "06 11 11 11 11",
		"email": "secours@exemple.org", "inviter": false})
	if code != 201 {
		t.Fatalf("contact : %d %v", code, k)
	}
	secours := k["id"].(string)
	lea := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, lea, "lea@exemple.org", "navigateur", "")
	zoe := e.compte("zoe@exemple.org", "Zoé")
	e.suivre(nav, zoe, "zoe@exemple.org", "navigateur", "")
	e.appel("PATCH", "/compte", zoe, map[string]any{"emailsDebut": false})
	marc := e.compte("marc@exemple.org", "Marc")
	e.suivre(nav, marc, "marc@exemple.org", "navigateur", "")

	t0 := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	id := uuid(t)
	d := demarrage(bateau, tel, t0, 47.70, -3.36)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["personnesAlertees"] = []string{contactParEmail(e, nav, "lea@exemple.org")["id"].(string),
		contactParEmail(e, nav, "zoe@exemple.org")["id"].(string), secours}
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}

	n0 := e.courrier.nombre()
	fin := map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(time.Now())}
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	memes(t, "e-mails de fin", e.courrier.recusPar(n0, "a terminé la navigation"), "lea@exemple.org", "nav@exemple.org", "secours@exemple.org")
	if txt := e.courrier.texte(n0, "lea@exemple.org", "a terminé la navigation"); !strings.Contains(txt, "dans votre compte NautiLink") {
		t.Errorf("e-mail de fin à un ami avec compte : %q", txt)
	}
	if c := e.courrier.texte(n0, "nav@exemple.org", "Copie de l'e-mail de fin"); !strings.Contains(c, "secours@exemple.org") {
		t.Errorf("copie de l'e-mail de fin : %q", c)
	}

	// Fin rejouée : rien de plus.
	n1 := e.courrier.nombre()
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); code != 200 {
		t.Fatalf("fin rejouée : %d %v", code, r)
	}
	if l := e.courrier.recusPar(n1, "a terminé la navigation"); len(l) != 0 {
		t.Errorf("e-mails de fin renvoyés : %v", l)
	}
}
