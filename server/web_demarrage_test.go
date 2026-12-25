package main

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestDemarrageWebFormulaire : RG-WEB-05, RG-WEB-07 : position et décalage
// remplis par static/conduite.js, absents sans JavaScript.
func TestDemarrageWebFormulaire(t *testing.T) {
	if v := decalageWeb("60"); v == nil || *v != 60 {
		t.Errorf("decalageWeb(60) = %v", v)
	}
	for _, s := range []string{"", "abc", "900", "-900"} {
		if decalageWeb(s) != nil {
			t.Errorf("decalageWeb(%q) non nul", s)
		}
	}
	h := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	r := formulaireEssai(url.Values{"latitude": {"47.7"}, "longitude": {"-3.36"}, "precision": {"12"}})
	if p := positionWeb(r, h); p == nil || p.Latitude != 47.7 || p.Longitude != -3.36 || *p.PrecisionMetres != 12 || !p.HeureAcquisition.Equal(h) {
		t.Errorf("positionWeb : %+v", p)
	}
	// RG-NAV-51 : vitesse et route du navigateur Internet, quand il les donne
	r = formulaireEssai(url.Values{"latitude": {"47.7"}, "longitude": {"-3.36"}, "vitesseNoeuds": {"4.86"}, "routeDegres": {"90"}})
	if p := positionWeb(r, h); p == nil || p.VitesseNoeuds == nil || *p.VitesseNoeuds != 4.86 || p.RouteDegres == nil || *p.RouteDegres != 90 {
		t.Errorf("positionWeb avec vitesse et route : %+v", p)
	}
	if p := positionWeb(formulaireEssai(url.Values{"latitude": {"47.7"}, "longitude": {"-3.36"}, "vitesseNoeuds": {""}}), h); p == nil || p.VitesseNoeuds != nil || p.RouteDegres != nil {
		t.Errorf("positionWeb sans vitesse : %+v", p)
	}
	if positionWeb(formulaireEssai(url.Values{"latitude": {""}}), h) != nil {
		t.Error("sans position : position non nulle")
	}
	r = formulaireEssai(url.Values{"bateauId": {"b1"}, "personnesABord": {"3"}, "destination": {" Glénan "},
		"chefDeBord": {"Paul"}, "email": {"11111111-0000-4000-8000-000000000001", "pas-un-uuid", "11111111-0000-4000-8000-000000000001"}})
	d := demarrageWeb(r, "Paul", h)
	if !d.web || d.BateauID != "b1" || d.FrequenceMinutes != 5 || d.PersonnesABord != 3 || d.Destination.Texte != "Glénan" ||
		d.ChefDeBord != nil || len(*d.PersonnesAlertees) != 1 || d.Debut.Type != "debut" || d.Debut.Origine != "web" || d.Debut.Position != nil {
		t.Errorf("demarrageWeb : %+v", d)
	}
	r = formulaireEssai(url.Values{"chefDeBord": {"Léa"}})
	if d := demarrageWeb(r, "Paul", h); d.ChefDeBord == nil || *d.ChefDeBord != "Léa" || len(*d.PersonnesAlertees) != 0 {
		t.Errorf("chef de bord et aucune personne cochée : %+v", d)
	}
}

