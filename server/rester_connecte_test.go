package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// cookieRendu : cookie nom posé par la réponse, ou nil.
func cookieRendu(rec *httptest.ResponseRecorder, nom string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == nom {
			return c
		}
	}
	return nil
}

// verifierCookie : cookie persistant (90 jours, 1 heure pour l'administration) si persistant, cookie de
// session (ni Max-Age ni Expires) sinon (D-160).
func verifierCookie(t *testing.T, rec *httptest.ResponseRecorder, nom string, persistant bool, quand string) {
	t.Helper()
	c := cookieRendu(rec, nom)
	if c == nil {
		t.Fatalf("%s : cookie %s absent", quand, nom)
	}
	entete := strings.Join(rec.Result().Header.Values("Set-Cookie"), "\n")
	duree := 90 * 24 * 3600 // Application web (TODO-6.83) ; espace administrateur : 1 heure
	if nom != nomCookie {
		duree = 3600
	}
	if persistant && (c.MaxAge != duree || !strings.Contains(entete, fmt.Sprintf("Max-Age=%d", duree))) {
		t.Fatalf("%s : cookie persistant de %d s attendu : %q", quand, duree, entete)
	}
	if !persistant && (c.MaxAge != 0 || c.RawExpires != "" || strings.Contains(entete, "Max-Age") || strings.Contains(entete, "Expires")) {
		t.Fatalf("%s : cookie de session attendu : %q", quand, entete)
	}
}

func TestResterConnecteWeb(t *testing.T) {
	e := nouvelEssai(t)
	jMobile := e.compte("paul@exemple.org", "Paul")

	// Case « Rester connecté » présente et cochée par défaut.
	n := e.navigateur()
	page := n.envoyer("GET", "/nautilink/connexion", nil).Body.String()
	if !strings.Contains(page, `name="rester" value="oui" checked`) || !strings.Contains(page, "Rester connecté") {
		t.Fatalf("case « Rester connecté » absente ou décochée : %s", page)
	}

	// Cochée : cookie persistant, prolongé à chaque page.
	rec := n.envoyer("POST", "/nautilink/connexion", map[string]string{"email": "paul@exemple.org", "motdepasse": "essai-nautilink", "rester": "oui"})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	verifierCookie(t, rec, nomCookie, true, "connexion cochée")
	verifierCookie(t, n.envoyer("GET", "/nautilink/compte", nil), nomCookie, true, "page, case cochée")

	// Décochée : cookie de session, y compris quand il est prolongé.
	n2 := e.navigateur()
	rec = n2.envoyer("POST", "/nautilink/connexion", map[string]string{"email": "paul@exemple.org", "motdepasse": "essai-nautilink"})
	verifierCookie(t, rec, nomCookie, false, "connexion décochée")
	if rec := n2.envoyer("GET", "/nautilink/compte", nil); rec.Code != http.StatusOK {
		t.Fatalf("page, case décochée : %d", rec.Code)
	} else {
		verifierCookie(t, rec, nomCookie, false, "page, case décochée")
	}
	// Erreur de saisie : la case garde le choix de l'utilisateur.
	if page := e.navigateur().envoyer("POST", "/nautilink/connexion", map[string]string{"email": "paul@exemple.org", "motdepasse": "faux"}).Body.String(); strings.Contains(page, `value="oui" checked`) {
		t.Fatal("case recochée après une erreur alors qu'elle était décochée")
	}

	// 89 jours sans usage : les sessions Web tiennent, la session mobile aussi
	// (90 jours partout, RG-CPT-08, D-412, TODO-6.83).
	vieillir := func(intervalle string) {
		t.Helper()
		if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE sessions SET derniere_utilisation = now() - $1::interval", intervalle); err != nil {
			t.Fatal(err)
		}
	}
	vieillir("89 days")
	for i, nav := range []*navigateurWeb{n, n2} {
		if rec := nav.envoyer("GET", "/nautilink/compte", nil); rec.Code != http.StatusOK {
			t.Fatalf("session Web %d après 89 jours : %d", i, rec.Code)
		}
	}
	// 91 jours sans usage : les sessions Web, cochée ou non, ont expiré.
	vieillir("91 days")
	for i, nav := range []*navigateurWeb{n, n2} {
		rec := nav.envoyer("GET", "/nautilink/compte", nil)
		if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/nautilink/connexion") {
			t.Fatalf("session Web %d après 91 jours : %d", i, rec.Code)
		}
		if nav.cookies[nomCookie] != nil {
			t.Fatalf("session Web %d : cookie non effacé", i)
		}
	}
	_ = jMobile

	// Inscription sur le Web : sans case, comme la case cochée par défaut.
	rec = e.navigateur().envoyer("POST", "/nautilink/inscription", map[string]string{"nom": "Lou", "email": "lou@exemple.org",
		"motdepasse": "essai-nautilink", "avertissement": versionAvertissement})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("inscription : %d %s", rec.Code, rec.Body.String())
	}
	verifierCookie(t, rec, nomCookie, true, "inscription")
}

