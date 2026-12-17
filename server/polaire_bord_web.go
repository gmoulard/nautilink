package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// Boutons « Moteur », « Voilure » et « Vent » de l'écran de navigation de
// l'Application web (RG-NAV-53, D-372) : trois petits formulaires, sans
// JavaScript, qui passent par « Paramètres navigation » (changerParametres)
// et s'inscrivent au journal de bord.

type voileCochee struct {
	Nom    string
	Cochee bool
}

type bordWeb struct {
	Moteur      bool
	TexteMoteur string // état affiché sur le bouton
	Voiles      []voileCochee
	Voilure     string
	Vent        string // vent saisi de moins d'une heure, sinon « Météo-France »
	VentVitesse string
	VentDir     string
	VaguesGRIB  string // « Vagues prévues (GRIB) : 1,5 m » (RG-NAV-62, D-390), vide sans hauteur de vagues
	VentGRIB    string // « Vent prévu (GRIB) : … » (RG-NAV-62), vide sans fichier qui couvre le moment
}

// bordDe : état actuel d'après le journal [evts] et les voiles de la fiche
// du bateau (RG-BAT-01) ; une voile inscrite qui n'est plus sur la fiche
// reste proposée.
func (a *app) bordDe(ctx context.Context, n navLigne, evts []evenementJSON, l string) (*bordWeb, error) {
	var e etatPolaire
	for _, ev := range evts {
		e.appliquer(ev)
	}
	var voiles []string
	if err := a.b.pool.QueryRow(ctx, "SELECT voiles FROM bateaux WHERE id = $1", n.bateau).Scan(&voiles); err != nil {
		return nil, err
	}
	voiles = slices.Clone(voilesOuDefaut(l, voiles))
	for _, v := range e.voilure {
		if !slices.ContainsFunc(voiles, func(x string) bool { return strings.EqualFold(x, v) }) {
			voiles = append(voiles, v)
		}
	}
	b := &bordWeb{Moteur: e.moteur, TexteMoteur: texteMoteur(l, e.moteur), Voilure: texteVoilure(l, e.voilure)}
	for _, v := range voiles {
		b.Voiles = append(b.Voiles, voileCochee{v, slices.ContainsFunc(e.voilure, func(x string) bool { return strings.EqualFold(x, v) })})
	}
	vent := e.vent
	if vent != nil && a.maintenant().Sub(e.heureVent) > dureeVentSaisi {
		vent = nil
	}
	b.Vent = texteVent(l, vent)
	if vent != nil {
		b.VentVitesse = strconv.FormatFloat(vent.VitesseNoeuds, 'f', -1, 64)
		b.VentDir = strconv.FormatFloat(vent.DirectionDegres, 'f', -1, 64)
	}
	// Vent du fichier météo à la dernière position, maintenant (RG-NAV-62).
	var der *positionJSON
	for _, ev := range evts {
		if ev.Position != nil && !ev.Masque && !ev.Position.ChoisieSurCarte {
			der = ev.Position
		}
	}
	if v, ok := a.ventPrevuMaintenant(ctx, n.bateau, der, a.maintenant()); ok {
		b.VentGRIB = traduire(l, "Vent prévu (GRIB) : %d nœuds du %03d° à %s", int(math.Round(v.VitesseNoeuds)), int(v.DirectionDegres)%360, v.Heure.In(zoneParis()).Format("15:04"))
		if v.AVagues {
			b.VaguesGRIB = traduire(l, "Vagues prévues (GRIB) : %s m", strings.Replace(strconv.FormatFloat(v.HauteurVaguesM, 'f', 1, 64), ".", ",", 1))
		}
	}
	return b, nil
}

// champsBordWeb : contenu du PATCH d'après le formulaire [quoi].
func champsBordWeb(r *http.Request, quoi string) (champs, error) {
	if err := r.ParseForm(); err != nil {
		return nil, errInvalide("Formulaire illisible.")
	}
	mettre := func(v any) champs {
		b, _ := json.Marshal(v)
		return champs{quoi: b}
	}
	switch quoi {
	case "moteur":
		return mettre(r.FormValue("moteur") == "marche"), nil
	case "voilure":
		v := r.Form["voile"]
		if autre := strings.TrimSpace(r.FormValue("autre")); autre != "" {
			v = append(v, autre)
		}
		if v == nil {
			v = []string{}
		}
		return mettre(v), nil
	default:
		vit, err1 := strconv.ParseFloat(strings.Replace(r.FormValue("vitesse"), ",", ".", 1), 64)
		dir, err2 := strconv.ParseFloat(strings.Replace(r.FormValue("direction"), ",", ".", 1), 64)
		if err1 != nil || err2 != nil {
			return nil, errInvalide("Vent invalide : force de 0 à 100 nœuds, direction de 0 à 359 degrés.")
		}
		return mettre(ventSaisiJSON{VitesseNoeuds: vit, DirectionDegres: dir}), nil
	}
}

func (a *app) routesWebBord(mux *http.ServeMux, c string, echec func(http.ResponseWriter, *http.Request, *session, *donneesPage, error) error,
	page func(id, ok string) string) {
	for _, quoi := range []string{"moteur", "voilure", "vent"} {
		mux.HandleFunc("POST "+c+"/navigations/{id}/"+quoi, a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
			id := r.PathValue("id")
			if _, err := a.navigationConduite(r.Context(), s.utilisateur, id); err != nil {
				return err
			}
			ch, err := champsBordWeb(r, quoi)
			if err != nil {
				return echec(w, r, s, d, err)
			}
			if _, err := a.changerParametres(r.Context(), s.utilisateur, id, ch); err != nil {
				return echec(w, r, s, d, err)
			}
			// Retour à « Polaire en direct », où sont les boutons (TODO-6.68).
			retour := c + "/navigations/" + id + "/polaire-direct"
			if r.FormValue("unite") == "pourcentage" {
				retour += "?unite=pourcentage"
			}
			http.Redirect(w, r, retour, http.StatusSeeOther)
			return nil
		}))
	}
}
