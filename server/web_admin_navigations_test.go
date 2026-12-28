package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Navigations, journaux de bord, positions et alertes SOS dans l'espace
// administrateur (RG-ADM-03, TODO-7.1, TS-ADM-17) : consultation tracée,
// corbeille, restauration, suppression définitive avec confirmation.
func TestAdminNavigations(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")
	t0 := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	horloge(e, t0)
	nav, bateau, tel := e.marin("marin@exemple.org", "Marin", "Alizé")
	idNav := e.id(nav)
	id, _, _ := e.naviguer(nav, bateau, tel, t0, nil)
	if c, x := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, alerteSos(bateau, id, t0.Add(30*time.Minute), true)); c != 201 && c != 200 {
		t.Fatalf("SOS : %d %v", c, x)
	}

	n := e.navigateur()
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	page := func(chemin string, attendus ...string) {
		t.Helper()
		rec := n.envoyer("GET", "/nautilink-admin"+chemin, nil)
		if rec.Code != 200 {
			t.Fatalf("%s : %d", chemin, rec.Code)
		}
		for _, a := range attendus {
			if !strings.Contains(rec.Body.String(), a) {
				t.Fatalf("%s : %q absent", chemin, a)
			}
		}
	}
	page("/navigations?recherche=MARIN@", "/nautilink-admin/navigations/"+id, "En cours", "marin@exemple.org", "Taille totale", " Ko")
	page("/utilisateurs/"+idNav, "/utilisateurs/"+idNav+"/navigations")
	page("/navigations/"+id, "Place en base par type de données", "Fiche de la navigation", "Journal : Début de navigation", "Journal de bord", "Alizé")
	tailles, err := e.a.taillesParType(t.Context(), id)
	total, err2 := e.a.placeDeNavigation(t.Context(), id)
	var somme int64
	for _, l := range tailles {
		somme += l.Taille
	}
	if err != nil || err2 != nil || somme != total || total == 0 {
		t.Fatalf("tailles : %v %v, somme %d, total %d", err, err2, somme, total)
	}
	// Photo du journal : montrée dans la fiche, servie à l'administrateur seul.
	var evt string
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT id FROM evenements WHERE navigation_id = $1 AND type = 'debut'", id).Scan(&evt); err != nil {
		t.Fatal(err)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "INSERT INTO fichiers (evenement_id, type_media, contenu) VALUES ($1, 'image/jpeg', 'essai')", evt); err != nil {
		t.Fatal(err)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE evenements SET fichier_type = 'image/jpeg', fichier_taille = 5 WHERE id = $1", evt); err != nil {
		t.Fatal(err)
	}
	adressePhoto := "/nautilink-admin/navigations/" + id + "/fichiers/" + evt
	page("/navigations/"+id, "Photos (fichiers)", `src="`+adressePhoto+`"`)
	if rec := n.envoyer("GET", adressePhoto, nil); rec.Code != 200 || rec.Body.String() != "essai" {
		t.Fatalf("photo : %d", rec.Code)
	}
	if rec := e.navigateur().envoyer("GET", adressePhoto, nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("photo sans connexion : %d", rec.Code)
	}
	page("/utilisateurs", "Espace disque", "Applications", ">NautiLink</td>", " Ko</td>")
	if x := nomsApplications("nautilink,roadlink"); x != "NautiLink et Roadlink" {
		t.Errorf("applications : %q", x)
	}
	page("/utilisateurs/"+idNav+"/navigations", "/nautilink-admin/navigations/"+id, "Voie d&#39;eau", "47.71234, -3.36789")
	page("/navigations/"+id, "Journal de bord", "Voie d&#39;eau", "Cette navigation est en cours.", "Supprimer définitivement")
	if c := e.compter("SELECT count(*) FROM journal_admin WHERE action = 'consultation' AND ressource = 'navigations'"); c != 5 {
		t.Fatalf("consultations tracées : %d", c)
	}

	// En cours : pas de corbeille.
	if rec := n.envoyer("POST", "/nautilink-admin/navigations/"+id+"/corbeille", nil); rec.Code != http.StatusConflict {
		t.Fatalf("corbeille en cours : %d", rec.Code)
	}
	if c, x := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(t0.Add(2 * time.Hour))}); c != 200 {
		t.Fatalf("fin : %d %v", c, x)
	}
	if rec := n.envoyer("POST", "/nautilink-admin/navigations/"+id+"/corbeille", nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("corbeille : %d", rec.Code)
	}
	if e.compter("SELECT count(*) FROM navigations WHERE id = $1 AND supprimee_le IS NOT NULL", id) != 1 {
		t.Fatal("navigation hors de la corbeille")
	}
	page("/navigations/"+id, "Dans la corbeille jusqu", "Restaurer la navigation")
	if rec := n.envoyer("POST", "/nautilink-admin/navigations/"+id+"/restauration", nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("restauration : %d", rec.Code)
	}
	if e.compter("SELECT count(*) FROM navigations WHERE id = $1 AND supprimee_le IS NULL", id) != 1 {
		t.Fatal("navigation non restaurée")
	}
	// Suppression définitive : confirmation exigée ; alertes SOS gardées.
	if rec := n.envoyer("POST", "/nautilink-admin/navigations/"+id+"/suppression", nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sans confirmation : %d", rec.Code)
	}
	rec := n.envoyer("POST", "/nautilink-admin/navigations/"+id+"/suppression", map[string]string{"confirmation": "oui"})
	if rec.Code != http.StatusSeeOther || !strings.HasSuffix(rec.Header().Get("Location"), "/utilisateurs/"+idNav+"/navigations?ok=supprime") {
		t.Fatalf("suppression : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if e.compter("SELECT count(*) FROM navigations WHERE id = $1", id) != 0 || e.compter("SELECT count(*) FROM alertes_sos WHERE navigateur_id = $1", idNav) != 1 {
		t.Fatal("suppression définitive")
	}
	for _, a := range []string{"corbeille", "restauration", "suppression"} {
		if e.compter("SELECT count(*) FROM journal_admin WHERE action = $1 AND ressource = 'navigations' AND cible = $2", a, id) != 1 {
			t.Fatalf("%s non tracée", a)
		}
	}
	// Sans session administrateur : renvoi vers la connexion.
	if rec := e.navigateur().envoyer("GET", "/nautilink-admin/navigations/"+id, nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("sans session : %d", rec.Code)
	}
}

