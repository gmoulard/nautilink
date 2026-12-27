package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// SMS envoyés par le serveur (RG-SMS-11 à RG-SMS-14, D-313) : par l'API
// d'Octopush (D-313, docs/etudes/sms-serveur.md), seulement quand le
// téléphone ne l'a pas fait :
//
//   - SOS : sans attendre, à tous les amis qui ont un numéro (RG-SOS-05),
//     même quand le téléphone l'a déjà envoyé ou déclaré, et en copie au
//     navigateur s'il a un numéro (D-411) ; hors plafond ;
//   - début et fin : aux amis cochés « SMS » selon les réglages de
//     RG-SMS-02, 10 minutes après la réception du début ou de la fin, pour
//     chaque numéro que le téléphone ou la page n'a pas déclaré (PUT
//     /v1/navigations/{id}/sms) ; sans attendre pour une navigation de
//     l'Application web dont la page n'ouvre pas de SMS (ordinateur) ;
//   - position envoyée à la main, note, photo, note vocale, incident ou
//     avarie (D-411) : comme le début et la fin, selon les préférences par
//     type (RG-SMS-02), déclaration par événement ;
//   - alerte de retard (RG-NOT-09) : le téléphone ne l'envoie jamais ; à
//     tous les amis qui ont un numéro, avec l'e-mail.
//
// Seulement avec un abonnement actif (RG-ECO-15, D-367). Une ancienne
// application, qui ne déclare rien (declareSms faux), ne
// reçoit aucun SMS du serveur, hors SOS et alerte de retard : sans cela, ses amis en recevraient deux.
// Plafond de 20 SMS du serveur par navigation, SOS non compté. Un ami qui a
// refusé les SMS dans son profil (« Recevoir les SMS », RG-SMS-01) ne reçoit
// ni le début ni la fin ; le SOS, l'alerte de retard et sa fin lui parviennent
// toujours (D-347).

const (
	delaiSmsNav       = 10 * time.Minute
	plafondSmsServeur = 20 // par navigation, SOS non compté (D-313)
	essaisSmsServeur  = 3  // nouvel essai à la minute suivante
	essaisSmsSos      = 10
)

// statutsSmsServeur : a_envoyer, envoye (accepté par Octopush), echec
// (refusé après les essais), plafond (non envoyé : plafond de la
// navigation atteint), non_configure (Octopush non réglé), sans_abonnement
// (compte sans abonnement actif, RG-ECO-15).
var verrouSmsServeur sync.Mutex

// smsDeclareEnvoye : statuts d'un SMS que le téléphone a envoyé lui-même.
const smsDeclareEnvoye = `('accepte_pour_envoi', 'livraison_confirmee')`

// telephoneComparable : numéro sans espaces ni ponctuation, au format
// international, pour comparer un numéro déclaré à celui de la fiche.
func telephoneComparable(s string) string {
	if t, err := normaliserTelephone(s); err == nil {
		return t
	}
	return strings.TrimSpace(s)
}

// destinataireSms : ami prévenu par SMS.
type destinataireSms struct {
	contact, nom, telephone string
}

