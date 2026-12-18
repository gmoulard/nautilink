package main

import (
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// SMS préremplis de l'Application web ouverte sur un téléphone (RG-WEB-01,
// RG-SMS-12, D-411) : après le début, la fin, une position envoyée à la
// main, une note, une photo, une note vocale, un incident ou un SOS, la
// page liste les amis qui ont un numéro, chacun avec un lien « sms: »
// prérempli (destinataire et texte, lien vers la navigation compris) ;
// static/sms.js déclare au serveur le SMS ouvert (PUT
// /v1/navigations/{id}/sms), qui ne l'envoie plus. Les autres numéros
// reçoivent celui du serveur 10 minutes après, pour un navigateur abonné
// (RG-ECO-15). Sur un ordinateur, la page n'est pas montrée : le serveur
// envoie sans attendre.

// smsPrerempli : un SMS à ouvrir.
type smsPrerempli struct {
	Nom, Telephone string
	Lien           template.URL // « sms: », refusé sinon par html/template
	Copie          bool         // copie au navigateur (SOS, RG-SMS-08)
}

type donneesSmsTelephone struct {
	Navigation, Type, Evenement, Suite string
	Sos                                bool
	Sms                                []smsPrerempli
}

// lienSms : lien « sms: » prérempli, compris par l'iPhone et Android.
func lienSms(telephone, texte string) string {
	return "sms:" + telephone + "?&body=" + strings.ReplaceAll(url.QueryEscape(texte), "+", "%20")
}

// suiteSms : page à ouvrir après les SMS, seulement dans l'Application web.
func suiteSms(c, suite, defaut string) string {
	if strings.HasPrefix(suite, c+"/") && !strings.HasPrefix(suite, "//") && !strings.Contains(suite, "\\") {
		return suite
	}
	return defaut
}

// pageSms : adresse de la page des SMS préremplis quand la page qui a
// envoyé le formulaire est ouverte sur un téléphone (champ « declareSms »
// de static/conduite.js), sinon [suite].
func pageSms(c string, r *http.Request, chemin, typ, evenement, suite string) string {
	if r.FormValue("declareSms") == "" {
		return suite
	}
	q := url.Values{"suite": {suite}}
	if typ != "" {
		q.Set("type", typ)
	}
	if evenement != "" {
		q.Set("evenement", evenement)
	}
	return c + chemin + "?" + q.Encode()
}

func (a *app) routesWebSms(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/navigations/{id}/sms", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		n, err := a.navigationDuNavigateur(r.Context(), s.utilisateur, id)
		if err != nil {
			return err
		}
		q := r.URL.Query()
		p := donneesSmsTelephone{Navigation: id, Type: q.Get("type"), Evenement: q.Get("evenement"),
			Suite: suiteSms(c, q.Get("suite"), c+"/navigations/"+id)}
		evenement := p.Evenement
		switch {
		case p.Type == "debut" || p.Type == "fin":
			evenement = ""
		case slices.Contains(typesSmsEvenement, p.Type) && estUUID(evenement):
			var ok bool
			if err := a.b.pool.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM evenements WHERE id = $1 AND navigation_id = $2 AND type = $3)`,
				evenement, id, p.Type).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return errIntrouvable()
			}
		default:
			return errInvalide("SMS invalide.")
		}
		// Navigation démarrée sur un ordinateur : le serveur envoie sans
		// attendre ; ouvrir les SMS en plus les doublerait.
		var declare bool
		if err := a.b.pool.QueryRow(r.Context(), "SELECT declare_sms FROM navigations WHERE id = $1", id).Scan(&declare); err != nil {
			return err
		}
		var dests []destinataireSms
		var texte string
		if declare {
			if dests, texte, err = a.smsOrdinairePrevu(r.Context(), n, p.Type, evenement); err != nil {
				return err
			}
		}
		if len(dests) == 0 {
			http.Redirect(w, r, p.Suite, http.StatusSeeOther)
			return nil
		}
		for _, x := range dests {
			p.Sms = append(p.Sms, smsPrerempli{Nom: x.nom, Telephone: x.telephone, Lien: template.URL(lienSms(x.telephone, texte))})
		}
		d.Titre, d.D = "Envoyer les SMS", p
		a.rendre(w, "sms-telephone.html", d)
		return nil
	}))
	// Déclaration d'un SMS ouvert par la page (static/sms.js), comme
	// PUT /v1/navigations/{id}/sms : statut « accepte_pour_envoi » (le
	// navigateur Internet ne sait pas si « Envoyer » a été touché).
	mux.HandleFunc("POST "+c+"/navigations/{id}/sms", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		err := a.declarerSmsNavigation(r.Context(), s.utilisateur, r.PathValue("id"), []smsDeclareJSON{{Type: r.FormValue("type"),
			EvenementID: r.FormValue("evenement"), Telephone: r.FormValue("telephone"), Statut: "accepte_pour_envoi"}})
		if err != nil {
			w.WriteHeader(enErreurAPI(err).statut)
			return nil
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	// SOS (RG-SMS-08, D-411) : SMS SOS prérempli à chaque ami et copie au
	// navigateur ; le serveur envoie aussi le sien, sans attendre, pour un
	// abonné : rien à déclarer.
	mux.HandleFunc("GET "+c+"/alertes-sos/{id}/sms", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		id := r.PathValue("id")
		var auteur string
		if !estUUID(id) || a.b.pool.QueryRow(r.Context(), "SELECT navigateur_id::text FROM alertes_sos WHERE id = $1", id).Scan(&auteur) != nil || auteur != s.utilisateur {
			return errIntrouvable()
		}
		dd, _, err := a.donneesEtDestinatairesSos(r.Context(), id)
		if err != nil {
			return err
		}
		dests, err := a.destinatairesSmsSos(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		p := donneesSmsTelephone{Sos: true, Suite: suiteSms(c, r.URL.Query().Get("suite"), c+"/alertes-sos/"+id+"/que-faire?ok=sos")}
		texte := texteSmsSos(dd, a.cfg.AdressePublique)
		for _, x := range dests {
			p.Sms = append(p.Sms, smsPrerempli{Nom: x.nom, Telephone: x.telephone, Lien: template.URL(lienSms(x.telephone, texte)), Copie: x.contact == ""})
		}
		if len(p.Sms) == 0 {
			http.Redirect(w, r, p.Suite, http.StatusSeeOther)
			return nil
		}
		d.Titre, d.D = "Envoyer les SMS", p
		a.rendre(w, "sms-telephone.html", d)
		return nil
	}))
}
