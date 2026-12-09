package main

import (
	"strings"
	"testing"
	"time"
)

// TestParametresNavigation : « Paramètres navigation » (RG-NAV-42, D-216,
// D-217, TS-NAV-43 à TS-NAV-45) : paramètres initiaux dans le journal ;
// changements inscrits avec l'ancienne et la nouvelle valeur, sans e-mail ;
// bateau changé vers un bateau qui a déjà une navigation en cours, numéro
// suivant, bateau du téléphone inchangé ; plus de 100 personnes refusé ;
// ami ajouté : e-mail de début avec la position actuelle ; événements
// « parametres » modifiables et supprimables ; navigation terminée refusée.
func TestParametresNavigation(t *testing.T) {
	e := nouvelEssai(t)
	nav, alize, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	_, b := e.appel("POST", "/bateaux", nav, map[string]any{"nom": "Mistral", "type": "voilier"})
	mistral := b["id"].(string)
	jeton2, tel2 := e.secondTelephone("nav@exemple.org")
	if code, _ := e.appel("PUT", "/bateaux/"+mistral+"/telephone", nav, map[string]any{"appareilId": tel2}); code != 200 {
		t.Fatalf("association de Mistral : %d", code)
	}
	_, k1 := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	_, k2 := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Marc", "email": "marc@exemple.org", "inviter": false})
	lea, marc := k1["id"].(string), k2["id"].(string)

	// Mistral a déjà une navigation en cours (n° 1).
	if _, code, r := e.naviguer(jeton2, mistral, tel2, time.Now(), nil); code != 201 {
		t.Fatalf("navigation de Mistral : %d %v", code, r)
	}
	// Navigation d'Alizé : Léa seule cochée « E-mail ».
	id := uuid(t)
	d := demarrage(alize, tel, time.Now(), 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["casesAmis"] = []map[string]any{{"contactId": lea, "sms": true}, {"contactId": marc, "email": false, "sms": false}}
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	journal := func() []map[string]any {
		t.Helper()
		_, j := e.appel("GET", "/navigations/"+id+"/evenements", nav, nil)
		var l []map[string]any
		for _, ev := range j["evenements"].([]any) {
			if m := ev.(map[string]any); m["type"] == "parametres" {
				l = append(l, m)
			}
		}
		return l
	}
	if l := journal(); len(l) != 1 || l[0]["texte"] != "Paramètres initiaux : bateau Alizé ; destination : Glénan ; personnes à bord : 2 ; "+
		"positions automatiques : 30 minutes ; amis alertés : Léa (E-mail, SMS), Marc (SOS seulement)." {
		t.Fatalf("paramètres initiaux : %v", l)
	}
	// Plus de 100 personnes à bord : refusé, au démarrage comme en cours.
	if code, _ := e.appel("PATCH", "/navigations/"+id+"/parametres", nav, map[string]any{"personnesABord": 101}); code != 422 {
		t.Fatalf("101 personnes : %d", code)
	}
	d2 := demarrage(alize, tel, time.Now(), 47, -3)
	d2["debut"].(map[string]any)["id"] = uuid(t)
	d2["personnesABord"] = 101
	if code, _ := e.appel("PUT", "/navigations/"+uuid(t), nav, d2); code != 422 {
		t.Fatalf("démarrage à 101 personnes : %d", code)
	}

	// Changements : bateau, destination, personnes, fréquence, personnes alertées.
	n0 := e.courrier.nombre()
	code, r := e.appel("PATCH", "/navigations/"+id+"/parametres", nav, map[string]any{"bateauId": mistral,
		"destination": map[string]any{"texte": "Belle-Île"}, "personnesABord": 3, "frequenceMinutes": 60,
		"casesAmis": []map[string]any{{"contactId": lea, "sms": true}, {"contactId": marc, "alerteSeulement": false, "sms": false}}})
	if code != 200 || r["personnesABord"] != 3.0 || r["frequenceMinutes"] != 60.0 || r["numero"] != 2.0 ||
		r["destination"].(map[string]any)["texte"] != "Belle-Île" || r["fiche"].(map[string]any)["nom"] != "Mistral" {
		t.Fatalf("changement : %d %v", code, r)
	}
	if n := e.compter("SELECT count(*) FROM bateaux WHERE id = $1 AND appareil_associe_id = $2", alize, tel); n != 1 {
		t.Fatal("bateau du téléphone changé")
	}
	l := journal()
	attendus := []string{"Bateau : Alizé → Mistral", "Destination : Glénan → Belle-Île", "Personnes à bord : 2 → 3",
		"Positions automatiques : 30 minutes → 1 heure",
		"Amis alertés : Léa (E-mail, SMS), Marc (SOS seulement) → Léa (E-mail, SMS), Marc (E-mail)"}
	if len(l) != 1+len(attendus) {
		t.Fatalf("journal : %v", l)
	}
	for i, a := range attendus {
		if l[i+1]["texte"] != a {
			t.Errorf("changement %d : %q, %q attendu", i, l[i+1]["texte"], a)
		}
	}
	// Seul Marc, ajouté aux personnes alertées, reçoit l'e-mail de début
	// avec la position actuelle (et le navigateur sa copie) ; rien d'autre.
	if got := e.courrier.nombre() - n0; got != 2 {
		t.Fatalf("e-mails après le changement : %d, 2 attendus", got)
	}
	if txt := e.courrier.dernier(t, "marc@exemple.org"); !strings.Contains(txt, "a démarré la navigation") ||
		!strings.Contains(txt, "Position actuelle : 47.00000, -3.00000") || !strings.Contains(txt, "Destination : Belle-Île") {
		t.Fatalf("e-mail de début à Marc : %q", txt)
	}
	// Sans changement : rien d'inscrit.
	if code, _ := e.appel("PATCH", "/navigations/"+id+"/parametres", nav, map[string]any{"personnesABord": 3}); code != 200 || len(journal()) != 6 {
		t.Fatalf("sans changement : %d %d", code, len(journal()))
	}
	// Événement « parametres » : modifiable et supprimable (RG-JRN-06).
	ev := l[3]["id"].(string)
	if code, _ := e.appel("PATCH", "/navigations/"+id+"/evenements/"+ev, nav, map[string]any{"texte": "Trois à bord"}); code != 200 {
		t.Fatalf("modification de l'événement : %d", code)
	}
	if code, _ := e.appel("DELETE", "/navigations/"+id+"/evenements/"+ev, nav, nil); code != 204 {
		t.Fatalf("suppression de l'événement : %d", code)
	}
	// Navigation terminée : « Paramètres navigation » refusé.
	if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(time.Now())}); code != 200 {
		t.Fatalf("fin : %d", code)
	}
	if code, r := e.appel("PATCH", "/navigations/"+id+"/parametres", nav, map[string]any{"personnesABord": 4}); code != 409 || r["code"] != "navigation_terminee" {
		t.Fatalf("navigation terminée : %d %v", code, r)
	}
	// Démarrage sur un bateau qui a déjà une navigation en cours : refusé (RG-NAV-03).
	d3 := demarrage(mistral, tel2, time.Now(), 47, -3)
	d3["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+uuid(t), jeton2, d3); code != 409 || r["code"] != "navigation_en_cours" {
		t.Fatalf("démarrage sur Mistral occupé : %d %v", code, r)
	}
}

