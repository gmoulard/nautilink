package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Fonctions de l'application mobile dans l'Application web (TODO-6.8,
// RG-WEB-01, RG-WEB-02, D-150), sans SMS (RG-IOS-02) : pendant une
// navigation en cours, son navigateur envoie « Envoyer position », une note
// ou un incident (« PAN - Incident », RG-JRN-11, D-165, D-225), une photo ou une note
// vocale (fichier choisi, comme les ajouts : RG-JRN-04, RG-JRN-08) et la
// termine (RG-NAV-13 ; le téléphone l'apprend, RG-NAV-33) ; la page envoie
// les positions automatiques tant qu'elle reste ouverte (static/conduite.js) ;
// SOS par Internet seulement, depuis la page de la navigation ou le tableau
// de bord (RG-SOS-01, RG-SOS-02, RG-SOS-15), hors navigation avec le bateau
// choisi parmi ceux du compte. Position : géolocalisation du navigateur
// Internet si la personne l'accepte, sinon aucune (le SOS prend la dernière
// position du journal, RG-SOS-10) (RG-WEB-05, D-163) ; heures dans le fuseau
// du navigateur Internet, sinon celui du début de la navigation, sinon UTC
// (RG-WEB-07). Démarrage : web_demarrage.go.

func init() {
	messages["envoye"] = "Envoyé au journal de bord."
	messages["terminee"] = "Navigation terminée."
	messages["sos"] = "Alerte SOS envoyée : les e-mails partent à vos amis dont l'e-mail est connu, et, avec l'abonnement, un SMS envoyé par NautiLink à ceux qui ont un numéro. Alertez aussi les secours, canal 16 de la VHF ou 196."
}

// heureWebMaintenant : heure d'un envoi fait depuis le Web, dans le fuseau
// indiqué (RG-PRM-07, RG-WEB-07).
func (a *app) heureWebMaintenant(decalage *int) time.Time {
	return a.maintenant().In(zoneDe(decalage)).Truncate(time.Second)
}

// fuseauWeb : fuseau du navigateur Internet (RG-WEB-07), sinon celui du
// début de la navigation.
func fuseauWeb(r *http.Request, n navLigne) *int {
	if f := decalageWeb(r.FormValue("decalage")); f != nil {
		return f
	}
	return n.decalage
}

// finReelleWeb : heure réelle de la fin donnée après la proposition de
// terminer (D-454), « hh:mm » dans le fuseau de maintenant ; une heure à
// venir désigne la veille ; ramenée entre le début et maintenant. Vide ou
// illisible : maintenant.
func finReelleWeb(texte string, maintenant, debut time.Time) time.Time {
	hm, err := time.Parse("15:04", texte)
	if err != nil {
		return maintenant
	}
	f := time.Date(maintenant.Year(), maintenant.Month(), maintenant.Day(), hm.Hour(), hm.Minute(), 0, 0, maintenant.Location())
	if f.After(maintenant) {
		f = f.AddDate(0, 0, -1)
	}
	if f.Before(debut) {
		f = debut.In(maintenant.Location())
	}
	return f
}

// navigationConduite : navigation en cours de ce navigateur.
func (a *app) navigationConduite(ctx context.Context, utilisateur, id string) (navLigne, error) {
	n, err := a.navigationDuNavigateur(ctx, utilisateur, id)
	if err == nil && !n.enCours() {
		err = &erreurAPI{http.StatusConflict, "navigation_terminee", "Cette navigation est terminée.", 0}
	}
	return n, err
}

// navigationDuSos : navigation indiquée par la page du SOS ; vide si
// l'administrateur l'a supprimée (RG-ADM-19), pour un SOS avec choix du
// bateau, comme depuis l'accueil, au lieu d'une page introuvable.
func (a *app) navigationDuSos(ctx context.Context, id string) (string, error) {
	if oui, err := a.supprimeeParAdmin(ctx, id); err != nil || oui {
		return "", err
	}
	return id, nil
}

// dernierePosition : dernière position du journal de la navigation, pour un
// SOS sans GPS (RG-SOS-10, RG-SOS-23).
func (a *app) dernierePosition(ctx context.Context, navigation string) (*positionJSON, error) {
	var p positionJSON
	var hp *time.Time
	err := a.b.pool.QueryRow(ctx, `SELECT latitude, longitude, precision_metres, heure_position, heure_acquisition, position_choisie FROM evenements
		WHERE navigation_id = $1 AND latitude IS NOT NULL AND longitude IS NOT NULL AND supprime_le IS NULL
		ORDER BY heure_acquisition DESC, numero_ordre DESC NULLS LAST LIMIT 1`, navigation).
		Scan(&p.Latitude, &p.Longitude, &p.PrecisionMetres, &hp, &p.HeureAcquisition, &p.ChoisieSurCarte)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if hp != nil {
		p.HeureAcquisition = *hp
	}
	return &p, err
}

type donneesPageSos struct {
	Navigation *navigationJSON
	Bateaux    []bateauJSON
}

func (a *app) routesWebConduite(mux *http.ServeMux, c string) {
	page := func(id, ok string) string { return c + "/navigations/" + id + "?ok=" + ok }
	echec := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage, err error) error {
		statut := enErreurAPI(err).statut
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		nav, err := a.donneesDeLaNavigation(r.Context(), s.utilisateur, r.PathValue("id"), d.langue())
		if err != nil {
			return err
		}
		d.Titre, d.D = nav.N.Nom, nav
		origineSeulement(w)
		w.WriteHeader(statut)
		a.rendre(w, "navigation.html", d)
		return nil
	}

	// « PAN - Incident » (RG-JRN-11, D-225) : page du formulaire de
	// l'incident, texte prérempli, sans JavaScript nécessaire.
	pageIncident := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, err := a.navigationConduite(r.Context(), s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		res, err := a.resumer(r.Context(), n, "navigateur")
		if err != nil {
			return err
		}
		d.Titre, d.D = "PAN - Incident", donneesPageSos{Navigation: &res}
		a.rendre(w, "incident.html", d)
		return nil
	}
	mux.HandleFunc("GET "+c+"/navigations/{id}/incident", a.web(true, pageIncident))

	// Position de l'incident choisie sur la carte, comme celle du SOS
	// (RG-WEB-05, RG-JRN-11) : l'incident est parti sans la position du
	// navigateur Internet ; la position choisie part comme une position
	// manuelle.
	mux.HandleFunc("GET "+c+"/navigations/{id}/incident/position", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, err := a.navigationConduite(r.Context(), s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		res, err := a.resumer(r.Context(), n, "navigateur")
		if err != nil {
			return err
		}
		p := donneesPositionIncident{ID: r.PathValue("id"), Bateau: res.Bateau.Nom, Cause: messageCause(r.FormValue("cause")),
			Choix: choixCarteDe(res.DernierePosition, true)}
		d.Titre, d.D = "Position de l'incident", p
		origineSeulement(w)
		a.rendre(w, "incident-position.html", d)
		return nil
	}))

	// Note, photo ou note vocale pendant la navigation, et l'incident de
	// la page « PAN - Incident » (type « incident »).
	mux.HandleFunc("POST "+c+"/navigations/{id}/conduite", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		n, err := a.navigationConduite(r.Context(), s.utilisateur, id)
		if err != nil {
			return err
		}
		var donnees []byte
		if f, _, err := r.FormFile("fichier"); err == nil {
			donnees, err = io.ReadAll(io.LimitReader(f, tailleFichierMax+1))
			f.Close()
			if err != nil {
				return errInvalide("Fichier illisible.")
			}
		}
		h := a.heureWebMaintenant(fuseauWeb(r, n))
		e := evenementJSON{ID: nouvelUUID(), Type: "note", Origine: "web", Texte: texteOuNul(ptr(r.FormValue("texte"))),
			HeureAcquisition: h, Position: positionWeb(r, h)}
		if donnees, e.Fichier, err = fichierAjout(donnees); err != nil {
			return echec(w, r, s, d, err)
		}
		switch {
		case r.FormValue("type") == "incident": // RG-JRN-11, D-165 : texte obligatoire, une pièce jointe
			e.Type = "incident"
		case e.Fichier != nil && e.Fichier.TypeMedia == "image/jpeg":
			e.Type = "photo"
		case e.Fichier != nil:
			e.Type = "note_vocale"
		case e.Texte == nil:
			return echec(w, r, s, d, errInvalide("Écrivez une note ou choisissez une photo ou une note vocale."))
		}
		if _, _, err := a.envoyerEvenement(r.Context(), s.utilisateur, id, e); err != nil {
			if e.Type == "incident" { // erreur montrée sur la page de l'incident
				if d.Erreur, err = messageErreur(err); err != nil {
					return err
				}
				d.F["texte"] = r.FormValue("texte")
				w.WriteHeader(http.StatusUnprocessableEntity)
				return pageIncident(w, r, s, d)
			}
			return echec(w, r, s, d, err)
		}
		if e.Fichier != nil {
			if err := a.deposerFichier(r.Context(), s.utilisateur, e.ID, e.Fichier.TypeMedia, donnees); err != nil {
				return err
			}
		}
		if e.Type == "incident" && e.Position == nil { // RG-WEB-05 : la position choisie sur la carte peut suivre
			suite := c + "/navigations/" + id + "/incident/position?cause=" + url.QueryEscape(r.FormValue("cause"))
			http.Redirect(w, r, pageSms(c, r, "/navigations/"+id+"/sms", e.Type, e.ID, suite), http.StatusSeeOther)
			return nil
		}
		http.Redirect(w, r, pageSms(c, r, "/navigations/"+id+"/sms", e.Type, e.ID, page(id, "envoye")+"#evenement-"+e.ID), http.StatusSeeOther)
		return nil
	}))

	// « Terminer la navigation », avec confirmation (RG-NAV-13) : fenêtre
	// ouverte par static/conduite.js, qui envoie « confirmation » (D-178).
	mux.HandleFunc("POST "+c+"/navigations/{id}/fin", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		n, err := a.navigationConduite(r.Context(), s.utilisateur, id)
		if err != nil {
			return err
		}
		if r.FormValue("confirmation") == "" {
			// Sans JavaScript, pas de fenêtre de confirmation : la
			// même question sur une page (D-178).
			res, err := a.resumer(r.Context(), n, "navigateur")
			if err != nil {
				return err
			}
			d.Titre, d.D = "Terminer la navigation ?", donneesNavigation{N: res}
			a.rendre(w, "fin.html", d)
			return nil
		}
		h := a.heureWebMaintenant(fuseauWeb(r, n))
		fin := evenementJSON{ID: nouvelUUID(), Type: "fin", Origine: "web", HeureAcquisition: finReelleWeb(r.FormValue("finReelle"), h, n.debut), Position: positionWeb(r, h)}
		if _, err := a.terminer(r.Context(), s.utilisateur, id, fin); err != nil {
			return echec(w, r, s, d, err)
		}
		http.Redirect(w, r, pageSms(c, r, "/navigations/"+id+"/sms", "fin", "", page(id, "terminee")), http.StatusSeeOther)
		return nil
	}))

	// « Navigation longue » ou « Continuer » (RG-NAV-86) : réponse à la
	// question posée 8 heures après le début, puis chaque semaine.
	mux.HandleFunc("POST "+c+"/navigations/{id}/longue", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		n, err := a.navigationDuNavigateur(r.Context(), s.utilisateur, id)
		if err != nil {
			return err
		}
		if !n.enCours() && !n.arretSansReponse() {
			return echec(w, r, s, d, &erreurAPI{http.StatusConflict, "navigation_terminee", "Cette navigation est terminée.", 0})
		}
		e := evenementJSON{ID: nouvelUUID(), Type: typeNavigationLongue, Origine: "web", HeureAcquisition: a.heureWebMaintenant(fuseauWeb(r, n))}
		if _, _, err := a.envoyerEvenement(r.Context(), s.utilisateur, id, e); err != nil {
			return echec(w, r, s, d, err)
		}
		http.Redirect(w, r, page(id, "longue"), http.StatusSeeOther)
		return nil
	}))

	// « Je suis arrivé » après un arrêt sans réponse (RG-NAV-87) : la fin
	// est confirmée, une alerte de retard encore ouverte est levée.
	mux.HandleFunc("POST "+c+"/navigations/{id}/arrivee", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		n, err := a.navigationDuNavigateur(r.Context(), s.utilisateur, id)
		if err != nil {
			return err
		}
		if n.arretSansReponse() {
			fin := evenementJSON{ID: nouvelUUID(), Type: "fin", Origine: "web", HeureAcquisition: a.heureWebMaintenant(fuseauWeb(r, n))}
			if _, err := a.terminer(r.Context(), s.utilisateur, id, fin); err != nil {
				return echec(w, r, s, d, err)
			}
		}
		http.Redirect(w, r, page(id, "terminee"), http.StatusSeeOther)
		return nil
	}))

	// « Envoyer position » (position manuelle, renvoi vers la page) et
	// positions automatiques de static/conduite.js (204), par la
	// géolocalisation du navigateur Internet (RG-WEB-05).
	mux.HandleFunc("POST "+c+"/navigations/{id}/position", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		n, err := a.navigationConduite(r.Context(), s.utilisateur, id)
		if err != nil {
			return err
		}
		auto := r.FormValue("type") == "position_automatique"
		h := a.heureWebMaintenant(fuseauWeb(r, n))
		e := evenementJSON{ID: nouvelUUID(), Type: "position_manuelle", Origine: "web", HeureAcquisition: h, Position: positionWeb(r, h)}
		if auto {
			e.Type = "position_automatique"
		}
		if e.Position == nil {
			err = errInvalide(messageSansPosition(r.FormValue("cause")))
		} else {
			_, _, err = a.envoyerEvenement(r.Context(), s.utilisateur, id, e)
		}
		switch {
		case auto && err != nil:
			w.WriteHeader(enErreurAPI(err).statut)
		case auto:
			w.WriteHeader(http.StatusNoContent)
		case err != nil:
			return echec(w, r, s, d, err)
		default:
			http.Redirect(w, r, pageSms(c, r, "/navigations/"+id+"/sms", e.Type, e.ID, page(id, "position")+"#evenement-"+e.ID), http.StatusSeeOther)
		}
		return nil
	}))

	// « Paramètres navigation » (RG-NAV-42, D-216, D-217) : formulaire de la
	// page de la navigation en cours, sans JavaScript ; le serveur inscrit
	// chaque changement au journal de bord (changerParametres).
	mux.HandleFunc("POST "+c+"/navigations/{id}/parametres", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		n, err := a.navigationConduite(r.Context(), s.utilisateur, id)
		if err != nil {
			return err
		}
		ch, err := champsParametresWeb(r, n)
		if err != nil {
			return echec(w, r, s, d, err)
		}
		if _, err := a.changerParametres(r.Context(), s.utilisateur, id, ch); err != nil {
			return echec(w, r, s, d, err)
		}
		http.Redirect(w, r, page(id, "parametres")+"#titre-journal", http.StatusSeeOther)
		return nil
	}))
	a.routesWebBord(mux, c, echec, page)

	// Boîte de confirmation du SOS (RG-SOS-02) : pendant la navigation en
	// cours indiquée, sinon hors navigation avec le choix du bateau.
	sos := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage, navigation string) error {
		d.Titre = "Envoyer un SOS - Mayday ?"
		var donnees donneesPageSos
		navigation, err := a.navigationDuSos(r.Context(), navigation)
		if err != nil {
			return err
		}
		if navigation != "" {
			n, err := a.navigationConduite(r.Context(), s.utilisateur, navigation)
			if err != nil {
				return err
			}
			res, err := a.resumer(r.Context(), n, "navigateur")
			if err != nil {
				return err
			}
			donnees.Navigation = &res
		} else {
			var err error
			if donnees.Bateaux, err = a.bateaux(r.Context(), s.utilisateur); err != nil {
				return err
			}
			if len(donnees.Bateaux) == 0 && d.Erreur == "" { // RG-SOS-23
				d.Erreur = "Aucun bateau dans votre compte : NautiLink ne peut pas envoyer l'alerte. Alertez les secours : canal 16 de la VHF ou 196."
			}
		}
		d.D = donnees
		a.rendre(w, "sos.html", d)
		return nil
	}
	mux.HandleFunc("GET "+c+"/sos", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		return sos(w, r, s, d, r.URL.Query().Get("navigation"))
	}))
	mux.HandleFunc("POST "+c+"/sos", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		al := alerteSosJSON{ProblemeRencontre: texteOuNul(ptr(r.FormValue("probleme"))), HeureDeclenchement: a.heureWebMaintenant(decalageWeb(r.FormValue("decalage")))}
		al.Position = positionWeb(r, al.HeureDeclenchement) // RG-WEB-05 : position actuelle
		nav, err := a.navigationDuSos(r.Context(), r.FormValue("navigationId"))
		if err != nil {
			return err
		}
		if nav != "" {
			n, err := a.navigationConduite(r.Context(), s.utilisateur, nav)
			if err != nil {
				return err
			}
			al.NavigationID, al.HeureDeclenchement = &n.id, a.heureWebMaintenant(fuseauWeb(r, n))
			if al.Position != nil {
				al.Position.HeureAcquisition = al.HeureDeclenchement
			} else if al.Position, err = a.dernierePosition(r.Context(), n.id); err != nil {
				return err
			} else if al.Position != nil {
				al.NaturePosition = "derniere_connue"
			}
		} else {
			al.BateauID = r.FormValue("bateauId")
		}
		if nom := strings.TrimSpace(r.FormValue("nom")); nom != "" && len([]rune(nom)) <= 100 { // RG-CPT-20, D-266
			_, _ = a.b.pool.Exec(r.Context(), "UPDATE utilisateurs SET nom = $2 WHERE id = $1 AND nom = ''", s.utilisateur, nom)
		}
		_, res, err := a.envoyerAlerte(r.Context(), r, s.utilisateur, nouvelUUID(), al)
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			w.WriteHeader(http.StatusUnprocessableEntity)
			return sos(w, r, s, d, r.FormValue("navigationId"))
		}
		if res.NaturePosition != "actuelle" {
			// RG-WEB-05, D-217 : l'alerte est partie ; la position
			// choisie sur la carte peut suivre.
			http.Redirect(w, r, pageSms(c, r, "/alertes-sos/"+res.ID+"/sms", "", "",
				c+"/alertes-sos/"+res.ID+"/position?cause="+url.QueryEscape(r.FormValue("cause"))), http.StatusSeeOther)
			return nil
		}
		http.Redirect(w, r, pageSms(c, r, "/alertes-sos/"+res.ID+"/sms", "", "", c+"/alertes-sos/"+res.ID+"/que-faire?ok=sos"), http.StatusSeeOther) // RG-SOS-24, D-226
		return nil
	}))

	// Position du SOS choisie sur la carte (RG-WEB-05, D-217, D-218).
	pagePositionSos := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		var p donneesPositionSos
		var nature string
		var lat, lon *float64
		var navigation *string
		err := a.b.pool.QueryRow(r.Context(), `SELECT al.nature_position, al.latitude, al.longitude, al.navigation_id::text, b.nom FROM alertes_sos al
			JOIN bateaux b ON b.id = al.bateau_id WHERE al.id = $1 AND al.navigateur_id = $2`, id, s.utilisateur).
			Scan(&nature, &lat, &lon, &navigation, &p.Bateau)
		if errors.Is(err, pgx.ErrNoRows) {
			return errIntrouvable()
		}
		if err != nil {
			return err
		}
		if nature == "actuelle" {
			http.Redirect(w, r, c+"/alertes-sos", http.StatusSeeOther)
			return nil
		}
		p.ID, p.Cause, p.Choix = id, messageCause(r.FormValue("cause")), choixCarte{Latitude: 46.5, Longitude: -2.5, Zoom: 5, Champs: true}
		if lat != nil && lon != nil {
			p.Choix = choixCarte{Latitude: *lat, Longitude: *lon, Zoom: 12, Champs: true}
		}
		if navigation != nil {
			p.Navigation = *navigation
		}
		if d.Message == "" {
			d.Message = messages["sos"]
		}
		d.Titre, d.D = "Position du SOS", p
		origineSeulement(w)
		a.rendre(w, "position-sos.html", d)
		return nil
	}
	mux.HandleFunc("GET "+c+"/alertes-sos/{id}/position", a.web(true, pagePositionSos))
	mux.HandleFunc("POST "+c+"/alertes-sos/{id}/position", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		h := a.heureWebMaintenant(decalageWeb(r.FormValue("decalage")))
		p := positionWeb(r, h)
		if p == nil {
			d.Erreur = "Touchez la carte ou indiquez la latitude et la longitude de votre position."
			w.WriteHeader(http.StatusUnprocessableEntity)
			return pagePositionSos(w, r, s, d)
		}
		if err := a.positionChoisieSos(r.Context(), a.adressePublique(r), s.utilisateur, r.PathValue("id"), "web", *p); err != nil {
			if enErreurAPI(err).statut == http.StatusNotFound {
				return err
			}
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			w.WriteHeader(enErreurAPI(err).statut)
			return pagePositionSos(w, r, s, d)
		}
		http.Redirect(w, r, c+"/alertes-sos/"+r.PathValue("id")+"/que-faire?ok=position-sos", http.StatusSeeOther)
		return nil
	}))

	// « Que faire maintenant » (RG-SOS-24, D-226, D-227) : page de résultat
	// du SOS, avec le texte de docs/textes/conduite-apres-sos.md et le nom
	// du bateau de l'alerte ; « J'ai compris » ramène à la page d'où le SOS
	// est parti (navigation, sinon tableau de bord).
	mux.HandleFunc("GET "+c+"/alertes-sos/{id}/que-faire", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		var q donneesQueFaire
		var navigation *string
		err := a.b.pool.QueryRow(r.Context(), `SELECT b.nom, al.navigation_id::text FROM alertes_sos al
			JOIN bateaux b ON b.id = al.bateau_id WHERE al.id = $1 AND al.navigateur_id = $2`, r.PathValue("id"), s.utilisateur).
			Scan(&q.Bateau, &navigation)
		if errors.Is(err, pgx.ErrNoRows) {
			return errIntrouvable()
		}
		if err != nil {
			return err
		}
		q.Retour = "/"
		if navigation != nil {
			q.Retour = "/navigations/" + *navigation
		}
		d.Titre, d.D = "Que faire maintenant", q
		a.rendre(w, "que-faire.html", d)
		return nil
	}))
}