func TestResterConnecteAdmin(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")

	n := e.navigateur()
	page := n.envoyer("GET", "/nautilink-admin/connexion", nil).Body.String()
	if !strings.Contains(page, `name="rester" value="oui" checked`) || !strings.Contains(page, "Rester connecté") {
		t.Fatalf("case « Rester connecté » absente ou décochée : %s", page)
	}
	rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink", "rester": "oui"})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d %s", rec.Code, rec.Body.String())
	}
	verifierCookie(t, rec, nomCookieAdmin, true, "connexion cochée")
	verifierCookie(t, n.envoyer("GET", "/nautilink-admin/", nil), nomCookieAdmin, true, "page, case cochée")

	n2 := e.navigateur()
	rec = n2.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"})
	verifierCookie(t, rec, nomCookieAdmin, false, "connexion décochée")
	verifierCookie(t, n2.envoyer("GET", "/nautilink-admin/", nil), nomCookieAdmin, false, "page, case décochée")

	vieillir := func(intervalle string) {
		t.Helper()
		if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE sessions_admin SET derniere_utilisation = now() - $1::interval", intervalle); err != nil {
			t.Fatal(err)
		}
	}
	vieillir("59 minutes")
	for i, nav := range []*navigateurWeb{n, n2} {
		if rec := nav.envoyer("GET", "/nautilink-admin/", nil); rec.Code != http.StatusOK {
			t.Fatalf("session admin %d après 59 minutes : %d", i, rec.Code)
		}
	}
	vieillir("61 minutes")
	for i, nav := range []*navigateurWeb{n, n2} {
		if rec := nav.envoyer("GET", "/nautilink-admin/", nil); rec.Code != http.StatusSeeOther ||
			rec.Header().Get("Location") != "/nautilink-admin/connexion" {
			t.Fatalf("session admin %d après 61 minutes : %d", i, rec.Code)
		}
	}
}

// Session de l'Application web vieille de plus de 90 jours pendant une
// navigation en cours : jamais coupée ; la navigation terminée, elle expire
// (RG-CPT-08, DIF-12, TODO-6.83).
func TestSessionWebPendantNavigation(t *testing.T) {
	e := nouvelEssai(t)
	jeton, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	debut := time.Now().Add(-time.Hour).UTC()
	id, code, r := e.naviguer(jeton, bateau, tel, debut, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	web := e.webConnecte("nav@exemple.org")
	vieillir := func() {
		t.Helper()
		if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE sessions SET derniere_utilisation = now() - interval '120 days' WHERE support <> 'mobile'"); err != nil {
			t.Fatal(err)
		}
	}
	vieillir()
	if rec := web.envoyer("GET", "/nautilink/compte", nil); rec.Code != http.StatusOK {
		t.Fatalf("session Web de 120 jours pendant la navigation : %d", rec.Code)
	}
	if c, x := e.appel("PUT", "/navigations/"+id+"/fin", jeton, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(time.Now().UTC())}); c != 200 {
		t.Fatalf("fin : %d %v", c, x)
	}
	vieillir()
	rec := web.envoyer("GET", "/nautilink/compte", nil)
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/nautilink/connexion") {
		t.Fatalf("session Web de 120 jours après la navigation : %d", rec.Code)
	}
}