// amisAvecTelephone : amis du navigateur qui ont un numéro ; [ordinaire] (début,
// fin) : sans ceux qui refusent les SMS dans leur profil (RG-SMS-01), refus
// sans effet sur le SOS et l'alerte de retard (RG-SMS-11, D-347) ; [garder] non
// nul : ceux qu'il garde (cases « SMS »).
func (a *app) amisAvecTelephone(ctx context.Context, navigateur string, ordinaire bool, garder func(contact string) bool) ([]destinataireSms, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT c.id::text, c.nom, c.telephone FROM contacts c
		WHERE c.navigateur_id = $1 AND c.supprime_le IS NULL AND coalesce(c.telephone, '') <> ''
		AND (NOT $2 OR coalesce((SELECT u.telephone IS NULL OR u.recevoir_sms FROM utilisateurs u WHERE u.id = c.utilisateur_id), true))
		ORDER BY c.nom`, navigateur, ordinaire)
	if err != nil {
		return nil, err
	}
	l, err := pgx.CollectRows(lignes, func(r pgx.CollectableRow) (destinataireSms, error) {
		var d destinataireSms
		err := r.Scan(&d.contact, &d.nom, &d.telephone)
		return d, err
	})
	if err != nil {
		return nil, err
	}
	vus := map[string]bool{}
	var res []destinataireSms
	for _, d := range l {
		d.telephone = telephoneComparable(d.telephone)
		if vus[d.telephone] || (garder != nil && !garder(d.contact)) {
			continue
		}
		vus[d.telephone] = true
		res = append(res, d)
	}
	return res, nil
}

// compteValide : compte à l'adresse e-mail confirmée (RG-CPT-09), qui
// n'est pas un compte par défaut sans mot de passe (RG-CPT-18).
func (a *app) compteValide(ctx context.Context, utilisateur string) (bool, error) {
	var ok bool
	err := a.b.pool.QueryRow(ctx, "SELECT email_verifie_le IS NOT NULL AND NOT par_defaut FROM utilisateurs WHERE id = $1", utilisateur).Scan(&ok)
	return ok, err
}

// mettreSmsEnFile : un SMS par destinataire ; la clé empêche un second envoi
// du même message au même numéro.
func (a *app) mettreSmsEnFile(ctx context.Context, navigateur string, navigation, alerte *string, typ, cle, texte string, dests []destinataireSms) error {
	if typ != "sos" { // RG-SMS-15, D-315 : compte non validé, SOS seulement
		if ok, err := a.compteValide(ctx, navigateur); err != nil || !ok {
			return err
		}
	}
	// RG-ECO-15, D-367 : sans abonnement, aucun SMS du serveur, SOS compris ;
	// la ligne gardée dit au navigateur ce qui n'est pas parti.
	statut := "sans_abonnement"
	if ok, err := a.abonne(ctx, navigateur); err != nil {
		return err
	} else if ok {
		statut = "a_envoyer"
	}
	for _, d := range dests {
		if _, err := a.b.pool.Exec(ctx, `INSERT INTO sms_serveur (cle, navigateur_id, navigation_id, alerte_id, type, telephone, contact_id, nom, texte, statut)
			VALUES ($1, $2, $3, $4, $5, $6, nullif($7, '')::uuid, $8, $9, $10) ON CONFLICT (cle) DO NOTHING`,
			cle+":"+d.telephone, navigateur, navigation, alerte, typ, d.telephone, d.contact, d.nom, texte, statut); err != nil {
			return err
		}
	}
	return nil
}

// ------------------------------------------------------------------ tâche de chaque minute

// smsDuServeur : SOS, début et fin que le téléphone n'a pas envoyés, puis
// envoi de la file.
func (a *app) smsDuServeur(ctx context.Context) error {
	verrouSmsServeur.Lock()
	defer verrouSmsServeur.Unlock()
	if err := a.smsSosNonEnvoyes(ctx); err != nil {
		return err
	}
	if err := a.smsNavNonEnvoyes(ctx, "debut"); err != nil {
		return err
	}
	if err := a.smsNavNonEnvoyes(ctx, "fin"); err != nil {
		return err
	}
	if err := a.smsEvenementsNonEnvoyes(ctx); err != nil {
		return err
	}
	return a.envoyerFileSms(ctx)
}

// smsSosNonEnvoyes : alertes SOS pas encore traitées, sans attendre (D-411).
func (a *app) smsSosNonEnvoyes(ctx context.Context) error {
	t := a.maintenant()
	lignes, err := a.b.pool.Query(ctx, `SELECT id::text, navigateur_id::text FROM alertes_sos
		WHERE sms_serveur_traite_le IS NULL`)
	if err != nil {
		return err
	}
	type sos struct{ id, navigateur string }
	l, err := pgx.CollectRows(lignes, func(r pgx.CollectableRow) (sos, error) {
		var s sos
		err := r.Scan(&s.id, &s.navigateur)
		return s, err
	})
	if err != nil {
		return err
	}
	for _, s := range l {
		if _, err := a.b.pool.Exec(ctx, "UPDATE alertes_sos SET sms_serveur_traite_le = $2 WHERE id = $1", s.id, t); err != nil {
			return err
		}
		if err := a.smsSos(ctx, s.id, s.navigateur); err != nil {
			log.Printf("alerte %s : SMS du serveur : %v", s.id, err)
		}
	}
	return nil
}

func (a *app) smsSos(ctx context.Context, id, navigateur string) error {
	if !a.sosEmailPermis(ctx, navigateur, id) { // RG-CPT-21 : même décision que l'e-mail
		return nil
	}
	d, _, err := a.donneesEtDestinatairesSos(ctx, id)
	if err != nil {
		return err
	}
	reste, err := a.destinatairesSmsSos(ctx, navigateur)
	if err != nil {
		return err
	}
	return a.mettreSmsEnFile(ctx, navigateur, d.al.NavigationID, &id, "sos", "sos:"+id, texteSmsSos(d, a.cfg.AdressePublique), reste)
}

// smsPositionSos : SMS « Position du SOS » du serveur (D-411), mêmes
// destinataires que le SMS SOS, mis en file pour la minute suivante.
func (a *app) smsPositionSos(ctx context.Context, id, navigateur string) error {
	if !a.sosEmailPermis(ctx, navigateur, id) {
		return nil
	}
	d, _, err := a.donneesEtDestinatairesSos(ctx, id)
	if err != nil || d.al.Position == nil {
		return err
	}
	dests, err := a.destinatairesSmsSos(ctx, navigateur)
	if err != nil {
		return err
	}
	return a.mettreSmsEnFile(ctx, navigateur, d.al.NavigationID, &id, "sos", "sos-position:"+id, texteSmsPositionSos(d, a.cfg.AdressePublique), dests)
}

// destinatairesSmsSos : tous les amis qui ont un numéro, même ceux que le
// téléphone a déclarés (D-411), puis la copie au navigateur (RG-SMS-08).
func (a *app) destinatairesSmsSos(ctx context.Context, navigateur string) ([]destinataireSms, error) {
	dests, err := a.amisAvecTelephone(ctx, navigateur, false, nil)
	if err != nil {
		return nil, err
	}
	var nom, tel string
	if err := a.b.pool.QueryRow(ctx, "SELECT nom, coalesce(telephone, '') FROM utilisateurs WHERE id = $1", navigateur).Scan(&nom, &tel); err != nil {
		return nil, err
	}
	if tel != "" {
		tel = telephoneComparable(tel)
		if !slices.ContainsFunc(dests, func(x destinataireSms) bool { return x.telephone == tel }) {
			dests = append(dests, destinataireSms{nom: nom, telephone: tel})
		}
	}
	return dests, nil
}

// texteSmsPositionSos : « SOS <bateau> : position GPS à <heure> : <lien> »,
// ou « position … (position choisie sur la carte) » sur l'Application web.
func texteSmsPositionSos(d donneesSos, adresse string) string {
	l, p := d.lng, d.al.Position
	quoi := enLangue(l, " : position GPS ", ": GPS position ", ": posición GPS ", ": posizione GPS ", ": GPS-Position ")
	if p.ChoisieSurCarte {
		quoi = enLangue(l, " : position ", ": position ", ": posición ", ": posizione ", ": Position ")
	}
	t := "SOS " + d.bateau.Nom + quoi + coordonneesDans(l, *p) + enLangue(l, " à ", " at ", " a las ", " alle ", " um ") +
		heureEnvoyee(p.HeureAcquisition, d.decalage, true) + suffixeChoisie(l, p.ChoisieSurCarte) + " : " + lienCarteSms(p.Latitude, p.Longitude)
	if s := ligneSuivre(l, d.lien(adresse)); s != "" {
		t += "\n" + s
	}
	return t
}

// smsNavNonEnvoyes : début ou fin des navigations dont le délai est passé.
func (a *app) smsNavNonEnvoyes(ctx context.Context, typ string) error {
	t := a.maintenant()
	colonne, recu := "sms_debut_traite_le", "creee_le"
	condition := "true"
	if typ == "fin" {
		colonne, recu, condition = "sms_fin_traite_le", "coalesce(fin_recue_le, fin_enregistree)", "fin_enregistree IS NOT NULL"
	}
	if _, err := a.b.pool.Exec(ctx, `UPDATE navigations SET `+colonne+` = $1
		WHERE `+colonne+` IS NULL AND `+condition+` AND NOT declare_sms AND appareil_id IS NOT NULL`, t); err != nil {
		return err
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT id::text FROM navigations WHERE `+colonne+` IS NULL AND `+condition+`
		AND ((appareil_id IS NULL AND NOT declare_sms) OR `+recu+` + make_interval(secs => $2) <= $1)`, t, delaiSmsNav.Seconds())
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(lignes, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET "+colonne+" = $2 WHERE id = $1", id, t); err != nil {
			return err
		}
		if err := a.smsNavigation(ctx, id, typ); err != nil {
			log.Printf("navigation %s : SMS du serveur (%s) : %v", id, typ, err)
		}
	}
	return nil
}