// donneesQueFaire : page « Que faire maintenant » (que-faire.html).
type donneesQueFaire struct {
	Bateau, Retour string
}

// donneesPositionIncident : page « Position de l'incident »
// (incident-position.html).
type donneesPositionIncident struct {
	ID, Bateau, Cause string
	Choix             choixCarte
}

// donneesPositionSos : page « Position du SOS » (position-sos.html).
type donneesPositionSos struct {
	ID, Bateau, Navigation, Cause string
	Choix                         choixCarte
}

// choixCarte : centre de départ de la carte où choisir une position
// (RG-WEB-05, static/conduite.js).
type choixCarte struct {
	Latitude, Longitude float64
	Zoom                int
	Champs              bool // champs nommés, pour un formulaire propre
	Posee               bool // latitude et longitude remplies et marque posée
	// Destination : carte du choix de la destination (RG-NAV-04, D-331),
	// sans latitude ni longitude affichées : seul le nom du lieu compte.
	Destination bool
}

// choixCarteDestination : carte de la fenêtre « Destination sur la carte »,
// centrée sur la France.
func choixCarteDestination() choixCarte {
	return choixCarte{Latitude: 46.5, Longitude: -2.5, Zoom: 5, Destination: true}
}

// choixCarteDe : carte centrée sur la dernière position connue, sinon sur
// la France.
func choixCarteDe(l *lieuJSON, champs bool) choixCarte {
	if l != nil && l.Position != nil {
		return choixCarte{Latitude: l.Position.Latitude, Longitude: l.Position.Longitude, Zoom: 12, Champs: champs}
	}
	return choixCarte{Latitude: 46.5, Longitude: -2.5, Zoom: 5, Champs: champs}
}

