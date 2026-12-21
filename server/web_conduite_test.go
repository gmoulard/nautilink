package main

import (
	"strings"
	"testing"
	"time"
)

// TestRenduConduite : formulaires de conduite pour le navigateur d'une
// navigation en cours seulement (RG-WEB-01) ; bouton SOS sur la page et le
// tableau de bord (RG-SOS-01, RG-WEB-02).
func TestRenduConduite(t *testing.T) {
	enCours := donneesNavEssai(true, true)
	if s := rendu(t, "navigation.html", enCours); !strings.Contains(s, "Pendant la navigation") || !strings.Contains(s, "/sos?navigation=") ||
		!strings.Contains(s, "/conduite") || !strings.Contains(s, "Terminer la navigation") {
		t.Error("navigateur, navigation en cours : formulaires absents")
	}
	if s := rendu(t, "navigation.html", donneesNavEssai(false, true)); strings.Contains(s, "Pendant la navigation") {
		t.Error("ami : formulaires de conduite affichés")
	}
	// Conduite sur la page en lecture, pas sur la page « Modification »,
	// qui ne propose ni le bateau ni les heures pendant la navigation
	// (RG-WEB-12, D-200, D-199).
	nav := enCours.D.(donneesNavigation)
	nav.Edition, nav.Modifier = true, &modificationNav{Nom: nav.N.Nom}
	copie := *enCours
	copie.D = nav
	modif := &copie
	if s := rendu(t, "navigation.html", modif); strings.Contains(s, "Pendant la navigation") || strings.Contains(s, "/sos?navigation=") ||
		strings.Contains(s, "Terminer la navigation") || strings.Contains(s, `name="bateauId"`) || !strings.Contains(s, "Modifier la navigation") {
		t.Error("page « Modification » d'une navigation en cours : conduite ou bateau affichés")
	}
	if s := rendu(t, "navigation.html", donneesNavEssai(true, false)); strings.Contains(s, "Pendant la navigation") {
		t.Error("navigation terminée : formulaires de conduite affichés")
	}
	page := rendu(t, "sos.html", &donneesPage{Base: "/nautilink", Connecte: true, D: donneesPageSos{Bateaux: []bateauJSON{{ID: "b1", Nom: "Alizé"}, {ID: "b2", Nom: "Mistral"}}}})
	for _, attendu := range []string{"Envoyer un SOS - Mayday ?", `name="bateauId"`, "Mistral", "Problème rencontré (facultatif)", "Confirmer le SOS", "canal 16"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("boîte du SOS : %q absent", attendu)
		}
	}
}