// smsPrevu : réglages SMS de la navigation, sinon ceux du compte
// (RG-SMS-02) ; début et fin activés par défaut.
func (a *app) smsPrevu(ctx context.Context, n navLigne, typ string) (bool, error) {
	var p parametresJSON
	if len(n.parametres) > 0 && string(n.parametres) != "null" {
		if err := json.Unmarshal(n.parametres, &p); err != nil {
			return false, err
		}
	} else {
		var err error
		if p, err = a.parametres(ctx, n.navigateur); err != nil {
			return false, err
		}
	}
	if p.SmsActifs != nil && !*p.SmsActifs {
		return false, nil
	}
	t := p.SmsParType
	switch typ {
	case "fin":
		return t.Fin == nil || *t.Fin, nil
	case "position_manuelle": // désactivés par défaut (D-304)
		return t.PositionsManuelles != nil && *t.PositionsManuelles, nil
	case "note":
		return t.Notes != nil && *t.Notes, nil
	case "photo":
		return t.Photos != nil && *t.Photos, nil
	case "note_vocale":
		return t.NotesVocales != nil && *t.NotesVocales, nil
	case "incident":
		return t.Incidents == nil || *t.Incidents, nil
	}
	return t.Debut == nil || *t.Debut, nil
}

// typesSmsEvenement : événements du journal qui donnent un SMS ordinaire,
// en plus du début et de la fin (RG-SMS-02, RG-SMS-11).
var typesSmsEvenement = []string{"position_manuelle", "note", "photo", "note_vocale", "incident"}

// smsEvenementsNonEnvoyes : événements dont le délai est passé (10 minutes
// après la réception, sans attendre pour une page qui n'ouvre pas de SMS) ;
// rien pour une ancienne application qui ne déclare pas ses SMS.
func (a *app) smsEvenementsNonEnvoyes(ctx context.Context) error {
	t := a.maintenant()
	if _, err := a.b.pool.Exec(ctx, `UPDATE evenements e SET sms_traite_le = $1 FROM navigations n
		WHERE n.id = e.navigation_id AND e.sms_traite_le IS NULL AND e.type = ANY($2)
		AND (e.supprime_le IS NOT NULL OR (NOT n.declare_sms AND n.appareil_id IS NOT NULL))`, t, typesSmsEvenement); err != nil {
		return err
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT e.id::text, e.navigation_id::text, e.type FROM evenements e JOIN navigations n ON n.id = e.navigation_id
		WHERE e.sms_traite_le IS NULL AND e.type = ANY($2)
		AND ((n.appareil_id IS NULL AND NOT n.declare_sms) OR e.recu_le + make_interval(secs => $3) <= $1)
		ORDER BY e.recu_le`, t, typesSmsEvenement, delaiSmsNav.Seconds())
	if err != nil {
		return err
	}
	type ev struct{ id, navigation, typ string }
	l, err := pgx.CollectRows(lignes, func(r pgx.CollectableRow) (ev, error) {
		var x ev
		err := r.Scan(&x.id, &x.navigation, &x.typ)
		return x, err
	})
	if err != nil {
		return err
	}
	for _, x := range l {
		if _, err := a.b.pool.Exec(ctx, "UPDATE evenements SET sms_traite_le = $2 WHERE id = $1", x.id, t); err != nil {
			return err
		}
		if err := a.smsOrdinaire(ctx, x.navigation, x.typ, x.id); err != nil {
			log.Printf("navigation %s : SMS du serveur (%s) : %v", x.navigation, x.typ, err)
		}
	}
	return nil
}

func (a *app) smsNavigation(ctx context.Context, id, typ string) error {
	return a.smsOrdinaire(ctx, id, typ, "")
}

// smsOrdinaire : SMS ordinaire de la navigation [id] (début, fin, ou
// événement [evenement] du journal) aux amis cochés « SMS » dont le numéro
// n'a pas été déclaré.
func (a *app) smsOrdinaire(ctx context.Context, id, typ, evenement string) error {
	n, err := a.navigation(ctx, a.b.pool, id)
	if err != nil {
		return err
	}
	dests, texte, err := a.smsOrdinairePrevu(ctx, n, typ, evenement)
	if err != nil || len(dests) == 0 {
		return err
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT telephone FROM sms_declares WHERE navigation_id = $1 AND type = $2
		AND evenement_id = $3 AND statut IN `+smsDeclareEnvoye, id, typ, evenement)
	if err != nil {
		return err
	}
	tels, err := pgx.CollectRows(lignes, pgx.RowTo[string])
	if err != nil {
		return err
	}
	declares := map[string]bool{}
	for _, x := range tels {
		declares[telephoneComparable(x)] = true
	}
	var reste []destinataireSms
	for _, x := range dests {
		if !declares[x.telephone] {
			reste = append(reste, x)
		}
	}
	if len(reste) == 0 {
		return nil
	}
	cle := typ + ":" + n.id
	if evenement != "" {
		cle = typ + ":" + evenement
	} else if typ == "fin" && n.arretSansReponse() { // RG-NAV-87 : la fin confirmée ensuite a son SMS
		cle = fmt.Sprintf("arret:%s:%d", n.id, n.finEnr.Unix())
	}
	return a.mettreSmsEnFile(ctx, n.navigateur, &n.id, nil, typ, cle, texte, reste)
}

