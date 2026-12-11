package main

import (
	"net/http"
	"strings"
	"time"
)

// Application web du compte par défaut (TODO-6.40, RG-CPT-18 à RG-CPT-22,
// D-265, D-266) : créé au premier geste utile (« Démarrer navigation »,
// « Ajouter un ami », « SOS - Mayday ») depuis la page « Avant de commencer »
// où ces pages renvoient un visiteur (D-307) ; bandeau du cadre ; « Protéger mon compte »
// dans « Mon compte » ; page du lien de fusion.

// dureeCookieParDefaut : le compte par défaut n'existe que par son cookie
// (RG-CPT-19).
const dureeCookieParDefaut = 10 * 365 * 24 * time.Hour

func init() {
	messages["protege"] = "Un e-mail vous a été envoyé : ouvrez le lien pour confirmer votre adresse et protéger votre compte."
	messages["fusionne"] = "Comptes réunis."
	messages["ancien_garde"] = "Votre compte est gardé seul ; l'autre compte a été supprimé."
}

func (a *app) poserCookieParDefaut(w http.ResponseWriter, jeton string) {
	http.SetCookie(w, &http.Cookie{Name: nomCookie, Value: jeton, Path: a.cfg.Chemin + "/",
		MaxAge: int(dureeCookieParDefaut.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

// gesteUtile : pages où un visiteur sans compte peut recevoir un compte par
// défaut (RG-CPT-18).
func gesteUtile(retour string) bool {
	for _, p := range []string{"/demarrer", "/contacts/nouveau", "/sos"} {
		if strings.Contains(retour, p) {
			return true
		}
	}
	return false
}

type donneesFusion struct{ Jeton string }

func (a *app) routesWebComptesParDefaut(mux *http.ServeMux, c string) {
	// Entrée sans compte (D-307) : page où mènent « Démarrer navigation » et
	// « SOS - Mayday » cliqués hors session ; connecté, la page demandée.
	mux.HandleFunc("GET "+c+"/sans-compte", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		d.Retour = r.URL.Query().Get("retour")
		if s != nil || !gesteUtile(d.Retour) {
			http.Redirect(w, r, a.retourSur(d.Retour), http.StatusSeeOther)
			return nil
		}
		d.Titre = "Avant de commencer"
		a.rendre(w, "sans-compte.html", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/par-defaut", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		retour := a.retourSur(r.FormValue("retour"))
		if s != nil {
			http.Redirect(w, r, retour, http.StatusSeeOther)
			return nil
		}
		// Champ piège invisible : rempli, c'est un robot (défi anti-robot
		// simple, sans service externe).
		if r.FormValue("site") != "" {
			return errInterdit("interdit", "Requête refusée.")
		}
		id, _, err := a.creerCompteParDefaut(r.Context(), r, d.Langue, r.FormValue("avertissement"), "")
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			d.Titre, d.Retour = "Avant de commencer", r.FormValue("retour")
			w.WriteHeader(http.StatusUnprocessableEntity)
			a.rendre(w, "sans-compte.html", d)
			return nil
		}
		jeton, _, err := a.ouvrirSession(r.Context(), id, "web", true)
		if err != nil {
			return err
		}
		a.poserCookieParDefaut(w, jeton)
		http.Redirect(w, r, retour, http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/compte/protection", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		err := a.protegerParEmail(r.Context(), r, s.utilisateur, r.FormValue("email"), r.FormValue("motdepasse"))
		if err == nil {
			http.Redirect(w, r, c+"/compte?ok=protege", http.StatusSeeOther)
			return nil
		}
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		p, err := a.profil(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		d.F["email"] = r.FormValue("email")
		w.WriteHeader(http.StatusUnprocessableEntity)
		d.Titre, d.D = "Mon compte", p
		a.rendre(w, "compte.html", d)
		return nil
	}))
	mux.HandleFunc("GET "+c+"/fusion", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		jeton := r.URL.Query().Get("jeton")
		if _, _, err := a.lienFusion(r.Context(), jeton); err != nil {
			return err
		}
		d.Titre, d.D = "Réunir vos comptes", donneesFusion{jeton}
		a.rendre(w, "fusion.html", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/fusion", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		choix := r.FormValue("choix")
		if err := a.choisirFusion(r.Context(), r.FormValue("jeton"), choix); err != nil {
			return err
		}
		ok := "fusionne"
		if choix == "ancien" {
			ok = "ancien_garde"
		}
		http.Redirect(w, r, c+"/connexion?ok="+ok, http.StatusSeeOther)
		return nil
	}))
}
