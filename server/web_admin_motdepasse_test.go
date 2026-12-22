package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Espace administrateur : lien « Mot de passe oublié ? » et mot de passe mis
// par l'administrateur, sur un compte créé par Google (RG-ADM-20).
func TestAdminMotDePasseCompteGoogle(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")

	f := nouveauFournisseurEssai(t)
	e.a.verificateurs["google"] = &verificateurIdentite{nom: "google", emetteurs: []string{"https://accounts.google.com"},
		adresseCles: f.srv.URL, clients: []string{"client-nautilink"}}
	rev := map[string]any{"iss": "https://accounts.google.com", "aud": "client-nautilink", "sub": "g-jc2",
		"email": "jc2@exemple.org", "email_verified": true, "name": "JC", "exp": time.Now().Add(time.Hour).Unix()}
	corps := map[string]string{"fournisseur": "google", "jetonIdentite": f.jeton(rev), "avertissementVersion": versionAvertissement}
	code, s := e.appel("POST", "/sessions", "", corps)
	if code != 200 {
		t.Fatalf("connexion Google : %d %v", code, s)
	}
	jJC := s["jetonAcces"].(string)
	id := e.id(jJC)

	n := e.navigateur()
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion admin : %d", rec.Code)
	}
	if rec := n.envoyer("GET", "/nautilink-admin/utilisateurs/"+id, nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Envoyer le lien « Mot de passe oublié ? »") {
		t.Fatalf("fiche : %d", rec.Code)
	}

	// Lien envoyé, jeton créé, journal écrit.
	if rec := n.envoyer("POST", "/nautilink-admin/utilisateurs/"+id+"/mot-de-passe", map[string]string{"action": "lien"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("lien : %d %s", rec.Code, rec.Body.String())
	}
	jeton := jetonDuTexte(t, e.courrier.dernier(t, "jc2@exemple.org"))
	if e.compter("SELECT count(*) FROM jetons_email WHERE utilisateur_id = $1 AND objet = 'mot_de_passe'", id) != 1 {
		t.Fatal("jeton non créé")
	}
	if code, _ := e.appel("POST", "/compte/mot-de-passe", "", map[string]string{"jeton": jeton, "motDePasse": "choisi-par-jc-2"}); code != 204 {
		t.Fatalf("choix par le lien : %d", code)
	}

	// Mot de passe mis par l'administrateur : trop court refusé, puis accepté.
	if rec := n.envoyer("POST", "/nautilink-admin/utilisateurs/"+id+"/mot-de-passe", map[string]string{"action": "definir", "motdepasse": "court"}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("mot de passe court : %d", rec.Code)
	}
	if rec := n.envoyer("POST", "/nautilink-admin/utilisateurs/"+id+"/mot-de-passe", map[string]string{"action": "definir", "motdepasse": "secret-admin-77"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("mot de passe mis : %d %s", rec.Code, rec.Body.String())
	}
	if code, _ := e.appel("POST", "/sessions", "", map[string]string{"email": "jc2@exemple.org", "motDePasse": "secret-admin-77"}); code != 200 {
		t.Fatalf("connexion par e-mail et mot de passe : %d", code)
	}
	if code, _ := e.appel("GET", "/compte", jJC, nil); code != 401 {
		t.Fatalf("session encore ouverte : %d", code)
	}

	// Journal : deux actions, jamais le mot de passe.
	if e.compter("SELECT count(*) FROM journal_admin WHERE ressource = 'mot_de_passe' AND cible = $1", id) != 2 {
		t.Fatal("journal de l'administration incomplet")
	}
	if e.compter("SELECT count(*) FROM journal_admin WHERE details::text LIKE '%secret-admin-77%' OR cible LIKE '%secret-admin-77%'") != 0 {
		t.Fatal("mot de passe écrit au journal")
	}
}