// choixCartePosee : carte où la position [p] déjà choisie reste posée,
// par exemple après un démarrage refusé par le serveur ; sans position,
// carte centrée sur la France.
func choixCartePosee(p *positionJSON) choixCarte {
	if p == nil {
		return choixCarteDe(nil, false)
	}
	return choixCarte{Latitude: p.Latitude, Longitude: p.Longitude, Zoom: 12, Posee: true}
}

// messageCause : cause réelle de l'absence de position, donnée par
// static/conduite.js (RG-WEB-05, D-212) ; vide si inconnue (JavaScript
// désactivé).
func messageCause(cause string) string {
	switch cause {
	case "refusee":
		return "Localisation refusée pour ce site : autorisez-la dans les réglages du site de votre navigateur Internet."
	case "systeme":
		return "Position introuvable : la localisation de votre téléphone ou de votre ordinateur est sans doute coupée ; activez-la dans ses réglages."
	case "delai":
		return "Délai dépassé : votre position n'a pas été trouvée à temps."
	case "http":
		return "Page ouverte en http non sécurisé : le navigateur Internet ne donne pas la position. Ouvrez l'adresse en https."
	case "absente":
		return "Votre navigateur Internet ne donne pas de position."
	}
	return ""
}

// messageSansPosition : refus de « Envoyer position » sans position.
func messageSansPosition(cause string) string {
	if m := messageCause(cause); m != "" {
		return "Position indisponible. " + m + " Vous pouvez aussi choisir la position sur la carte."
	}
	return "Position indisponible : autorisez la localisation pour ce site dans votre navigateur Internet (JavaScript activé), puis réessayez."
}

