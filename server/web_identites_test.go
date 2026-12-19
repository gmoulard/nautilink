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

// TestRenduFournisseursWeb : boutons « Continuer avec Google » et
// « Continuer avec Apple » seulement quand le fournisseur est configuré.
func TestRenduFournisseursWeb(t *testing.T) {
	d := &donneesPage{Base: "/nautilink", F: map[string]string{}}
	for _, page := range []string{"connexion.html", "inscription.html"} {
		if s := rendu(t, page, d); strings.Contains(s, "Continuer avec") {
			t.Errorf("%s : bouton sans fournisseur configuré", page)
		}
	}
	d.ConnexionGoogle, d.ConnexionApple, d.Retour = true, true, "/nautilink/bateaux"
	for _, page := range []string{"connexion.html", "inscription.html"} {
		s := rendu(t, page, d)
		for _, attendu := range []string{`href="/nautilink/connexion/google?retour=%2fnautilink%2fbateaux">Continuer avec Google</a>`,
			`href="/nautilink/connexion/apple?retour=%2fnautilink%2fbateaux">Continuer avec Apple</a>`, `<span>ou</span>`} {
			if !strings.Contains(s, attendu) {
				t.Errorf("%s : %q absent", page, attendu)
			}
		}
	}
	if len(fournisseursWebDe(config{GoogleWebClient: "c"})) != 0 || len(fournisseursWebDe(config{GoogleWebClient: "c", GoogleWebSecret: "s"})) != 1 {
		t.Error("Google : identifiant et secret tous deux requis")
	}
	if nomApple(`{"name":{"firstName":"Léa","lastName":"Marin"},"email":"lea@exemple.org"}`) != "Léa Marin" || nomApple("") != "" {
		t.Error("nom donné par Apple")
	}
}

