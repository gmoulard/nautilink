package main

import (
	"net/http"
	"strings"
	"testing"
)

// TestReglagesAdmins : avec PostgreSQL : liste blanche des administrateurs
// gardée en base et modifiée dans « Réglages » (RG-ADM-18, D-376) : une
// adresse ajoutée donne l'accès, retirée le retire ; les adresses de
// NAUTILINK_ADMINS sont montrées sans « Retirer » ; adresse invalide, déjà
// dans la liste ou sa propre adresse refusées.
func TestReglagesAdmins(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.compte("admin@exemple.org", "Admin")
	e.compte("tom@exemple.org", "Tom")
	e.confirmerEmail("admin@exemple.org")
	e.confirmerEmail("tom@exemple.org")

	connexion := func(email string) (*navigateurWeb, int) {
		n := e.navigateur()
		rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": email, "motdepasse": "essai-nautilink"})
		return n, rec.Code
	}
	n, code := connexion("admin@exemple.org")
	if code != http.StatusSeeOther {
		t.Fatalf("connexion admin : %d", code)
	}
	if _, code := connexion("tom@exemple.org"); code != http.StatusUnauthorized {
		t.Fatalf("tom avant l'ajout : %d", code)
	}
	page := n.envoyer("GET", "/nautilink-admin/reglages", nil).Body.String()
	if !strings.Contains(page, "Administrateurs") || !strings.Contains(page, "admin@exemple.org") || strings.Contains(page, `/reglages/admins/suppression`) {
		t.Fatalf("carte « Administrateurs » : %s", page)
	}

	// Ajout : accès donné aussitôt, majuscules sans effet.
	if rec := n.envoyer("POST", "/nautilink-admin/reglages/admins", map[string]string{"email": " Tom@Exemple.org "}); rec.Code != http.StatusSeeOther {
		t.Fatalf("ajout : %d %s", rec.Code, rec.Body.String())
	}
	nTom, code := connexion("tom@exemple.org")
	if code != http.StatusSeeOther {
		t.Fatalf("tom après l'ajout : %d", code)
	}
	page = n.envoyer("GET", "/nautilink-admin/reglages", nil).Body.String()
	if !strings.Contains(page, "tom@exemple.org") || !strings.Contains(page, `name="email" value="tom@exemple.org"`) {
		t.Fatalf("tom dans la liste, avec « Retirer » : %s", page)
	}

	// Refus : invalide, déjà dans la liste (base ou variable), sa propre adresse.
	for _, c := range []struct{ chemin, email string }{
		{"/reglages/admins", "pas une adresse"},
		{"/reglages/admins", "tom@exemple.org"},
		{"/reglages/admins", "admin@exemple.org"},
	} {
		if rec := n.envoyer("POST", "/nautilink-admin"+c.chemin, map[string]string{"email": c.email}); rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s %q : %d", c.chemin, c.email, rec.Code)
		}
	}
	if rec := nTom.envoyer("POST", "/nautilink-admin/reglages/admins/suppression", map[string]string{"email": "tom@exemple.org"}); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("retirer sa propre adresse : %d", rec.Code)
	}

	// Retrait : accès retiré aussitôt, session ouverte comprise.
	if rec := n.envoyer("POST", "/nautilink-admin/reglages/admins/suppression", map[string]string{"email": "tom@exemple.org"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("retrait : %d %s", rec.Code, rec.Body.String())
	}
	if rec := nTom.envoyer("GET", "/nautilink-admin/", nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("session de tom après le retrait : %d", rec.Code)
	}
	var traces int
	e.a.b.pool.QueryRow(t.Context(), "SELECT count(*) FROM journal_admin WHERE ressource = 'reglages' AND cible = 'admins'").Scan(&traces)
	if traces != 2 {
		t.Fatalf("actions tracées : %d", traces)
	}
}
