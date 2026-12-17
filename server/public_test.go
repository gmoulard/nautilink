package main

import (
	"strings"
	"testing"
	"time"
)

// TestLienPublic : avec PostgreSQL : lien public d'une navigation
// (RG-PAR-15, D-233) : page, direct et exports sans compte, sans la liste
// des amis ; donné au navigateur seul ; désactivé, recréé ; plus valable
// trois mois après la fin ; réglage du compte pour les nouvelles
// navigations.
func TestLienPublic(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	t0 := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)
	horloge(e, t0.Add(10*time.Hour))
	f := t0.Add(time.Hour)
	id, _, _ := e.naviguer(nav, bateau, tel, t0, &f)
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Capitainerie", "telephone": "06 99 88 77 66", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	paul := e.compte("paul@exemple.org", "Paul")
	e.suivre(nav, paul, "paul@exemple.org", "navigateur", "")

	_, d := e.appel("GET", "/navigations/"+id, nav, nil)
	lien, _ := d["lienPublic"].(string)
	if !strings.HasPrefix(lien, "https://exemple.org/nautilink/public/") {
		t.Fatalf("lien public absent pour le navigateur : %v", d["lienPublic"])
	}
	if _, d := e.appel("GET", "/navigations/"+id, paul, nil); d["lienPublic"] != nil {
		t.Fatal("lien public donné à un ami")
	}
	chemin := strings.TrimPrefix(lien, "https://exemple.org")
	anonyme := e.navigateur()
	rec := anonyme.envoyer("GET", chemin, nil)
	page := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(page, "Alizé") || !strings.Contains(page, "Exporter en PDF") ||
		!strings.Contains(page, "Cette page publique s'ouvre sans compte") {
		t.Fatalf("page publique : %d %s", rec.Code, page)
	}
	for _, interdit := range []string{"Capitainerie", "titre-personnes", "Modification", "/navigations/" + id, "Retour au log de nav"} {
		if strings.Contains(page, interdit) {
			t.Fatalf("page publique avec %q", interdit)
		}
	}
	if rec.Header().Get("X-Robots-Tag") == "" {
		t.Error("page publique sans X-Robots-Tag")
	}
	for _, suite := range []string{"/pdf", "/csv", "/yaml", "/gpx", "/direct?depuis=0&version=0"} {
		if rec := anonyme.envoyer("GET", chemin+suite, nil); rec.Code != 200 {
			t.Fatalf("%s : %d", suite, rec.Code)
		}
	}
	if rec := anonyme.envoyer("GET", "/nautilink/public/inconnu-inconnu-inconnu-inconnu-0000", nil); rec.Code != 404 {
		t.Fatalf("jeton inconnu : %d", rec.Code)
	}
	// La page du navigateur montre le lien ; celle de l'ami non.
	web := e.webConnecte("nav@exemple.org")
	if p := web.envoyer("GET", "/nautilink/navigations/"+id, nil).Body.String(); !strings.Contains(p, lien) {
		t.Fatal("lien absent de la page du navigateur")
	}
	if p := e.webConnecte("paul@exemple.org").envoyer("GET", "/nautilink/navigations/"+id, nil).Body.String(); strings.Contains(p, "/public/") {
		t.Fatal("lien public sur la page de l'ami")
	}
	// Nouveau lien : l'ancien ne marche plus.
	if rec := web.envoyer("POST", "/nautilink/navigations/"+id+"/lien-public", map[string]string{"action": "creer"}); rec.Code != 303 {
		t.Fatalf("nouveau lien : %d", rec.Code)
	}
	if rec := anonyme.envoyer("GET", chemin, nil); rec.Code != 404 {
		t.Fatalf("ancien lien encore valable : %d", rec.Code)
	}
	_, d = e.appel("GET", "/navigations/"+id, nav, nil)
	lien2, _ := d["lienPublic"].(string)
	chemin2 := strings.TrimPrefix(lien2, "https://exemple.org")
	if lien2 == "" || lien2 == lien || anonyme.envoyer("GET", chemin2, nil).Code != 200 {
		t.Fatalf("nouveau lien : %q", lien2)
	}
	// Un ami ne change pas le lien.
	if rec := e.webConnecte("paul@exemple.org").envoyer("POST", "/nautilink/navigations/"+id+"/lien-public", map[string]string{"action": "desactiver"}); rec.Code == 303 {
		t.Fatal("un ami a désactivé le lien")
	}
	// Trois mois après la fin : plus valable.
	horloge(e, f.AddDate(0, 3, 0).Add(time.Minute))
	if rec := anonyme.envoyer("GET", chemin2, nil); rec.Code != 404 {
		t.Fatalf("lien après trois mois : %d", rec.Code)
	}
	horloge(e, t0.Add(10*time.Hour))
	// Désactivé.
	if rec := web.envoyer("POST", "/nautilink/navigations/"+id+"/lien-public", map[string]string{"action": "desactiver"}); rec.Code != 303 {
		t.Fatalf("désactivation : %d", rec.Code)
	}
	if rec := anonyme.envoyer("GET", chemin2, nil); rec.Code != 404 {
		t.Fatalf("lien désactivé encore valable : %d", rec.Code)
	}
	if p := web.envoyer("GET", "/nautilink/navigations/"+id, nil).Body.String(); !strings.Contains(p, "Créer un lien public") {
		t.Fatal("« Créer un lien public » absent")
	}
	// E-mail de début à un ami : lien public de la navigation.
	h := t0.Add(5 * time.Hour)
	id3, _, _ := e.naviguer(nav, bateau, tel, t0.Add(4*time.Hour), &h)
	_, d3 := e.appel("GET", "/navigations/"+id3, nav, nil)
	if l, _ := d3["lienPublic"].(string); l == "" || !strings.Contains(e.courrier.dernier(t, "paul@exemple.org"), l) {
		t.Fatalf("e-mail de début sans le lien public %q", l)
	}
	// Réglage du compte décoché : nouvelle navigation sans lien.
	if code, r := e.appel("PATCH", "/compte", nav, map[string]any{"lienPublic": false}); code != 200 || r["lienPublic"] != false {
		t.Fatalf("réglage : %d %v", code, r)
	}
	g := t0.Add(3 * time.Hour)
	id2, _, _ := e.naviguer(nav, bateau, tel, t0.Add(2*time.Hour), &g)
	if _, d := e.appel("GET", "/navigations/"+id2, nav, nil); d["lienPublic"] != nil {
		t.Fatal("lien public malgré le réglage décoché")
	}
}

