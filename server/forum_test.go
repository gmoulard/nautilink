package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestRenduForum : « Forum » sous « Paramètres » (TODO-6.86), page des sujets et page d'un sujet, sans
// base (RG-WEB-17, RG-WEB-20).
func TestRenduForum(t *testing.T) {
	if r := rubriqueDe("/forum/abc"); r != "parametres" {
		t.Fatalf("rubrique : %q", r)
	}
	quand := time.Date(2026, 12, 13, 9, 30, 0, 0, time.UTC)
	d := &donneesPage{Base: "/nautilink", Connecte: true, Rubrique: "parametres", F: map[string]string{"moyenne": "4,5"},
		D: donneesForum{Notes: notesForum{Moyenne: 4.5, Nombre: 2, Mien: 4},
			Sujets: []sujetForum{{ID: "s1", Titre: "Traversée <Groix>", Auteur: "Marie", Retour: true, Reponses: 2, ActifLe: quand}}}}
	s := rendu(t, "forum.html", d)
	for _, attendu := range []string{`<a href="/nautilink/parametres" aria-current="page">Paramètres</a>`, "Note moyenne : 4,5 sur 5 (2 avis)",
		`value="4" required checked`, "Traversée &lt;Groix&gt;", "Retour d'expérience", "2 réponses", "13/12/2026 10:30", `action="/nautilink/forum/note"`} {
		if !strings.Contains(s, attendu) {
			t.Errorf("%q absent de la page du forum", attendu)
		}
	}
	d.D = donneesForum{Sujet: sujetForum{ID: "s1", Titre: "Traversée"}, Messages: []messageForum{
		{ID: "m1", Auteur: "Marie", Texte: "Bonjour", CreeLe: quand, Mien: true}, {ID: "m2", Texte: "Réponse", CreeLe: quand}}}
	s = rendu(t, "forum-sujet.html", d)
	if !strings.Contains(s, `/forum/messages/m1/suppression`) || strings.Contains(s, `/forum/messages/m2/suppression`) ||
		!strings.Contains(s, "Anonyme") || strings.Contains(s, "masquage") {
		t.Fatalf("page du sujet : %s", s)
	}
	d.Admin = true
	if s = rendu(t, "forum-sujet.html", d); !strings.Contains(s, `/forum/messages/m2/masquage`) || !strings.Contains(s, `/forum/s1/masquage`) {
		t.Fatalf("page du sujet pour un administrateur : %s", s)
	}
}