// TestRenduDemarrage : écran de démarrage (RG-NAV-25, RG-NAV-27, RG-NAV-35,
// RG-SOS-14, RG-ECO-04) et formulaires de conduite (RG-WEB-05, RG-JRN-11).
func TestRenduDemarrage(t *testing.T) {
	dd := donneesDemarrage{Bateaux: []bateauJSON{{ID: "b1", Nom: "Alizé"}, {ID: "b2", Nom: "Mistral"}}, BateauID: "b2",
		PersonnesABord: 2, ChefDeBord: "Paul", Nombres: []int{1, 2, 3},
		Personnes: []personneAlertee{{ID: "c1", Nom: "Léa", Cochee: true}, {ID: "c2", Nom: "Marc", Sos: true, Cochee: true, SansEmail: true, AvecTelephone: true, Sms: true}}}
	page := rendu(t, "demarrer.html", &donneesPage{Base: "/nautilink", Connecte: true, EmailVerifie: true, D: dd})
	for _, attendu := range []string{"<h1>Démarrer navigation</h1>", `class="avec-position"`, `name="latitude"`, `name="decalage"`,
		`<option value="b2" selected>Mistral`, `value="Paul"`, `<select id="personnesABord" name="personnesABord" required>`, `<option value="2" selected>2</option>`,
		`value="c2" checked data-sos`, "aucune adresse connue", "<summary>Ajouter un ami</summary>", "Amis alertés</h2>",
		`name="nouvelAmiEmail"`, `formaction="/nautilink/demarrer/ami" formnovalidate>Ajouter l'ami</button>`, "la page ouvre chaque SMS prérempli", `name="sms"`, "Le SOS et l'alerte de retard partent toujours à tous les amis",
		"tant que la page de la navigation reste ouverte", ">Début de navigation</button>", "/nautilink/static/conduite.js"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("démarrage : %q absent", attendu)
		}
	}
	if strings.Contains(page, " style=") || strings.Contains(page, "onclick") || strings.Contains(page, "<script>") {
		t.Error("démarrage : script ou style en ligne, refusé par la politique de sécurité")
	}
	if strings.Contains(page, "Aucun SMS") || strings.Contains(page, "sans-sos") || strings.Contains(page, `max="999"`) {
		t.Error("démarrage : « Aucun SMS » ou avertissement « Aucun ami coché » (D-280, D-313) ou champ libre des personnes à bord")
	}
	// Liste d'amis vide seulement : personne ne recevrait le SOS (D-353).
	const sansAmi = "Aucun ami dans votre liste : personne ne recevra votre alerte SOS."
	if strings.Contains(page, sansAmi) {
		t.Error("démarrage : « Aucun ami dans votre liste » avec des amis")
	}
	dd.Personnes = nil
	if p := rendu(t, "demarrer.html", &donneesPage{Base: "/nautilink", Connecte: true, EmailVerifie: true, D: dd}); !strings.Contains(p, sansAmi) {
		t.Error("démarrage sans ami : avertissement SOS absent")
	}
	if !strings.Contains(page, `id="choix-debut" hidden`) || strings.Contains(page, "refus-demarrage") {
		t.Error("premier affichage : choix de la position ouvert ou refus affiché")
	}
	// Démarrage refusé par le serveur avec une position choisie sur la
	// carte (RG-WEB-05) : refus près des boutons, choix ouvert, position
	// gardée.
	refuse := dd
	refuse.PositionChoisie = &positionJSON{Latitude: 48.17554, Longitude: 1.17081, ChoisieSurCarte: true}
	page = rendu(t, "demarrer.html", &donneesPage{Base: "/nautilink", Connecte: true, EmailVerifie: true, Erreur: "Une navigation est déjà en cours.", D: refuse})
	for _, attendu := range []string{`id="refus-demarrage" role="alert">Une navigation est déjà en cours.`, `id="choix-debut" >`,
		`value="48.17554"`, `value="1.17081"`} {
		if !strings.Contains(page, attendu) {
			t.Errorf("démarrage refusé : %q absent", attendu)
		}
	}
	if page := rendu(t, "demarrer.html", &donneesPage{Base: "/nautilink", Connecte: true, EmailVerifie: true, D: donneesDemarrage{}}); !strings.Contains(page, "Aucun bateau dans votre compte") {
		t.Error("sans bateau : message absent")
	}
	if page := rendu(t, "demarrer.html", &donneesPage{Base: "/nautilink", Connecte: true, D: dd}); !strings.Contains(page, "Confirmez d'abord votre adresse") {
		t.Error("adresse non confirmée : message absent")
	}

	enCours := donneesNavEssai(true, true)
	page = rendu(t, "navigation.html", enCours)
	for _, attendu := range []string{">Position</button>", ">SOS - Mayday</a>", `/navigations/11111111-0000-4000-8000-000000000001/incident"><svg`, `</svg>PAN - Incident</a>`,
		`id="positions-auto"`, `data-frequence="0"`, "/nautilink/static/conduite.js", "/position", `id="vitesse-graphe"`, `id="route-boussole"`,
		"En arrière-plan ou écran éteint, les positions automatiques peuvent s"} { // D-417
		if !strings.Contains(page, attendu) {
			t.Errorf("conduite : %q absent", attendu)
		}
	}
	nav := enCours.D.(donneesNavigation)
	nav.AvecTelephone = true
	enCours.D = nav
	// RG-NAV-39, D-414 : la page envoie aussi ses positions automatiques.
	if page := rendu(t, "navigation.html", enCours); !strings.Contains(page, `id="positions-auto"`) || !strings.Contains(page, "Le téléphone associé au bateau envoie") {
		t.Error("navigation rattachée au téléphone : positions automatiques du Web absentes")
	}
	if page := rendu(t, "navigation.html", donneesNavEssai(false, true)); strings.Contains(page, "conduite.js") {
		t.Error("ami : script de conduite chargé")
	}
	if page := rendu(t, "tableau.html", &donneesPage{Base: "/nautilink", Connecte: true, D: donneesTableau{}}); !strings.Contains(page, `href="/nautilink/demarrer"`) {
		t.Error("tableau de bord : « Démarrer navigation » absent")
	}
	rec := requete(t, nouveauRouteur(config{Chemin: "/nautilink"}, &base{}), "/nautilink/static/conduite.js")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "geolocation") {
		t.Errorf("conduite.js : %d", rec.Code)
	}
}

