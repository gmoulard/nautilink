package main

import (
	"strings"
	"testing"
	"time"
)

// TestInvitationsAccepteesALaCreation : à la création d'un compte, une fois
// son adresse confirmée, les invitations en attente envoyées à cette adresse
// sont acceptées (RG-PAR-12, D-197, TODO-4.18).
func TestInvitationsAccepteesALaCreation(t *testing.T) {
	e := nouvelEssai(t)
	inviteur := func(email, nom string) string {
		j := e.compte(email, nom)
		e.verifier(email)
		return j
	}
	anne := inviteur("anne@exemple.org", "Anne")
	bob := inviteur("bob@exemple.org", "Bob")
	carl := inviteur("carl@exemple.org", "Carl")
	dana := inviteur("dana@exemple.org", "Dana")
	// Anne : invitation en attente, périmètre navigateur, adresse écrite en
	// majuscules. Bob : invitation expirée. Carl : invitation annulée.
	// Dana : invitation par téléphone seulement, ami avec la même adresse.
	e.appel("POST", "/contacts", anne, map[string]any{"nom": "Léa", "email": "LEA@exemple.org", "perimetre": "navigateur"})
	e.appel("POST", "/contacts", bob, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "perimetre": "navigateur"})
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE invitations SET expire_le = now() - interval '1 second' WHERE navigateur_id = $1", e.id(bob)); err != nil {
		t.Fatal(err)
	}
	e.appel("POST", "/contacts", carl, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "perimetre": "navigateur"})
	_, l := e.liste("GET", "/invitations", carl, nil)
	if code, _ := e.appel("DELETE", "/invitations/"+l[0]["id"].(string), carl, nil); code != 204 {
		t.Fatalf("annulation : %d", code)
	}
	_, kd := e.appel("POST", "/contacts", dana, map[string]any{"nom": "Léa", "telephone": "06 12 34 56 78", "perimetre": "navigateur"})
	if code, _ := e.appel("PATCH", "/contacts/"+kd["id"].(string), dana, map[string]any{"email": "lea@exemple.org"}); code != 200 {
		t.Fatalf("adresse ajoutée : %d", code)
	}

	// Compte créé par e-mail : rien tant que l'adresse n'est pas confirmée.
	n0 := e.courrier.nombre()
	lea := e.compte("lea@exemple.org", "Léa")
	idLea := e.id(lea)
	if n := e.compter("SELECT count(*) FROM acces WHERE ami_id = $1", idLea); n != 0 {
		t.Fatalf("accès avant la confirmation de l'adresse : %d", n)
	}
	lien := e.courrier.texte(n0, "lea@exemple.org", "confirmez")
	if code, r := e.appel("POST", "/compte/verification", "", map[string]any{"jeton": jetonDuTexte(t, lien)}); code != 204 {
		t.Fatalf("confirmation : %d %v", code, r)
	}
	_, recus := e.liste("GET", "/acces?role=ami", lea, nil)
	if len(recus) != 3 || recus[0]["navigateur"].(map[string]any)["nom"] != "Anne" || recus[0]["perimetre"] != "navigateur" {
		t.Fatalf("accès reçus : %v", recus)
	}
	if c := contactParEmail(e, anne, "lea@exemple.org"); c["etatInvitation"] != "acceptee" || c["utilisateurId"] != idLea {
		t.Fatalf("ami d'Anne : %v", c)
	}
	if !strings.Contains(e.courrier.dernier(t, "anne@exemple.org"), "a accepté votre invitation") {
		t.Fatal("copie « nouvel accès » au navigateur absente")
	}
	// Par défaut, les amis partagent les navigations (D-256) : invitation
	// expirée (Bob) ou par téléphone (Dana), l'ami de même adresse est
	// rattaché (RG-CTC-06) et suit les navigations ; invitation annulée
	// (Carl) : rattaché, sans accès.
	for _, j := range []string{bob, carl, dana} {
		_, d := e.liste("GET", "/acces?role=navigateur", j, nil)
		if attendu := map[string]int{bob: 1, carl: 0, dana: 1}[j]; len(d) != attendu {
			t.Fatalf("accès donnés : %d attendu, %v", attendu, d)
		}
		if c := contactParEmail(e, j, "lea@exemple.org"); c["utilisateurId"] != idLea {
			t.Fatalf("ami non rattaché : %v", c)
		}
	}
	if !strings.Contains(e.courrier.dernier(t, "bob@exemple.org"), "votre ami, suit maintenant") {
		t.Fatal("copie « nouvel accès » à Bob absente")
	}

	// Compte créé par Google, adresse vérifiée : accepté dès la création.
	e.appel("POST", "/contacts", anne, map[string]any{"nom": "Max", "email": "max@exemple.org", "perimetre": "navigateur"})
	f := nouveauFournisseurEssai(t)
	e.a.verificateurs["google"] = &verificateurIdentite{nom: "google", emetteurs: []string{"https://accounts.google.com"},
		adresseCles: f.srv.URL, clients: []string{"client-nautilink"}}
	rev := map[string]any{"iss": "https://accounts.google.com", "aud": "client-nautilink", "sub": "g-max",
		"email": "max@exemple.org", "email_verified": true, "name": "Max", "exp": time.Now().Add(time.Hour).Unix()}
	code, s := e.appel("POST", "/sessions", "", map[string]string{"fournisseur": "google", "jetonIdentite": f.jeton(rev),
		"avertissementVersion": versionAvertissement})
	if code != 200 {
		t.Fatalf("compte Google : %d %v", code, s)
	}
	if _, recus := e.liste("GET", "/acces?role=ami", s["jetonAcces"].(string), nil); len(recus) != 1 {
		t.Fatalf("accès du compte Google : %v", recus)
	}
	// Adresse non vérifiée par le fournisseur : rien.
	e.appel("POST", "/contacts", anne, map[string]any{"nom": "Zoé", "email": "zoe@exemple.org", "perimetre": "navigateur"})
	rev["sub"], rev["email"], rev["email_verified"] = "g-zoe", "zoe@exemple.org", false
	code, s = e.appel("POST", "/sessions", "", map[string]string{"fournisseur": "google", "jetonIdentite": f.jeton(rev),
		"avertissementVersion": versionAvertissement})
	if code != 200 {
		t.Fatalf("compte Google non vérifié : %d %v", code, s)
	}
	if _, recus := e.liste("GET", "/acces?role=ami", s["jetonAcces"].(string), nil); len(recus) != 0 {
		t.Fatalf("accès sans adresse vérifiée : %v", recus)
	}
}

