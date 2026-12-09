package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Démarrage d'une navigation depuis l'Application web (TODO-6.8, RG-WEB-06,
// D-163) : bateau parmi ceux du compte (RG-CPT-05), destination, fréquence
// (RG-NAV-05), personnes à bord (RG-NAV-27), chef de bord (RG-NAV-35),
// personnes alertées avec les cases « Alerte seulement » et « E-mail »
// (RG-NAV-25 : aucun SMS depuis le Web, RG-WEB-01), quota (RG-NAV-07, RG-ECO-04), avertissement
// sans ami coché (RG-SOS-14). Position du début par la géolocalisation du
// navigateur Internet si la personne l'accepte (RG-WEB-05), heures dans son
// fuseau (RG-WEB-07) : champs remplis par static/conduite.js. La navigation
// n'est rattachée à aucun téléphone ; le téléphone associé du bateau la
// reprend (RG-NAV-33) et lui est rattaché à son premier envoi.

type personneAlertee struct {
	ID, Nom         string
	Sos, Cochee     bool
	AlerteSeulement bool // case « Alerte seulement » (RG-NAV-25, D-210)
	SansEmail       bool // ni e-mail ni compte : aucun e-mail possible
}

type donneesDemarrage struct {
	Bateaux        []bateauJSON
	BateauID       string
	Destination    string
	Frequences     []optionFrequence
	PersonnesABord int
	ChefDeBord     string
	Personnes      []personneAlertee
	SansAmiAlerte  bool
	QuotaEpuise    string // RG-ECO-04 : explication et heure de disponibilité

	// PositionChoisie : position du début choisie sur la carte, gardée
	// quand le serveur refuse le démarrage (RG-WEB-05) ; nulle sinon.
	PositionChoisie *positionJSON

	// « Ajouter un ami » sans quitter la page (RG-NAV-26, D-258) : nom de
	// l'ami ajouté ; refus et saisie gardée.
	AmiAjoute string
	ErreurAmi string
	NouvelAmi struct{ Nom, Telephone, Email string }
}

type optionFrequence struct {
	Minutes int
	Libelle string
	Choisie bool
}

func init() {
	messages["demarree"] = "Navigation démarrée. Gardez cette page ouverte pour envoyer les positions automatiques."
	messages["position"] = "Position envoyée."
}

// decalageWeb : décalage horaire du navigateur Internet, en minutes, lu par
// static/conduite.js (RG-WEB-07) ; absent ou invalide : nul (UTC).
func decalageWeb(v string) *int {
	m, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || m < -14*60 || m > 14*60 {
		return nil
	}
	return &m
}

// positionWeb : position de la géolocalisation du navigateur Internet
// (RG-WEB-05), remplie par static/conduite.js ; absente : nulle.
func positionWeb(r *http.Request, h time.Time) *positionJSON {
	lat, err1 := strconv.ParseFloat(r.FormValue("latitude"), 64)
	lon, err2 := strconv.ParseFloat(r.FormValue("longitude"), 64)
	if err1 != nil || err2 != nil {
		return nil
	}
	p := &positionJSON{Latitude: lat, Longitude: lon, HeureAcquisition: h}
	if r.FormValue("choisie") == "carte" { // RG-WEB-05, D-212 : sans précision
		p.ChoisieSurCarte = true
		return p
	}
	if prec, err := strconv.ParseFloat(r.FormValue("precision"), 64); err == nil && prec >= 0 {
		p.PrecisionMetres = &prec
	}
	return p
}

// demarrageWeb : contenu du démarrage d'après le formulaire.
func demarrageWeb(r *http.Request, nomNavigateur string, h time.Time) demarrageJSON {
	d := demarrageJSON{web: true, BateauID: r.FormValue("bateauId"), Debut: evenementJSON{ID: nouvelUUID(), Type: "debut",
		Origine: "web", HeureAcquisition: h, Position: positionWeb(r, h)}}
	d.FrequenceMinutes, _ = strconv.Atoi(r.FormValue("frequence"))
	d.PersonnesABord, _ = strconv.Atoi(r.FormValue("personnesABord"))
	if dest := strings.TrimSpace(r.FormValue("destination")); dest != "" {
		d.Destination = &destinationJSON{Texte: dest}
	}
	if chef := strings.TrimSpace(r.FormValue("chefDeBord")); chef != nomNavigateur {
		d.ChefDeBord = &chef
	}
	alertees := []string{}
	for _, id := range r.Form["email"] {
		if estUUID(id) && !slices.Contains(alertees, id) {
			alertees = append(alertees, id)
		}
	}
	d.PersonnesAlertees = &alertees
	// Cases de chaque ami listé (champ caché « ami ») : « Alerte seulement »
	// et « E-mail » ; pas de case SMS sur le Web (RG-NAV-25, RG-WEB-01).
	cases := []caseAmiJSON{}
	for _, id := range r.Form["ami"] {
		if !estUUID(id) || slices.ContainsFunc(cases, func(c caseAmiJSON) bool { return c.ContactID == id }) {
			continue
		}
		seulement, email := slices.Contains(r.Form["alerteSeulement"], id), slices.Contains(alertees, id)
		cases = append(cases, caseAmiJSON{ContactID: id, AlerteSeulement: &seulement, Email: &email})
	}
	if len(r.Form["ami"]) > 0 {
		d.CasesAmis = &cases
	}
	return d
}

// donneesDuDemarrage : écran de démarrage prérempli (RG-NAV-05, RG-NAV-27,
// RG-NAV-35) ; après une erreur, les valeurs saisies.
func (a *app) donneesDuDemarrage(ctx context.Context, utilisateur, nom string, saisie *demarrageJSON, l string) (donneesDemarrage, error) {
	var d donneesDemarrage
	var err error
	if d.Bateaux, err = a.bateaux(ctx, utilisateur); err != nil {
		return d, err
	}
	p, err := a.parametres(ctx, utilisateur)
	if err != nil {
		return d, err
	}
	frequence := 60
	if p.FrequenceParDefaut != nil {
		frequence = *p.FrequenceParDefaut
	}
	d.PersonnesABord, d.ChefDeBord = 1, nom
	if err := a.b.pool.QueryRow(ctx, `SELECT coalesce((SELECT personnes_a_bord FROM navigations WHERE navigateur_id = $1
		ORDER BY debut_enregistre DESC LIMIT 1), 1)`, utilisateur).Scan(&d.PersonnesABord); err != nil {
		return d, err
	}
	var cochees []string
	if saisie != nil {
		d.BateauID, frequence, d.PersonnesABord = saisie.BateauID, saisie.FrequenceMinutes, saisie.PersonnesABord
		if saisie.Destination != nil {
			d.Destination = saisie.Destination.Texte
		}
		if saisie.ChefDeBord != nil {
			d.ChefDeBord = *saisie.ChefDeBord
		}
		cochees = *saisie.PersonnesAlertees
		if p := saisie.Debut.Position; p != nil && p.ChoisieSurCarte {
			d.PositionChoisie = p
		}
	}
	seulement := func(id string) bool { // cochée par défaut (RG-NAV-25)
		if saisie == nil || saisie.CasesAmis == nil {
			return true
		}
		for _, c := range *saisie.CasesAmis {
			if c.ContactID == id {
				return c.AlerteSeulement == nil || *c.AlerteSeulement
			}
		}
		return true
	}
	for _, m := range frequences {
		d.Frequences = append(d.Frequences, optionFrequence{Minutes: m, Libelle: frequenceDans(l, m), Choisie: m == frequence})
	}
	contacts, _, _, err := a.contacts(ctx, utilisateur, 0)
	if err != nil {
		return d, err
	}
	// Tous les amis sont alertés, SOS compris (RG-NAV-25, D-176).
	d.SansAmiAlerte = true
	for _, c := range contacts {
		pa := personneAlertee{ID: c.ID, Nom: c.Nom, Sos: true, Cochee: saisie == nil || slices.Contains(cochees, c.ID),
			AlerteSeulement: seulement(c.ID), SansEmail: c.Email == nil && c.UtilisateurID == nil}
		if pa.Sos && pa.Cochee {
			d.SansAmiAlerte = false
		}
		d.Personnes = append(d.Personnes, pa)
	}
	if err := a.verifierQuotaAuDemarrage(ctx, utilisateur); err != nil {
		var q *erreurQuota
		if !errors.As(err, &q) {
			return d, err
		}
		d.QuotaEpuise = texteQuotaEpuise(q)
	}
	return d, nil
}

// texteQuotaEpuise : RG-ECO-04 : explication et heure à laquelle des minutes
// redeviennent disponibles (en UTC : le fuseau du navigateur Internet n'est
// pas encore connu à l'affichage).
func texteQuotaEpuise(q *erreurQuota) string {
	return q.message + " Des minutes redeviennent disponibles le " + heureWeb(q.disponibleLe, nil) + "."
}

func (a *app) routesWebDemarrage(mux *http.ServeMux, c string) {
	page := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage, saisie *demarrageJSON) error {
		dd, err := a.donneesDuDemarrage(r.Context(), s.utilisateur, d.Nom, saisie, d.langue())
		if err != nil {
			return err
		}
		d.Titre, d.D = "Démarrer navigation", dd
		origineSeulement(w) // dalles de la carte du choix de position (RG-WEB-05)
		a.rendre(w, "demarrer.html", d)
		return nil
	}
	mux.HandleFunc("GET "+c+"/demarrer", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		// Compte sans bateau : « Mon bateau » (voilier) créé d'office, puis
		// l'écran de démarrage (RG-NAV-34, D-294).
		if d.EmailVerifie {
			l, err := a.bateaux(r.Context(), s.utilisateur)
			if err != nil {
				return err
			}
			if len(l) == 0 {
				if _, err := a.creerBateau(r.Context(), s.utilisateur, champs{
					"nom": json.RawMessage(`"` + nomBateauParDefaut + `"`), "type": json.RawMessage(`"voilier"`)}); err != nil {
					return err
				}
			}
		}
		return page(w, r, s, d, nil)
	}))
	mux.HandleFunc("POST "+c+"/demarrer", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := r.ParseForm(); err != nil {
			return errInvalide("Formulaire illisible.")
		}
		saisie := demarrageWeb(r, d.Nom, a.heureWebMaintenant(decalageWeb(r.FormValue("decalage"))))
		id := nouvelUUID()
		_, _, err := a.demarrer(r.Context(), s.utilisateur, id, saisie)
		if err == nil {
			http.Redirect(w, r, c+"/navigations/"+id+"?ok=demarree", http.StatusSeeOther)
			return nil
		}
		statut := http.StatusUnprocessableEntity
		if e := (*erreurAPI)(nil); errors.As(err, &e) {
			statut = e.statut
		}
		var q *erreurQuota
		if errors.As(err, &q) {
			d.Erreur = texteQuotaEpuise(q)
		} else if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		w.WriteHeader(statut)
		return page(w, r, s, d, &saisie)
	}))
	// « Ajouter l'ami » (RG-NAV-26, D-258) : l'ami est créé comme dans
	// « Mes amis » (invitation à suivre toutes les navigations), puis la page
	// revient avec ce qui était saisi et le nouvel ami coché.
	mux.HandleFunc("POST "+c+"/demarrer/ami", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := r.ParseForm(); err != nil {
			return errInvalide("Formulaire illisible.")
		}
		saisie := demarrageWeb(r, d.Nom, a.heureWebMaintenant(decalageWeb(r.FormValue("decalage"))))
		nom, tel, email := strings.TrimSpace(r.FormValue("nouvelAmiNom")), strings.TrimSpace(r.FormValue("nouvelAmiTelephone")),
			strings.TrimSpace(r.FormValue("nouvelAmiEmail"))
		champsAmi := champs{"nom": enJSON(nom), "perimetre": enJSON("navigateur"), "telephone": enJSON(nil), "email": enJSON(nil)}
		if tel != "" {
			champsAmi["telephone"] = enJSON(tel)
		}
		if email != "" {
			champsAmi["email"] = enJSON(email)
		}
		k, _, err := a.creerContact(r.Context(), r, s.utilisateur, champsAmi)
		if err != nil {
			message, err := messageErreur(err)
			if err != nil {
				return err
			}
			dd, err := a.donneesDuDemarrage(r.Context(), s.utilisateur, d.Nom, &saisie, d.langue())
			if err != nil {
				return err
			}
			dd.ErreurAmi = message
			dd.NouvelAmi.Nom, dd.NouvelAmi.Telephone, dd.NouvelAmi.Email = nom, tel, email
			d.Titre, d.D = "Démarrer navigation", dd
			origineSeulement(w)
			w.WriteHeader(http.StatusUnprocessableEntity)
			a.rendre(w, "demarrer.html", d)
			return nil
		}
		alertees := append(*saisie.PersonnesAlertees, k.ID)
		saisie.PersonnesAlertees = &alertees
		dd, err := a.donneesDuDemarrage(r.Context(), s.utilisateur, d.Nom, &saisie, d.langue())
		if err != nil {
			return err
		}
		dd.AmiAjoute = k.Nom
		d.Titre, d.D = "Démarrer navigation", dd
		origineSeulement(w)
		a.rendre(w, "demarrer.html", d)
		return nil
	}))
}