// TestDemarrageWeb : avec PostgreSQL : TS-WEB-05 à TS-WEB-07 : démarrage
// depuis l'Application web sans téléphone, positions, reprise par le
// téléphone associé, incident, fin et SOS avec position.
func TestDemarrageWeb(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Paul", "Alizé")
	code, k := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Marc", "telephone": "06 99 88 77 66", "email": "marc@exemple.org", "inviter": false})
	if code != 201 {
		t.Fatalf("ami : %d %v", code, k)
	}
	marc := k["id"].(string)
	lea := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, lea, "lea@exemple.org", "navigateur", "")
	web := e.webConnecte("nav@exemple.org")

	// Compte sans bateau : « Mon bateau » (voilier) créé d'office, puis
	// l'écran de démarrage (RG-NAV-34, D-294).
	e.confirmerEmail("lea@exemple.org")
	webLea := e.webConnecte("lea@exemple.org")
	if page := webLea.envoyer("GET", "/nautilink/demarrer", nil).Body.String(); !strings.Contains(page, "Mon bateau") || !strings.Contains(page, "Début de navigation") {
		t.Fatalf("démarrage sans bateau : %s", page)
	}
	webLea.envoyer("GET", "/nautilink/demarrer", nil)
	if n := e.compter("SELECT count(*) FROM bateaux b JOIN utilisateurs u ON u.id = b.proprietaire_id WHERE u.email = 'lea@exemple.org' AND b.nom = 'Mon bateau' AND b.type = 'voilier'"); n != 1 {
		t.Fatalf("bateau par défaut : %d", n)
	}

	page := web.envoyer("GET", "/nautilink/demarrer", nil).Body.String()
	for _, attendu := range []string{"Alizé", "Marc", `value="` + marc + `"`, `value="Paul"`, "Début de navigation"} {
		if !strings.Contains(page, attendu) {
			t.Fatalf("écran de démarrage : %q absent", attendu)
		}
	}
	if strings.Count(page, `name="email"`) != 2 { // les deux amis
		t.Fatalf("écran de démarrage : personnes alertées : %s", page)
	}
	rec := web.envoyer("POST", "/nautilink/demarrer", map[string]string{"bateauId": bateau, "personnesABord": "3",
		"chefDeBord": "Paul", "destination": "Glénan", "email": marc, "latitude": "47.7", "longitude": "-3.36", "precision": "15", "decalage": "60"})
	if rec.Code != 303 || !strings.HasSuffix(rec.Header().Get("Location"), "?ok=demarree") {
		t.Fatalf("démarrage : %d %s", rec.Code, rec.Body.String())
	}
	id := strings.TrimSuffix(strings.TrimPrefix(rec.Header().Get("Location"), "/nautilink/navigations/"), "?ok=demarree")
	_, n := e.appel("GET", "/navigations/"+id, nav, nil)
	if n["etat"] != "en_cours" || n["chefDeBord"] != "Paul" || n["personnesABord"] != 3.0 || n["frequenceMinutes"] != 5.0 || n["nom"] != "Alizé — Glénan" {
		t.Fatalf("navigation démarrée : %v", n)
	}
	if e.compter("SELECT count(*) FROM navigations WHERE id = $1 AND appareil_id IS NULL AND decalage_minutes = 60 AND personnes_alertees = ARRAY[$2::uuid]", id, marc) != 1 {
		t.Fatal("navigation sans téléphone, fuseau du navigateur Internet et personne cochée attendus")
	}
	if e.compter("SELECT count(*) FROM evenements WHERE navigation_id = $1 AND type = 'debut' AND origine = 'web' AND latitude = 47.7", id) != 1 {
		t.Fatal("début sans la position du navigateur Internet")
	}
	// Un bateau, une navigation en cours (RG-NAV-03).
	if rec := web.envoyer("POST", "/nautilink/demarrer", map[string]string{"bateauId": bateau, "personnesABord": "1"}); rec.Code != 409 ||
		!strings.Contains(rec.Body.String(), "déjà en cours") {
		t.Fatalf("second démarrage : %d", rec.Code)
	}

	base := "/nautilink/navigations/" + id
	if rec := web.envoyer("POST", base+"/position", map[string]string{"type": "position_automatique", "latitude": "47.71", "longitude": "-3.37", "decalage": "60"}); rec.Code != 204 {
		t.Fatalf("position automatique : %d", rec.Code)
	}
	if rec := web.envoyer("POST", base+"/position", map[string]string{"type": "position_automatique"}); rec.Code != 422 {
		t.Fatalf("position automatique sans position : %d", rec.Code)
	}
	if rec := web.envoyer("POST", base+"/position", map[string]string{}); rec.Code != 422 || !strings.Contains(rec.Body.String(), "Position indisponible") {
		t.Fatalf("« Position » sans position : %d", rec.Code)
	}
	if rec := web.envoyer("POST", base+"/position", map[string]string{"latitude": "47.72", "longitude": "-3.38"}); rec.Code != 303 {
		t.Fatalf("« Position » : %d", rec.Code)
	}
	if rec := web.envoyerFichier(base+"/conduite", map[string]string{"type": "incident", "texte": "Safran cassé", "latitude": "47.73", "longitude": "-3.39"}, nil); rec.Code != 303 {
		t.Fatalf("incident : %d %s", rec.Code, rec.Body.String())
	}
	// « PAN - Incident » (RG-JRN-11, D-225, TS-WEB-18) : page du
	// formulaire, texte prérempli ; sans texte (ou modèle seul), l'erreur
	// est montrée sur la même page.
	if page := web.envoyer("GET", base+"/incident", nil).Body.String(); !strings.Contains(page, "<h1>PAN - Incident</h1>") ||
		!strings.Contains(page, `name="type" value="incident"`) || !strings.Contains(page, ">Avarie sur ") || !strings.Contains(page, "Envoyer l'incident") {
		t.Fatalf("page « PAN - Incident » : %s", page)
	}
	if rec := web.envoyerFichier(base+"/conduite", map[string]string{"type": "incident"}, nil); rec.Code != 303 || !strings.Contains(rec.Header().Get("Location"), "/incident/position") { // texte facultatif (RG-JRN-11) ; sans position : carte, comme le SOS (RG-WEB-05)
		t.Fatalf("incident sans texte : %d", rec.Code)
	}
	for typ, nombre := range map[string]int{"position_automatique": 1, "position_manuelle": 1, "incident": 1} {
		if e.compter("SELECT count(*) FROM evenements WHERE navigation_id = $1 AND type = $2 AND origine = 'web' AND latitude IS NOT NULL", id, typ) != nombre {
			t.Errorf("%s : %d attendu", typ, nombre)
		}
	}
	if page := web.envoyer("GET", base, nil).Body.String(); !strings.Contains(page, `id="positions-auto"`) {
		t.Fatal("page de la navigation : positions automatiques du Web absentes")
	}

	// SOS avec la position du navigateur Internet : position actuelle.
	if rec := web.envoyer("POST", "/nautilink/sos", map[string]string{"navigationId": id, "latitude": "47.74", "longitude": "-3.4", "decalage": "60"}); rec.Code != 303 {
		t.Fatalf("SOS : %d", rec.Code)
	}
	_, l := e.liste("GET", "/alertes-sos?navigationId="+id, nav, nil)
	if len(l) != 1 || l[0]["naturePosition"] != "actuelle" {
		t.Fatalf("alerte : %v", l)
	}

	// Reprise par le téléphone associé (RG-NAV-33) : rattaché à son premier envoi.
	h := time.Now().Truncate(time.Second)
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+uuid(t), nav, position("", h, 1, 47.75, -3.41)); code != 201 {
		t.Fatalf("position du téléphone : %d %v", code, r)
	}
	if e.compter("SELECT count(*) FROM navigations WHERE id = $1 AND appareil_id = $2", id, tel) != 1 {
		t.Fatal("navigation non rattachée au téléphone associé")
	}
	// RG-NAV-39, D-414 : la page continue d'envoyer ses positions automatiques.
	if page := web.envoyer("GET", base, nil).Body.String(); !strings.Contains(page, `id="positions-auto"`) {
		t.Fatal("téléphone rattaché : positions automatiques du Web arrêtées")
	}
	if rec := web.envoyer("POST", base+"/position", map[string]string{"type": "position_automatique", "latitude": "47.76", "longitude": "-3.40"}); rec.Code != 204 {
		t.Fatalf("position automatique du Web, téléphone rattaché : %d", rec.Code)
	}

	// Fin depuis le Web, avec position.
	if rec := web.envoyer("POST", base+"/fin", map[string]string{"confirmation": "on", "latitude": "47.76", "longitude": "-3.42"}); rec.Code != 303 {
		t.Fatalf("fin : %d", rec.Code)
	}
	if e.compter("SELECT count(*) FROM evenements WHERE navigation_id = $1 AND type = 'fin' AND latitude = 47.76", id) != 1 {
		t.Fatal("fin sans position")
	}
	if rec := web.envoyer("POST", base+"/position", map[string]string{"type": "position_automatique", "latitude": "47.7", "longitude": "-3.3"}); rec.Code != 409 {
		t.Fatalf("position après la fin : %d", rec.Code)
	}

	// « Reprendre » (RG-NAV-81, TS-NAV-85) : réglages repris, nouvelle
	// navigation, l'ancienne inchangée.
	if page := web.envoyer("GET", "/nautilink/", nil).Body.String(); strings.Contains(page, "demarrer?reprise=") {
		t.Fatal("log de nav : « Reprendre » dans la liste")
	}
	if page := web.envoyer("GET", "/nautilink/navigations/"+id, nil).Body.String(); !strings.Contains(page, "demarrer?reprise="+id) {
		t.Fatal("détail de la dernière navigation : « Reprendre » absent")
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET frequence_secondes = 60 WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	page = web.envoyer("GET", "/nautilink/demarrer?reprise="+id, nil).Body.String()
	for _, attendu := range []string{`name="reprise" value="` + id + `"`, `value="Glénan"`, `name="email" value="` + marc + `" checked`} {
		if !strings.Contains(page, attendu) {
			t.Fatalf("reprise : %q absent : %s", attendu, page)
		}
	}
	rec = web.envoyer("POST", "/nautilink/demarrer", map[string]string{"reprise": id, "bateauId": bateau, "personnesABord": "3",
		"destination": "Glénan", "email": marc})
	if rec.Code != 303 {
		t.Fatalf("redémarrage : %d %s", rec.Code, rec.Body.String())
	}
	if e.compter("SELECT count(*) FROM navigations WHERE id <> $1 AND frequence_secondes = 60 AND fin_enregistree IS NULL", id) != 1 ||
		e.compter("SELECT count(*) FROM navigations WHERE id = $1 AND fin_enregistree IS NOT NULL", id) != 1 {
		t.Fatal("nouvelle navigation à la fréquence reprise attendue, l'ancienne inchangée")
	}
	// Corbeille : pas de reprise.
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET supprimee_le = now() WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if page := web.envoyer("GET", "/nautilink/demarrer?reprise="+id, nil).Body.String(); strings.Contains(page, `name="reprise"`) {
		t.Fatal("corbeille : reprise proposée")
	}
}

