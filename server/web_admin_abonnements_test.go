package main

import (
	"net/http"
	"strings"
	"testing"
)

// Gestion des abonnements dans l'espace administrateur (RG-ADM-09, D-196).
func TestAbonnementsAdmin(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	e.compte("admin@exemple.org", "Admin")
	jMarin := e.compte("marin@exemple.org", "Marin")
	jAutre := e.compte("autre@exemple.org", "Autre")
	e.confirmerEmail("admin@exemple.org")
	n := e.navigateur()
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	marin, autre := e.id(jMarin), e.id(jAutre)
	fiche := "/nautilink-admin/utilisateurs/" + marin
	actif := func(j string) bool {
		_, q := e.appel("GET", "/quota", j, nil)
		return q["abonnement"].(map[string]any)["actif"] == true
	}

	if rec := n.envoyer("GET", fiche, nil); !strings.Contains(rec.Body.String(), "Aucun abonnement : version gratuite.") ||
		!strings.Contains(rec.Body.String(), "Offrir un abonnement") {
		t.Fatal("fiche sans abonnement")
	}
	// Offrir : 10 ans, reconnu par le quota ; une deuxième fois refusé.
	if rec := n.envoyer("POST", fiche+"/abonnement", map[string]string{"action": "offrir"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("offrir : %d %s", rec.Code, rec.Body.String())
	}
	if !actif(jMarin) {
		t.Fatal("abonnement offert non actif")
	}
	// E-mail bilingue au compte, en copie aux administrateurs (D-316).
	e.courrier.mu.Lock()
	var offert *courrierRecu
	for i := range e.courrier.recus {
		if c := &e.courrier.recus[i]; c.A == "marin@exemple.org" && strings.Contains(c.Sujet, "abonnement offert") {
			offert = c
		}
	}
	e.courrier.mu.Unlock()
	if offert == nil || len(offert.Copie) != 1 || offert.Copie[0] != "admin@exemple.org" ||
		!strings.Contains(offert.Texte, lienTesteurPlay) || !strings.Contains(offert.Texte, lienAppStore) ||
		!strings.Contains(offert.Texte, "Comme promis") || !strings.Contains(offert.Texte, "As promised") {
		t.Fatalf("e-mail de l'abonnement offert : %+v", offert)
	}
	if rec := n.envoyer("POST", fiche+"/abonnement", map[string]string{"action": "offrir"}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("offrir deux fois : %d", rec.Code)
	}
	rec := n.envoyer("GET", fiche, nil)
	if !strings.Contains(rec.Body.String(), "offert par l&#39;équipe NautiLink") || !strings.Contains(rec.Body.String(), "Je confirme la fin de cet abonnement") {
		t.Fatalf("fiche après l'offre : %s", rec.Body.String())
	}

	// Liste : colonne et filtre.
	if rec := n.envoyer("GET", "/nautilink-admin/utilisateurs?abonnement=abonnes", nil); !strings.Contains(rec.Body.String(), "marin@exemple.org") ||
		strings.Contains(rec.Body.String(), "autre@exemple.org") || !strings.Contains(rec.Body.String(), "Jusqu'au") {
		t.Fatal("filtre abonnés")
	}
	if rec := n.envoyer("GET", "/nautilink-admin/utilisateurs?abonnement=gratuits", nil); strings.Contains(rec.Body.String(), "marin@exemple.org") ||
		!strings.Contains(rec.Body.String(), "autre@exemple.org") {
		t.Fatal("filtre version gratuite")
	}
	if code, brut := n.adminAppel("GET", "/admin/utilisateurs?abonnement=abonnes", nil); code != 200 || !strings.Contains(string(brut), `"actif":true`) {
		t.Fatalf("API, filtre : %d %s", code, brut)
	}

	// Modifier toutes les informations.
	modif := map[string]string{"action": "modifier", "canal": "stripe", "debut": "2026-01-01T10:00", "fin": "2036-01-01T10:00", "reference": "cs_essai"}
	if rec := n.envoyer("POST", fiche+"/abonnement", modif); rec.Code != http.StatusSeeOther {
		t.Fatalf("modifier : %d %s", rec.Code, rec.Body.String())
	}
	ab, err := e.a.abonnementAdmin(t.Context(), marin)
	if err != nil || *ab.Canal != "stripe" || ab.Reference != "cs_essai" || ab.Debut.UTC().Format("2006-01-02T15:04") != "2026-01-01T09:00" || ab.Fin.Year() != 2036 {
		t.Fatalf("abonnement modifié : %+v %v", ab, err)
	}
	// Refus : fin avant le début, canal inconnu, référence d'un autre compte.
	for _, mauvais := range []map[string]string{
		{"action": "modifier", "canal": "stripe", "debut": "2026-01-01T10:00", "fin": "2025-01-01T10:00"},
		{"action": "modifier", "canal": "troc", "debut": "2026-01-01T10:00", "fin": "2036-01-01T10:00"},
		{"action": "modifier", "canal": "stripe", "debut": "2026-01-01T10:00", "fin": "2036-01-01T10:00", "reference": "cs_essai", "_autre": "1"},
	} {
		cible := fiche
		if mauvais["_autre"] != "" {
			cible = "/nautilink-admin/utilisateurs/" + autre
		}
		if rec := n.envoyer("POST", cible+"/abonnement", mauvais); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("refus attendu %v : %d", mauvais, rec.Code)
		}
	}

	// Mettre fin : confirmation demandée, puis version gratuite ; un nouvel offre redevient possible.
	if rec := n.envoyer("POST", fiche+"/abonnement", map[string]string{"action": "terminer"}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("fin sans confirmation : %d", rec.Code)
	}
	if rec := n.envoyer("POST", fiche+"/abonnement", map[string]string{"action": "terminer", "confirmation": "oui"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("fin : %d %s", rec.Code, rec.Body.String())
	}
	if actif(jMarin) {
		t.Fatal("abonnement terminé encore actif")
	}
	if rec := n.envoyer("POST", fiche+"/abonnement", map[string]string{"action": "terminer", "confirmation": "oui"}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("fin deux fois : %d", rec.Code)
	}
	if rec := n.envoyer("GET", fiche, nil); !strings.Contains(rec.Body.String(), "Terminé : version gratuite") {
		t.Fatal("état terminé absent de la fiche")
	}

	// Chaque action est tracée.
	_, brut := n.adminAppel("GET", "/admin/journal", nil)
	if strings.Count(string(brut), `"ressource":"abonnements"`) != 3 {
		t.Fatalf("journal : %s", brut)
	}
}
