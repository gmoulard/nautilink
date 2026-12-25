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

	"github.com/jackc/pgx/v5"
)

// Démarrage d'une navigation depuis l'Application web (TODO-6.8, RG-WEB-06,
// D-163) : bateau parmi ceux du compte (RG-CPT-05), destination, fréquence
// (RG-NAV-05), personnes à bord (RG-NAV-27), chef de bord (RG-NAV-35),
// amis alertés avec la case « E-mail »
// (RG-NAV-25 : aucun SMS depuis le Web, RG-WEB-01), quota (RG-NAV-07, RG-ECO-04), avertissement
// sans ami coché (RG-SOS-14). Position du début par la géolocalisation du
// navigateur Internet si la personne l'accepte (RG-WEB-05), heures dans son
// fuseau (RG-WEB-07) : champs remplis par static/conduite.js. La navigation
// n'est rattachée à aucun téléphone ; le téléphone associé du bateau la
// reprend (RG-NAV-33) et lui est rattaché à son premier envoi.

type personneAlertee struct {
	ID, Nom     string
	Sos, Cochee bool
	SansEmail   bool // ni e-mail ni compte : aucun e-mail possible
	// AvecTelephone : case « SMS » montrée (RG-NAV-25, D-411) ; Sms : cochée.
	AvecTelephone, Sms bool
}

type donneesDemarrage struct {
	Bateaux        []bateauJSON
	BateauID       string
	Destination    string
	PersonnesABord int
	ChefDeBord     string
	Personnes      []personneAlertee
	Nombres        []int // 1 à personnesABordMax (RG-NAV-27, D-217)

	// PositionChoisie : position du début choisie sur la carte, gardée
	// quand le serveur refuse le démarrage (RG-WEB-05) ; nulle sinon.
	PositionChoisie *positionJSON

	// Reprise : navigation reprise par « Reprendre » (RG-NAV-81), vide sinon.
	Reprise string

	// « Ajouter un ami » sans quitter la page (RG-NAV-26, D-258) : nom de
	// l'ami ajouté ; refus et saisie gardée.
	AmiAjoute string
	ErreurAmi string
	NouvelAmi struct{ Nom, Telephone, Email string }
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
	// Vitesse et route de la géolocalisation, quand le navigateur Internet
	// les donne (RG-NAV-51) ; écartées si invalides.
	v, err1 := strconv.ParseFloat(r.FormValue("vitesseNoeuds"), 64)
	rt, err2 := strconv.ParseFloat(r.FormValue("routeDegres"), 64)
	if err1 == nil && err2 == nil && v >= 0 && v <= 100 && rt >= 0 && rt < 360 {
		p.VitesseNoeuds, p.RouteDegres = &v, &rt
	}
	return p
}