// smsOrdinairePrevu : destinataires et texte du SMS ordinaire [typ] de la
// navigation [n] (événement [evenement] du journal, sinon début ou fin),
// déclarés ou non ; aucun quand les réglages SMS l'excluent (RG-SMS-02).
// Servent au serveur et à la page de l'Application web qui ouvre les SMS
// préremplis (D-411).
func (a *app) smsOrdinairePrevu(ctx context.Context, n navLigne, typ, evenement string) ([]destinataireSms, string, error) {
	if n.supprimee != nil {
		return nil, "", nil
	}
	if ok, err := a.smsPrevu(ctx, n, typ); err != nil || !ok {
		return nil, "", err
	}
	// Cases « SMS » de l'écran de démarrage (RG-NAV-25) ; un ami sans case
	// (ajouté après) est coché.
	decoches := map[string]bool{}
	for _, c := range n.casesAmis {
		if c.Sms != nil && !*c.Sms {
			decoches[c.ContactID] = true
		}
	}
	dests, err := a.amisAvecTelephone(ctx, n.navigateur, true, func(c string) bool { return !decoches[c] })
	if err != nil || len(dests) == 0 {
		return nil, "", err
	}
	var texte string
	if evenement == "" {
		texte, err = a.texteSmsNavigation(ctx, n, typ)
	} else {
		texte, err = a.texteSmsEvenement(ctx, n, typ, evenement)
	}
	return dests, texte, err
}

// cleSmsRetard : clé des SMS d'une alerte de retard ; la réception de la
// dernière position avant elle distingue deux alertes de la même navigation.
func cleSmsRetard(navigation string, derniere time.Time) string {
	return fmt.Sprintf("retard:%s:%d", navigation, derniere.Unix())
}

// smsRetard : alerte de retard par SMS à tous les amis qui ont un numéro
// (RG-NOT-09, D-313).
func (a *app) smsRetard(ctx context.Context, n navLigne, derniere time.Time, texte string) error {
	dests, err := a.amisAvecTelephone(ctx, n.navigateur, false, nil)
	if err != nil {
		return err
	}
	return a.mettreSmsEnFile(ctx, n.navigateur, &n.id, nil, "retard", cleSmsRetard(n.id, derniere), texte, dests)
}

// smsFinRetard : fin de l'alerte partie à [alerte], aux numéros qui ont eu
// son SMS ([cleAlerte]) et à eux seuls (RG-SMS-11, D-343) : ni un SMS refusé
// ou arrêté par le plafond, ni un numéro qu'Octopush dit ne pas avoir servi.
func (a *app) smsFinRetard(ctx context.Context, n navLigne, cleAlerte string, alerte time.Time, texte string) error {
	return a.smsSuiteRetard(ctx, n, "fin_retard", cleAlerte, alerte, texte)
}

// smsSuiteRetard : SMS aux numéros qui ont eu celui de l'alerte : sa fin, ou
// l'arrêt de la navigation sans réponse (RG-NAV-87).
func (a *app) smsSuiteRetard(ctx context.Context, n navLigne, cle, cleAlerte string, alerte time.Time, texte string) error {
	lignes, err := a.b.pool.Query(ctx, `SELECT coalesce(contact_id::text, ''), nom, telephone FROM sms_serveur
		WHERE cle = $1 || ':' || telephone AND statut IN ('a_envoyer', 'envoye')
		AND livraison NOT IN ('NOT_DELIVERED', 'BAD_DESTINATION', 'BLACKLISTED_NUMBER', 'NOT_ALLOWED') ORDER BY nom`,
		cleAlerte)
	if err != nil {
		return err
	}
	dests, err := pgx.CollectRows(lignes, func(r pgx.CollectableRow) (d destinataireSms, err error) {
		return d, r.Scan(&d.contact, &d.nom, &d.telephone)
	})
	if err != nil {
		return err
	}
	return a.mettreSmsEnFile(ctx, n.navigateur, &n.id, nil, "retard", fmt.Sprintf("%s:%s:%d", cle, n.id, alerte.Unix()), texte, dests)
}

// ------------------------------------------------------------------ textes

// lienCarteSms : lien Google Maps des coordonnées (D-13).
func lienCarteSms(lat, lon float64) string {
	return fmt.Sprintf("https://www.google.com/maps?q=%.5f,%.5f", lat, lon)
}

// texteSmsSos : les deux SMS SOS (RG-SOS-07, RG-SOS-08) en un seul
// message, comme l'iPhone (RG-IOS-02), dans la langue du navigateur.
func texteSmsSos(d donneesSos, adresse string) string {
	if d.sortie() {
		return texteSmsSosSortie(d, adresse)
	}
	l, b, al := d.lng, d.bateau, d.al
	longueur, largeur := nombreTexte(b.LongueurPieds, enLangue(l, "pieds", "ft")), nombreTexte(b.LargeurMetres, "m")
	premier := []string{"SOS " + b.Nom + ", " + valeurOuTiret(b.Type) + ", " + enLangue(l, "longueur ", "length ") + valeurOuTiret(longueur) +
		", " + enLangue(l, "largeur ", "beam ") + valeurOuTiret(largeur) + ", " + valeurOuTiret(b.Immatriculation) + "."}
	if p := al.PersonnesABord; p != nil {
		if *p == 1 {
			premier = append(premier, enLangue(l, "1 personne à bord.", "1 person on board."))
		} else {
			premier = append(premier, fmt.Sprintf(enLangue(l, "%d personnes à bord.", "%d people on board."), *p))
		}
	}
	if d.chef != "" {
		premier = append(premier, enLangue(l, "Chef de bord : ", "Skipper: ")+d.chef+".")
	}
	if p := al.ProblemeRencontre; p != nil && strings.TrimSpace(*p) != "" {
		premier = append(premier, enLangue(l, "Problème : ", "Problem: ")+strings.TrimSpace(*p)+".")
	}
	if p := al.Position; p != nil {
		premier = append(premier, enLangue(l, "Position ", "Position ")+coordonneesDans(l, *p)+enLangue(l, " à ", " at ")+
			heureEnvoyee(p.HeureAcquisition, d.decalage, true)+" : "+lienCarteSms(p.Latitude, p.Longitude))
	} else {
		premier = append(premier, enLangue(l, "GPS NON DISPONIBLE", "GPS UNAVAILABLE"))
	}
	premier = append(premier, d.procedure(l))
	second := "SOS " + b.Nom + enLangue(l, " (suite). Port d'attache : ", " (continued). Home port: ") + valeurOuTiret(b.PortAttache) +
		enLangue(l, ". Moteur : ", ". Engine: ") + valeurOuTiret(b.Moteur) +
		enLangue(l, ". Autonomie : ", ". Range: ") + valeurOuTiret(b.Autonomie) +
		enLangue(l, ". Carburant : ", ". Fuel: ") + valeurOuTiret(nombreTexte(b.CapaciteCarburantLitres, "l")) +
		enLangue(l, ". Vitesse : ", ". Speed: ") + valeurOuTiret(nombreTexte(b.VitesseNoeuds, enLangue(l, "nœuds", "kn"))) +
		enLangue(l, ". Largeur : ", ". Beam: ") + valeurOuTiret(largeur) +
		enLangue(l, ". Tirant d'eau : ", ". Draught: ") + valeurOuTiret(nombreTexte(b.TirantEauMetres, "m")) + "."
	// Lien vers la navigation dans le second SMS (RG-SMS-09, D-411).
	if s := ligneSuivre(l, d.lien(adresse)); s != "" {
		second += "\n" + s
	}
	return strings.Join(premier, "\n") + "\n" + second
}