func init() {
	messages["position-sos"] = "Position du SOS envoyée : vos amis alertés reçoivent un second e-mail « Position du SOS »."
}

// parametresNav : formulaire « Paramètres navigation » de la page de la
// navigation en cours (RG-NAV-42) : valeurs actuelles.
type parametresNav struct {
	Bateaux        []bateauJSON
	BateauID       string
	Destination    string
	PersonnesABord int
	Nombres        []int // 1 à personnesABordMax (D-217)
	Personnes      []personneAlertee
	Frequence      int              // secondes (RG-NAV-05, D-372)
	Frequences     []choixFrequence // 30 s, 1 min, 2 min, 5 min
}

// choixFrequence : une fréquence proposée, avec son libellé.
type choixFrequence struct {
	Secondes int
	Libelle  string
}

func choixFrequences(l string) []choixFrequence {
	var r []choixFrequence
	for _, s := range frequencesSecondes {
		r = append(r, choixFrequence{s, frequenceSecondesDans(l, s)})
	}
	return r
}

func init() {
	messages["longue"] = "Réponse enregistrée : la navigation continue."
	messages["parametres"] = "Paramètres de la navigation enregistrés et inscrits au journal de bord."
}

// casesActuelles : cases de chaque ami pour cette navigation (RG-NAV-25) ;
// sans cases gardées, « E-mail » d'après les personnes alertées.
func casesActuelles(n navLigne, ami string) (email bool, sms *bool) {
	for _, c := range n.casesAmis {
		if c.ContactID == ami {
			return c.Email == nil && (n.alertees == nil || slices.Contains(n.alertees, ami)) || c.Email != nil && *c.Email, c.Sms
		}
	}
	return n.alertees == nil || slices.Contains(n.alertees, ami), nil
}

