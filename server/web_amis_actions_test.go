package main

import (
	"strings"
	"testing"
)

// TestRenduListeAmis : actions de chaque ami dans la liste « Mes amis », comme
// sur la liste de l'application mobile (D-295, RG-CTC-02, RG-CTC-04, RG-PAR-05,
// RG-PAR-06) : modifier et supprimer toujours ; retirer l'accès s'il y en a un ;
// renvoyer l'invitation sans compte, invitation en attente ou expirée ;
// donner l'accès sans accès ni invitation en attente.
func TestRenduListeAmis(t *testing.T) {
	texte := func(s string) *string { return &s }
	ligne := func(id, nom, etat string, invite bool, compte *string) ligneContact {
		return ligneContact{contactJSON: contactJSON{ID: id, Nom: nom, Email: texte(nom + "@exemple.org"),
			EtatInvitation: etat, Invite: invite, UtilisateurID: compte}}
	}
	suit := ligne("c1", "suit", "acceptee", true, texte("u1"))
	suit.AccesID = "a1"
	attente := ligne("c2", "attente", "envoyee", true, nil)
	attente.Renvoi = true
	expiree := ligne("c3", "expiree", "expiree", true, nil)
	expiree.Renvoi = true
	retire := ligne("c4", "retire", "aucune", false, texte("u4"))
	retire.Donner = true
	d := &donneesPage{Base: "/nautilink", Connecte: true, Titre: "Mes amis",
		D: donneesContacts{Contacts: []ligneContact{suit, attente, expiree, retire}}}
	page := rendu(t, "contacts.html", d)

	// Une ligne par ami, de « <tr> » à « </tr> ».
	lignes := map[string]string{}
	for _, nom := range []string{"suit", "attente", "expiree", "retire"} {
		debut := strings.Index(page, ">"+nom+"</a>")
		if debut < 0 {
			t.Fatalf("ami %q absent : %s", nom, page)
		}
		fin := strings.Index(page[debut:], "</tr>")
		lignes[nom] = page[debut : debut+fin]
	}
	attendus := map[string][]string{
		"suit":    {"/contacts/c1\">Modifier", "/acces/a1/retrait", "/contacts/c1/suppression"},
		"attente": {"/contacts/c2\">Modifier", "/contacts/c2/renvoi", "/contacts/c2/suppression"},
		"expiree": {"/contacts/c3/renvoi", "/contacts/c3/suppression"},
		"retire":  {"/contacts/c4/acces", "/contacts/c4/suppression"},
	}
	interdits := map[string][]string{
		"suit":    {"/renvoi", "/contacts/c1/acces"},
		"attente": {"/retrait", "/contacts/c2/acces"},
		"expiree": {"/retrait", "/contacts/c3/acces"},
		"retire":  {"/retrait", "/renvoi"},
	}
	for nom, l := range lignes {
		for _, a := range attendus[nom] {
			if !strings.Contains(l, a) {
				t.Errorf("ami %q sans %q : %s", nom, a, l)
			}
		}
		for _, i := range interdits[nom] {
			if strings.Contains(l, i) {
				t.Errorf("ami %q avec %q : %s", nom, i, l)
			}
		}
		// Les gestes qui détruisent se confirment sur place, avec « Annuler »
		// et sans case à cocher (D-308).
		if strings.Count(l, `name="confirmation"`) != 0 || strings.Count(l, ">Annuler</a>") != strings.Count(l, "<details") {
			t.Errorf("ami %q : confirmation sans « Annuler » ou avec case : %s", nom, l)
		}
	}
}
