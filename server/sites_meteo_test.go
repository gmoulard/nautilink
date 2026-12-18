package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestLienSiteMeteo(t *testing.T) {
	p := &positionJSON{Latitude: 47.70123, Longitude: -3.36}
	tout := &lieuJSON{Nom: ptr("Île de Groix"), Position: p}
	for _, c := range []struct {
		adresse, secours string
		lieu             *lieuJSON
		attendu          string
	}{
		{"https://a.fr/x?lat={latitude}&lon={longitude}", "", tout, "https://a.fr/x?lat=47.7012&lon=-3.3600"},
		{"https://a.fr/#9/{latitude}/{longitude}", "", tout, "https://a.fr/#9/47.7012/-3.3600"},
		{"https://a.fr/{commune}", "", tout, "https://a.fr/%C3%8Ele%20de%20Groix"},
		{"https://a.fr/{commune}", "", &lieuJSON{Nom: ptr("A&B/C+{latitude}")}, "https://a.fr/A%26B%2FC%2B%7Blatitude%7D"},
		{"https://a.fr/{commune}", "https://a.fr/mer", &lieuJSON{Position: p}, "https://a.fr/mer"},
		{"https://a.fr/{latitude}", "", nil, "https://a.fr/"},
		{"https://a.fr/fixe", "https://a.fr/mer", nil, "https://a.fr/fixe"},
	} {
		if got := lienSiteMeteo(c.adresse, c.secours, c.lieu); got != c.attendu {
			t.Errorf("%s : %q, attendu %q", c.adresse, got, c.attendu)
		}
	}
}

func TestNormaliserSiteMeteo(t *testing.T) {
	for entree, attendu := range map[string]string{
		" HTTPS://Www.A.fr ":         "https://www.a.fr/",
		"a.fr/Mer?x={latitude}":      "https://a.fr/Mer?x={latitude}",
		"http://a.fr/{commune}#Haut": "http://a.fr/{commune}#Haut",
	} {
		if _, got, err := normaliserSiteMeteo("A", entree); err != nil || got != attendu {
			t.Errorf("%q : %q %v", entree, got, err)
		}
	}
	for _, v := range []string{"", "javascript:alert(1)", "javascript://a.fr/%0aalert(1)", "file:///etc/passwd", "ftp://a.fr/", "localhost",
		"https://moi:mdp@a.fr/", "https://{commune}.fr/", "https://a.fr/a b", "https://", strings.Repeat("a", 500) + ".fr"} {
		if _, got, err := normaliserSiteMeteo("A", v); err == nil {
			t.Errorf("%q accepté : %q", v, got)
		}
	}
	if _, _, err := normaliserSiteMeteo("  ", "https://a.fr"); err == nil {
		t.Error("nom vide accepté")
	}
	if _, _, err := normaliserSiteMeteo(strings.Repeat("é", 61), "https://a.fr"); err == nil {
		t.Error("nom trop long accepté")
	}
}

// TestAdressesInternesRefusees : la vérification ne joint jamais le réseau
// du serveur.
func TestAdressesInternesRefusees(t *testing.T) {
	for ip, publique := range map[string]bool{
		"8.8.8.8": true, "2a00:1450:4007::1": true,
		"127.0.0.1": false, "10.1.2.3": false, "172.17.0.1": false, "192.168.1.1": false, "169.254.169.254": false,
		"100.64.0.1": false, "0.0.0.0": false, "::1": false, "fd00::1": false, "fe80::1": false, "::ffff:192.168.1.1": false,
		"64:ff9b::c0a8:101": false, "224.0.0.1": false, "255.255.255.255": false,
	} {
		if got := adressePubliqueIP(netip.MustParseAddr(ip)); got != publique {
			t.Errorf("%s : %v", ip, got)
		}
	}
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("serveur local joint") }))
	defer s.Close()
	if _, err := clientSitesMeteo().Get(s.URL); err == nil || !strings.Contains(err.Error(), errAdresseInterne.Error()) {
		t.Errorf("adresse locale : %v", err)
	}
}

type fauxSites func(*http.Request) int

func (f fauxSites) RoundTrip(r *http.Request) (*http.Response, error) {
	code := f(r)
	if code == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
}