// parametresNavDe : valeurs du formulaire « Paramètres navigation ».
func (a *app) parametresNavDe(ctx context.Context, utilisateur string, n navLigne, l string) (*parametresNav, error) {
	p := &parametresNav{BateauID: n.bateau, PersonnesABord: n.personnes, Frequence: n.frequenceSecondes, Frequences: choixFrequences(l)}
	var err error
	if p.Bateaux, err = a.bateaux(ctx, utilisateur); err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(p.Bateaux, func(b bateauJSON) bool { return b.ID == n.bateau }) {
		// Bateau d'un autre compte : gardé dans la liste.
		b := bateauJSON{ID: n.bateau}
		if b.Nom, err = a.nomBateau(ctx, n.bateau); err != nil {
			return nil, err
		}
		p.Bateaux = append([]bateauJSON{b}, p.Bateaux...)
	}
	if n.destination != nil {
		p.Destination = n.destination.Texte
	}
	for i := 1; i <= personnesABordMax; i++ {
		p.Nombres = append(p.Nombres, i)
	}
	contacts, _, _, err := a.contacts(ctx, utilisateur, 0)
	if err != nil {
		return nil, err
	}
	for _, c := range contacts {
		email, _ := casesActuelles(n, c.ID)
		p.Personnes = append(p.Personnes, personneAlertee{ID: c.ID, Nom: c.Nom, Sos: true, Cochee: email,
			SansEmail: c.Email == nil && c.UtilisateurID == nil})
	}
	return p, nil
}

