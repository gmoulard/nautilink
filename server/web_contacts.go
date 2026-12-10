package main

import (
	"net/http"
	"net/url"
)

// Pages « Amis » (TODO-4.3, D-176) : amis, invitations, accès, page
// d'invitation.

// ligneContact : un ami de la liste, avec les actions que la liste lui offre,
// comme la liste de l'application mobile (RG-CTC-04, RG-PAR-05, RG-PAR-06).
type ligneContact struct {
	contactJSON
	AccesID string // accès donné à cet ami : « Retirer l'accès »
	Renvoi  bool   // « Renvoyer l'invitation » : ami sans compte, invitation en attente ou expirée
	Donner  bool   // « Donner l'accès » : ni accès ni invitation en attente
}

type donneesContacts struct {
	Contacts      []ligneContact
	Saisie        contactJSON
	Invitations   []invitationJSON
	Donnes, Recus []accesJSON
}

var formulaireContact = map[string]string{"nom": "texte", "telephone": "texte", "email": "texte",
	"perimetre": "texte"}

// champsContact : formulaire en modification partielle ; un champ vide est effacé.
func champsContact(r *http.Request) champs {
	c := formulaireEnChamps(r, formulaireContact)
	for _, nom := range []string{"telephone", "email"} {
		if r.FormValue(nom) == "" {
			c[nom] = enJSON(nil)
		}
	}
	return c
}

func init() {
	messages["ami_supprime"] = "Ami supprimé : il n'a plus accès à vos navigations."
	messages["acces_retire"] = "Cet ami n'a plus accès à vos navigations."
	messages["acces_donne"] = "Invitation envoyée : votre ami voit vos navigations dès qu'il l'accepte."
	messages["acces_partage"] = "Votre ami a déjà un compte NautiLink : il voit vos navigations dès maintenant."
}