// TestSitesMeteo : TS-NAV-49, TS-NAV-50, TS-ADM-15 : liste commune, choix
// compté une fois par navigateur, ajout vérifié, page Web, administration.
func TestSitesMeteo(t *testing.T) {
	e := nouvelEssai(t)
	var demandes []string
	e.a.clientSites = &http.Client{Transport: fauxSites(func(r *http.Request) int {
		demandes = append(demandes, r.URL.String())
		switch r.URL.Host {
		case "absent.fr":
			return 404
		case "muet.fr":
			return 0
		}
		return 200
	})}
	paul, lea := e.compte("paul@exemple.org", "Paul"), e.compte("lea@exemple.org", "Léa")

	if code, _ := e.appelBrut("GET", "/sites-meteo", "", nil); code != 401 {
		t.Fatalf("liste sans session : %d", code)
	}
	_, l := e.liste("GET", "/sites-meteo", paul, nil)
	if len(l) != 2 || l[0]["nom"] != "Météo-France" || l[0]["choisi"] != false || l[1]["nom"] != "Météo-France Marine" ||
		l[1]["lien"] != "https://meteofrance.com/meteo-marine" || l[1]["choix"] != 0.0 || l[1]["choisi"] != true {
		t.Fatalf("liste de départ : %v", l)
	}
	mf := l[0]["id"].(string)

	code, x := e.appel("POST", "/sites-meteo", paul, map[string]string{"nom": "Vent", "adresse": "vent.fr/?p={latitude},{longitude}"})
	if code != 201 || x["adresse"] != "https://vent.fr/?p={latitude},{longitude}" || len(demandes) != 1 || demandes[0] != "https://vent.fr/?p=47.7000,-3.3600" {
		t.Fatalf("ajout : %d %v %v", code, x, demandes)
	}
	vent := x["id"].(string)
	// D-435 : à relire par un administrateur, ni listé ni choisi avant.
	if code, _ := e.appelBrut("PUT", "/sites-meteo/"+vent+"/choix", paul, nil); code != 404 || x["aRelire"] != true {
		t.Fatalf("site à relire choisi : %d %v", code, x)
	}
	if _, l := e.liste("GET", "/sites-meteo", paul, nil); len(l) != 2 {
		t.Fatalf("site à relire listé : %v", l)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE sites_meteo SET a_relire = false WHERE id = $1", vent); err != nil {
		t.Fatal(err)
	}
	for adresse, message := range map[string]string{
		"https://absent.fr":                         "code 404",
		"https://muet.fr":                           "ne répond pas",
		"https://VENT.fr/?p={latitude},{longitude}": "déjà dans la liste : « Vent »",
		"javascript:alert(1)":                       "pas valide",
	} {
		if code, r := e.appel("POST", "/sites-meteo", lea, map[string]string{"nom": "X", "adresse": adresse}); code != 422 || !strings.Contains(r["message"].(string), message) {
			t.Errorf("%s : %d %v", adresse, code, r)
		}
	}

	for _, j := range []string{paul, paul, lea} {
		if code, _ := e.appelBrut("POST", "/sites-meteo/"+vent+"/choix", j, nil); code != 204 {
			t.Fatalf("choix : %d", code)
		}
	}
	e.appelBrut("POST", "/sites-meteo/"+mf+"/choix", paul, nil)
	if code, _ := e.appelBrut("POST", "/sites-meteo/00000000-0000-4000-8000-000000000000/choix", paul, nil); code != 404 {
		t.Errorf("site inconnu : %d", code)
	}
	la, lo := cleLieu(47.701, -3.36)
	if _, err := e.a.b.pool.Exec(t.Context(), "INSERT INTO lieux (latitude, longitude, nom) VALUES ($1, $2, 'Lorient')", la, lo); err != nil {
		t.Fatal(err)
	}
	_, l = e.liste("GET", "/sites-meteo?latitude=47.701&longitude=-3.36", lea, nil)
	if len(l) != 3 || l[0]["id"] != vent || l[0]["choix"] != 2.0 || l[0]["lien"] != "https://vent.fr/?p=47.7010,-3.3600" ||
		l[1]["choix"] != 1.0 || l[1]["lien"] != "https://meteofrance.com/recherche/Lorient" ||
		l[0]["choisi"] != false || l[2]["choisi"] != true { // POST …/choix compte sans changer le site du compte
		t.Fatalf("liste rangée : %v", l)
	}

	// TS-NAV-52 : site choisi dans « Paramètres » (PUT), par compte.
	for range 2 {
		if code, _ := e.appelBrut("PUT", "/sites-meteo/"+mf+"/choix", lea, nil); code != 204 {
			t.Fatalf("réglage : %d", code)
		}
	}
	if code, _ := e.appelBrut("PUT", "/sites-meteo/00000000-0000-4000-8000-000000000000/choix", lea, nil); code != 404 {
		t.Errorf("réglage d'un site inconnu : %d", code)
	}
	choisi := func(jeton string) (nom string) {
		_, l := e.liste("GET", "/sites-meteo", jeton, nil)
		for _, s := range l {
			if s["choisi"] == true {
				nom += s["nom"].(string)
			}
		}
		return nom
	}
	if a, b := choisi(lea), choisi(paul); a != "Météo-France" || b != "Météo-France Marine" || e.compter("SELECT choix FROM sites_meteo WHERE id = $1", mf) != 2 {
		t.Errorf("sites choisis : %q, %q", a, b)
	}
	if code, _ := e.appelBrut("GET", "/sites-meteo?latitude=NaN&longitude=1", lea, nil); code != 422 {
		t.Errorf("position illisible : %d", code)
	}

	// Le nombre reste quand un compte est supprimé.
	if _, err := e.a.b.pool.Exec(t.Context(), "DELETE FROM utilisateurs WHERE id = $1", e.id(paul)); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT choix FROM sites_meteo WHERE id = $1", vent); n != 2 {
		t.Errorf("choix après la suppression d'un compte : %d", n)
	}

	// Espace administrateur.
	e.a.cfg.Admins = []string{"lea@exemple.org"}
	e.confirmerEmail("lea@exemple.org")
	n := e.navigateur()
	if rec := n.envoyer("GET", "/nautilink-admin/sites-meteo", nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("administration sans session : %d", rec.Code)
	}
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "lea@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	if p := n.envoyer("GET", "/nautilink-admin/sites-meteo", nil).Body.String(); !strings.Contains(p, "Sites proposés") || !strings.Contains(p, "PredictWind</a> : pas encore essayé") || !strings.Contains(p, "<h2>Vent</h2>") {
		t.Fatal("page « Sites météo » : sites ou sites proposés absents")
	}
	// D-435 : un site à relire, montré avec son auteur, puis accepté.
	if _, err := e.a.b.pool.Exec(t.Context(), "INSERT INTO sites_meteo (nom, adresse, a_relire, createur_id) VALUES ('Brise', 'https://brise.fr/', true, $1)", e.id(lea)); err != nil {
		t.Fatal(err)
	}
	brise := e.texte("SELECT id::text FROM sites_meteo WHERE nom = 'Brise'")
	if p := n.envoyer("GET", "/nautilink-admin/sites-meteo", nil).Body.String(); !strings.Contains(p, "<h2>Brise — à relire</h2>") || !strings.Contains(p, "Ajouté par Léa") {
		t.Fatal("site à relire absent de l'administration")
	}
	if rec := n.envoyer("POST", "/nautilink-admin/sites-meteo/"+brise+"/acceptation", map[string]string{}); rec.Code != http.StatusSeeOther ||
		e.compter("SELECT count(*) FROM sites_meteo WHERE a_relire") != 0 {
		t.Fatalf("acceptation : %d", rec.Code)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "DELETE FROM sites_meteo WHERE id = $1", brise); err != nil {
		t.Fatal(err)
	}
	avant := len(demandes)
	if rec := n.envoyer("POST", "/nautilink-admin/sites-meteo/"+mf, map[string]string{"nom": "MF", "adresse": "https://meteofrance.com/recherche/{commune}"}); rec.Code != http.StatusSeeOther || len(demandes) != avant {
		t.Fatalf("nom seul : %d, %d demandes", rec.Code, len(demandes)-avant)
	}
	if e.compter("SELECT count(*) FROM sites_meteo WHERE nom = 'MF' AND adresse_secours IS NOT NULL") != 1 {
		t.Error("adresse de secours perdue")
	}
	if rec := n.envoyer("POST", "/nautilink-admin/sites-meteo/"+mf, map[string]string{"nom": "MF", "adresse": "https://absent.fr"}); rec.Code != 422 || !strings.Contains(rec.Body.String(), "code 404") {
		t.Fatalf("adresse refusée : %d", rec.Code)
	}
	if rec := n.envoyer("POST", "/nautilink-admin/sites-meteo/"+vent+"/suppression", map[string]string{}); rec.Code != 422 {
		t.Fatalf("suppression sans confirmation : %d", rec.Code)
	}
	if rec := n.envoyer("POST", "/nautilink-admin/sites-meteo/"+vent+"/suppression", map[string]string{"confirmation": "oui"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("suppression : %d", rec.Code)
	}
	if e.compter("SELECT count(*) FROM sites_meteo") != 2 || e.compter("SELECT count(*) FROM sites_meteo_choix WHERE site_id = $1", vent) != 0 {
		t.Error("site ou choix restant")
	}
}

