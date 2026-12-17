package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestConnexionAdminGoogle : « Continuer avec Google » de la page de
// connexion de l'espace administrateur (D-375, RG-ADM-07) : adresse garantie
// par Google et dans NAUTILINK_ADMINS acceptée, compte créé s'il n'existe
// pas ; adresse hors de la liste ou non vérifiée refusée, sans session.
func TestConnexionAdminGoogle(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"chef@exemple.org", "pasverifie@exemple.org"}
	cles := nouveauFournisseurEssai(t)
	var revendications map[string]any
	jetons := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("code") != "code-ok" || !strings.HasSuffix(r.Form.Get("redirect_uri"), "/nautilink/connexion/google/retour") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"id_token": cles.jeton(revendications)})
	}))
	t.Cleanup(jetons.Close)

	// Sans Google configuré : pas de bouton.
	if strings.Contains(e.navigateur().envoyer("GET", "/nautilink-admin/connexion", nil).Body.String(), "Continuer avec Google") {
		t.Fatal("bouton Google sans fournisseur configuré")
	}
	e.a.verificateurs["google"] = &verificateurIdentite{nom: "google", emetteurs: []string{"https://accounts.google.com"}, adresseCles: cles.srv.URL, clients: []string{"web-google"}}
	e.a.fournisseursWeb["google"] = &fournisseurWeb{nom: "google", libelle: "Google", autorisation: "https://google.exemple/auth",
		jetons: jetons.URL, client: "web-google", portee: "openid email", secret: func() (string, error) { return "secret", nil }}
	if !strings.Contains(e.navigateur().envoyer("GET", "/nautilink-admin/connexion", nil).Body.String(), `href="/nautilink/connexion/google?admin=1">Continuer avec Google</a>`) {
		t.Fatal("bouton Google absent de la page de connexion de l'espace administrateur")
	}

	// essayer : départ depuis la page admin, retour de Google avec l'adresse donnée.
	essayer := func(email string, verifie bool) (*navigateurWeb, *httptest.ResponseRecorder) {
		t.Helper()
		n := e.navigateur()
		rec := n.envoyer("GET", "/nautilink/connexion/google?admin=1", nil)
		loc, _ := url.Parse(rec.Header().Get("Location"))
		q := loc.Query()
		if rec.Code != 303 || loc.Host != "google.exemple" || q.Get("redirect_uri") != "https://exemple.org/nautilink/connexion/google/retour" {
			t.Fatalf("départ vers Google : %d %s", rec.Code, loc)
		}
		revendications = map[string]any{"iss": "https://accounts.google.com", "aud": "web-google", "sub": "g-" + email,
			"email": email, "email_verified": verifie, "name": "Chef", "nonce": q.Get("nonce"), "exp": time.Now().Add(time.Hour).Unix()}
		return n, n.envoyer("GET", "/nautilink/connexion/google/retour?code=code-ok&state="+q.Get("state"), nil)
	}

	// Adresse dans la liste, sans compte : compte créé, session ouverte.
	n, rec := essayer("Chef@exemple.org", true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `content="0;url=/nautilink-admin/"`) {
		t.Fatalf("connexion admin par Google : %d %s", rec.Code, rec.Body.String())
	}
	if p := n.envoyer("GET", "/nautilink-admin/", nil); p.Code != 200 || !strings.Contains(p.Body.String(), "Tableau de bord") {
		t.Fatalf("espace administrateur après Google : %d", p.Code)
	}
	// Seconde connexion : même compte.
	if _, rec := essayer("chef@exemple.org", true); rec.Code != 200 {
		t.Fatalf("seconde connexion admin par Google : %d %s", rec.Code, rec.Body.String())
	}
	var comptes int
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT count(*) FROM utilisateurs WHERE email = 'chef@exemple.org'").Scan(&comptes); err != nil || comptes != 1 {
		t.Fatalf("comptes chef@exemple.org : %d %v", comptes, err)
	}

	// Refus : hors de la liste, adresse non vérifiée par Google.
	for _, cas := range []struct {
		email   string
		verifie bool
	}{{"intrus@exemple.org", true}, {"pasverifie@exemple.org", false}} {
		n, rec := essayer(cas.email, cas.verifie)
		if rec.Code != 403 || !strings.Contains(rec.Body.String(), "est pas autorisée comme administrateur") {
			t.Fatalf("%s : %d %s", cas.email, rec.Code, rec.Body.String())
		}
		if p := n.envoyer("GET", "/nautilink-admin/", nil); p.Code != 303 {
			t.Fatalf("%s : session ouverte (%d)", cas.email, p.Code)
		}
		var c int
		e.a.b.pool.QueryRow(t.Context(), "SELECT count(*) FROM utilisateurs WHERE email = $1", cas.email).Scan(&c)
		if c != 0 {
			t.Fatalf("%s : compte créé", cas.email)
		}
	}

	// Le flux de l'Application web n'est pas changé : sans admin=1, retour
	// vers l'Application web, pas de session de l'espace administrateur.
	n2 := e.navigateur()
	rec = n2.envoyer("GET", "/nautilink/connexion/google?retour=/nautilink/bateaux", nil)
	loc, _ := url.Parse(rec.Header().Get("Location"))
	revendications["nonce"] = loc.Query().Get("nonce")
	revendications["sub"], revendications["email"], revendications["email_verified"] = "g-chef@exemple.org", "chef@exemple.org", true
	if rec := n2.envoyer("GET", "/nautilink/connexion/google/retour?code=code-ok&state="+loc.Query().Get("state"), nil); rec.Code != 303 || rec.Header().Get("Location") != "/nautilink/bateaux" {
		t.Fatalf("connexion Web : %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if _, ok := n2.cookies[nomCookieAdmin]; ok {
		t.Fatal("session de l'espace administrateur ouverte par la connexion Web")
	}
}