// TestCompteRecreeRetrouveSesAmis : un compte supprimé puis recréé à la même
// adresse suit de nouveau les navigations des amis qui l'avaient gardé dans
// leur liste (D-256, RG-CTC-06) ; sauf si l'un d'eux lui avait retiré ses
// accès (RG-PAR-06).
func TestCompteRecreeRetrouveSesAmis(t *testing.T) {
	e := nouvelEssai(t)
	anne := e.compte("anne@exemple.org", "Anne")
	e.verifier("anne@exemple.org")
	lea := e.compte("lea@exemple.org", "Léa")
	e.verifier("lea@exemple.org")
	tom := e.compte("tom@exemple.org", "Tom")
	e.verifier("tom@exemple.org")
	// Anne invite Léa et Tom, qui acceptent : Anne devient leur amie, avec
	// accès à leurs navigations (RG-PAR-14). Tom lui retire ensuite ses accès.
	e.suivre(anne, lea, "lea@exemple.org", "navigateur", "")
	e.suivre(anne, tom, "tom@exemple.org", "navigateur", "")
	idTom := e.id(tom)
	if _, d := e.liste("GET", "/acces?role=navigateur", tom, nil); len(d) != 1 {
		t.Fatalf("accès de Tom à Anne : %v", d)
	} else if code, _ := e.appel("DELETE", "/acces/"+d[0]["id"].(string), tom, nil); code != 204 {
		t.Fatalf("retrait : %d", code)
	}
	// Anne supprime son compte, puis le recrée avec la même adresse.
	if code, r := e.appel("POST", "/compte/suppression", anne, map[string]any{"motDePasse": "motdepasse"}); code != 204 {
		t.Fatalf("suppression : %d %v", code, r)
	}
	n0 := e.courrier.nombre()
	anne = e.compte("anne@exemple.org", "Anne")
	if _, recus := e.liste("GET", "/acces?role=ami", anne, nil); len(recus) != 0 {
		t.Fatalf("accès avant la confirmation de l'adresse : %v", recus)
	}
	lien := e.courrier.texte(n0, "anne@exemple.org", "confirmez")
	if code, r := e.appel("POST", "/compte/verification", "", map[string]any{"jeton": jetonDuTexte(t, lien)}); code != 204 {
		t.Fatalf("confirmation : %d %v", code, r)
	}
	_, recus := e.liste("GET", "/acces?role=ami", anne, nil)
	if len(recus) != 1 || recus[0]["navigateur"].(map[string]any)["nom"] != "Léa" || recus[0]["perimetre"] != "navigateur" {
		t.Fatalf("accès reçus par Anne recréée : %v", recus)
	}
	if !strings.Contains(e.courrier.dernier(t, "lea@exemple.org"), "Anne, votre ami, suit maintenant toutes vos navigations") {
		t.Fatal("copie « nouvel accès » à Léa absente")
	}
	// Pas d'accès en retour : Léa ne suit pas Anne sans l'avoir accepté.
	if _, d := e.liste("GET", "/acces?role=navigateur", anne, nil); len(d) != 0 {
		t.Fatalf("accès donnés par Anne recréée : %v", d)
	}
	if n := e.compter("SELECT count(*) FROM acces WHERE navigateur_id = $1", idTom); n != 0 {
		t.Fatalf("Tom avait retiré ses accès : %d", n)
	}
}