func valeurOuTiret(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return strings.TrimSpace(s)
}

// texteSmsNavigation : SMS de début ou de fin, comme celui du téléphone
// (RG-SMS-04, RG-SMS-09) : en-tête, destination (début), position ou « GPS
// NON DISPONIBLE », lien pour suivre la navigation (début).
func (a *app) texteSmsNavigation(ctx context.Context, n navLigne, typ string) (string, error) {
	var lng string
	if err := a.b.pool.QueryRow(ctx, "SELECT langue FROM utilisateurs WHERE id = $1", n.navigateur).Scan(&lng); err != nil {
		return "", err
	}
	nomBateau, err := a.nomBateau(ctx, n.bateau)
	if err != nil {
		return "", err
	}
	heure := n.debut
	quoi := enLangue(lng, "début de navigation", "voyage start")
	if typ == "fin" {
		quoi = enLangue(lng, "fin de navigation", "voyage end")
		if n.fin != nil {
			heure = *n.fin
		}
	}
	if typ == "fin" && n.arretSansReponse() { // RG-NAV-87
		var qui string
		if err := a.b.pool.QueryRow(ctx, "SELECT nom FROM utilisateurs WHERE id = $1", n.navigateur).Scan(&qui); err != nil {
			return "", err
		}
		d := donneesSos{}
		if esFilDeRoute(ctx, a.b.pool, n.bateau) {
			d.bateau.Application = appFilDeRoute
		}
		pos, err := a.derniereDe(ctx, n.id)
		if err != nil {
			return "", err
		}
		l := []string{d.marque() + " " + nomBateau + enLangue(lng, " : ", ": ") + phraseArretSansReponse(lng, qui, heureEnvoyee(*n.finEnr, n.decalage, false), d.sortie())}
		if pos != nil {
			l = append(l, enLangue(lng, "Dernière position connue", "Last known position")+enLangue(lng, " : ", ": ")+lienCarteSms(pos.lat, pos.lon)+
				" ("+heureEnvoyee(pos.heure, n.decalage, false)+")")
		}
		return strings.Join(append(l, ligneSuivre(lng, a.lienNavigationSms(n))), "\n"), nil
	}
	l := []string{"NautiLink " + nomBateau + " — " + quoi + enLangue(lng, " à ", " at ") + heureEnvoyee(heure, n.decalage, false) + "."}
	if typ == "debut" && n.destination != nil {
		if dst := destinationTexte(n.destination); dst != "" {
			l = append(l, enLangue(lng, "Destination : ", "Destination: ")+dst+".")
		}
	}
	// Position de l'événement lui-même (RG-SMS-04) : une fin sans position
	// donne « GPS NON DISPONIBLE », jamais une ancienne position.
	pos, err := a.positionDuType(ctx, n.id, typ)
	if err != nil {
		return "", err
	}
	if pos == nil {
		l = append(l, enLangue(lng, "GPS NON DISPONIBLE", "GPS UNAVAILABLE"))
	} else {
		p := positionJSON{Latitude: pos.lat, Longitude: pos.lon}
		l = append(l, enLangue(lng, "Position ", "Position ")+coordonneesDans(lng, p)+" : "+lienCarteSms(pos.lat, pos.lon))
	}
	// Lien vers la navigation, au début comme à la fin (RG-SMS-09, D-411).
	l = append(l, ligneSuivre(lng, a.lienNavigationSms(n)))
	return strings.Join(l, "\n"), nil
}

// texteSmsEvenement : SMS d'une position envoyée à la main, d'une note,
// d'une photo, d'une note vocale ou d'un incident, comme celui du téléphone
// (RG-SMS-04 à RG-SMS-06, RG-SMS-09, RG-JRN-11) : en-tête, position ou
// « GPS NON DISPONIBLE » pour une position, note, lien de l'événement.
func (a *app) texteSmsEvenement(ctx context.Context, n navLigne, typ, evenement string) (string, error) {
	var lng string
	if err := a.b.pool.QueryRow(ctx, "SELECT langue FROM utilisateurs WHERE id = $1", n.navigateur).Scan(&lng); err != nil {
		return "", err
	}
	nomBateau, err := a.nomBateau(ctx, n.bateau)
	if err != nil {
		return "", err
	}
	var heure time.Time
	var lat, lon *float64
	var note *string
	if err := a.b.pool.QueryRow(ctx, `SELECT heure_acquisition, latitude, longitude, texte FROM evenements WHERE id = $1`, evenement).
		Scan(&heure, &lat, &lon, &note); err != nil {
		return "", err
	}
	quoi := map[string]string{
		"position_manuelle": enLangue(lng, "position", "position", "posición", "posizione", "Position"),
		"note":              enLangue(lng, "note", "note", "nota", "nota", "Notiz"),
		"photo":             enLangue(lng, "photo", "photo", "foto", "foto", "Foto"),
		"note_vocale":       enLangue(lng, "note vocale", "voice note", "nota de voz", "nota vocale", "Sprachnotiz"),
		"incident":          enLangue(lng, "incident - avarie", "incident - damage", "incidente - avería", "incidente - avaria", "Vorfall - Schaden"),
	}[typ]
	l := []string{"NautiLink " + nomBateau + " — " + quoi + enLangue(lng, " à ", " at ", " a las ", " alle ", " um ") + heureEnvoyee(heure, n.decalage, false) + "."}
	if typ == "position_manuelle" {
		if lat == nil || lon == nil {
			l = append(l, enLangue(lng, "GPS NON DISPONIBLE", "GPS UNAVAILABLE"))
		} else {
			l = append(l, enLangue(lng, "Position ", "Position ")+coordonneesDans(lng, positionJSON{Latitude: *lat, Longitude: *lon})+" : "+lienCarteSms(*lat, *lon))
		}
	}
	if note != nil && strings.TrimSpace(*note) != "" {
		l = append(l, enLangue(lng, "Note : ", "Note: ", "Nota: ", "Nota: ", "Notiz: ")+strings.TrimSpace(*note))
	}
	lien := a.lienNavigationSms(n) + "#evenement-" + evenement
	switch typ {
	case "position_manuelle", "note":
		l = append(l, ligneSuivre(lng, lien))
	case "photo":
		l = append(l, enLangue(lng, "Photo : ", "Photo: ", "Foto: ", "Foto: ", "Foto: ")+lien)
	case "note_vocale":
		l = append(l, enLangue(lng, "Note vocale : ", "Voice note: ", "Nota de voz: ", "Nota vocale: ", "Sprachnotiz: ")+lien)
	case "incident":
		l = append(l, enLangue(lng, "Détails : ", "Details: ", "Detalles: ", "Dettagli: ", "Details: ")+lien)
	}
	return strings.Join(l, "\n"), nil
}

