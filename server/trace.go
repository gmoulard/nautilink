package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Trace au navigateur (RG-NOT-06, D-159) : un e-mail pour chaque élément
// reçu de sa navigation, sauf les positions automatiques (D-342), puis un
// récapitulatif avec tout le journal à la fin ; aucun quand aucun ami n'est
// coché « E-mail » (D-361). Langue du navigateur (RG-PRM-04).

// amisParEmail : au moins un ami reçoit les e-mails de la navigation (coché
// « E-mail », adresse connue, RG-NAV-25) ; sinon le navigateur ne reçoit ni
// copie ni trace (RG-NOT-03, RG-NOT-06, D-361).
func (a *app) amisParEmail(ctx context.Context, n navLigne) (bool, error) {
	dests, err := a.destinatairesSos(ctx, n.navigateur, &n.id, n.alertees)
	return len(dests) > 0, err
}

func nomTypeTrace(l, typ string) string {
	switch typ {
	case "debut":
		return enLangue(l, "Début de navigation", "Trip start")
	case "position_automatique":
		return enLangue(l, "Position automatique", "Automatic position")
	case "position_manuelle":
		return enLangue(l, "Position envoyée", "Position sent")
	case "note", "ajout":
		return enLangue(l, "Note", "Note")
	case "photo":
		return enLangue(l, "Photo", "Photo")
	case "note_vocale":
		return enLangue(l, "Note vocale", "Voice note")
	case "sos":
		return "SOS"
	case "incident":
		return enLangue(l, "Incident - avarie", "Incident or damage")
	case "fin":
		return enLangue(l, "Fin de navigation", "Trip end")
	case "parametres":
		return enLangue(l, "Paramètres navigation", "Trip settings")
	case "meteo":
		return enLangue(l, "Météo", "Weather")
	case typeNavigationLongue:
		return enLangue(l, "Navigation longue confirmée", "Long trip confirmed", "Navegación larga confirmada", "Navigazione lunga confermata", "Langer Törn bestätigt")
	}
	return typ
}

// ligneTrace : une ligne du journal, avec l'heure, la position ou « GPS non
// disponible », le lieu et le texte.
func ligneTrace(l, typ string, h time.Time, decalage *int, lat, lon *float64, choisie bool, lieu, texte *string) string {
	var s strings.Builder
	s.WriteString(heureEnvoyee(h, decalage, true) + " · " + nomTypeTrace(l, typ)) // RG-PRM-07
	switch {
	case lat != nil && lon != nil:
		fmt.Fprintf(&s, " · %.5f, %.5f (https://maps.google.com/?q=%.5f,%.5f)", *lat, *lon, *lat, *lon)
		if choisie { // RG-WEB-05, D-212
			s.WriteString(" · " + marqueChoisie(l))
		}
	case typ == "debut" || typ == "position_automatique" || typ == "position_manuelle" || typ == "fin":
		s.WriteString(" · " + enLangue(l, "GPS non disponible", "GPS unavailable"))
	}
	if lieu != nil && *lieu != "" {
		s.WriteString(" · " + *lieu)
	}
	if texte != nil && *texte != "" {
		s.WriteString("\n   " + *texte)
	}
	return s.String()
}

type infosTrace struct {
	email, langue, nom, bateau string
	decalage                   *int
	n                          navLigne
	navigateur                 string // nom du navigateur
	b                          bateauJSON
	chef                       string
}

func (a *app) infosTrace(ctx context.Context, navigation string) (infosTrace, error) {
	var i infosTrace
	n, err := a.navigation(ctx, a.b.pool, navigation)
	if err != nil {
		return i, err
	}
	i.n, i.nom, i.decalage = n, n.nom, n.decalage
	if err := a.b.pool.QueryRow(ctx, "SELECT email, langue, nom FROM utilisateurs WHERE id = $1", n.navigateur).
		Scan(&i.email, &i.langue, &i.navigateur); err != nil {
		return i, err
	}
	if i.b, err = lireBateau(a.b.pool.QueryRow(ctx, "SELECT "+colonnesBateau+" FROM bateaux WHERE id = $1", n.bateau)); err != nil {
		return i, err
	}
	i.bateau, i.chef = i.b.Nom, chefDeBord(n, i.navigateur)
	return i, nil
}

// titre : titre des e-mails de la navigation (RG-NOT-10).
func (i infosTrace) titre(l string, copie bool, fin string) string {
	debut := i.n.debut
	return titreNavigation(l, copie, i.bateau, &debut, i.decalage, fin)
}