// TestConnexionWebFournisseurs : avec PostgreSQL et de faux fournisseurs :
// départ vers le fournisseur (état, nonce), retour avec le code (Google en
// GET, Apple par un formulaire de son site), premier compte avec
// l'avertissement à accepter, connexion suivante directe, état ou nonce faux
// refusés, adresse d'un compte existant rattachée si elle est vérifiée
// (RG-CPT-02, RG-CPT-06, RG-CPT-11, TODO-6.22).
func TestConnexionWebFournisseurs(t *testing.T) {
	e := nouvelEssai(t)
	cles := nouveauFournisseurEssai(t)
	var revendications map[string]any // jeton rendu par le faux fournisseur
	jetons := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("code") != "code-ok" || r.Form.Get("client_secret") != "secret" || r.Form.Get("grant_type") != "authorization_code" ||
			!strings.HasSuffix(r.Form.Get("redirect_uri"), "/nautilink/connexion/"+r.Form.Get("client_id")[4:]+"/retour") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"id_token": cles.jeton(revendications)})
	}))
	t.Cleanup(jetons.Close)
	for _, f := range []struct{ nom, emetteur string }{{"google", "https://accounts.google.com"}, {"apple", "https://appleid.apple.com"}} {
		e.a.verificateurs[f.nom] = &verificateurIdentite{nom: f.nom, emetteurs: []string{f.emetteur}, adresseCles: cles.srv.URL, clients: []string{"web-" + f.nom}}
		e.a.fournisseursWeb[f.nom] = &fournisseurWeb{nom: f.nom, libelle: strings.ToUpper(f.nom[:1]) + f.nom[1:],
			autorisation: "https://" + f.nom + ".exemple/auth", jetons: jetons.URL, client: "web-" + f.nom, portee: "openid email",
			formPost: f.nom == "apple", secret: func() (string, error) { return "secret", nil }}
	}
	if !strings.Contains(e.navigateur().envoyer("GET", "/nautilink/connexion", nil).Body.String(), "Continuer avec Google") {
		t.Fatal("bouton Google absent de la page de connexion")
	}
	// depart : état et nonce envoyés au fournisseur.
	depart := func(n *navigateurWeb, f string) (etat, nonce string) {
		t.Helper()
		rec := n.envoyer("GET", "/nautilink/connexion/"+f+"?retour=/nautilink/bateaux", nil)
		loc, _ := url.Parse(rec.Header().Get("Location"))
		q := loc.Query()
		if rec.Code != 303 || loc.Host != f+".exemple" || q.Get("client_id") != "web-"+f || q.Get("redirect_uri") != "https://exemple.org/nautilink/connexion/"+f+"/retour" ||
			q.Get("state") == "" || q.Get("nonce") == "" || (f == "apple") != (q.Get("response_mode") == "form_post") {
			t.Fatalf("départ vers %s : %d %s", f, rec.Code, loc)
		}
		return q.Get("state"), q.Get("nonce")
	}
	rev := func(sujet, email string, verifie any, nonce, emetteur, aud string) map[string]any {
		return map[string]any{"iss": emetteur, "aud": aud, "sub": sujet, "email": email, "email_verified": verifie,
			"name": "Voile", "nonce": nonce, "exp": time.Now().Add(time.Hour).Unix()}
	}

	// Google, premier compte : avertissement à accepter, puis connecté.
	n := e.navigateur()
	etat, nonce := depart(n, "google")
	revendications = rev("g-1", "voile@exemple.org", true, nonce, "https://accounts.google.com", "web-google")
	rec := n.envoyer("GET", "/nautilink/connexion/google/retour?code=code-ok&state="+etat, nil)
	suite := rec.Header().Get("Location")
	if rec.Code != 303 || !strings.HasPrefix(suite, "/nautilink/connexion/google/suite?cle=") {
		t.Fatalf("retour de Google : %d %q", rec.Code, suite)
	}
	page := n.envoyer("GET", suite, nil).Body.String()
	if !strings.Contains(page, "Continuer avec Google") || !strings.Contains(page, `name="avertissement"`) {
		t.Fatalf("page de l'avertissement : %s", page)
	}
	cle := strings.TrimPrefix(suite, "/nautilink/connexion/google/suite?cle=")
	if rec := n.envoyer("POST", "/nautilink/connexion/google/suite", map[string]string{"cle": cle}); rec.Code != 422 {
		t.Fatalf("sans l'avertissement : %d", rec.Code)
	}
	rec = n.envoyer("POST", "/nautilink/connexion/google/suite", map[string]string{"cle": cle, "avertissement": versionAvertissement})
	if rec.Code != 303 || rec.Header().Get("Location") != "/nautilink/bateaux" {
		t.Fatalf("création du compte : %d %q %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	if p := n.envoyer("GET", "/nautilink/compte", nil); p.Code != 200 || !strings.Contains(p.Body.String(), "voile@exemple.org") {
		t.Fatalf("connecté après Google : %d", p.Code)
	}
	// Connexion suivante : directe.
	n2 := e.navigateur()
	etat, nonce = depart(n2, "google")
	revendications = rev("g-1", "voile@exemple.org", true, nonce, "https://accounts.google.com", "web-google")
	if rec := n2.envoyer("GET", "/nautilink/connexion/google/retour?code=code-ok&state="+etat, nil); rec.Code != 303 || rec.Header().Get("Location") != "/nautilink/bateaux" {
		t.Fatalf("seconde connexion Google : %d %q", rec.Code, rec.Header().Get("Location"))
	}
	// État faux, nonce faux, connexion annulée : erreur affichée, pas de session.
	for _, cas := range []struct{ nom, requete, nonce string }{
		{"état faux", "code=code-ok&state=faux", ""},
		{"nonce faux", "code=code-ok&state=", "autre"},
		{"annulée", "error=access_denied&state=", ""},
	} {
		n3 := e.navigateur()
		etat, nonce := depart(n3, "google")
		if cas.nonce != "" {
			nonce = cas.nonce
		}
		revendications = rev("g-1", "voile@exemple.org", true, nonce, "https://accounts.google.com", "web-google")
		q := cas.requete
		if strings.HasSuffix(q, "state=") {
			q += etat
		}
		rec := n3.envoyer("GET", "/nautilink/connexion/google/retour?"+q, nil)
		page := n3.envoyer("GET", rec.Header().Get("Location"), nil).Body.String()
		if !strings.Contains(page, `class="erreur"`) || strings.Contains(page, `name="avertissement"`) {
			t.Fatalf("%s : %s", cas.nom, page)
		}
		if p := n3.envoyer("GET", "/nautilink/compte", nil); p.Code != 303 {
			t.Fatalf("%s : session ouverte (%d)", cas.nom, p.Code)
		}
	}
	// Apple, par un formulaire envoyé de son site, avec l'adresse vérifiée
	// d'un compte existant : rattachée (RG-CPT-11).
	e.compte("pris@exemple.org", "Pris")
	n4 := e.navigateur()
	etat, nonce = depart(n4, "apple")
	revendications = rev("a-1", "pris@exemple.org", "true", nonce, "https://appleid.apple.com", "web-apple")
	rec = n4.envoyer("POST", "/nautilink/connexion/apple/retour", map[string]string{"code": "code-ok", "state": etat,
		"user": `{"name":{"firstName":"Léa","lastName":"Marin"}}`}, "Origin", "https://appleid.apple.com", "Sec-Fetch-Site", "cross-site")
	if rec.Code != 303 || rec.Header().Get("Location") != "/nautilink/bateaux" {
		t.Fatalf("retour d'Apple : %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if p := n4.envoyer("GET", "/nautilink/compte", nil); p.Code != 200 || !strings.Contains(p.Body.String(), "pris@exemple.org") {
		t.Fatalf("compte rattaché : %d", p.Code)
	}
	// Fournisseur non configuré : rien.
	delete(e.a.fournisseursWeb, "apple")
	if rec := e.navigateur().envoyer("GET", "/nautilink/connexion/apple", nil); rec.Code != 404 {
		t.Fatalf("Apple non configuré : %d", rec.Code)
	}
}

// TestRetourAppleAndroid : le formulaire d'Apple est renvoyé à l'application
// Android par une adresse intent:// (RG-CPT-02, D-263), sans base de données.
func TestRetourAppleAndroid(t *testing.T) {
	a := &app{cfg: config{GooglePlayPaquet: "fr.nautilink.nautilink"}}
	mux := http.NewServeMux()
	a.routesWebIdentites(mux, "/nautilink")
	corps := url.Values{"code": {"c1"}, "id_token": {"a.b.c"}, "state": {"e&1"}}
	req := httptest.NewRequest(http.MethodPost, "/nautilink/connexion/apple/android", strings.NewReader(corps.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	attendu := "intent://callback?code=c1&id_token=a.b.c&state=e%261#Intent;package=fr.nautilink.nautilink;scheme=signinwithapple;end"
	if rec.Code != http.StatusTemporaryRedirect || rec.Header().Get("Location") != attendu {
		t.Fatalf("retour : %d %q", rec.Code, rec.Header().Get("Location"))
	}
	req = httptest.NewRequest(http.MethodGet, "/nautilink/connexion/apple/android", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code == http.StatusTemporaryRedirect {
		t.Error("GET accepté")
	}
	// Roadlink (D-423) : même formulaire, rendu à son paquet.
	req = httptest.NewRequest(http.MethodPost, "/nautilink/connexion/apple/android/roadlink", strings.NewReader(corps.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	attendu = "intent://callback?code=c1&id_token=a.b.c&state=e%261#Intent;package=org.moulard.roadlink;scheme=signinwithapple;end"
	if rec.Code != http.StatusTemporaryRedirect || rec.Header().Get("Location") != attendu {
		t.Fatalf("retour Roadlink : %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

// TestDepartFournisseurAdressePublique : parti d'une autre adresse du serveur,
// le départ vers Google repasse par l'adresse publique, où le fournisseur
// reviendra avec le cookie d'état (D-306) ; sur l'adresse publique, départ
// direct vers Google.
func TestDepartFournisseurAdressePublique(t *testing.T) {
	h := nouveauRouteur(config{Chemin: "/nautilink", AdressePublique: "https://app.exemple.org/nautilink",
		GoogleWebClient: "web-google", GoogleWebSecret: "secret"}, &base{})
	req := httptest.NewRequest("GET", "/nautilink/connexion/google?retour=/nautilink/bateaux", nil)
	req.Host = "nautilink.autre.exemple"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if loc := rec.Header().Get("Location"); rec.Code != 303 || loc != "https://app.exemple.org/nautilink/connexion/google?retour=%2Fnautilink%2Fbateaux" {
		t.Fatalf("autre adresse : %d %q", rec.Code, loc)
	}
	req = httptest.NewRequest("GET", "/nautilink/connexion/google?retour=/nautilink/bateaux", nil)
	req.Host = "app.exemple.org"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if loc := rec.Header().Get("Location"); rec.Code != 303 || !strings.HasPrefix(loc, "https://accounts.google.com/") || len(rec.Result().Cookies()) == 0 {
		t.Fatalf("adresse publique : %d %q", rec.Code, loc)
	}
}