// champsParametresWeb : contenu du PATCH de « Paramètres navigation »
// d'après le formulaire ; la case SMS, absente du Web (RG-WEB-01), garde sa
// valeur.
func champsParametresWeb(r *http.Request, n navLigne) (champs, error) {
	if err := r.ParseForm(); err != nil {
		return nil, errInvalide("Formulaire illisible.")
	}
	ch := champs{}
	mettre := func(nom string, v any) {
		b, _ := json.Marshal(v)
		ch[nom] = b
	}
	if b := r.FormValue("bateauId"); b != "" {
		mettre("bateauId", b)
	}
	if dest := strings.TrimSpace(r.FormValue("destination")); dest != "" {
		if n.destination != nil && dest == n.destination.Texte {
			mettre("destination", n.destination) // position de la destination gardée
		} else {
			mettre("destination", destinationJSON{Texte: dest})
		}
	} else {
		mettre("destination", nil)
	}
	p, err := strconv.Atoi(r.FormValue("personnesABord"))
	if err != nil {
		return nil, errPersonnesABord()
	}
	mettre("personnesABord", p)
	if f, err := strconv.Atoi(r.FormValue("frequenceSecondes")); err == nil { // RG-NAV-42, D-372
		mettre("frequenceSecondes", f)
	}
	if amis := r.Form["ami"]; len(amis) > 0 {
		alertees := []string{}
		cases := []caseAmiJSON{}
		for _, id := range amis {
			if !estUUID(id) || slices.ContainsFunc(cases, func(c caseAmiJSON) bool { return c.ContactID == id }) {
				continue
			}
			email := slices.Contains(r.Form["email"], id)
			_, sms := casesActuelles(n, id)
			cases = append(cases, caseAmiJSON{ContactID: id, Email: &email, Sms: sms})
			if email {
				alertees = append(alertees, id)
			}
		}
		mettre("casesAmis", cases)
		mettre("personnesAlertees", alertees)
	}
	return ch, nil
}
