package main

import (
	"log"
	"net/http"
)

// Connexion à l'espace administrateur par Google (D-375, RG-ADM-07) :
// « Continuer avec Google » de la page de connexion de l'espace
// administrateur suit le même flux que l'Application web (web_identites.go),
// avec la même adresse de retour déclarée chez Google ; le cookie d'état porte
// le repère retourAdmin. Au retour, l'adresse doit être garantie vérifiée par
// Google et figurer dans la liste blanche des administrateurs
// (NAUTILINK_ADMINS et écran « Réglages », web_reglages_admins.go) ; sinon la connexion est refusée. Le compte NautiLink de
// cette adresse est ouvert, ou créé s'il n'existe pas (avertissement bêta
// tenu pour accepté), comme par « Continuer avec Google » de l'Application
// web, puis la session de l'espace administrateur est ouverte, « Rester
// connecté » comme la case cochée par défaut (D-160).

// retourAdmin : repère gardé à la place de l'adresse de retour dans le cookie
// d'état ; ce n'est pas une adresse, retourSur ne le laisse jamais passer.
const retourAdmin = "admin"

// pageConnexionAdmin : page de connexion de l'espace administrateur avec un
// message d'erreur.
func (a *app) pageConnexionAdmin(w http.ResponseWriter, r *http.Request, statut int, erreur string) {
	d := a.donneesAdminDe(r)
	d.Titre, d.Erreur, d.F["rester"] = "Connexion à l'espace administrateur", erreur, "oui"
	w.Header().Set("X-Robots-Tag", "noindex")
	w.WriteHeader(statut)
	a.rendreAdmin(w, "admin-connexion.html", d)
}

// connexionAdminFournisseur : jeton d'identité déjà vérifié (signature,
// destinataire, nonce) ; liste blanche, compte, session de l'espace
// administrateur.
func (a *app) connexionAdminFournisseur(w http.ResponseWriter, r *http.Request, f *fournisseurWeb, jeton string, idt identiteExterne) {
	email, err := normaliserEmail(idt.Email)
	autorise := false
	if err == nil && idt.EmailVerifie {
		if autorise, err = a.estAdmin(r.Context(), email); err != nil {
			log.Printf("connexion %s à l'espace administrateur : %v", f.nom, err)
			a.pageConnexionAdmin(w, r, http.StatusInternalServerError, "La connexion par "+f.libelle+" n'a pas abouti : recommencez.")
			return
		}
	}
	if !autorise {
		log.Printf("connexion %s à l'espace administrateur (IP %s) refusée : adresse %q (vérifiée : %t) hors de NAUTILINK_ADMINS",
			f.nom, adresseClient(r), idt.Email, idt.EmailVerifie)
		a.pageConnexionAdmin(w, r, http.StatusForbidden, "Cette adresse "+f.libelle+" n'est pas autorisée comme administrateur.")
		return
	}
	id, err := a.connexionExterne(r.Context(), r, f.nom, jeton, versionAvertissement, "")
	var session string
	if err == nil {
		session, err = a.ouvrirSessionAdmin(r.Context(), id, true)
	}
	if err != nil {
		m, err2 := messageErreur(err)
		if err2 != nil {
			log.Printf("connexion %s à l'espace administrateur : %v", f.nom, err2)
			m = "La connexion par " + f.libelle + " n'a pas abouti : recommencez."
		}
		a.pageConnexionAdmin(w, r, http.StatusForbidden, m)
		return
	}
	log.Printf("connexion %s à l'espace administrateur (IP %s) : %s, compte %s", f.nom, adresseClient(r), email, id)
	a.poserCookieAdmin(w, session, true)
	a.rendreAdmin(w, "admin-entree.html", a.donneesAdminDe(r))
}