// Navigation en cours supprimée par l'administrateur (RG-ADM-19, TS-ADM-19) :
// le téléphone est prévenu à son envoi suivant, son démarrage rejoué ne la
// recrée pas, un SOS part quand même et le bateau peut repartir.
func TestAdminSupprimerNavigationEnCours(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")
	t0 := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	horloge(e, t0)
	nav, bateau, tel := e.marin("marin@exemple.org", "Marin", "Alizé")
	id := uuid(t)
	depart := demarrage(bateau, tel, t0, 47, -3)
	depart["debut"].(map[string]any)["id"] = uuid(t)
	if c, x := e.appel("PUT", "/navigations/"+id, nav, depart); c != 201 {
		t.Fatalf("démarrage : %d %v", c, x)
	}
	n := e.navigateur()
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	adresse := "/nautilink-admin/navigations/" + id + "/suppression"
	if rec := n.envoyer("POST", adresse, nil); rec.Code != http.StatusUnprocessableEntity || e.compter("SELECT count(*) FROM navigations WHERE id = $1", id) != 1 {
		t.Fatalf("sans confirmation : %d", rec.Code)
	}
	if rec := n.envoyer("POST", adresse, map[string]string{"confirmation": "oui"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("suppression : %d", rec.Code)
	}
	if e.compter("SELECT count(*) FROM navigations WHERE id = $1", id) != 0 || e.compter("SELECT count(*) FROM evenements WHERE navigation_id = $1", id) != 0 {
		t.Fatal("navigation non supprimée")
	}
	if e.compter("SELECT count(*) FROM journal_admin WHERE action = 'suppression' AND ressource = 'navigations' AND cible = $1", id) != 1 {
		t.Fatal("suppression non tracée")
	}

	refusee := func(quoi string, c int, x map[string]any) {
		t.Helper()
		if c != http.StatusConflict || x["code"] != "navigation_cloturee" || !strings.Contains(x["message"].(string), "supprimée par l'administration") {
			t.Fatalf("%s : %d %v", quoi, c, x)
		}
	}
	ev := uuid(t)
	c, x := e.appel("PUT", "/navigations/"+id+"/evenements/"+ev, nav, map[string]any{"id": ev, "type": "note", "texte": "Cap au large",
		"heureAcquisition": heure(t0.Add(10 * time.Minute))})
	refusee("événement", c, x)
	c, x = e.appel("PUT", "/navigations/"+id, nav, depart)
	refusee("démarrage rejoué", c, x)

	if c, x := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, alerteSos(bateau, id, t0.Add(30*time.Minute), true)); c != 201 {
		t.Fatalf("SOS : %d %v", c, x)
	}
	// Web : la page du SOS restée ouverte propose le choix du bateau, l'alerte part.
	m := e.navigateur()
	if rec := m.envoyer("POST", "/nautilink/connexion", map[string]string{"email": "marin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion du navigateur : %d", rec.Code)
	}
	if rec := m.envoyer("GET", "/nautilink/sos?navigation="+id, nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), bateau) {
		t.Fatalf("page du SOS : %d", rec.Code)
	}
	if rec := m.envoyer("POST", "/nautilink/sos", map[string]string{"navigationId": id, "bateauId": bateau}); rec.Code != http.StatusSeeOther {
		t.Fatalf("SOS sur le Web : %d %s", rec.Code, rec.Body)
	}
	if c := e.compter("SELECT count(*) FROM alertes_sos WHERE bateau_id = $1", bateau); c != 2 {
		t.Fatalf("alertes : %d", c)
	}
	if _, c, x := e.naviguer(nav, bateau, tel, t0.Add(time.Hour), nil); c != 201 {
		t.Fatalf("nouveau démarrage : %d %v", c, x)
	}
}

func TestTailleTexte(t *testing.T) {
	for n, attendu := range map[int64]string{0: "—", 850: "850 o", 12595: "12,3 Ko", 4 << 20: "4,0 Mo"} {
		if x := tailleTexte(n); x != attendu {
			t.Errorf("%d : %q au lieu de %q", n, x, attendu)
		}
	}
}