// champs : tableau du bateau, avec la position donnée.
func (i infosTrace) champs(l string, pos *positionMail, nomPos string) []champMail {
	personnes := i.n.personnes
	return champsBateau(l, i.b, &personnes, i.chef, pos, nomPos, i.decalage)
}

func (a *app) lienNavigation(navigation string) string {
	if a.cfg.AdressePublique == "" {
		return ""
	}
	return a.cfg.AdressePublique + "/navigations/" + navigation
}

// lienVersNavigation : lien d'un e-mail vers la navigation : le lien public
// tant qu'il est valable (RG-PAR-15, D-247), sinon la page avec connexion.
func (a *app) lienVersNavigation(n navLigne) string {
	if p := a.lienPublicValable(n); p != "" {
		return p
	}
	return a.lienNavigation(n.id)
}

// positionDe : position d'un élément du journal, pour le tableau du bateau.
func positionDe(e evenementJSON) *positionMail {
	if e.Position == nil {
		return nil
	}
	return &positionMail{lat: e.Position.Latitude, lon: e.Position.Longitude, heure: e.HeureAcquisition, choisie: e.Position.ChoisieSurCarte}
}

// traceEvenement : e-mail au navigateur pour un élément reçu (position,
// note, photo, note vocale), titre « COPIE » (RG-NOT-06, RG-NOT-10), avec
// le lien public de la navigation tant qu'il est valable (D-247).
func (a *app) traceEvenement(ctx context.Context, navigation string, e evenementJSON) {
	i, err := a.infosTrace(ctx, navigation)
	if err != nil || i.email == "" {
		if err != nil {
			log.Printf("trace %s : %v", navigation, err)
		}
		return
	}
	if ok, err := a.amisParEmail(ctx, i.n); err != nil || !ok {
		if err != nil {
			log.Printf("trace %s : %v", navigation, err)
		}
		return
	}
	var lat, lon *float64
	choisie := false
	if e.Position != nil {
		lat, lon, choisie = &e.Position.Latitude, &e.Position.Longitude, e.Position.ChoisieSurCarte
	}
	l := i.langue
	m := messageNL{langue: l, gras: []string{
		enLangue(l, "Trace de votre navigation « ", "Trace of your trip “") + i.nom + enLangue(l, " » (", "” (") + i.bateau + ") :",
		ligneTrace(l, e.Type, e.HeureAcquisition, i.decalage, lat, lon, choisie, e.Lieu, e.Texte)},
		champs: i.champs(l, positionDe(e), ""), lien: a.lienVersNavigation(i.n)}
	a.envoyerMessage(i.email, i.titre(l, true, ""), m)
}