// TestForum : sujets, réponses, suppression par l'auteur, masquage par un
// administrateur, note de l'application, limite de 10 messages par heure par
// compte et par adresse IP (RG-WEB-17 à RG-WEB-20).
func TestForum(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"marie@exemple.org"}
	e.a.cfg.CopieForum = "nautilink.admin@gmail.com"
	e.h = e.a.routeur()
	t0 := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	horloge(e, t0)
	e.compte("marie@exemple.org", "Marie")
	e.compte("paul@exemple.org", "Paul")
	marie, paul := e.webConnecte("marie@exemple.org"), e.webConnecte("paul@exemple.org")

	if rec := marie.envoyer("POST", "/nautilink/forum", map[string]string{"titre": " ", "texte": "x"}); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "Donnez un titre au sujet.") {
		t.Fatalf("sujet sans titre : %d", rec.Code)
	}
	rec := marie.envoyer("POST", "/nautilink/forum", map[string]string{"titre": "Traversée vers Groix", "texte": "Tout a bien marché.", "genre": "retour"})
	if rec.Code != 303 {
		t.Fatalf("nouveau sujet : %d %s", rec.Code, rec.Body)
	}
	sujet := strings.TrimPrefix(strings.Split(rec.Header().Get("Location"), "?")[0], "/nautilink/forum/")
	if rec := paul.envoyer("POST", "/nautilink/forum/"+sujet, map[string]string{"texte": "Merci !"}); rec.Code != 303 {
		t.Fatalf("réponse : %d", rec.Code)
	}
	// Copie de chaque message à l'adresse du forum (D-317).
	if c := e.courrier.dernier(t, "nautilink.admin@gmail.com"); !strings.Contains(c, "Réponse sur le forum NautiLink") ||
		!strings.Contains(c, "Paul <paul@exemple.org>") || !strings.Contains(c, "Merci !") || !strings.Contains(c, "/forum/"+sujet) {
		t.Fatalf("copie de la réponse : %s", c)
	}
	page := paul.envoyer("GET", "/nautilink/forum", nil).Body.String()
	if !strings.Contains(page, "Traversée vers Groix") || !strings.Contains(page, "1 réponse") || !strings.Contains(page, "Retour d'expérience") ||
		strings.Contains(page, "marie@exemple.org</") {
		t.Fatalf("liste des sujets : %s", page)
	}
	page = paul.envoyer("GET", "/nautilink/forum/"+sujet, nil).Body.String()
	if !strings.Contains(page, "Marie") || !strings.Contains(page, "Merci !") || strings.Count(page, "/suppression") != 1 {
		t.Fatalf("page du sujet : %s", page)
	}

	// Paul ne supprime pas le message de Marie ; ni lui ni elle ne masquent.
	var premier string
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT id FROM forum_messages WHERE sujet_id = $1 ORDER BY cree_le, texte DESC LIMIT 1", sujet).Scan(&premier); err != nil {
		t.Fatal(err)
	}
	if rec := paul.envoyer("POST", "/nautilink/forum/messages/"+premier+"/suppression", map[string]string{}); rec.Code != 404 {
		t.Fatalf("suppression par un autre : %d", rec.Code)
	}
	if rec := paul.envoyer("POST", "/nautilink/forum/messages/"+premier+"/masquage", map[string]string{"masquer": "1"}); rec.Code != 404 {
		t.Fatalf("masquage sans être administrateur : %d", rec.Code)
	}

	// Administrateur : masque le sujet, que Paul ne voit plus.
	e.confirmerEmail("marie@exemple.org")
	if rec := marie.envoyer("POST", "/nautilink/forum/"+sujet+"/masquage", map[string]string{"masquer": "1"}); rec.Code != 303 {
		t.Fatalf("masquage du sujet : %d", rec.Code)
	}
	if rec := paul.envoyer("GET", "/nautilink/forum/"+sujet, nil); rec.Code != 404 {
		t.Fatalf("sujet masqué vu par Paul : %d", rec.Code)
	}
	if strings.Contains(paul.envoyer("GET", "/nautilink/forum", nil).Body.String(), "Groix") {
		t.Fatal("sujet masqué dans la liste de Paul")
	}
	if !strings.Contains(marie.envoyer("GET", "/nautilink/forum", nil).Body.String(), "Groix") {
		t.Fatal("sujet masqué absent de la liste de l'administrateur")
	}

	// Suppression par l'auteur : le sujet sans message disparaît.
	if rec := marie.envoyer("POST", "/nautilink/forum/"+sujet+"/masquage", map[string]string{}); rec.Code != 303 {
		t.Fatalf("réaffichage : %d", rec.Code)
	}
	if rec := marie.envoyer("POST", "/nautilink/forum/messages/"+premier+"/suppression", map[string]string{}); rec.Code != 303 {
		t.Fatalf("suppression par l'auteur : %d", rec.Code)
	}
	if n := e.compter("SELECT count(*) FROM forum_sujets"); n != 1 {
		t.Fatalf("%d sujet(s) après la suppression du premier message", n)
	}

	// Note de l'application : une par compte, modifiable.
	for _, n := range []string{"3", "5"} {
		if rec := paul.envoyer("POST", "/nautilink/forum/note", map[string]string{"note": n}); rec.Code != 303 {
			t.Fatalf("note %s : %d", n, rec.Code)
		}
	}
	marie.envoyer("POST", "/nautilink/forum/note", map[string]string{"note": "4"})
	if rec := paul.envoyer("POST", "/nautilink/forum/note", map[string]string{"note": "6"}); rec.Code != 422 {
		t.Fatalf("note 6 : %d", rec.Code)
	}
	if page := paul.envoyer("GET", "/nautilink/forum", nil).Body.String(); !strings.Contains(page, "4,5 sur 5 (2 avis)") || !strings.Contains(page, `value="5" required checked`) {
		t.Fatalf("note moyenne : %s", page)
	}

	// Limite : Paul a écrit 1 message ; 9 de plus passent, le 11e est refusé.
	for i := 0; i < 9; i++ {
		if rec := paul.envoyer("POST", "/nautilink/forum", map[string]string{"titre": "Sujet", "texte": "Texte"}); rec.Code != 303 {
			t.Fatalf("message %d : %d", i+2, rec.Code)
		}
	}
	if rec := paul.envoyer("POST", "/nautilink/forum", map[string]string{"titre": "Sujet", "texte": "Texte"}); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "10 messages par heure") {
		t.Fatalf("11e message : %d", rec.Code)
	}
	// Même adresse IP, autre compte : refusé aussi.
	e.compte("jean@exemple.org", "Jean")
	jean := e.webConnecte("jean@exemple.org")
	if rec := jean.envoyer("POST", "/nautilink/forum", map[string]string{"titre": "Sujet", "texte": "Texte"}); rec.Code != 422 {
		t.Fatalf("même adresse IP : %d", rec.Code)
	}
	// Autre adresse IP : accepté ; une heure plus tard, Paul écrit de nouveau.
	if rec := jean.envoyer("POST", "/nautilink/forum", map[string]string{"titre": "Sujet", "texte": "Texte"}, "X-Forwarded-For", "203.0.113.7"); rec.Code != 303 {
		t.Fatalf("autre adresse IP : %d", rec.Code)
	}
	horloge(e, t0.Add(61*time.Minute))
	if rec := paul.envoyer("POST", "/nautilink/forum", map[string]string{"titre": "Sujet", "texte": "Texte"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("une heure plus tard : %d", rec.Code)
	}
	// Suppression du compte de Jean : ses sujets et messages restent, sans
	// auteur, affichés « Anonyme » (RG-WEB-19).
	avant := e.compter("SELECT count(*) FROM forum_messages")
	if _, err := e.a.b.pool.Exec(context.Background(), "DELETE FROM utilisateurs WHERE email = $1", "jean@exemple.org"); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM forum_messages"); n != avant {
		t.Fatalf("messages après suppression du compte : %d, attendu %d", n, avant)
	}
	if n := e.compter("SELECT count(*) FROM forum_messages WHERE auteur_id IS NULL"); n != 1 {
		t.Fatalf("messages sans auteur : %d", n)
	}
	if rec := paul.envoyer("GET", "/nautilink/forum", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Anonyme") {
		t.Fatalf("forum après suppression du compte : %d", rec.Code)
	}
}
