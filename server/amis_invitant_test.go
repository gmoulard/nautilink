package main

import (
	"strings"
	"testing"
	"time"
)

// amisQuiDesignent : amis de « jeton » rattachés au compte « compte ».
func amisQuiDesignent(e *essai, jeton, compte string) []map[string]any {
	e.t.Helper()
	_, l := e.appel("GET", "/contacts", jeton, nil)
	var trouves []map[string]any
	for _, c := range l["contacts"].([]any) {
		if k := c.(map[string]any); k["utilisateurId"] == compte {
			trouves = append(trouves, k)
		}
	}
	return trouves
}

// accesRecuDe : accès reçus par « jeton » du navigateur « compte ».
func accesRecuDe(e *essai, jeton, compte string) []map[string]any {
	e.t.Helper()
	_, l := e.liste("GET", "/acces?role=ami", jeton, nil)
	var trouves []map[string]any
	for _, ac := range l {
		if ac["navigateur"].(map[string]any)["id"] == compte {
			trouves = append(trouves, ac)
		}
	}
	return trouves
}

// TestInvitantDevientAmi : à toute acceptation d'une invitation (par le
// lien, à la création du compte, par un compte existant), l'invitant devient
// ami de l'invité avec un accès de périmètre navigateur accepté d'office ;
// déjà ami, il reçoit l'accès sans doublon ; accès retiré auparavant par
// l'invité : rien n'est redonné (RG-PAR-14, D-207, TODO-4.24).
func TestInvitantDevientAmi(t *testing.T) {
	e := nouvelEssai(t)
	anne := e.compte("anne@exemple.org", "Anne")
	e.verifier("anne@exemple.org")
	idAnne := e.id(anne)
	if code, _ := e.appel("PATCH", "/compte", anne, map[string]any{"telephone": "06 11 22 33 44"}); code != 200 {
		t.Fatalf("téléphone d'Anne : %d", code)
	}
	verifierAmi := func(quoi, invite string) {
		t.Helper()
		k := amisQuiDesignent(e, invite, idAnne)
		if len(k) != 1 || k[0]["nom"] != "Anne" || k[0]["email"] != "anne@exemple.org" || k[0]["telephone"] != "+33611223344" {
			t.Fatalf("%s : amis qui désignent Anne : %v", quoi, k)
		}
		ac := accesRecuDe(e, anne, e.id(invite))
		if len(ac) != 1 || ac[0]["perimetre"] != "navigateur" || ac[0]["navigationId"] != nil {
			t.Fatalf("%s : accès reçus par Anne : %v", quoi, ac)
		}
	}

	// 1. Compte existant, acceptation par l'API : Léa navigue, Anne voit
	// ses navigations ; e-mail « nouvel accès » à Anne, copie à Léa.
	lea, bateau, tel := e.marin("lea@exemple.org", "Léa", "Alizé")
	t0 := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)
	horloge(e, t0.Add(10*time.Hour))
	fin := t0.Add(time.Hour)
	navLea, _, _ := e.naviguer(lea, bateau, tel, t0, &fin)
	if code, _ := e.appel("GET", "/navigations/"+navLea, anne, nil); code != 404 {
		t.Fatalf("navigation de Léa vue avant l'invitation : %d", code)
	}
	n0 := e.courrier.nombre()
	e.suivreParLeLien(anne, lea, "navigateur")
	verifierAmi("acceptation par l'API", lea)
	if code, _ := e.appel("GET", "/navigations/"+navLea, anne, nil); code != 200 {
		t.Fatalf("navigation de Léa vue par Anne : %d", code)
	}
	if !strings.Contains(e.courrier.texte(n0, "anne@exemple.org", "vous suivez maintenant Léa"), "a accepté votre invitation") ||
		!strings.Contains(e.courrier.texte(n0, "lea@exemple.org", "Anne suit maintenant vos navigations"), "qui vous a invité") {
		t.Fatal("e-mail « nouvel accès » à l'invitant ou copie à l'invité absents")
	}

	// 2. Déjà ami (adresse écrite autrement, ajouté sans
	// invitation), acceptation par le lien de l'Application web : il reçoit
	// l'accès, sans doublon (RG-CTC-06).
	bob := e.compte("bob@exemple.org", "Bob")
	e.verifier("bob@exemple.org")
	if code, _ := e.appel("POST", "/contacts", bob, map[string]any{"nom": "Anne M.", "email": "ANNE@exemple.org", "inviter": false}); code != 201 {
		t.Fatalf("ami de Bob : %d", code)
	}
	_, inv := e.appel("POST", "/invitations", anne, map[string]any{"canal": "telephone", "telephone": "06 55 44 33 22", "perimetre": "navigateur"})
	jeton := jetonDuTexte(t, inv["lien"].(string))
	if rec := e.webConnecte("bob@exemple.org").envoyer("POST", "/nautilink/invitation", map[string]string{"jeton": jeton}); rec.Code != 303 {
		t.Fatalf("acceptation par le lien : %d", rec.Code)
	}
	k := amisQuiDesignent(e, bob, idAnne)
	_, tous := e.appel("GET", "/contacts", bob, nil)
	if len(k) != 1 || len(tous["contacts"].([]any)) != 1 || k[0]["nom"] != "Anne M." || k[0]["telephone"] != "+33611223344" {
		t.Fatalf("déjà ami : %v", tous)
	}
	if ac := accesRecuDe(e, anne, e.id(bob)); len(ac) != 1 || ac[0]["perimetre"] != "navigateur" {
		t.Fatalf("déjà ami : accès reçus par Anne : %v", ac)
	}

	// 3. Création du compte à l'adresse invitée (RG-PAR-12).
	e.appel("POST", "/invitations", anne, map[string]any{"canal": "email", "email": "carl@exemple.org", "perimetre": "navigateur"})
	carl := e.compte("carl@exemple.org", "Carl")
	if ac := accesRecuDe(e, anne, e.id(carl)); len(ac) != 0 {
		t.Fatalf("accès avant la confirmation de l'adresse : %v", ac)
	}
	lien := e.courrier.texte(0, "carl@exemple.org", "confirmez")
	if code, r := e.appel("POST", "/compte/verification", "", map[string]any{"jeton": jetonDuTexte(t, lien)}); code != 204 {
		t.Fatalf("confirmation : %d %v", code, r)
	}
	verifierAmi("création du compte", carl)

	// 4. Accès retirés auparavant par l'invité : rien n'est redonné. Dana
	// a invité Anne, puis lui a retiré ses accès ; Anne invite Dana.
	dana := e.compte("dana@exemple.org", "Dana")
	e.verifier("dana@exemple.org")
	e.suivreParLeLien(dana, anne, "navigateur")
	ac := accesRecuDe(e, anne, e.id(dana))
	if len(ac) != 1 {
		t.Fatalf("accès de Dana à Anne : %v", ac)
	}
	if code, _ := e.appel("DELETE", "/acces/"+ac[0]["id"].(string), dana, nil); code != 204 {
		t.Fatalf("retrait : %d", code)
	}
	e.suivreParLeLien(anne, dana, "navigateur")
	if ac := accesRecuDe(e, anne, e.id(dana)); len(ac) != 0 {
		t.Fatalf("accès retiré redonné : %v", ac)
	}
	if k := amisQuiDesignent(e, dana, idAnne); len(k) != 1 {
		t.Fatalf("amis de Dana : %v", k)
	}
	// Dana invite de nouveau Anne : l'accès revient par cette invitation.
	e.suivreParLeLien(dana, anne, "navigateur")
	if ac := accesRecuDe(e, anne, e.id(dana)); len(ac) != 1 {
		t.Fatalf("nouvelle invitation de Dana : %v", ac)
	}
}
