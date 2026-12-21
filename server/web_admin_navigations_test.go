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
	page("/navigations?recherche=MARIN@", "/nautilink-admin/navigations/"+id, "En cours", "marin@exemple.org")
	page("/utilisateurs/"+idNav, "/utilisateurs/"+idNav+"/navigations")
	page("/utilisateurs/"+idNav+"/navigations", "/nautilink-admin/navigations/"+id, "Voie d&#39;eau", "47.71234, -3.36789")
	page("/navigations/"+id, "Journal de bord", "Voie d&#39;eau", "ne peut être ni mise dans la corbeille")
	if c := e.compter("SELECT count(*) FROM journal_admin WHERE action = 'consultation' AND ressource = 'navigations'"); c != 3 {
		t.Fatalf("consultations tracées : %d", c)
	}

	// En cours : ni corbeille ni suppression.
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