// TestLienPublicValide : validité sans base (RG-PAR-15).
func TestLienPublicValide(t *testing.T) {
	j := "jeton"
	fin := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	n := navLigne{jetonPublic: &j}
	if !lienPublicValide(n, fin.AddDate(5, 0, 0)) {
		t.Error("navigation en cours : lien refusé")
	}
	n.finEnr = &fin
	if !lienPublicValide(n, fin.AddDate(0, 2, 27)) || lienPublicValide(n, fin.AddDate(0, 3, 1)) {
		t.Error("trois mois après la fin")
	}
	n.supprimee = &fin
	if lienPublicValide(n, fin) {
		t.Error("corbeille : lien accepté")
	}
	if lienPublicValide(navLigne{}, fin) {
		t.Error("sans jeton : lien accepté")
	}
}

// lienPublicDe : lien public de la navigation [id], tel que les e-mails aux
// amis le donnent (RG-PAR-15).
func (e *essai) lienPublicDe(id string) string {
	e.t.Helper()
	n, err := e.a.navigation(e.t.Context(), e.a.b.pool, id)
	if err != nil || n.jetonPublic == nil {
		e.t.Fatalf("navigation %s sans lien public : %v", id, err)
	}
	return "https://exemple.org/nautilink/public/" + *n.jetonPublic
}
