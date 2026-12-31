package main

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Page « Paramètres » (TODO-4.4) : paramètres généraux, les mêmes que sur le
// téléphone (RG-PRM-01).

type donneesParametres struct {
	P         parametresJSON
	FondPerso bool        // fond d'écran personnel posé (RG-PRM-08)
	Sites     []siteMeteo // site ouvert par « Météo » (RG-NAV-45, D-346)
	Trous     bool        // « Contribuer à la carte des trous de réseau » (RG-PRM-11)
	// Délai entre deux positions (RG-PRM-14).
	Profils           []profilDelaiGps
	Perso             bool
	PersoDelai, Crans string
	Cran, DernierCran int
}

// libelleFrequence : 15 → « 15 minutes », 120 → « 2 heures », 1440 → « 1 jour ».
func libelleFrequence(m int) string {
	pluriel := func(n int, un, plusieurs string) string {
		if n > 1 {
			return strconv.Itoa(n) + " " + plusieurs
		}
		return "1 " + un
	}
	switch {
	case m%1440 == 0:
		return pluriel(m/1440, "jour", "jours")
	case m%60 == 0:
		return pluriel(m/60, "heure", "heures")
	}
	return pluriel(m, "minute", "minutes")
}

func init() {
	messages["langue"] = "Langue enregistrée."
	messages["meteo"] = "Site météo enregistré."
}

// pageParametres : page « Paramètres », aussi rendue après un fond d'écran
// refusé.
func (a *app) pageParametres(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
	p, err := a.parametres(r.Context(), s.utilisateur)
	if err != nil {
		return err
	}
	donnees := donneesParametres{P: p, FondPerso: d.FondPerso}
	donnees.choisirDelaiGps(d.Langue, p.FrequenceSecondes)
	if pr, err := a.profil(r.Context(), s.utilisateur); err == nil {
		donnees.Trous = pr.ContribuerTrousReseau
	} else {
		return err
	}
	if donnees.Sites, err = a.sitesMeteo(r.Context(), s.utilisateur, nil); err != nil {
		return err
	}
	d.Titre, d.D = "Paramètres", donnees
	a.rendre(w, "parametres.html", d)
	return nil
}

func (a *app) routesWebParametres(mux *http.ServeMux, c string) {
	page := a.pageParametres
	mux.HandleFunc("GET "+c+"/parametres", a.web(true, page))
	mux.HandleFunc("POST "+c+"/parametres", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		f := formulaireEnChamps(r, map[string]string{"smsActifs": "case", "mignon": "case"})
		f["smsParType"] = enJSON(formulaireEnChamps(r, map[string]string{"debut": "case",
			"positionsManuelles": "case", "notes": "case", "photos": "case", "notesVocales": "case", "incidents": "case", "fin": "case"}))
		// RG-PRM-14 : un profil, ou le cran de la barre « Personnalisé ».
		if profil := r.FormValue("profilGps"); profil != "" {
			secondes, _ := strconv.Atoi(profil)
			if profil == "perso" {
				if i, err := strconv.Atoi(r.FormValue("cranGps")); err == nil && i >= 0 && i < len(cransDelaiGps) {
					secondes = cransDelaiGps[i]
				}
			}
			if frequenceSecondesAdmise(secondes) {
				f["frequenceSecondes"] = enJSON(secondes)
			}
		}
		_, err := a.modifierParametres(r.Context(), s.utilisateur, f)
		if err == nil { // RG-PRM-11 : réglage du compte
			_, err = a.modifierProfil(r.Context(), s.utilisateur, champs{"contribuerTrousReseau": enJSON(r.FormValue("contribuerTrousReseau") != "")})
		}
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			w.WriteHeader(http.StatusUnprocessableEntity)
			return page(w, r, s, d)
		}
		http.Redirect(w, r, c+"/parametres?ok=parametres", http.StatusSeeOther)
		return nil
	}))
	// Drapeaux des langues (RG-PRM-03, D-413) : langue des pages gardée dans
	// le navigateur Internet, et celle du compte une fois connecté ; retour à
	// la page d'où vient le toucher.
	mux.HandleFunc("POST "+c+"/langue", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		l := r.FormValue("langue")
		if !langueConnue(l) {
			return errInvalide("Langue inconnue.")
		}
		if s != nil {
			if _, err := a.modifierProfil(r.Context(), s.utilisateur, champs{"langue": enJSON(l)}); err != nil {
				return err
			}
		}
		http.SetCookie(w, &http.Cookie{Name: cookieLangue, Value: l, Path: c + "/", MaxAge: 365 * 24 * 3600,
			HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
		retour := c + "/"
		if u, err := url.Parse(r.Referer()); err == nil && u.Host == r.Host && strings.HasPrefix(u.Path, c+"/") {
			retour = u.RequestURI()
		}
		http.Redirect(w, r, retour, http.StatusSeeOther)
		return nil
	}))
	// Choix « Langue » (RG-PRM-03, D-231) : la langue du compte, la même que
	// dans « Mon compte » ; la page suivante s'affiche dans cette langue.
	mux.HandleFunc("POST "+c+"/parametres/langue", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if _, err := a.modifierProfil(r.Context(), s.utilisateur, champs{"langue": enJSON(r.FormValue("langue"))}); err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			w.WriteHeader(http.StatusUnprocessableEntity)
			return page(w, r, s, d)
		}
		http.Redirect(w, r, c+"/parametres?ok=langue", http.StatusSeeOther)
		return nil
	}))
}

// profilDelaiGps : profil proposé dans « Paramètres » (RG-PRM-14).
type profilDelaiGps struct {
	Valeur, Nom, Aide, Delai string
	Choisi                   bool
}

// choisirDelaiGps : profils, barre « Personnalisé » et libellés de ses crans.
func (d *donneesParametres) choisirDelaiGps(l string, secondes int) {
	d.Profils = []profilDelaiGps{
		{Valeur: "900", Nom: "Croisière", Aide: "Économise la batterie"},
		{Valeur: "300", Nom: "Normal", Aide: "Réglage habituel"},
		{Valeur: "10", Nom: "Régate", Aide: "Trace précise, batterie sollicitée"},
	}
	perso := true
	for i := range d.Profils {
		s, _ := strconv.Atoi(d.Profils[i].Valeur)
		d.Profils[i].Delai = frequenceSecondesDans(l, s)
		if s == secondes {
			d.Profils[i].Choisi, perso = true, false
		}
	}
	d.Perso, d.PersoDelai, d.Cran = perso, frequenceSecondesDans(l, secondes), 8
	libelles := make([]string, len(cransDelaiGps))
	for i, s := range cransDelaiGps {
		libelles[i] = frequenceSecondesDans(l, s)
		if s <= secondes {
			d.Cran = i
		}
	}
	d.Crans, d.DernierCran = strings.Join(libelles, "|"), len(cransDelaiGps)-1
}
