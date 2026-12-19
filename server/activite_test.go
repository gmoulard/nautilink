package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// RG-ADM-12, RG-DON-02, D-213 : dernière connexion, dernière activité, hits
// par compte et par jour, actions métier avec leur support, page de détail.
func TestActiviteDesComptes(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	ctx := t.Context()

	jeton, bateau, tel := e.marin("marin@exemple.org", "Marin", "Alizé")
	id := e.id(jeton)
	fin := time.Now()
	e.naviguer(jeton, bateau, tel, fin.Add(-time.Hour), &fin)
	// Échec : rien de noté.
	if code, _ := e.appel("PATCH", "/bateaux/"+bateau, jeton, map[string]any{"nom": ""}); code < 400 {
		t.Fatalf("bateau sans nom accepté : %d", code)
	}
	web := e.webConnecte("marin@exemple.org")
	if rec := web.envoyer("POST", "/nautilink/deconnexion", map[string]string{}); rec.Code != http.StatusSeeOther {
		t.Fatalf("déconnexion : %d", rec.Code)
	}

	// Hits : comptés en mémoire, écrits par la tâche de fond, sans détail.
	if n := e.compter("SELECT count(*) FROM hits_jour"); n != 0 {
		t.Fatalf("hits écrits avant la tâche : %d", n)
	}
	if err := e.a.enregistrerHits(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM hits_jour WHERE utilisateur_id = $1", id); n != 1 {
		t.Fatalf("lignes de hits : %d", n)
	}
	if n := e.compter("SELECT nombre FROM hits_jour WHERE utilisateur_id = $1", id); n < 6 {
		t.Fatalf("hits : %d", n)
	}
	if n := e.compter("SELECT count(*) FROM utilisateurs WHERE id = $1 AND derniere_activite IS NOT NULL AND derniere_connexion IS NOT NULL", id); n != 1 {
		t.Fatal("dernière connexion ou dernière activité absente")
	}

	type ligne struct{ action, support string }
	lignes, err := e.a.b.pool.Query(ctx, "SELECT action, support FROM actions_compte WHERE utilisateur_id = $1 ORDER BY id", id)
	if err != nil {
		t.Fatal(err)
	}
	var vues []ligne
	for lignes.Next() {
		var l ligne
		if err := lignes.Scan(&l.action, &l.support); err != nil {
			t.Fatal(err)
		}
		vues = append(vues, l)
	}
	attendues := []ligne{{"Connexion", "android"}, {"Bateau ajouté", "android"}, {"Téléphone associé changé", "android"},
		{"Navigation démarrée", "android"}, {"Navigation terminée", "android"}, {"Connexion", "web"}, {"Déconnexion", "web"}}
	if len(vues) != len(attendues) {
		t.Fatalf("actions : %v", vues)
	}
	for i := range attendues {
		if vues[i] != attendues[i] {
			t.Fatalf("action %d : %v, attendu %v (%v)", i, vues[i], attendues[i], vues)
		}
	}

	// Liste et page de détail, réservées aux administrateurs et tracées.
	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")
	n := e.navigateur()
	if rec := n.envoyer("GET", "/nautilink-admin/utilisateurs/"+id+"/activite", nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("détail sans session : %d", rec.Code)
	}
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion admin : %d", rec.Code)
	}
	rec := n.envoyer("GET", "/nautilink-admin/utilisateurs", nil)
	for _, m := range []string{"Dernière connexion", "Dernière activité", `data-label="Navigations" class="nombre">1<`, `class="empilable triable"`, "static/tableau.js", "-admin/utilisateurs/" + id + "/activite"} {
		if !strings.Contains(rec.Body.String(), m) {
			t.Fatalf("liste sans %q", m)
		}
	}
	rec = n.envoyer("GET", "/nautilink-admin/utilisateurs/"+id+"/activite", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("détail : %d %s", rec.Code, rec.Body.String())
	}
	page := rec.Body.String()
	for _, m := range []string{"Hits par semaine", "Navigations par semaine", "1 navigations sur un an", `class="barre"`,
		"<title>Semaine du", "Navigation démarrée", "Android", "Application web", "Déconnexion"} {
		if !strings.Contains(page, m) {
			t.Fatalf("détail sans %q", m)
		}
	}
	if n := e.compter("SELECT count(*) FROM journal_admin WHERE ressource = 'activite' AND cible = $1", id); n != 1 {
		t.Fatalf("consultation tracée : %d", n)
	}
	// Les requêtes de l'espace administrateur ne sont pas des hits du compte.
	if rec := n.envoyer("GET", "/nautilink-admin/utilisateurs/pas-un-uuid/activite", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("identifiant illisible : %d", rec.Code)
	}

	// Purge : hits au-delà d'un an, actions au-delà de 30 jours.
	if _, err := e.a.b.pool.Exec(ctx, `INSERT INTO hits_jour VALUES ($1, current_date - 400, 5), ($1, current_date - 300, 7);
		`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := e.a.b.pool.Exec(ctx, `INSERT INTO actions_compte (utilisateur_id, le, action, support)
		VALUES ($1, now() - interval '31 days', 'Ancienne', 'web')`, id); err != nil {
		t.Fatal(err)
	}
	if err := e.a.purgerActivite(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM hits_jour WHERE utilisateur_id = $1", id); n != 2 {
		t.Fatalf("hits après la purge : %d", n)
	}
	if n := e.compter("SELECT count(*) FROM actions_compte WHERE action = 'Ancienne'"); n != 0 {
		t.Fatal("action de plus de 30 jours gardée")
	}
}

