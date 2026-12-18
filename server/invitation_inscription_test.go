package main

import (
	"strings"
	"testing"
)

// TestInscriptionDepuisLInvitation : le lien d'invitation ouvre « Créer un
// compte » prérempli avec le nom, le téléphone et l'e-mail saisis par
// l'invitant ; tout est modifiable, et l'invitation suivie est acceptée même
// si l'e-mail change (RG-PAR-13, D-207, TODO-4.23).
func TestInscriptionDepuisLInvitation(t *testing.T) {
	e := nouvelEssai(t)
	anne := e.compte("anne@exemple.org", "Anne")
	e.verifier("anne@exemple.org")
	if code, r := e.appel("POST", "/contacts", anne, map[string]any{"nom": "Léa Marin", "email": "lea@exemple.org",
		"telephone": "06 12 34 56 78", "perimetre": "navigateur"}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	_, l := e.liste("GET", "/invitations", anne, nil)
	jeton := jetonDuTexte(t, l[0]["lien"].(string))

	n := e.navigateur()
	rec := n.envoyer("GET", "/nautilink/invitation?jeton="+jeton, nil)
	page := rec.Body.String()
	for _, attendu := range []string{"Créer mon compte", `value="Léa Marin"`, `value="lea@exemple.org"`,
		`value="&#43;33612345678"`, `name="invitation" value="` + jeton + `"`, "Anne"} {
		if rec.Code != 200 || !strings.Contains(page, attendu) {
			t.Fatalf("page de création préremplie : %d, %q absent de %s", rec.Code, attendu, page)
		}
	}

	// Téléphone invalide : rien n'est créé, la saisie et l'invitation restent.
	formulaire := map[string]string{"nom": "Léa", "email": "lea.perso@exemple.org", "telephone": "abc",
		"motdepasse": "essai-nautilink", "avertissement": versionAvertissement, "invitation": jeton,
		"retour": "/nautilink/invitation?jeton=" + jeton}
	rec = n.envoyer("POST", "/nautilink/inscription", formulaire)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), `name="invitation" value="`+jeton+`"`) ||
		e.compter("SELECT count(*) FROM utilisateurs WHERE email = 'lea.perso@exemple.org'") != 0 {
		t.Fatalf("téléphone invalide : %d", rec.Code)
	}

	// Nom, téléphone et e-mail changés : compte créé, invitation acceptée.
	formulaire["telephone"] = "06 98 76 54 32"
	rec = n.envoyer("POST", "/nautilink/inscription", formulaire)
	if rec.Code != 303 || strings.Contains(rec.Header().Get("Location"), "invitation") {
		t.Fatalf("création : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	var lea, nom, telephone string
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT id, nom, coalesce(telephone, '') FROM utilisateurs WHERE email = 'lea.perso@exemple.org'").
		Scan(&lea, &nom, &telephone); err != nil {
		t.Fatal(err)
	}
	if nom != "Léa" || telephone != "+33698765432" {
		t.Fatalf("compte : %q %q", nom, telephone)
	}
	if n := e.compter("SELECT count(*) FROM acces WHERE navigateur_id = $1 AND ami_id = $2 AND perimetre = 'navigateur'", e.id(anne), lea); n != 1 {
		t.Fatalf("invitation suivie non acceptée : %d accès", n)
	}
	if c := contactParEmail(e, anne, "lea@exemple.org"); c["etatInvitation"] != "acceptee" || c["utilisateurId"] != lea {
		t.Fatalf("ami d'Anne : %v", c)
	}
}