// demarrageWeb : contenu du démarrage d'après le formulaire.
func demarrageWeb(r *http.Request, nomNavigateur string, h time.Time) demarrageJSON {
	d := demarrageJSON{web: true, BateauID: r.FormValue("bateauId"), Debut: evenementJSON{ID: nouvelUUID(), Type: "debut",
		Origine: "web", HeureAcquisition: h, Position: positionWeb(r, h)}}
	d.FrequenceMinutes = frequenceAutomatique
	// Page ouverte sur un téléphone : elle ouvre les SMS préremplis et les
	// déclare ; le serveur attend 10 minutes (RG-SMS-12, D-411).
	d.DeclareSms = r.FormValue("declareSms") != ""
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
	// Cases de chaque ami listé (champ caché « ami ») : « E-mail » et
	// « SMS » (RG-NAV-25, RG-WEB-01, D-411) ; un ami sans numéro (pas de
	// case « SMS ») garde la case nulle.
	cases := []caseAmiJSON{}
	for _, id := range r.Form["ami"] {
		if !estUUID(id) || slices.ContainsFunc(cases, func(c caseAmiJSON) bool { return c.ContactID == id }) {
			continue
		}
		email := slices.Contains(alertees, id)
		ca := caseAmiJSON{ContactID: id, Email: &email}
		if slices.Contains(r.Form["avecTelephone"], id) {
			sms := slices.Contains(r.Form["sms"], id)
			ca.Sms = &sms
		}
		cases = append(cases, ca)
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
	d.PersonnesABord, d.ChefDeBord = 1, nom
	// Bateau de la dernière navigation du compte, choisi d'office
	// (RG-NAV-02) ; sans navigation, le premier de la liste.
	if err := a.b.pool.QueryRow(ctx, `SELECT coalesce((SELECT bateau_id::text FROM navigations WHERE navigateur_id = $1
		ORDER BY debut_enregistre DESC LIMIT 1), '')`, utilisateur).Scan(&d.BateauID); err != nil {
		return d, err
	}
	if err := a.b.pool.QueryRow(ctx, `SELECT coalesce((SELECT personnes_a_bord FROM navigations WHERE navigateur_id = $1
		ORDER BY debut_enregistre DESC LIMIT 1), 1)`, utilisateur).Scan(&d.PersonnesABord); err != nil {
		return d, err
	}
	var cochees []string
	smsDecoches := map[string]bool{}
	if saisie != nil {
		if saisie.CasesAmis != nil {
			for _, ca := range *saisie.CasesAmis {
				smsDecoches[ca.ContactID] = ca.Sms != nil && !*ca.Sms
			}
		}
		d.BateauID, d.PersonnesABord = saisie.BateauID, saisie.PersonnesABord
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
	contacts, _, _, err := a.contacts(ctx, utilisateur, 0)
	if err != nil {
		return d, err
	}
	for i := 1; i <= personnesABordMax; i++ {
		d.Nombres = append(d.Nombres, i)
	}
	// Tous les amis sont alertés, SOS compris, sans avertissement quand
	// aucun n'est coché (RG-NAV-25, D-176, D-280).
	for _, c := range contacts {
		pa := personneAlertee{ID: c.ID, Nom: c.Nom, Sos: true, Cochee: saisie == nil || slices.Contains(cochees, c.ID),
			SansEmail: c.Email == nil && c.UtilisateurID == nil, AvecTelephone: c.Telephone != nil && *c.Telephone != "", Sms: !smsDecoches[c.ID]}
		d.Personnes = append(d.Personnes, pa)
	}
	return d, nil
}

// navigationReprise : navigation reprise par « Reprendre » (RG-NAV-81) : du
// navigateur, terminée et hors corbeille ; faux sinon (démarrage ordinaire).
func (a *app) navigationReprise(ctx context.Context, utilisateur, id string) (navLigne, bool, error) {
	if !estUUID(id) {
		return navLigne{}, false, nil
	}
	n, err := a.navigation(ctx, a.b.pool, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return navLigne{}, false, nil
	}
	if err != nil {
		return n, false, err
	}
	return n, n.navigateur == utilisateur && !n.enCours() && n.supprimee == nil, nil
}

// reprendre : écran de démarrage prérempli avec les réglages de la
// navigation reprise (RG-NAV-81) : bateau, destination, chef de bord et cases
// des amis ; un ami absent de ces cases reste coché (RG-NAV-25).
func (d *donneesDemarrage) reprendre(n navLigne) {
	d.Reprise = n.id
	if slices.ContainsFunc(d.Bateaux, func(b bateauJSON) bool { return b.ID == n.bateau }) {
		d.BateauID = n.bateau
	}
	if n.destination != nil {
		d.Destination = n.destination.Texte
	}
	if n.chef != nil {
		d.ChefDeBord = *n.chef
	}
	for _, c := range n.casesAmis {
		for i := range d.Personnes {
			if p := &d.Personnes[i]; p.ID == c.ContactID {
				p.Cochee = c.Email == nil || *c.Email
				p.Sms = c.Sms == nil || *c.Sms
			}
		}
	}
}

func (a *app) routesWebDemarrage(mux *http.ServeMux, c string) {
	page := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage, saisie *demarrageJSON) error {
		dd, err := a.donneesDuDemarrage(r.Context(), s.utilisateur, d.Nom, saisie, d.langue())
		if err != nil {
			return err
		}
		if saisie == nil {
			n, ok, err := a.navigationReprise(r.Context(), s.utilisateur, r.URL.Query().Get("reprise"))
			if err != nil {
				return err
			}
			if ok {
				dd.reprendre(n)
			}
		} else {
			dd.Reprise = r.FormValue("reprise")
		}
		d.Titre, d.D = "Démarrer navigation", dd
		origineSeulement(w) // dalles de la carte du choix de position (RG-WEB-05)
		a.rendre(w, "demarrer.html", d)
		return nil
	}
	mux.HandleFunc("GET "+c+"/demarrer", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		// Compte sans bateau : « Mon bateau » (voilier) créé d'office, puis
		// l'écran de démarrage (RG-NAV-34, D-294).
		if d.EmailVerifie || d.ParDefaut { // compte par défaut : sans adresse (D-307)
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
		// Compte par défaut sans nom : nom demandé avant le premier envoi aux
		// amis (RG-CPT-20, D-307).
		if nom := strings.TrimSpace(r.FormValue("nomNavigateur")); d.Nom == "" && nom != "" && len([]rune(nom)) <= 100 {
			if _, err := a.b.pool.Exec(r.Context(), "UPDATE utilisateurs SET nom = $2 WHERE id = $1 AND nom = ''", s.utilisateur, nom); err != nil {
				return err
			}
			d.Nom = nom
		}
		saisie := demarrageWeb(r, d.Nom, a.heureWebMaintenant(decalageWeb(r.FormValue("decalage"))))
		prm, err := a.parametres(r.Context(), s.utilisateur) // fréquence par défaut (RG-PRM-12)
		if err != nil {
			return err
		}
		saisie.FrequenceSecondes = prm.FrequenceSecondes
		// Navigation reprise : sa fréquence des positions (RG-NAV-81).
		if n, ok, err := a.navigationReprise(r.Context(), s.utilisateur, r.FormValue("reprise")); err != nil {
			return err
		} else if ok && frequenceSecondesValide(n.frequenceSecondes) {
			saisie.FrequenceSecondes = n.frequenceSecondes
		}
		id := nouvelUUID()
		_, _, err = a.demarrer(r.Context(), s.utilisateur, id, saisie)
		if err == nil {
			http.Redirect(w, r, pageSms(c, r, "/navigations/"+id+"/sms", "debut", "", c+"/navigations/"+id+"?ok=demarree"), http.StatusSeeOther)
			return nil
		}
		statut := http.StatusUnprocessableEntity
		if e := (*erreurAPI)(nil); errors.As(err, &e) {
			statut = e.statut
		}
		if d.Erreur, err = messageErreur(err); err != nil {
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
			dd.ErreurAmi, dd.Reprise = message, r.FormValue("reprise")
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
		dd.AmiAjoute, dd.Reprise = k.Nom, r.FormValue("reprise")
		d.Titre, d.D = "Démarrer navigation", dd
		origineSeulement(w)
		a.rendre(w, "demarrer.html", d)
		return nil
	}))
}