func TestGrapheSemaines(t *testing.T) {
	l := lundi(time.Date(2026, 12, 2, 23, 30, 0, 0, time.UTC)) // jeudi 3 décembre, 0 h 30 à Paris
	if l.Format(time.DateOnly) != "2026-11-30" || l.Weekday() != time.Monday {
		t.Fatalf("lundi : %v", l)
	}
	premier := l.AddDate(0, 0, -7*(semainesGraphe-1))
	g := grapheSemaines("Hits par semaine", "hits", map[string]int{l.Format(time.DateOnly): 10, premier.Format(time.DateOnly): 4}, premier)
	if len(g.Barres) != semainesGraphe || g.Total != "14 hits sur un an" {
		t.Fatalf("graphe : %d barres, %q", len(g.Barres), g.Total)
	}
	if g.Barres[0].Hauteur <= 0 || g.Barres[1].Hauteur != 0 || g.Barres[52].Hauteur <= g.Barres[0].Hauteur {
		t.Fatalf("hauteurs : %v %v %v", g.Barres[0], g.Barres[1], g.Barres[52])
	}
	if !strings.Contains(g.Barres[52].Bulle, "Semaine du 30/11/2026 : 10 hits") {
		t.Fatalf("bulle : %q", g.Barres[52].Bulle)
	}
}

// D-222 : actions faites par le serveur seul, support « serveur ».
func TestActionsDuServeur(t *testing.T) {
	e := nouvelEssai(t)
	ctx := t.Context()
	jeton, bateau, tel := e.marin("marin@exemple.org", "Marin", "Alizé")
	id := e.id(jeton)
	fin := time.Now().Add(-2 * time.Hour)
	ancienne, _, _ := e.naviguer(jeton, bateau, tel, fin.Add(-time.Hour), &fin)
	if _, err := e.a.b.pool.Exec(ctx, "UPDATE navigations SET supprimee_le = now() - interval '31 days' WHERE id = $1", ancienne); err != nil {
		t.Fatal(err)
	}
	if err := e.a.purgerLaCorbeille(ctx); err != nil {
		t.Fatal(err)
	}
	if _, code, _ := e.naviguer(jeton, bateau, tel, time.Now(), nil); code != http.StatusCreated {
		t.Fatalf("démarrage : %d", code)
	}
	horloge(e, time.Now().Add(3*time.Hour))
	if err := e.a.alertesDeRetard(ctx); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"Navigation supprimée de la corbeille", "Alerte de retard envoyée"} {
		if n := e.compter("SELECT count(*) FROM actions_compte WHERE utilisateur_id = $1 AND action = $2 AND support = 'serveur' AND session_id IS NULL",
			id, action); n != 1 {
			t.Fatalf("%s : %d", action, n)
		}
	}
}