// TestParametresNavigationWeb : avec PostgreSQL : TS-WEB-19 : « Paramètres
// navigation » sur la page de la navigation en cours de l'Application web
// (RG-NAV-42, D-216, D-217) : formulaire sans JavaScript, changements
// inscrits au journal, bateau déjà en navigation accepté, case SMS gardée,
// refus affiché, positions automatiques de la page à la nouvelle fréquence.
func TestParametresNavigationWeb(t *testing.T) {
	e := nouvelEssai(t)
	nav, alize, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	_, b := e.appel("POST", "/bateaux", nav, map[string]any{"nom": "Mistral", "type": "voilier"})
	mistral := b["id"].(string)
	_, k1 := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	lea := k1["id"].(string)
	web := e.webConnecte("nav@exemple.org")
	rec := web.envoyer("POST", "/nautilink/demarrer", map[string]string{"bateauId": mistral, "frequence": "60", "personnesABord": "1"})
	if rec.Code != 303 {
		t.Fatalf("navigation de Mistral : %d %s", rec.Code, rec.Body.String())
	}
	pageWeb := strings.SplitN(rec.Header().Get("Location"), "?", 2)[0]
	id := uuid(t)
	d := demarrage(alize, tel, time.Now(), 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["casesAmis"] = []map[string]any{{"contactId": lea, "email": false, "sms": true}}
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	base := "/nautilink/navigations/" + id
	page := web.envoyer("GET", base, nil).Body.String()
	for _, m := range []string{"<summary>Paramètres navigation</summary>", `action="` + base + `/parametres"`, `<option value="100"`,
		`name="email" value="` + lea + `" >`} {
		if !strings.Contains(page, m) {
			t.Fatalf("formulaire « Paramètres navigation » sans %q", m)
		}
	}
	if rec := web.envoyer("POST", base+"/parametres", map[string]string{"bateauId": alize, "personnesABord": "101", "frequence": "60"}); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "de 1 à 100") {
		t.Fatalf("101 personnes à bord : %d", rec.Code)
	}
	if rec := web.envoyer("POST", base+"/parametres", map[string]string{"bateauId": mistral, "destination": "Groix", "personnesABord": "4",
		"frequence": "15", "ami": lea, "email": lea}); rec.Code != 303 || !strings.HasSuffix(rec.Header().Get("Location"), "?ok=parametres#titre-journal") {
		t.Fatalf("paramètres : %d %s", rec.Code, rec.Body.String())
	}
	_, n := e.appel("GET", "/navigations/"+id, nav, nil)
	if n["bateau"].(map[string]any)["id"] != mistral || n["numero"] != 2.0 || n["personnesABord"] != 4.0 || n["frequenceMinutes"] != 15.0 {
		t.Fatalf("navigation : %v", n)
	}
	cases, _ := n["casesAmis"].([]any)
	if len(cases) != 1 || cases[0].(map[string]any)["email"] != true || cases[0].(map[string]any)["alerteSeulement"] != true ||
		cases[0].(map[string]any)["sms"] != true {
		t.Fatalf("cases : %v", n["casesAmis"])
	}
	page = web.envoyer("GET", base+"?ok=parametres", nil).Body.String()
	for _, m := range []string{"Paramètres de la navigation enregistrés", "Bateau : Alizé → Mistral", "Destination : ", "Personnes à bord : ",
		"Positions automatiques : 30 minutes → 15 minutes"} {
		if !strings.Contains(page, m) {
			t.Errorf("page après le changement sans %q", m)
		}
	}
	if !strings.Contains(e.courrier.dernier(t, "lea@exemple.org"), "a démarré la navigation") {
		t.Error("Léa ajoutée aux e-mails : e-mail de début absent")
	}
	// Navigation menée depuis la page : positions automatiques à la
	// nouvelle fréquence (RG-WEB-05).
	if !strings.Contains(web.envoyer("GET", pageWeb, nil).Body.String(), `data-frequence="60"`) {
		t.Fatal("page de la navigation web : fréquence absente")
	}
	if rec := web.envoyer("POST", pageWeb+"/parametres", map[string]string{"bateauId": mistral, "personnesABord": "1", "frequence": "15"}); rec.Code != 303 {
		t.Fatalf("fréquence : %d", rec.Code)
	}
	if !strings.Contains(web.envoyer("GET", pageWeb, nil).Body.String(), `data-frequence="15"`) {
		t.Fatal("positions automatiques de la page : ancienne fréquence")
	}
	// D-220 : la partie en direct reprend les paramètres changés ailleurs,
	// fréquence et formulaire compris.
	if rec := web.envoyer("GET", pageWeb+"/direct?depuis=0&version=0", nil); rec.Code != 200 || rec.Header().Get("X-Frequence") != "15" ||
		!strings.Contains(rec.Body.String(), `data-partie="direct-parametres"`) || !strings.Contains(rec.Body.String(), "<summary>Paramètres navigation</summary>") {
		t.Fatalf("partie en direct : %d %q", rec.Code, rec.Header().Get("X-Frequence"))
	}
}
