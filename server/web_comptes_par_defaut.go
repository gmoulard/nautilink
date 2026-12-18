package main

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Application web du compte par défaut (TODO-6.40, TODO-6.82, RG-CPT-18 à
// RG-CPT-24, D-265, D-266, D-412) : créé d'office à la première ouverture,
// une fois l'avertissement accepté (page « Avertissement », défi anti-robot),
// comme sur l'iPhone ; compte gardé de côté à la connexion à un autre compte.
// Avant D-412 : créé au premier geste utile (« Démarrer navigation »,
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

type donneesFusion struct {
	Jeton   string
	Reprise repriseFusion
}

// nomCookieGarde : jeton du compte par défaut gardé de côté sur ce
// navigateur Internet pendant qu'un autre compte y est ouvert (RG-CPT-23,
// D-412) ; repris quand l'autre compte est quitté.
const nomCookieGarde = "nautilink_garde"

func (a *app) poserCookieGarde(w http.ResponseWriter, jeton string) {
	age := int(dureeCookieParDefaut.Seconds())
	if jeton == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{Name: nomCookieGarde, Value: jeton, Path: a.cfg.Chemin + "/",
		MaxAge: age, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

// jetonParDefautValable : utilisateur du compte par défaut de ce jeton, ou "".
func (a *app) jetonParDefautValable(ctx context.Context, jeton string) string {
	var id string
	if jeton == "" || a.b.pool.QueryRow(ctx, `SELECT u.id FROM sessions s JOIN utilisateurs u ON u.id = s.utilisateur_id
		WHERE s.jeton_acces = $1 AND u.par_defaut`, empreinte(jeton)).Scan(&id) != nil {
		return ""
	}
	return id
}

// mettreDeCote : connexion à [autre] depuis un navigateur Internet qui porte
// un compte par défaut (RG-CPT-23, D-412) : il est gardé de côté (cookie
// nautilink_garde) ; rend vrai s'il a des données, pour proposer
// « Fusionner » ou « Garder sur cet appareil ».
func (a *app) mettreDeCote(ctx context.Context, w http.ResponseWriter, r *http.Request, autre string) bool {
	jeton, parCookie := jetonDe(r)
	if !parCookie {
		return false
	}
	id := a.jetonParDefautValable(ctx, jeton)
	if id == "" || id == autre {
		return false
	}
	a.poserCookieGarde(w, jeton)
	vide, err := a.compteVide(ctx, id)
	return err == nil && !vide
}

// apresConnexion : page qui suit une connexion : le choix « Fusionner » ou
// « Garder sur cet appareil » quand un compte par défaut non vide a été mis
// de côté, sinon [retour].
func (a *app) apresConnexion(ctx context.Context, w http.ResponseWriter, r *http.Request, autre, retour string) string {
	if a.mettreDeCote(ctx, w, r, autre) {
		return a.cfg.Chemin + "/compte-par-defaut?retour=" + url.QueryEscape(retour)
	}
	return retour
}

// reprendreGarde : compte par défaut gardé de côté repris, s'il existe
// encore (RG-CPT-23) ; rend son jeton, ou "".
func (a *app) reprendreGarde(ctx context.Context, w http.ResponseWriter, r *http.Request) string {
	c, err := r.Cookie(nomCookieGarde)
	if err != nil || c.Value == "" {
		return ""
	}
	a.poserCookieGarde(w, "")
	if a.jetonParDefautValable(ctx, c.Value) == "" {
		return ""
	}
	a.poserCookieParDefaut(w, c.Value)
	return c.Value
}

func (a *app) routesWebComptesParDefaut(mux *http.ServeMux, c string) {
	// Entrée sans compte (D-307) : page où mènent « Démarrer navigation » et
	// « SOS - Mayday » cliqués hors session ; connecté, la page demandée.
	mux.HandleFunc("GET "+c+"/sans-compte", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		d.Retour = r.URL.Query().Get("retour")
		if s != nil || (d.Retour != "" && !gesteUtile(d.Retour)) {
			http.Redirect(w, r, a.retourSur(d.Retour), http.StatusSeeOther)
			return nil
		}
		d.Titre = "Avertissement"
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
			d.Titre, d.Retour = "Avertissement", r.FormValue("retour")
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
	// Choix après la connexion à un autre compte (RG-CPT-23, D-412).
	mux.HandleFunc("GET "+c+"/compte-par-defaut", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		d.Titre, d.Retour = "Compte sans mot de passe de cet appareil", r.URL.Query().Get("retour")
		if g, err := r.Cookie(nomCookieGarde); err != nil || a.jetonParDefautValable(r.Context(), g.Value) == "" {
			http.Redirect(w, r, a.retourSur(d.Retour), http.StatusSeeOther)
			return nil
		}
		a.rendre(w, "compte-par-defaut.html", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/compte-par-defaut", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		retour := a.retourSur(r.FormValue("retour"))
		g, err := r.Cookie(nomCookieGarde)
		if err != nil || r.FormValue("choix") != "fusionner" {
			http.Redirect(w, r, retour, http.StatusSeeOther) // « Garder sur cet appareil »
			return nil
		}
		if _, err := a.absorber(r.Context(), s.utilisateur, g.Value, "fusionner", false); err != nil {
			return err
		}
		a.poserCookieGarde(w, "")
		http.Redirect(w, r, ajouterOK(retour, "fusionne"), http.StatusSeeOther)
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
		_, parDefaut, err := a.lienFusion(r.Context(), jeton)
		if err != nil {
			return err
		}
		reprise, err := a.aReprendre(r.Context(), parDefaut)
		if err != nil {
			return err
		}
		d.Titre, d.D = "Réunir vos comptes", donneesFusion{jeton, reprise}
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