// TestConduiteWeb : avec PostgreSQL : TS-WEB-01, TS-WEB-02 : note, photo,
// fin et SOS depuis l'Application web, sans SMS ; refus pour un ami.
func TestConduiteWeb(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	t0 := time.Date(2026, 11, 20, 8, 0, 0, 0, time.FixedZone("", 3600))
	horloge(e, t0.Add(time.Hour))
	id, code, _ := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	lea := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, lea, "lea@exemple.org", "navigateur", "")
	web, webLea := e.webConnecte("nav@exemple.org"), e.webConnecte("lea@exemple.org")
	base := "/nautilink/navigations/" + id

	if rec := web.envoyerFichier(base+"/conduite", map[string]string{"texte": "Ris pris"}, nil); rec.Code != 303 {
		t.Fatalf("note : %d %s", rec.Code, rec.Body.String())
	}
	if rec := web.envoyerFichier(base+"/conduite", nil, jpegEssai); rec.Code != 303 {
		t.Fatalf("photo : %d %s", rec.Code, rec.Body.String())
	}
	if rec := web.envoyerFichier(base+"/conduite", nil, nil); rec.Code != 422 {
		t.Fatalf("envoi vide : %d", rec.Code)
	}
	if rec := webLea.envoyerFichier(base+"/conduite", map[string]string{"texte": "x"}, nil); rec.Code != 403 {
		t.Fatalf("note d'un ami : %d", rec.Code)
	}
	_, j := e.appel("GET", "/navigations/"+id+"/evenements", nav, nil)
	types := map[string]bool{}
	for _, x := range j["evenements"].([]any) {
		ev := x.(map[string]any)
		if ev["origine"] == "web" {
			types[ev["type"].(string)] = true
		}
	}
	if !types["note"] || !types["photo"] {
		t.Fatalf("journal : %v", j)
	}

	// SOS pendant la navigation : dernière position du journal, e-mail au
	// ami, alerte inscrite au journal (RG-WEB-02).
	if page := web.envoyer("GET", "/nautilink/sos?navigation="+id, nil).Body.String(); !strings.Contains(page, `name="navigationId" value="`+id+`"`) {
		t.Fatalf("boîte du SOS : %s", page)
	}
	n0 := e.courrier.nombre()
	// Sans position du navigateur Internet : la page « Position du SOS »
	// suit (RG-WEB-05, D-217).
	if rec := web.envoyer("POST", "/nautilink/sos", map[string]string{"navigationId": id, "probleme": "Voie d'eau"}); rec.Code != 303 ||
		!strings.HasPrefix(rec.Header().Get("Location"), "/nautilink/alertes-sos/") || !strings.Contains(rec.Header().Get("Location"), "/position?cause=") {
		t.Fatalf("SOS : %d %s", rec.Code, rec.Body.String())
	}
	if e.courrier.nombre() == n0 || !strings.Contains(e.courrier.dernier(t, "lea@exemple.org"), "Voie d'eau") {
		t.Fatal("SOS : e-mail de l'ami absent")
	}
	_, l := e.liste("GET", "/alertes-sos?navigationId="+id, nav, nil)
	if len(l) != 1 || l[0]["naturePosition"] != "derniere_connue" || func() bool { s, _ := l[0]["sms"].([]any); return len(s) != 0 }() {
		t.Fatalf("alerte : %v", l)
	}
	if rec := webLea.envoyer("POST", "/nautilink/sos", map[string]string{"navigationId": id}); rec.Code != 403 {
		t.Fatalf("SOS d'un ami sur la navigation : %d", rec.Code)
	}

	// Fin : boutons turquoise, fenêtre de confirmation (D-178) ; sans
	// confirmation (pas de JavaScript), la question sur une page.
	page := web.envoyer("GET", base, nil).Body.String()
	for _, m := range []string{`class="bouton compact" href="https://`, `<form id="terminer"`, `<dialog id="confirmer-fin"`, `name="confirmation" value="oui"`} {
		if !strings.Contains(page, m) {
			t.Fatalf("page de la navigation sans %q", m)
		}
	}
	if strings.Contains(page, `type="checkbox" name="confirmation"`) && strings.Contains(page, "Je confirme la fin") {
		t.Fatal("case à cocher de la fin encore présente")
	}
	if rec := web.envoyer("POST", base+"/fin", map[string]string{}); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Terminer la navigation ?") {
		t.Fatalf("fin sans confirmation : %d", rec.Code)
	}
	if _, n := e.appel("GET", "/navigations/"+id, nav, nil); n["etat"] != "en_cours" {
		t.Fatalf("fin sans confirmation : %v", n)
	}
	if rec := web.envoyer("POST", base+"/fin", map[string]string{"confirmation": "on"}); rec.Code != 303 {
		t.Fatalf("fin : %d %s", rec.Code, rec.Body.String())
	}
	if _, n := e.appel("GET", "/navigations/"+id, nav, nil); n["etat"] != "terminee" {
		t.Fatalf("après la fin : %v", n)
	}
	if rec := web.envoyerFichier(base+"/conduite", map[string]string{"texte": "trop tard"}, nil); rec.Code != 409 {
		t.Fatalf("note après la fin : %d", rec.Code)
	}

	// SOS hors navigation : bateau du compte seulement.
	if rec := web.envoyer("POST", "/nautilink/sos", map[string]string{"bateauId": bateau}); rec.Code != 303 {
		t.Fatalf("SOS hors navigation : %d %s", rec.Code, rec.Body.String())
	}
	if rec := webLea.envoyer("POST", "/nautilink/sos", map[string]string{"bateauId": bateau}); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "Choisissez l&#39;un de vos bateaux.") {
		t.Fatalf("SOS sur le bateau d'un autre : %d", rec.Code)
	}
	if page := webLea.envoyer("GET", "/nautilink/sos", nil).Body.String(); !strings.Contains(page, "Aucun bateau dans votre compte") {
		t.Fatalf("SOS sans bateau : %s", page)
	}
}

