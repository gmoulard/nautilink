package main

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Pages « Alertes SOS » et « Assistance » de la gestion du compte
// (TODO-6.5, cahier des charges 6.3), comme sur l'application mobile
// (TODO-5.7). Historique des alertes (RG-SOS-12, RG-SOS-13) : celles du
// navigateur et, pour un ami, celles qu'il voit (RG-PAR-07, RG-SOS-20),
// avec la position transmise (RG-SOS-09 à RG-SOS-11), le statut de chaque
// SMS et les e-mails envoyés ; heures au format de RG-PRM-07, dans le fuseau
// du déclenchement. Assistance : « Écrire à l'équipe NautiLink »
// (RG-COM-09), avertissement bêta et sa date d'acceptation (RG-CPT-07),
// mémo sécurité en mer du site (RG-SOS-22).

const (
	adresseContact = "contact@nautilink.org" // RG-COM-09, D-230
	adresseEquipe  = "mailto:" + adresseContact
	adresseMemo    = "https://nautilink.org/memo.html" // page du mémo pour les applications (D-193)
	// Prévision marine de Météo-France (RG-NAV-37, D-166, D-169), adresses
	// vérifiées le 2026-11-26 et le 2026-11-27 : page générale, et recherche
	// de Météo-France sur la commune la plus proche de la dernière position.
	adresseMeteoMarine    = "https://meteofrance.com/meteo-marine"
	adresseMeteoRecherche = "https://meteofrance.com/recherche/"
	// Prévision du modèle AROME de Météo-France sur Windy (RG-NAV-37,
	// D-201) : « ?arome,<latitude>,<longitude>,<zoom> » ; sans position, la
	// France entière.
	adresseWindyArome  = "https://www.windy.com/?arome,"
	adresseAromeFrance = adresseWindyArome + "46.6,2.4,6"
)

// lienPrevisionArome : lien « Prévision AROME » de la page d'une navigation
// en cours (RG-NAV-37, D-201) : Windy sur le modèle AROME, centré sur la
// dernière position connue ; sans position, la France entière.
func lienPrevisionArome(derniere *lieuJSON) string {
	if derniere == nil || derniere.Position == nil {
		return adresseAromeFrance
	}
	p := derniere.Position
	return adresseWindyArome + strconv.FormatFloat(p.Latitude, 'f', 3, 64) + "," + strconv.FormatFloat(p.Longitude, 'f', 3, 64) + ",9"
}

// lienMeteoMarine : lien « Météo marine » (RG-NAV-37, TODO-4.11) : la
// recherche de Météo-France sur le lieu de la dernière position connue,
// celui du journal (RG-JRN-10) ; sans lieu connu, la page générale.
func lienMeteoMarine(derniere *lieuJSON) string {
	if derniere == nil || derniere.Nom == nil || strings.TrimSpace(*derniere.Nom) == "" {
		return adresseMeteoMarine
	}
	return adresseMeteoRecherche + url.PathEscape(strings.TrimSpace(*derniere.Nom))
}

var libellesStatutSms = map[string]string{
	"en_attente": "en attente", "accepte_pour_envoi": "accepté pour envoi",
	"livraison_confirmee": "livraison confirmée", "echec": "échec",
}

type ligneSms struct {
	Telephone, Statut string
	Second            bool
}

type ligneHistoriqueSos struct {
	A                  alerteSosJSON
	Heure, Position    string
	Bateau, Navigateur string
	Mienne             bool
	Nature             string
	Sms                []ligneSms
}

// historiqueSos : alertes visibles de l'utilisateur, de la plus récente à
// la plus ancienne, avec le bateau, le navigateur et le fuseau de chacune.
func (a *app) historiqueSos(ctx context.Context, utilisateur, lng string) ([]ligneHistoriqueSos, error) {
	l, err := a.alertes(ctx, utilisateur, "", "")
	if err != nil {
		return nil, err
	}
	lignes := []ligneHistoriqueSos{}
	for _, al := range l {
		h := ligneHistoriqueSos{A: al}
		var decalage *int
		var navigateur string
		if err := a.b.pool.QueryRow(ctx, `SELECT b.nom, u.nom, u.id::text, al.decalage_minutes FROM alertes_sos al
			JOIN bateaux b ON b.id = al.bateau_id JOIN utilisateurs u ON u.id = al.navigateur_id
			WHERE al.id = $1`, al.ID).Scan(&h.Bateau, &h.Navigateur, &navigateur, &decalage); err != nil {
			return nil, err
		}
		h.Mienne = navigateur == utilisateur
		h.Heure = heureWeb(al.HeureDeclenchement, decalage)
		switch {
		case al.Position != nil && al.Position.ChoisieSurCarte: // RG-WEB-05, D-212
			h.Nature = "position choisie sur la carte, pas une position GPS"
		case al.NaturePosition == "actuelle":
			h.Nature = "position actuelle"
		case al.NaturePosition == "derniere_connue":
			h.Nature = "dernière position connue, pas nécessairement la position actuelle"
		default:
			h.Nature = "GPS indisponible, aucune position connue"
		}
		if al.Position != nil {
			h.Position = coordonneesDans(lng, *al.Position) + ", " + heureWeb(al.Position.HeureAcquisition, decalage)
		}
		for _, s := range al.Sms {
			h.Sms = append(h.Sms, ligneSms{Telephone: s.Telephone, Statut: libellesStatutSms[s.Statut], Second: s.Rang > 1})
		}
		lignes = append(lignes, h)
	}
	return lignes, nil
}

type donneesAssistance struct {
	Equipe, Memo string
	Profil       profilJSON
	AccepteLe    string
}

func (a *app) routesWebAlertes(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/alertes-sos", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		l, err := a.historiqueSos(r.Context(), s.utilisateur, d.langue())
		if err != nil {
			return err
		}
		d.Titre, d.D = "Alertes SOS", l
		a.rendre(w, "alertes.html", d)
		return nil
	}))
	// Page « Comment se désabonner » (RG-NOT-10, D-224), ouverte sans
	// connexion depuis le lien de chaque e-mail : dans la langue de la page,
	// ou celle de ?langue=en (lien des e-mails en anglais) ou ?langue=fr.
	mux.HandleFunc("GET "+c+"/desabonnement", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if l := r.URL.Query().Get("langue"); langueConnue(l) {
			d.Langue = l
		}
		d.Titre = "Comment se désabonner"
		a.rendre(w, "desabonnement.html", d)
		return nil
	}))
	mux.HandleFunc("GET "+c+"/assistance", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		p, err := a.profil(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		d.Titre = "Assistance"
		d.D = donneesAssistance{Equipe: adresseEquipe, Memo: adresseMemoDans(d.langue()), Profil: p,
			AccepteLe: dateDans(d.langue(), p.AvertissementAccepteLe, nil)}
		a.rendre(w, "assistance.html", d)
		return nil
	}))
}