// lienNavigationSms : lien public valable de la navigation, sinon sa page
// avec connexion (RG-SMS-09, RG-PAR-15).
func (a *app) lienNavigationSms(n navLigne) string {
	if lien := a.lienPublicValable(n); lien != "" {
		return lien
	}
	return a.cfg.AdressePublique + "/navigations/" + n.id
}

// destinationTexte : destination en texte (RG-NAV-04), sinon ses
// coordonnées.
func destinationTexte(d *destinationJSON) string {
	if t := strings.TrimSpace(d.Texte); t != "" {
		return t
	}
	if d.Position != nil {
		return coordonnees(*d.Position)
	}
	return ""
}

// positionDuType : position de l'événement de ce type (« debut », « fin »), nulle
// sans position.
func (a *app) positionDuType(ctx context.Context, navigation, typ string) (*derniereConnue, error) {
	var p derniereConnue
	err := a.b.pool.QueryRow(ctx, `SELECT latitude, longitude, coalesce(heure_position, heure_acquisition) FROM evenements
		WHERE navigation_id = $1 AND type = $2 AND latitude IS NOT NULL AND supprime_le IS NULL
		ORDER BY heure_acquisition LIMIT 1`, navigation, typ).Scan(&p.lat, &p.lon, &p.heure)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &p, err
}

// texteSmsRetard : alerte de retard (RG-NOT-09) : aucune position depuis
// <heure>, dernière position connue, procédure, lien de la navigation.
func texteSmsRetard(d donneesSos, n navLigne, derniere time.Time, pos *derniereConnue, adresse string) string {
	l := d.lng
	tete := "PAN PAN PAN NautiLink "
	if d.sortie() { // RG-VEI-05 de Roadlink
		tete = "Roadlink "
	}
	t := []string{tete + d.bateau.Nom + enLangue(l, " : aucune position de ", ": no position from ") + d.navigateur +
		enLangue(l, " depuis ", " since ") + heureEnvoyee(derniere, n.decalage, false) + "."}
	if d.sortie() && d.sansReponse { // RG-VEI-05 de Roadlink
		t = []string{tete + d.bateau.Nom + enLangue(l, " : ", ": ") + texteNeRepondPas(l, d.navigateur, heureEnvoyee(derniere, n.decalage, false))}
	} else if d.sortie() {
		t = append(t, sansReseau(l))
	}
	if pos != nil {
		p := positionJSON{Latitude: pos.lat, Longitude: pos.lon}
		t = append(t, enLangue(l, "Dernière position ", "Last position ")+coordonneesDans(l, p)+enLangue(l, " à ", " at ")+
			heureEnvoyee(pos.heure, n.decalage, false)+" : "+lienCarteSms(pos.lat, pos.lon))
	}
	t = append(t, d.procedure(l))
	if adresse != "" {
		t = append(t, d.lienDe(adresse, n.id))
	}
	return strings.Join(t, "\n")
}

// ------------------------------------------------------------------ envoi par Octopush

// octopushConfigure : identifiants Octopush en service (écran « Réglages »
// de l'espace administrateur, sinon variables du serveur, D-314).
func (a *app) octopushConfigure() bool { return a.reglageOctopushEnService().configure() }

type smsAEnvoyer struct {
	id, navigation, typ, telephone, texte string
	essais                                int
}

// envoyerFileSms : SMS en attente, du plus ancien au plus récent.
func (a *app) envoyerFileSms(ctx context.Context) error {
	lignes, err := a.b.pool.Query(ctx, `SELECT id::text, coalesce(navigation_id::text, ''), type, telephone, texte, essais
		FROM sms_serveur WHERE statut = 'a_envoyer' ORDER BY (type = 'sos') DESC, cree_le LIMIT 100`)
	if err != nil {
		return err
	}
	l, err := pgx.CollectRows(lignes, func(r pgx.CollectableRow) (smsAEnvoyer, error) {
		var s smsAEnvoyer
		err := r.Scan(&s.id, &s.navigation, &s.typ, &s.telephone, &s.texte, &s.essais)
		return s, err
	})
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 20 * time.Second}
	o := a.reglageOctopushEnService()
	for _, s := range l {
		if !o.configure() {
			if _, err := a.b.pool.Exec(ctx, "UPDATE sms_serveur SET statut = 'non_configure' WHERE id = $1", s.id); err != nil {
				return err
			}
			continue
		}
		if s.typ != "sos" && s.navigation != "" {
			var envoyes int
			if err := a.b.pool.QueryRow(ctx, `SELECT count(*) FROM sms_serveur WHERE navigation_id = $1 AND type <> 'sos'
				AND statut = 'envoye'`, s.navigation).Scan(&envoyes); err != nil {
				return err
			}
			if envoyes >= plafondSmsServeur {
				if _, err := a.b.pool.Exec(ctx, "UPDATE sms_serveur SET statut = 'plafond' WHERE id = $1", s.id); err != nil {
					return err
				}
				continue
			}
		}
		r, err := a.envoyerOctopush(ctx, client, o, s.id, s.telephone, s.texte)
		if err != nil {
			max := essaisSmsServeur
			if s.typ == "sos" {
				max = essaisSmsSos
			}
			statut := "a_envoyer"
			if s.essais+1 >= max {
				statut = "echec"
			}
			log.Printf("SMS %s (%s) : %v", s.id, s.typ, err)
			if _, e := a.b.pool.Exec(ctx, "UPDATE sms_serveur SET essais = essais + 1, erreur = $2, statut = $3 WHERE id = $1",
				s.id, err.Error(), statut); e != nil {
				return e
			}
			continue
		}
		if _, err := a.b.pool.Exec(ctx, `UPDATE sms_serveur SET statut = 'envoye', essais = essais + 1, ticket = $2, cout = $3,
			erreur = '', envoye_le = $4 WHERE id = $1`, s.id, r.Ticket, r.Cout, a.maintenant()); err != nil {
			return err
		}
	}
	return nil
}

