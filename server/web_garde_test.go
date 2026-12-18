package main

import (
	"strings"
	"testing"
)

// TestCompteParDefautWebGarde : avec PostgreSQL : TODO-6.82, RG-CPT-18,
// RG-CPT-23, D-412 : première ouverture vers l'avertissement ; compte par
// défaut vide gardé de côté sans question, repris à la déconnexion ; non
// vide : choix « Fusionner » ou « Garder sur cet appareil ».
func TestCompteParDefautWebGarde(t *testing.T) {
	e := nouvelEssai(t)
	e.compte("autre@exemple.org", "Autre")
	web := e.navigateur()
	if rec := web.envoyer("GET", "/nautilink/", nil); rec.Code != 303 || rec.Header().Get("Location") != "/nautilink/sans-compte" {
		t.Fatalf("première ouverture : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if p := web.envoyer("GET", "/nautilink/sans-compte", nil).Body.String(); !strings.Contains(p, "Avertissement") || !strings.Contains(p, `name="site"`) {
		t.Fatal("page de l'avertissement sans défi anti-robot")
	}
	if rec := web.envoyer("GET", "/nautilink/?ok=compte_supprime", nil); rec.Code != 200 {
		t.Fatalf("après suppression : écran de connexion attendu, %d", rec.Code)
	}
	if rec := web.envoyer("POST", "/nautilink/par-defaut", map[string]string{"avertissement": versionAvertissement}); rec.Code != 303 {
		t.Fatalf("création : %d", rec.Code)
	}
	defaut := web.cookies[nomCookie].Value
	// Vide : gardé de côté sans question.
	rec := web.envoyer("POST", "/nautilink/connexion", map[string]string{"email": "autre@exemple.org", "motdepasse": "essai-nautilink", "rester": "oui"})
	if rec.Code != 303 || strings.Contains(rec.Header().Get("Location"), "compte-par-defaut") || web.cookies[nomCookieGarde] == nil {
		t.Fatalf("connexion, compte vide : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	// Déconnexion : le compte par défaut est repris.
	web.envoyer("POST", "/nautilink/deconnexion", nil)
	if c := web.cookies[nomCookie]; c == nil || c.Value != defaut {
		t.Fatal("compte par défaut non repris à la déconnexion")
	}
	// Avec un ami : choix proposé ; « Fusionner » le fait passer.
	if code, r := e.appel("POST", "/contacts", defaut, map[string]any{"nom": "Léa", "telephone": "+33611111111", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	rec = web.envoyer("POST", "/nautilink/connexion", map[string]string{"email": "autre@exemple.org", "motdepasse": "essai-nautilink"})
	if !strings.Contains(rec.Header().Get("Location"), "/nautilink/compte-par-defaut") {
		t.Fatalf("connexion, compte non vide : %s", rec.Header().Get("Location"))
	}
	if p := web.envoyer("GET", rec.Header().Get("Location"), nil).Body.String(); !strings.Contains(p, "Garder sur cet appareil") {
		t.Fatal("page du choix")
	}
	if rec := web.envoyer("POST", "/nautilink/compte-par-defaut", map[string]string{"choix": "fusionner"}); rec.Code != 303 {
		t.Fatalf("fusion : %d", rec.Code)
	}
	var n int
	e.a.b.pool.QueryRow(t.Context(), `SELECT count(*) FROM contacts c JOIN utilisateurs u ON u.id = c.navigateur_id WHERE u.email = 'autre@exemple.org' AND c.nom = 'Léa'`).Scan(&n)
	if n != 1 {
		t.Errorf("ami fusionné : %d", n)
	}
}