// TestPageMeteoWeb : RG-NAV-45, TS-NAV-52 : « Météo » d'une navigation en
// cours renvoie au site du compte ; choix et ajout dans « Paramètres ».
func TestPageMeteoWeb(t *testing.T) {
	e := nouvelEssai(t)
	code := 200
	e.a.clientSites = &http.Client{Transport: fauxSites(func(*http.Request) int { return code })}
	jeton, bateau, tel := e.marin("paul@exemple.org", "Paul", "Alizé")
	nav, statut, _ := e.naviguer(jeton, bateau, tel, time.Now().Add(-time.Hour), nil)
	if statut != 201 {
		t.Fatalf("démarrage : %d", statut)
	}
	n, chemin := e.webConnecte("paul@exemple.org"), "/nautilink/navigations/"+nav
	if p := n.envoyer("GET", chemin, nil).Body.String(); !strings.Contains(p, `href="`+chemin+`/meteo" target="_blank"`) || !strings.Contains(p, "</svg>Windy</a>") {
		t.Fatal("boutons « Météo » et « Windy » absents")
	}
	ouvre := func(attendu string) {
		t.Helper()
		if rec := n.envoyer("GET", chemin+"/meteo", nil); rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), attendu) {
			t.Fatalf("ouverture : %d %q, attendu %q", rec.Code, rec.Header().Get("Location"), attendu)
		}
	}
	ouvre("https://meteofrance.com/meteo-marine")
	parametres := "/nautilink/parametres"
	if p := n.envoyer("GET", parametres, nil).Body.String(); !strings.Contains(p, "selected>Météo-France Marine (0)</option>") || !strings.Contains(p, ">Météo-France (0)</option>") {
		t.Fatalf("liste de « Paramètres » : %s", p)
	}
	code = 403
	if rec := n.envoyer("POST", parametres+"/meteo/ajout", map[string]string{"nom": "Vent <b>", "adresse": "https://vent.fr/"}); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "code 403") || !strings.Contains(rec.Body.String(), `value="Vent &lt;b&gt;"`) {
		t.Fatalf("site refusé : %d %s", rec.Code, rec.Body.String())
	}
	code = 200
	if rec := n.envoyer("POST", parametres+"/meteo/ajout", map[string]string{"nom": "Vent", "adresse": "https://vent.fr/?{latitude}"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("ajout : %d", rec.Code)
	}
	ouvre("https://meteofrance.com/meteo-marine") // ajouté, pas choisi
	vent := e.texte("SELECT id::text FROM sites_meteo WHERE nom = 'Vent'")
	if rec := n.envoyer("POST", parametres+"/meteo", map[string]string{"site": vent}); rec.Code != http.StatusNotFound {
		t.Fatalf("site à relire choisi : %d", rec.Code) // D-435
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE sites_meteo SET a_relire = false WHERE id = $1", vent); err != nil {
		t.Fatal(err)
	}
	if rec := n.envoyer("POST", parametres+"/meteo", map[string]string{"site": vent}); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != parametres+"?ok=meteo#meteo" {
		t.Fatalf("choix : %d", rec.Code)
	}
	if rec := n.envoyer("POST", parametres+"/meteo", map[string]string{"site": "x"}); rec.Code != http.StatusNotFound {
		t.Errorf("site illisible : %d", rec.Code)
	}
	ouvre("https://vent.fr/")
	ouvre("https://vent.fr/")
	if p := n.envoyer("GET", parametres+"?ok=meteo", nil, "Accept-Language", "en").Body.String(); !strings.Contains(p, "selected>Vent (1)</option>") {
		t.Fatal("site choisi absent de « Paramètres »")
	}
	// Enregistrer les autres paramètres garde le site.
	n.envoyer("POST", parametres, map[string]string{"smsActifs": "on", "frequenceParDefaut": "30"})
	ouvre("https://vent.fr/")
	e.compte("lea@exemple.org", "Léa")
	if rec := e.webConnecte("lea@exemple.org").envoyer("GET", chemin+"/meteo", nil); rec.Code != http.StatusNotFound {
		t.Errorf("navigation d'un autre : %d", rec.Code)
	}
	// Site supprimé : retour au site par défaut, puis à la page de secours.
	if _, err := e.a.b.pool.Exec(t.Context(), "DELETE FROM sites_meteo WHERE id = $1", vent); err != nil {
		t.Fatal(err)
	}
	ouvre("https://meteofrance.com/meteo-marine")
	if _, err := e.a.b.pool.Exec(t.Context(), "DELETE FROM sites_meteo"); err != nil {
		t.Fatal(err)
	}
	ouvre("https://meteofrance.com/meteo-marine")
}