type reponseOctopush struct {
	Ticket  string  `json:"sms_ticket"`
	Nombre  int     `json:"number_of_contacts"`
	Cout    float64 `json:"total_cost"`
	Code    int     `json:"code"`
	Message string  `json:"message"`
}

// envoyerOctopush : POST /sms-campaign/send ; request_id (l'identifiant du
// SMS) évite un double envoi si la réponse se perd (Octopush refuse un
// request_id déjà vu pendant 24 heures, code 182).
func (a *app) envoyerOctopush(ctx context.Context, client *http.Client, o reglageOctopush, id, telephone, texte string) (reponseOctopush, error) {
	corps := map[string]any{
		"recipients": []map[string]string{{"phone_number": telephone}},
		"text":       texte,
		"type":       "sms_premium",
		"purpose":    "alert",
		"sender":     o.Expediteur,
	}
	if id != "" {
		corps["request_id"] = id
	}
	if o.Simulation {
		corps["simulation_mode"] = true
	}
	b, _ := json.Marshal(corps)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.cfg.OctopushAdresse+"/sms-campaign/send", bytes.NewReader(b))
	if err != nil {
		return reponseOctopush{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-login", o.Login)
	req.Header.Set("api-key", o.Cle)
	rep, err := client.Do(req)
	if err != nil {
		return reponseOctopush{}, err
	}
	defer rep.Body.Close()
	lu, _ := io.ReadAll(io.LimitReader(rep.Body, 64<<10))
	var r reponseOctopush
	_ = json.Unmarshal(lu, &r)
	if rep.StatusCode/100 != 2 {
		if r.Code == 182 { // request_id déjà vu : le premier envoi est passé
			return r, nil
		}
		if r.Message != "" {
			return r, fmt.Errorf("Octopush %d, code %d : %s", rep.StatusCode, r.Code, r.Message)
		}
		return r, fmt.Errorf("Octopush %d : %s", rep.StatusCode, strings.TrimSpace(string(lu)))
	}
	return r, nil
}

// ------------------------------------------------------------------ accusés de réception

// accuseOctopush : POST /v1/octopush/livraison/{jeton} : accusé de
// réception envoyé par Octopush (adresse réglée dans son interface,
// « Callbacks ») ; réponse vide et rapide, comme Octopush le demande.
func (a *app) accuseOctopush(w http.ResponseWriter, r *http.Request) {
	jeton := r.PathValue("jeton")
	if j := a.reglageOctopushEnService().Jeton; j == "" || subtle.ConstantTimeCompare([]byte(jeton), []byte(j)) != 1 {
		http.NotFound(w, r)
		return
	}
	lu, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	var m map[string]any
	if err := json.Unmarshal(lu, &m); err != nil {
		if v, err := url.ParseQuery(string(lu)); err == nil {
			m = map[string]any{}
			for k := range v {
				m[k] = v.Get(k)
			}
		}
	}
	texte := func(k string) string {
		for kk, v := range m {
			if strings.EqualFold(kk, k) {
				if s, ok := v.(string); ok {
					return strings.TrimSpace(s)
				}
				return strings.TrimSpace(fmt.Sprint(v))
			}
		}
		return ""
	}
	ticket, numero, statut := texte("message_id"), telephoneComparable(texte("number")), texte("status")
	if ticket != "" && statut != "" && a.b.prete() {
		if _, err := a.b.pool.Exec(r.Context(), `UPDATE sms_serveur SET livraison = $3, livre_le = now()
			WHERE ticket = $1 AND ($2 = '' OR telephone = $2)`, ticket, numero, statut); err != nil {
			log.Printf("accusé Octopush : %v", err)
		}
	}
	w.WriteHeader(http.StatusOK)
}

// ------------------------------------------------------------------ déclarations du téléphone

type smsDeclareJSON struct {
	Type      string `json:"type"`
	Telephone string `json:"telephone"`
	Statut    string `json:"statut"`
	// EvenementID : événement du journal d'un SMS de position, note,
	// photo, note vocale ou incident (D-411) ; absent pour le début et la fin.
	EvenementID string `json:"evenementId,omitempty"`
}

// declarerSmsNavigation : PUT /v1/navigations/{id}/sms (RG-SMS-12) : SMS
// de début ou de fin envoyés par le téléphone ; Android : accepté par le
// réseau ; iPhone : « Envoyer » touché dans la fenêtre de message.
func (a *app) declarerSmsNavigation(ctx context.Context, utilisateur, id string, l []smsDeclareJSON) error {
	if !estUUID(id) {
		return errIntrouvable()
	}
	var auteur string
	if err := a.b.pool.QueryRow(ctx, "SELECT navigateur_id FROM navigations WHERE id = $1", id).Scan(&auteur); err != nil {
		if err == pgx.ErrNoRows {
			return errIntrouvable()
		}
		return err
	}
	if auteur != utilisateur {
		return errIntrouvable()
	}
	for _, s := range l {
		evenement := s.Type != "debut" && s.Type != "fin"
		if (evenement && (!slices.Contains(typesSmsEvenement, s.Type) || !estUUID(s.EvenementID))) || (!evenement && s.EvenementID != "") ||
			strings.TrimSpace(s.Telephone) == "" || !slices.Contains(statutsSmsPermis, s.Statut) {
			return errInvalide("SMS invalide : type debut, fin, position_manuelle, note, photo, note_vocale ou incident (avec evenementId), téléphone, statut en_attente, accepte_pour_envoi, livraison_confirmee ou echec.")
		}
	}
	for _, s := range l {
		if _, err := a.b.pool.Exec(ctx, `INSERT INTO sms_declares (navigation_id, type, evenement_id, telephone, statut)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT (navigation_id, type, evenement_id, telephone) DO UPDATE SET statut = EXCLUDED.statut,
			mis_a_jour_le = now()`, id, s.Type, s.EvenementID, telephoneComparable(s.Telephone), s.Statut); err != nil {
			return err
		}
	}
	return nil
}

// ------------------------------------------------------------------ suivi

// smsServeurJSON : SMS envoyé (ou à envoyer) par le serveur, pour le suivi.
type smsServeurJSON struct {
	ID           string     `json:"id"`
	NavigationID *string    `json:"navigationId"`
	AlerteID     *string    `json:"alerteSosId"`
	Type         string     `json:"type"`
	Telephone    string     `json:"telephone"`
	Nom          string     `json:"nom"`
	Statut       string     `json:"statut"`
	Essais       int        `json:"essais"`
	Erreur       string     `json:"erreur,omitempty"`
	Livraison    string     `json:"livraison,omitempty"`
	Cout         *float64   `json:"cout,omitempty"`
	CreeLe       time.Time  `json:"creeLe"`
	EnvoyeLe     *time.Time `json:"envoyeLe,omitempty"`
	Texte        string     `json:"texte,omitempty"`
	Navigateur   string     `json:"-"`
}

const colonnesSmsServeur = `s.id::text, s.navigation_id::text, s.alerte_id::text, s.type, s.telephone, s.nom, s.statut, s.essais,
	s.erreur, s.livraison, s.cout, s.cree_le, s.envoye_le, s.texte, coalesce(nullif(u.nom, ''), u.email)`

func lireSmsServeur(r pgx.CollectableRow) (smsServeurJSON, error) {
	var s smsServeurJSON
	err := r.Scan(&s.ID, &s.NavigationID, &s.AlerteID, &s.Type, &s.Telephone, &s.Nom, &s.Statut, &s.Essais,
		&s.Erreur, &s.Livraison, &s.Cout, &s.CreeLe, &s.EnvoyeLe, &s.Texte, &s.Navigateur)
	return s, err
}

// smsServeurDeNavigation : SMS du serveur pour une navigation (SOS compris),
// pour son navigateur (RG-SMS-14).
func (a *app) smsServeurDeNavigation(ctx context.Context, navigation string) ([]smsServeurJSON, error) {
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesSmsServeur+` FROM sms_serveur s JOIN utilisateurs u ON u.id = s.navigateur_id
		WHERE s.navigation_id = $1 ORDER BY s.cree_le, s.nom`, navigation)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, lireSmsServeur)
}