// recapitulatifNavigation : à la fin de la navigation, e-mail au navigateur
// avec tout le journal de bord, dans l'ordre de l'heure d'acquisition.
func (a *app) recapitulatifNavigation(ctx context.Context, navigation string) {
	i, err := a.infosTrace(ctx, navigation)
	if err != nil || i.email == "" {
		if err != nil {
			log.Printf("récapitulatif %s : %v", navigation, err)
		}
		return
	}
	if ok, err := a.amisParEmail(ctx, i.n); err != nil || !ok {
		if err != nil {
			log.Printf("récapitulatif %s : %v", navigation, err)
		}
		return
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT type, heure_acquisition, latitude, longitude, position_choisie, lieu, texte, vent FROM evenements
		WHERE navigation_id = $1 AND supprime_le IS NULL ORDER BY heure_acquisition, numero_ordre NULLS LAST`, navigation)
	if err != nil {
		log.Printf("récapitulatif %s : %v", navigation, err)
		return
	}
	l := i.langue
	journal, err := pgx.CollectRows(lignes, func(r pgx.CollectableRow) (string, error) {
		var typ string
		var h time.Time
		var lat, lon *float64
		var choisie bool
		var lieu, texte *string
		var vent []byte
		if err := r.Scan(&typ, &h, &lat, &lon, &choisie, &lieu, &texte, &vent); err != nil {
			return "", err
		}
		if typ == "meteo" { // RG-NAV-57, D-377 : vent de l'élément « Météo » dans le récapitulatif
			var v ventJSON
			if len(vent) == 0 || json.Unmarshal(vent, &v) != nil {
				return "", nil
			}
			m := meteoDans(l, &v)
			texte = &m
		}
		return ligneTrace(l, typ, h, i.decalage, lat, lon, choisie, lieu, texte), nil
	})
	if err != nil {
		log.Printf("récapitulatif %s : %v", navigation, err)
		return
	}
	journal = slices.DeleteFunc(journal, func(x string) bool { return x == "" })
	var pos *positionMail
	if p, err := a.derniereDe(ctx, navigation); err == nil && p != nil {
		pos = &positionMail{lat: p.lat, lon: p.lon, heure: p.heure, choisie: p.choisie}
	}
	m := messageNL{langue: l, gras: []string{enLangue(l, "Journal de bord de votre navigation « ", "Logbook of your trip “") + i.nom + enLangue(l, " » (", "” (") + i.bateau + ") :"},
		champs: i.champs(l, pos, ""), suite: journal, lien: a.lienVersNavigation(i.n)}
	a.envoyerMessage(i.email, i.titre(l, true, ""), m)
}

// emailsIncident : e-mail d'un incident ou d'une avarie (RG-JRN-11,
// RG-NOT-10, D-224, D-227) aux amis de la navigation selon leur case
// « E-mail » (RG-NAV-25, D-298) ; la préférence « Incidents - avaries » ne vaut que pour les SMS ;
// chacun dans la langue de son compte, sinon celle du navigateur. Titre
// « PAN PAN PAN », fond rouge ; texte, tableau du bateau, lien vers la
// navigation où se voient la photo ou la note vocale (pas de pièce jointe),
// sans procédure. La copie au navigateur (RG-NOT-03, titre « COPIE ») part
// si un ami au moins est prévenu (D-361) et remplace l'e-mail de trace
// (RG-NOT-06).
func (a *app) emailsIncident(ctx context.Context, navigation string, e evenementJSON) {
	i, err := a.infosTrace(ctx, navigation)
	if err != nil {
		log.Printf("incident %s : %v", navigation, err)
		return
	}
	dests, err := a.destinatairesSos(ctx, i.n.navigateur, &navigation, i.n.alertees)
	if err != nil {
		log.Printf("incident %s : %v", navigation, err)
		return
	}
	pos, derniere := positionDe(e), false
	if pos == nil {
		if p, err := a.derniereDe(ctx, navigation); err == nil && p != nil {
			pos, derniere = &positionMail{lat: p.lat, lon: p.lon, heure: p.heure, choisie: p.choisie}, true
		}
	}
	texte := ""
	if e.Texte != nil {
		texte = strings.TrimSpace(*e.Texte)
	}
	fabriquer := func(l string) messageNL {
		gras := []string{enLangue(l, "INCIDENT - AVARIE signalé par ", "INCIDENT OR DAMAGE reported by ") + i.navigateur +
			enLangue(l, " sur le bateau ", " on the boat ") + i.bateau + enLangue(l, ", le ", ", on ") +
			heureEnvoyee(e.HeureAcquisition, i.decalage, true) + enLangue(l, " :\n", ":\n") + texte}
		if texte == "" { // texte facultatif (RG-JRN-11)
			gras[0] = strings.TrimRight(gras[0], " :\n") + "."
		}
		var suite []string
		if e.Fichier != nil {
			switch e.Fichier.TypeMedia {
			case "image/jpeg":
				suite = append(suite, enLangue(l, "Photo jointe à l'incident : à voir sur la page de la navigation.", "Photo attached to the incident: see the trip page."))
			case "audio/mp4":
				suite = append(suite, enLangue(l, "Note vocale jointe à l'incident : à écouter sur la page de la navigation.", "Voice note attached to the incident: listen to it on the trip page."))
			}
		}
		nomPos := enLangue(l, "Position", "Position")
		if derniere {
			nomPos = ""
		}
		return messageNL{langue: l, rouge: true, gras: gras, champs: i.champs(l, pos, nomPos), suite: suite, lien: a.lienVersNavigation(i.n)}
	}
	a.limiterDestinataires(ctx, i.n.navigateur, &dests) // RG-CPT-21
	for _, x := range dests {
		l := a.langueCompte(ctx, x, i.langue)
		a.envoyerMessage(x, i.titre(l, false, "PAN PAN PAN"), fabriquer(l))
	}
	if i.email != "" && len(dests) > 0 {
		l := i.langue
		m := avecListe(fabriquer(l), enLangue(l, "Copie de votre incident - avarie, envoyé par e-mail à : ", "Copy of your incident or damage report, sent by e-mail to: "), dests)
		a.envoyerMessage(i.email, i.titre(l, true, "PAN PAN PAN"), m)
	}
}