// TestLiensRelectureWeb : D-166 : « Mémo sécurité en mer » dans le pied de
// page de chaque page (RG-SOS-22) ; « Météo » pendant la navigation
// (RG-NAV-45).
func TestLiensRelectureWeb(t *testing.T) {
	h := nouveauRouteur(config{Chemin: "/nautilink"}, &base{})
	for _, chemin := range []string{"/nautilink/", "/nautilink/connexion", "/nautilink/inscription"} {
		if corps := requete(t, h, chemin).Body.String(); !strings.Contains(corps, `<a href="`+adresseMemo+`">Mémo sécurité en mer</a>`) {
			t.Errorf("%s : mémo absent du pied de page", chemin)
		}
	}
	if page := rendu(t, "navigation.html", donneesNavEssai(true, true)); !strings.Contains(page, `/meteo" target="_blank" rel="noopener"><svg`) || !strings.Contains(page, `</svg>Météo</a>`) {
		t.Error("navigation en cours : bouton « Météo » absent")
	}
	if page := rendu(t, "navigation.html", donneesNavEssai(true, false)); strings.Contains(page, `</svg>Météo</a>`) {
		t.Error("navigation terminée : bouton « Météo » affiché")
	}
}

// TestPrevisionArome : RG-NAV-37, D-201 : Windy sur le modèle AROME, centré
// sur la dernière position, la France entière sans position ; bouton sur la
// page d'une navigation en cours seulement.
func TestPrevisionArome(t *testing.T) {
	p := &lieuJSON{Position: &positionJSON{Latitude: 47.70123, Longitude: -3.36}}
	if got := lienPrevisionArome(p); got != "https://www.windy.com/?arome,47.701,-3.360,9" {
		t.Errorf("avec position : %q", got)
	}
	if lienPrevisionArome(nil) != "https://www.windy.com/?arome,46.6,2.4,6" || lienPrevisionArome(&lieuJSON{Nom: ptr("Lorient")}) != "https://www.windy.com/?arome,46.6,2.4,6" {
		t.Error("sans position : la France entière")
	}
	d := donneesNavEssai(true, true)
	nd := d.D.(donneesNavigation)
	nd.N.DernierePosition = p
	d.D = nd
	if page := rendu(t, "navigation.html", d); !strings.Contains(page, `href="https://www.windy.com/?arome,47.701,-3.360,9"><svg`) || !strings.Contains(page, `</svg>Windy</a>`) {
		t.Errorf("bouton « Windy » absent : %s", page)
	}
	if strings.Contains(rendu(t, "navigation.html", donneesNavEssai(true, false)), "windy.com") {
		t.Error("navigation terminée : « Windy » affiché")
	}
}

