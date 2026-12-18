package main

import (
	"net/http"
	"strings"
	"testing"
)

// Modification d'un ami depuis la fiche du compte dans l'espace
// administrateur (RG-ADM-15, D-337) : une nouvelle adresse rattache l'ami au
// compte de cette adresse, l'ancien compte perd ses accès.
func TestAdminModifieAmi(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")
	nav := e.compte("marin@exemple.org", "Marin")
	ancien := e.compte("ancien@exemple.org", "Ancien")
	nouveau := e.compte("nouveau@exemple.org", "Nouveau")
	e.confirmerEmail("marin@exemple.org")
	e.confirmerEmail("ancien@exemple.org")
	e.confirmerEmail("nouveau@exemple.org")
	idNav, idAncien, idNouveau := e.id(nav), e.id(ancien), e.id(nouveau)

	code, k := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Guillaume", "email": "ancien@exemple.org", "perimetre": "navigateur"})
	if code != 201 || k["utilisateurId"] != idAncien {
		t.Fatalf("ami : %d %v", code, k)
	}
	id := k["id"].(string)
	acces := func(ami string) int {
		return e.compter("SELECT count(*) FROM acces WHERE navigateur_id = $1 AND ami_id = $2", idNav, ami)
	}
	if acces(idAncien) != 1 {
		t.Fatal("accès d'office de l'ancien compte absent")
	}

	n := e.navigateur()
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	fiche := "/nautilink-admin/utilisateurs/" + idNav
	if rec := n.envoyer("GET", fiche, nil); !strings.Contains(rec.Body.String(), `action="/nautilink-admin/contacts/`+id+`"`) {
		t.Fatal("formulaire de modification de l'ami absent")
	}
	// Adresse invalide : refusée, fiche réaffichée.
	if rec := n.envoyer("POST", "/nautilink-admin/contacts/"+id, map[string]string{"nom": "Guillaume", "email": "pas-une-adresse"}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("adresse invalide : %d", rec.Code)
	}
	// Nouvelle adresse : rattachement au nouveau compte, accès déplacés.
	rec := n.envoyer("POST", "/nautilink-admin/contacts/"+id, map[string]string{"nom": "Guillaume M.", "telephone": "06 12 34 56 78", "email": "Nouveau@exemple.org"})
	if rec.Code != http.StatusSeeOther || !strings.HasSuffix(rec.Header().Get("Location"), "/utilisateurs/"+idNav+"?ok=enregistre") {
		t.Fatalf("modification : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	c, err := e.a.contact(t.Context(), e.a.b.pool, idNav, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Nom != "Guillaume M." || c.Email == nil || *c.Email != "nouveau@exemple.org" || c.Telephone == nil ||
		c.UtilisateurID == nil || *c.UtilisateurID != idNouveau {
		t.Fatalf("ami modifié : %+v", c)
	}
	if acces(idAncien) != 0 || acces(idNouveau) != 1 {
		t.Fatalf("accès : ancien %d, nouveau %d", acces(idAncien), acces(idNouveau))
	}
	if e.compter("SELECT count(*) FROM journal_admin WHERE action = 'modification' AND ressource = 'contacts' AND cible = $1", id) != 1 {
		t.Fatal("modification non tracée")
	}
	// Même adresse, autre casse : rien ne change pour le rattachement.
	n.envoyer("POST", "/nautilink-admin/contacts/"+id, map[string]string{"nom": "Guillaume", "email": "NOUVEAU@exemple.org"})
	if acces(idNouveau) != 1 {
		t.Fatal("accès perdus sans changement d'adresse")
	}
}