func (e *essai) texte(requete string, args ...any) (v string) {
	e.t.Helper()
	if err := e.a.b.pool.QueryRow(e.t.Context(), requete, args...).Scan(&v); err != nil {
		e.t.Fatal(err)
	}
	return v
}

// TestSitesMeteoProposes : D-341, D-346 : les 21 sites proposés entrent dans la
// liste s'ils répondent 200, sont réessayés une heure plus tard sinon, et ne
// reviennent pas après une suppression.
func TestSitesMeteoProposes(t *testing.T) {
	e := nouvelEssai(t)
	refuse, appels := "www.predictwind.com", 0
	e.a.clientSites = &http.Client{Transport: fauxSites(func(r *http.Request) int {
		appels++
		if r.URL.Host == refuse {
			return 403
		}
		return 200
	})}
	p, err := e.a.sitesProposes(t.Context())
	if err != nil || len(p) != 21 {
		t.Fatalf("%d sites proposés, %v", len(p), err)
	}
	for _, s := range p {
		if _, adresse, err := normaliserSiteMeteo(s.Nom, s.Adresse); err != nil || adresse != s.Adresse {
			t.Errorf("%s : %q %v", s.Nom, adresse, err)
		}
	}
	verifier := func(sites, proposes, demandes int) {
		t.Helper()
		appels = 0
		if err := e.a.verifierSitesProposes(t.Context()); err != nil {
			t.Fatal(err)
		}
		if a, b := e.compter("SELECT count(*) FROM sites_meteo"), e.compter("SELECT count(*) FROM sites_meteo_proposes"); a != sites || b != proposes || appels != demandes {
			t.Fatalf("%d sites, %d proposés, %d appels ; attendu %d, %d, %d", a, b, appels, sites, proposes, demandes)
		}
	}
	verifier(22, 1, 21)
	if r := e.texte("SELECT raison FROM sites_meteo_proposes"); !strings.Contains(r, "code 403") {
		t.Errorf("raison : %q", r)
	}
	verifier(22, 1, 0) // pas avant une heure
	if _, err := e.a.b.pool.Exec(t.Context(), "DELETE FROM sites_meteo WHERE nom = 'Yr'; UPDATE sites_meteo_proposes SET essai_le = now() - interval '61 minutes'"); err != nil {
		t.Fatal(err)
	}
	refuse = ""
	verifier(22, 0, 1)
	if e.compter("SELECT count(*) FROM sites_meteo WHERE nom = 'Yr'") != 0 {
		t.Error("site supprimé revenu")
	}
}