// TestLienMeteoMarine : RG-NAV-37, D-169 : recherche de Météo-France sur le
// lieu de la dernière position, encodé dans l'adresse ; sinon page générale.
func TestLienMeteoMarine(t *testing.T) {
	for _, c := range []struct {
		lieu    *lieuJSON
		attendu string
	}{
		{nil, "https://meteofrance.com/meteo-marine"},
		{&lieuJSON{}, "https://meteofrance.com/meteo-marine"},
		{&lieuJSON{Nom: ptr("  ")}, "https://meteofrance.com/meteo-marine"},
		{&lieuJSON{Nom: ptr("Lorient")}, "https://meteofrance.com/recherche/Lorient"},
		{&lieuJSON{Nom: ptr("Île de Groix")}, "https://meteofrance.com/recherche/%C3%8Ele%20de%20Groix"},
		{&lieuJSON{Nom: ptr("Saint-Pierre/Quiberon")}, "https://meteofrance.com/recherche/Saint-Pierre%2FQuiberon"},
	} {
		if got := lienMeteoMarine(c.lieu); got != c.attendu {
			t.Errorf("lienMeteoMarine(%v) = %q, attendu %q", c.lieu, got, c.attendu)
		}
	}
}

// TestAjoutAmiAuDemarrageWeb : « Ajouter un ami » de « Démarrer navigation »
// crée l'ami sans quitter la page, coché, ce qui était saisi gardé
// (RG-NAV-26, D-258).
func TestAjoutAmiAuDemarrageWeb(t *testing.T) {
	e := nouvelEssai(t)
	e.marin("nav@exemple.org", "Paul", "Alizé")
	web := e.webConnecte("nav@exemple.org")
	// Ni téléphone ni e-mail : refus affiché sur la page, saisie gardée.
	rec := web.envoyer("POST", "/nautilink/demarrer/ami", map[string]string{"destination": "Groix", "personnesABord": "3", "nouvelAmiNom": "Zoé"})
	page := rec.Body.String()
	if rec.Code != 422 || !strings.Contains(page, `<details class="ajout-ami" id="ajout-ami" open>`) || !strings.Contains(page, `value="Zoé"`) ||
		!strings.Contains(page, `value="Groix"`) || !strings.Contains(page, `role="alert"`) {
		t.Fatalf("refus de l'ajout : %d %s", rec.Code, page)
	}
	if n := e.compter("SELECT count(*) FROM contacts"); n != 0 {
		t.Fatalf("ami créé malgré le refus : %d", n)
	}
	rec = web.envoyer("POST", "/nautilink/demarrer/ami", map[string]string{"destination": "Groix", "personnesABord": "3", "nouvelAmiNom": "Léa", "nouvelAmiEmail": "lea@exemple.org"})
	page = rec.Body.String()
	var id string
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT id FROM contacts WHERE nom = 'Léa' AND invite").Scan(&id); err != nil {
		t.Fatalf("ami non créé : %v", err)
	}
	for _, attendu := range []string{"Ami ajouté et coché : Léa.", `value="` + id + `" checked`, `value="Groix"`,
		`<details class="ajout-ami" id="ajout-ami" >`} {
		if rec.Code != 200 || !strings.Contains(page, attendu) {
			t.Fatalf("après l'ajout : %d, %q absent de %s", rec.Code, attendu, page)
		}
	}
	if !strings.Contains(e.courrier.dernier(t, "lea@exemple.org"), "vous invite à suivre toutes ses navigations") {
		t.Fatal("invitation à Léa absente")
	}
}