// TestPositionChoisieSurCarte : avec PostgreSQL : TS-WEB-16, TS-WEB-17 : cause de
// l'absence de position, position choisie sur la carte pour « Envoyer
// position » et après un SOS, marquée dans le journal, les exports, l'API et
// le second e-mail « Position du SOS » (RG-WEB-05, D-212, D-217, D-218).
func TestPositionChoisieSurCarte(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	t0 := time.Date(2026, 11, 20, 8, 0, 0, 0, time.FixedZone("", 3600))
	horloge(e, t0.Add(time.Hour))
	id, code, _ := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	lea := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, lea, "lea@exemple.org", "navigateur", "")
	web, webLea := e.webConnecte("nav@exemple.org"), e.webConnecte("lea@exemple.org")
	base := "/nautilink/navigations/" + id

	page := web.envoyer("GET", base, nil).Body.String()
	for _, m := range []string{`data-choix="position"`, "Choisir la position sur la carte", `name="choisie" value="carte"`, `data-latitude="47"`} {
		if !strings.Contains(page, m) {
			t.Fatalf("page de la navigation sans %q", m)
		}
	}
	if rec := web.envoyer("POST", base+"/position", map[string]string{"cause": "delai"}); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "Délai dépassé") {
		t.Fatalf("position sans position : %d", rec.Code)
	}
	if rec := web.envoyer("POST", base+"/position", map[string]string{"latitude": "47.5", "longitude": "-3.1", "choisie": "carte"}); rec.Code != 303 {
		t.Fatalf("position choisie : %d %s", rec.Code, rec.Body.String())
	}
	_, j := e.appel("GET", "/navigations/"+id+"/evenements", nav, nil)
	choisies := 0
	for _, x := range j["evenements"].([]any) {
		ev := x.(map[string]any)
		if p, ok := ev["position"].(map[string]any); ok && p["choisieSurCarte"] == true {
			choisies++
			if ev["type"] != "position_manuelle" || p["precisionMetres"] != nil {
				t.Fatalf("position choisie : %v", ev)
			}
		}
	}
	if choisies != 1 {
		t.Fatalf("journal : %d position choisie : %v", choisies, j)
	}
	if page := web.envoyer("GET", base, nil).Body.String(); !strings.Contains(page, "(position choisie sur la carte)") {
		t.Fatal("journal de la page : marque absente")
	}
	if csv := web.envoyer("GET", base+"/csv", nil).Body.String(); !strings.Contains(csv, "position choisie sur la carte") {
		t.Fatal("CSV : marque absente")
	}
	if y := web.envoyer("GET", base+"/yaml", nil).Body.String(); !strings.Contains(y, "positionChoisieSurCarte: true") {
		t.Fatal("YAML : marque absente")
	}

	// SOS sans position du navigateur Internet : l'alerte part, avec la
	// dernière position connue, puis la position choisie suit.
	rec := web.envoyer("POST", "/nautilink/sos", map[string]string{"navigationId": id, "cause": "refusee"})
	lieu := rec.Header().Get("Location")
	if rec.Code != 303 || !strings.HasSuffix(lieu, "/position?cause=refusee") {
		t.Fatalf("SOS : %d %s", rec.Code, lieu)
	}
	if !strings.Contains(e.courrier.dernier(t, "lea@exemple.org"), "SOS") {
		t.Fatal("SOS : e-mail absent")
	}
	if page := web.envoyer("GET", lieu, nil).Body.String(); !strings.Contains(page, "Localisation refusée pour ce site") ||
		!strings.Contains(page, `name="choisie" value="carte"`) || !strings.Contains(page, "Envoyer cette position") {
		t.Fatalf("page « Position du SOS » : %s", page)
	}
	adresse := strings.TrimSuffix(lieu, "?cause=refusee")
	if rec := webLea.envoyer("GET", adresse, nil); rec.Code != 404 {
		t.Fatalf("page « Position du SOS » d'un ami : %d", rec.Code)
	}
	if rec := web.envoyer("POST", adresse, map[string]string{"choisie": "carte"}); rec.Code != 422 {
		t.Fatalf("position du SOS vide : %d", rec.Code)
	}
	if rec := web.envoyer("POST", adresse, map[string]string{"latitude": "47.6", "longitude": "-3.2", "choisie": "carte"}); rec.Code != 303 ||
		rec.Header().Get("Location") != strings.TrimSuffix(adresse, "/position")+"/que-faire?ok=position-sos" {
		t.Fatalf("position du SOS : %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	// Page de résultat du SOS : « Que faire maintenant », nom du bateau,
	// « J'ai compris » vers la navigation (RG-SOS-24, D-226, TS-WEB-02).
	page = web.envoyer("GET", strings.TrimSuffix(adresse, "/position")+"/que-faire?ok=position-sos", nil).Body.String()
	for _, attendu := range []string{"<h1>Que faire maintenant</h1>", "Il ne remplace pas les secours.", "« MAYDAY MAYDAY MAYDAY », ici Alizé (3 fois)",
		"112 si le 196 ne répond pas", `href="/nautilink/navigations/` + id + `">J'ai compris</a>`} {
		if !strings.Contains(page, attendu) {
			t.Errorf("« Que faire maintenant » : %q absent", attendu)
		}
	}
	if rec := webLea.envoyer("GET", strings.TrimSuffix(adresse, "/position")+"/que-faire", nil); rec.Code != 404 {
		t.Fatalf("« Que faire maintenant » d'un ami : %d", rec.Code)
	}
	if m := e.courrier.dernier(t, "lea@exemple.org"); !strings.Contains(m, "Position choisie sur la carte par Navigateur") || !strings.Contains(m, "47.60000, -3.20000") ||
		!strings.Contains(m, "Appelez d'abord Navigateur") {
		t.Fatalf("e-mail « Position du SOS » : %s", m)
	}
	_, l := e.liste("GET", "/alertes-sos?navigationId="+id, nav, nil)
	p, _ := l[0]["position"].(map[string]any)
	if len(l) != 1 || l[0]["naturePosition"] != "derniere_connue" || p["choisieSurCarte"] != true || p["latitude"] != 47.6 {
		t.Fatalf("alerte : %v", l)
	}
	if page := web.envoyer("GET", "/nautilink/alertes-sos", nil).Body.String(); !strings.Contains(page, "position choisie sur la carte, pas une position GPS") {
		t.Fatal("alertes SOS : marque absente")
	}
}

// TestRenduProposerFin : fenêtre « Navigation terminée ? » de la page de la
// navigation en cours, ouverte par conduite.js (RG-NAV-24, D-414).
func TestRenduProposerFin(t *testing.T) {
	s := rendu(t, "navigation.html", donneesNavEssai(true, true))
	for _, attendu := range []string{`<dialog id="proposer-fin"`, "Vous ne vous êtes pas éloigné de plus de 10 mètres depuis 2 heures.", "data-terminer>Terminer la navigation</button>", "data-continuer>Continuer</button>",
		// D-454 : heure réelle de la fin, cachée et non envoyée tant que la proposition n'a pas été acceptée.
		`<p class="fin-reelle" hidden><label>À quelle heure la navigation s'est-elle réellement terminée ? <input type="time" name="finReelle" required disabled></label></p>`} {
		if !strings.Contains(s, attendu) {
			t.Errorf("proposition de terminer : %q absent", attendu)
		}
	}
	if s := rendu(t, "navigation.html", donneesNavEssai(false, true)); strings.Contains(s, "proposer-fin") {
		t.Error("ami : proposition de terminer")
	}
}

// TestFinReelleWeb : heure réelle de la fin donnée après la proposition de
// terminer (D-454) : heure du jour, veille si elle est à venir, jamais avant
// le début ; vide ou illisible : maintenant.
func TestFinReelleWeb(t *testing.T) {
	paris := time.FixedZone("", 3600)
	maintenant := time.Date(2026, 12, 21, 18, 30, 0, 0, paris)
	debut := time.Date(2026, 12, 20, 9, 0, 0, 0, paris)
	for _, c := range []struct {
		texte  string
		attend time.Time
	}{
		{"16:05", time.Date(2026, 12, 21, 16, 5, 0, 0, paris)},
		{"23:10", time.Date(2026, 12, 20, 23, 10, 0, 0, paris)}, // à venir : la veille
		{"08:00", time.Date(2026, 12, 21, 8, 0, 0, 0, paris)},
		{"", maintenant},
		{"midi", maintenant},
	} {
		if g := finReelleWeb(c.texte, maintenant, debut); !g.Equal(c.attend) {
			t.Errorf("%q : %v, attendu %v", c.texte, g, c.attend)
		}
	}
	// Jamais avant le début.
	if g := finReelleWeb("08:00", maintenant, time.Date(2026, 12, 21, 12, 0, 0, 0, paris)); !g.Equal(time.Date(2026, 12, 21, 12, 0, 0, 0, paris)) {
		t.Errorf("avant le début : %v", g)
	}
}
