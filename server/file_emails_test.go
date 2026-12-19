package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// TestFileEmails : RG-NOT-08, D-209 (TS-NOT-06) : e-mail d'invitation refusé
// par le relais, gardé dans la file, « Invitation non envoyée » ; essai
// chaque minute ; accepté : « Invitation envoyée », plus jamais renvoyé ;
// abandon après 24 heures.
func TestFileEmails(t *testing.T) {
	e := nouvelEssai(t)
	t0 := time.Now()
	horloge := t0
	e.a.maintenant = func() time.Time { return horloge }
	j := e.compte("nav@exemple.org", "Navigateur")
	e.verifier("nav@exemple.org")

	envoyer := e.a.envoyer
	refus := true
	e.a.envoyer = func(dest string, copie []string, sujet, texte, html, desab string) error {
		if refus {
			return errors.New("451 envoi impossible pour le moment")
		}
		return envoyer(dest, copie, sujet, texte, html, desab)
	}
	code, k := e.appel("POST", "/contacts", j, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "perimetre": "navigateur"})
	if code != 201 || k["etatInvitation"] != "envoyee" || k["invitationNonEnvoyee"] != true {
		t.Fatalf("invitation refusée par le relais : %d %v", code, k)
	}
	if n := e.compter("SELECT count(*) FROM emails_a_envoyer"); n != 2 {
		t.Fatalf("file : %d e-mails, 2 attendus (invitation et copie)", n)
	}
	web := e.webConnecte("nav@exemple.org")
	if rec := web.envoyer("GET", "/nautilink/contacts", nil); !strings.Contains(rec.Body.String(), "Invitation non envoyée") {
		t.Fatalf("liste des amis : %s", rec.Body.String())
	}
	if rec := web.envoyer("GET", "/nautilink/contacts/"+k["id"].(string), nil); !strings.Contains(rec.Body.String(), "Invitation non envoyée") {
		t.Fatalf("fiche de l'ami : %s", rec.Body.String())
	}

	// Moins d'une minute après la remise : laissé au premier essai.
	n0 := e.courrier.nombre()
	refus = false
	horloge = t0.Add(30 * time.Second)
	if err := e.a.relancerEmails(t.Context()); err != nil || e.courrier.nombre() != n0 {
		t.Fatalf("relance avant une minute : %v, %d e-mails", err, e.courrier.nombre()-n0)
	}
	// Une minute après : envoyés une fois, retirés de la file.
	horloge = t0.Add(2 * time.Minute)
	if err := e.a.relancerEmails(t.Context()); err != nil || e.courrier.nombre() != n0+2 {
		t.Fatalf("relance : %v, %d e-mails", err, e.courrier.nombre()-n0)
	}
	if !strings.Contains(e.courrier.dernier(t, "lea@exemple.org"), "Navigateur vous invite") {
		t.Fatal("e-mail d'invitation relancé absent")
	}
	if c := contactParEmail(e, j, "lea@exemple.org"); c["invitationNonEnvoyee"] != false {
		t.Fatalf("invitation partie : %v", c)
	}
	if rec := web.envoyer("GET", "/nautilink/contacts", nil); !strings.Contains(rec.Body.String(), "Invitation envoyée") {
		t.Fatalf("liste des amis après l'envoi : %s", rec.Body.String())
	}
	horloge = t0.Add(3 * time.Minute)
	if err := e.a.relancerEmails(t.Context()); err != nil || e.courrier.nombre() != n0+2 {
		t.Fatalf("doublon : %v, %d e-mails", err, e.courrier.nombre()-n0)
	}

	// Refusé pendant 24 heures : abandonné, retiré de la file.
	refus = true
	horloge = t0.Add(4 * time.Minute)
	e.a.courriel("paul@exemple.org", "fr", "Essai", "Bonjour\n")
	horloge = t0.Add(4*time.Minute + 24*time.Hour)
	if err := e.a.relancerEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM emails_a_envoyer"); n != 0 {
		t.Fatalf("file après 24 heures : %d", n)
	}
}