// retourInvitation : par e-mail, retour à la liste ; par téléphone, la fiche
// de l'ami, qui affiche le lien à lui transmettre (RG-PAR-04).
func retourInvitation(w http.ResponseWriter, r *http.Request, c, id string, i invitationJSON, ok string) {
	if i.Canal == "email" && r.FormValue("retour") == "liste" {
		http.Redirect(w, r, c+"/contacts?ok="+ok, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, c+"/contacts/"+id+"?ok="+ok, http.StatusSeeOther)
}

func (a *app) routesWebContacts(mux *http.ServeMux, c string) {
	liste := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage, saisie contactJSON) error {
		l, _, _, err := a.contacts(r.Context(), s.utilisateur, 0)
		if err != nil {
			return err
		}
		donnes, err := a.listeAcces(r.Context(), s.utilisateur, "navigateur")
		if err != nil {
			return err
		}
		recus, err := a.listeAcces(r.Context(), s.utilisateur, "ami")
		if err != nil {
			return err
		}
		lignes := make([]ligneContact, 0, len(l))
		for _, k := range l {
			g := ligneContact{contactJSON: k}
			for _, ac := range donnes {
				if k.UtilisateurID != nil && ac.Ami.ID == *k.UtilisateurID {
					g.AccesID = ac.ID
					break
				}
			}
			attente := k.Invite && k.EtatInvitation == "envoyee"
			g.Renvoi = k.Invite && k.UtilisateurID == nil && (attente || k.EtatInvitation == "expiree")
			g.Donner = g.AccesID == "" && !g.Renvoi && !attente
			lignes = append(lignes, g)
		}
		d.Titre, d.D = "Mes amis", donneesContacts{Contacts: lignes, Saisie: saisie, Donnes: donnes, Recus: recus}
		a.rendre(w, "contacts.html", d)
		return nil
	}
	fiche := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage, saisie *contactJSON) error {
		k, err := a.contact(r.Context(), a.b.pool, s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		inv, err := a.invitations(r.Context(), r, s.utilisateur, k.ID)
		if err != nil {
			return err
		}
		if saisie != nil {
			k = *saisie
		}
		if len(inv) > 0 {
			inv = inv[:1]
		}
		d.Titre, d.D = k.Nom, donneesContacts{Saisie: k, Invitations: inv}
		a.rendre(w, "contact.html", d)
		return nil
	}
	echec := func(w http.ResponseWriter, d *donneesPage, err error, page func() error) error {
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		return page()
	}
	saisie := func(r *http.Request, k contactJSON) contactJSON {
		k.Nom = r.FormValue("nom")
		t, e := r.FormValue("telephone"), r.FormValue("email")
		k.Telephone, k.Email = &t, &e
		return k
	}

	mux.HandleFunc("GET "+c+"/contacts", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		return liste(w, r, s, d, contactJSON{})
	}))
	mux.HandleFunc("POST "+c+"/contacts", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		k, _, err := a.creerContact(r.Context(), r, s.utilisateur, champsContact(r))
		if err != nil {
			return echec(w, d, err, func() error { return liste(w, r, s, d, saisie(r, contactJSON{})) })
		}
		http.Redirect(w, r, c+"/contacts/"+k.ID+"?ok=contact", http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("GET "+c+"/contacts/{id}", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		return fiche(w, r, s, d, nil)
	}))
	mux.HandleFunc("POST "+c+"/contacts/{id}", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if _, err := a.modifierContact(r.Context(), r, s.utilisateur, r.PathValue("id"), champsContact(r)); err != nil {
			return echec(w, d, err, func() error {
				k, err := a.contact(r.Context(), a.b.pool, s.utilisateur, r.PathValue("id"))
				if err != nil {
					return err
				}
				k = saisie(r, k)
				return fiche(w, r, s, d, &k)
			})
		}
		http.Redirect(w, r, c+"/contacts/"+r.PathValue("id")+"?ok=contact", http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/contacts/{id}/suppression", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := a.supprimerContact(r.Context(), s.utilisateur, r.PathValue("id")); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/contacts?ok=ami_supprime", http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/invitations/{id}/annulation", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		var contact *string
		_ = a.b.pool.QueryRow(r.Context(), "SELECT contact_id::text FROM invitations WHERE id::text = $1 AND navigateur_id = $2",
			r.PathValue("id"), s.utilisateur).Scan(&contact)
		if err := a.annulerInvitation(r.Context(), s.utilisateur, r.PathValue("id")); err != nil {
			return err
		}
		vers := c + "/contacts"
		if contact != nil {
			vers += "/" + *contact
		}
		http.Redirect(w, r, vers+"?ok=annulee", http.StatusSeeOther)
		return nil
	}))
	// « Renvoyer l'invitation », tant que l'ami n'a pas de compte (RG-PAR-05,
	// D-197) : par téléphone, la fiche affiche le nouveau lien.
	mux.HandleFunc("POST "+c+"/contacts/{id}/renvoi", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		i, err := a.renvoyerInvitation(r.Context(), r, s.utilisateur, r.PathValue("id"))
		if err != nil {
			if r.FormValue("retour") == "liste" {
				return echec(w, d, err, func() error { return liste(w, r, s, d, contactJSON{}) })
			}
			return echec(w, d, err, func() error { return fiche(w, r, s, d, nil) })
		}
		retourInvitation(w, r, c, r.PathValue("id"), i, "renvoyee")
		return nil
	}))
	// « Donner l'accès » : nouvelle invitation, périmètre navigateur, par
	// e-mail si l'ami en a un, sinon par téléphone (RG-PAR-02, RG-PAR-03) ;
	// l'ami la reçoit puis l'accepte, comme depuis la liste de l'application.
	mux.HandleFunc("POST "+c+"/contacts/{id}/acces", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		k, err := a.contact(r.Context(), a.b.pool, s.utilisateur, id)
		if err != nil {
			return err
		}
		canal := "telephone"
		if k.Email != nil {
			canal = "email"
		}
		i, err := a.nouvelleInvitation(r.Context(), r, s.utilisateur, champs{"contactId": enJSON(id),
			"canal": enJSON(canal), "perimetre": enJSON("navigateur")})
		if err != nil {
			return echec(w, d, err, func() error { return liste(w, r, s, d, contactJSON{}) })
		}
		ok := "acces_donne"
		if i.Etat == "acceptee" { // ami qui a déjà un compte (RG-CTC-06, D-305)
			ok = "acces_partage"
		}
		retourInvitation(w, r, c, id, i, ok)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/acces/{id}/retrait", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := a.retirerAcces(r.Context(), s.utilisateur, r.PathValue("id")); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/contacts?ok=acces_retire", http.StatusSeeOther)
		return nil
	}))

	// Page du lien d'invitation : connexion ou création d'un compte, puis
	// acceptation (RG-PAR-05) ; aucun accès sans compte (RG-PAR-01). Sans
	// session, le lien ouvre « Créer un compte » prérempli avec ce que
	// l'invitant a saisi pour l'ami, tout modifiable (RG-PAR-13, D-207).
	mux.HandleFunc("GET "+c+"/invitation", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		jeton := r.URL.Query().Get("jeton")
		_, _, nom, etat, _, err := a.invitationParJeton(r.Context(), jeton)
		if err != nil {
			return err
		}
		if s == nil {
			d.Titre, d.Retour = "Créer un compte", c+"/invitation?jeton="+url.QueryEscape(jeton)
			d.D = map[string]string{"Navigateur": nom, "Invitation": jeton}
			if etat == "envoyee" {
				if d.F["nom"], d.F["telephone"], d.F["email"], err = a.inviteDeLInvitation(r.Context(), jeton); err != nil {
					return err
				}
			}
			a.rendre(w, "inscription.html", d)
			return nil
		}
		d.Titre = "Invitation"
		d.D = map[string]string{"Navigateur": nom, "Jeton": jeton}
		a.rendre(w, "invitation.html", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/invitation", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if _, err := a.accepterInvitation(r.Context(), s.utilisateur, r.FormValue("jeton")); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/contacts?ok=accepte", http.StatusSeeOther)
		return nil
	}))
}