// derniersSmsServeur : les 300 derniers SMS du serveur, pour l'espace
// administrateur, et le coût des 30 derniers jours.
func (a *app) derniersSmsServeur(ctx context.Context) ([]smsServeurJSON, float64, int, error) {
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesSmsServeur+` FROM sms_serveur s JOIN utilisateurs u ON u.id = s.navigateur_id
		ORDER BY s.cree_le DESC LIMIT 300`)
	if err != nil {
		return nil, 0, 0, err
	}
	l, err := pgx.CollectRows(lignes, lireSmsServeur)
	if err != nil {
		return nil, 0, 0, err
	}
	var cout float64
	var nombre int
	err = a.b.pool.QueryRow(ctx, `SELECT coalesce(sum(cout), 0), count(*) FROM sms_serveur
		WHERE statut = 'envoye' AND envoye_le > now() - interval '30 days'`).Scan(&cout, &nombre)
	return l, cout, nombre, err
}

// libelleStatutSms : statut affiché sur le Web et dans l'espace
// administrateur.
func libelleStatutSms(l, statut, livraison string) string {
	switch livraison {
	case "DELIVERED":
		return enLangue(l, "Reçu", "Delivered")
	case "NOT_DELIVERED", "BAD_DESTINATION", "BLACKLISTED_NUMBER", "NOT_ALLOWED":
		return enLangue(l, "Non reçu", "Not delivered")
	}
	switch statut {
	case "a_envoyer":
		return enLangue(l, "À envoyer", "Pending")
	case "envoye":
		return enLangue(l, "Envoyé", "Sent")
	case "echec":
		return enLangue(l, "Échec", "Failed")
	case "plafond":
		return enLangue(l, "Non envoyé : plafond atteint", "Not sent: limit reached")
	case "sans_abonnement":
		return enLangue(l, "Non envoyé : réservé à l'abonnement", "Not sent: subscription only")
	case "non_configure":
		return enLangue(l, "Non envoyé : SMS du serveur non réglés", "Not sent: server text messages not set up")
	}
	return statut
}

// libelleTypeSms : nature du SMS.
func libelleTypeSms(l, typ string) string {
	switch typ {
	case "sos":
		return "SOS"
	case "retard":
		return enLangue(l, "Alerte de retard", "Overdue alert")
	case "debut":
		return enLangue(l, "Début", "Start")
	case "fin":
		return enLangue(l, "Fin", "End")
	case "position_manuelle":
		return enLangue(l, "Position", "Position", "Posición", "Posizione", "Position")
	case "note":
		return enLangue(l, "Note", "Note", "Nota", "Nota", "Notiz")
	case "photo":
		return enLangue(l, "Photo", "Photo", "Foto", "Foto", "Foto")
	case "note_vocale":
		return enLangue(l, "Note vocale", "Voice note", "Nota de voz", "Nota vocale", "Sprachnotiz")
	case "incident":
		return enLangue(l, "Incident - avarie", "Incident - damage", "Incidente - avería", "Incidente - avaria", "Vorfall - Schaden")
	}
	return typ
}

// Cree : heure de création, pour heureParis de l'espace administrateur.
func (s smsServeurJSON) Cree() *time.Time { return &s.CreeLe }

// CoutTexte : coût facturé par Octopush, vide s'il n'est pas connu.
func (s smsServeurJSON) CoutTexte() string {
	if s.Cout == nil {
		return ""
	}
	return fmt.Sprintf("%.3f €", *s.Cout)
}
