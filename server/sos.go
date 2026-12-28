package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Alertes SOS et e-mails de notification (TODO-4.7) : RG-SOS-02 à RG-SOS-06,
// RG-SOS-09 à RG-SOS-13, RG-SOS-15, RG-ECO-12, RG-NAV-25, RG-NOT-01 à
// RG-NOT-03, RG-PRM-04. Une alerte est acceptée quel que soit le quota,
// l'abonnement ou la confirmation de l'adresse e-mail (RG-SOS-03,
// RG-CPT-09) ; elle est rejouable sans doublon (08-architecture.md §5).
// Contenu des e-mails : RG-SOS-17 ; relance des e-mails en échec : RG-SOS-18 ;
// historique vu des amis : RG-SOS-20 (D-118, D-119, D-121).
// SOS après la fin : RG-SOS-19, D-120 ; personnes ajoutées pendant la
// navigation : RG-SOS-21, D-122.

type statutSmsJSON struct {
	ContactID  *string    `json:"contactId"`
	Telephone  string     `json:"telephone"`
	Rang       int        `json:"rang"`
	Statut     string     `json:"statut"`
	Essais     int        `json:"essais"`
	MisAJourLe *time.Time `json:"misAJourLe,omitempty"`
}

var statutsSmsPermis = []string{"en_attente", "accepte_pour_envoi", "livraison_confirmee", "echec"}

type alerteSosJSON struct {
	ID                 string          `json:"id"`
	BateauID           string          `json:"bateauId"`
	NavigationID       *string         `json:"navigationId"`
	AppareilID         string          `json:"appareilId,omitempty"`
	HeureDeclenchement time.Time       `json:"heureDeclenchement"`
	Position           *positionJSON   `json:"position,omitempty"`
	NaturePosition     string          `json:"naturePosition"`
	ProblemeRencontre  *string         `json:"problemeRencontre"`
	PersonnesABord     *int            `json:"personnesABord,omitempty"`
	Sms                []statutSmsJSON `json:"sms"`
	EmailsEnvoyesA     []string        `json:"emailsEnvoyesA"`
	// NomNavigateur : champ « Votre nom » de la boîte du SOS d'un compte par
	// défaut sans nom ; devient le nom du compte (RG-CPT-20, D-266).
	NomNavigateur string `json:"nomNavigateur,omitempty"`
	// DeclareSms : le téléphone déclare chaque SMS SOS envoyé (PUT
	// /v1/alertes-sos/{id}/sms, statut « accepte_pour_envoi » ou mieux) ;
	// sans déclaration 2 minutes après, le serveur l'envoie (RG-SMS-12,
	// D-313). Une alerte de l'Application web n'a pas de téléphone : le
	// serveur envoie sans attendre.
	DeclareSms bool `json:"declareSms,omitempty"`
}

// normaliser : contrôles de l'alerte reçue. Un SOS n'est refusé que pour un
// défaut de l'application (identifiants, heure, position impossible) ; la
// nature de la position se déduit de sa présence (RG-SOS-09 à RG-SOS-11).
func (al *alerteSosJSON) normaliser() error {
	if !estUUID(al.ID) {
		return errInvalide("Identifiant d'alerte invalide.")
	}
	if al.NavigationID != nil && *al.NavigationID == "" {
		al.NavigationID = nil
	}
	if al.NavigationID != nil && !estUUID(*al.NavigationID) {
		return errInvalide("Identifiant de navigation invalide.")
	}
	if al.NavigationID == nil && !estUUID(al.BateauID) {
		return errInvalide("Indiquez le bateau de l'alerte.")
	}
	if al.AppareilID != "" && !estUUID(al.AppareilID) {
		return errInvalide("Identifiant de téléphone invalide.")
	}
	if al.HeureDeclenchement.IsZero() {
		return errInvalide("Heure de déclenchement manquante.")
	}
	if err := al.Position.valider(); err != nil {
		return err
	}
	switch {
	case al.Position == nil:
		al.NaturePosition = "aucune"
	case al.NaturePosition != "derniere_connue":
		al.NaturePosition = "actuelle"
	}
	al.ProblemeRencontre = texteOuNul(al.ProblemeRencontre)
	if al.PersonnesABord != nil && *al.PersonnesABord < 1 {
		al.PersonnesABord = nil
	}
	return nil
}

// empreinte : contenu envoyé par le téléphone, pour reconnaître un renvoi.
func (al alerteSosJSON) empreinte() []byte {
	var p *positionJSON
	if al.Position != nil {
		q := *al.Position
		q.HeureAcquisition = q.HeureAcquisition.UTC()
		p = &q
	}
	b, _ := json.Marshal([]any{al.BateauID, al.NavigationID, al.AppareilID, al.HeureDeclenchement.UTC(), p,
		al.NaturePosition, al.ProblemeRencontre, al.PersonnesABord})
	h := sha256.Sum256(b)
	return h[:]
}

// ------------------------------------------------------------------ réception

// envoyerAlerte : PUT /v1/alertes-sos/{alerteId}. Rend 201 (enregistrée,
// e-mails lancés) ou 200 (déjà reçue).
func (a *app) envoyerAlerte(ctx context.Context, r *http.Request, utilisateur, id string, al alerteSosJSON) (int, alerteSosJSON, error) {
	al.ID = id
	if err := al.normaliser(); err != nil {
		return 0, al, err
	}
	emp := al.empreinte()
	if code, deja, err := a.alerteDejaRecue(ctx, utilisateur, id, emp); code != 0 || err != nil {
		return code, deja, err
	}
	bateau, personnes := al.BateauID, al.PersonnesABord
	var navigation *string
	// attendue : navigation démarrée sans réseau, dont le démarrage, encore
	// dans la file du téléphone, part après l'alerte (RG-SOS-25).
	var attendue *string
	var n navLigne
	if al.NavigationID != nil {
		var err error
		if n, err = a.navigationDuNavigateur(ctx, utilisateur, *al.NavigationID); err != nil {
			inconnue, errInconnue := a.navigationInconnue(ctx, *al.NavigationID)
			if errInconnue != nil {
				return 0, al, errInconnue
			}
			if !inconnue || !estUUID(al.BateauID) {
				return 0, al, err
			}
			attendue = al.NavigationID
		}
	}
	if al.NavigationID != nil && attendue == nil {
		bateau = n.bateau
		if personnes == nil {
			personnes = &n.personnes
		}
		// SOS déclenché après une clôture automatique (RG-ECO-12) : SOS
		// depuis l'accueil. Après une fin ordinaire, il reste rattaché à la
		// navigation : journal et destinataires de celle-ci (RG-SOS-19,
		// D-120).
		if n.cloture == nil || !al.HeureDeclenchement.After(*n.cloture) {
			navigation = &n.id
		}
	} else if ok, err := a.peutDemarrer(ctx, utilisateur, bateau); err != nil {
		return 0, al, err
	} else if !ok {
		return 0, al, errInterdit("pas_proprietaire", "Choisissez l'un de vos bateaux.")
	}
	if al.ProblemeRencontre != nil { // RG-SOS-02, D-211 : le texte modèle seul compte comme vide
		nom, err := a.nomBateau(ctx, bateau)
		if err != nil {
			return 0, al, err
		}
		al.ProblemeRencontre = sansModele(al.ProblemeRencontre, modeleDetresse(nom))
	}
	var lat, lon, prec *float64
	var hp *time.Time
	if al.Position != nil {
		lat, lon, prec, hp = &al.Position.Latitude, &al.Position.Longitude, al.Position.PrecisionMetres, &al.Position.HeureAcquisition
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return 0, al, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO alertes_sos (id, navigateur_id, bateau_id, navigation_id, appareil_id, heure_declenchement,
		latitude, longitude, precision_metres, heure_position, nature_position, probleme, personnes_a_bord, empreinte, decalage_minutes, position_choisie)
		VALUES ($1, $2, $3, $4, nullif($5, '')::uuid, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
		id, utilisateur, bateau, navigation, al.AppareilID, al.HeureDeclenchement, lat, lon, prec, hp,
		al.NaturePosition, al.ProblemeRencontre, personnes, emp, decalageHoraire(al.HeureDeclenchement), al.Position != nil && al.Position.ChoisieSurCarte)
	if estDoublon(err) {
		// Deux envois simultanés de la même alerte : le second est un renvoi.
		tx.Rollback(ctx)
		code, deja, err := a.alerteDejaRecue(ctx, utilisateur, id, emp)
		if code == 0 && err == nil {
			err = errEvenementDifferent()
		}
		return code, deja, err
	}
	if err != nil {
		return 0, al, err
	}
	if attendue != nil {
		if _, err := tx.Exec(ctx, "UPDATE alertes_sos SET navigation_attendue = $2 WHERE id = $1", id, *attendue); err != nil {
			return 0, al, err
		}
	}
	if al.DeclareSms { // RG-SMS-12, D-313
		if _, err := tx.Exec(ctx, "UPDATE alertes_sos SET declare_sms = true WHERE id = $1", id); err != nil {
			return 0, al, err
		}
	}
	// Enregistrement dans le journal de la navigation (RG-SOS-04, RG-JRN-02) ;
	// hors navigation, seulement dans l'historique du bateau (RG-SOS-15).
	if navigation != nil {
		if err := insererEvenement(ctx, tx, *navigation, evenementSos(id, al.HeureDeclenchement, al.Position, al.NaturePosition)); err != nil {
			return 0, al, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, al, err
	}
	a.lancerEmailsSos(a.adressePublique(r), id)
	a.notifierSos(ctx, id)           // RG-IOS-06, RG-AND-08
	a.noterAction(ctx, "SOS envoyé") // RG-ADM-12
	res, err := a.alerte(ctx, id)
	return http.StatusCreated, res, err
}

// evenementSos : ligne du journal de bord d'une alerte.
func evenementSos(id string, heure time.Time, p *positionJSON, nature string) evenementJSON {
	e := evenementJSON{ID: id, Type: "sos", HeureAcquisition: heure, Position: p, AlerteSosID: &id}
	if p != nil {
		g := nature == "actuelle"
		e.GpsDisponible = &g
	}
	return e
}

// navigationInconnue : aucune navigation, d'aucun compte, sous cet identifiant.
func (a *app) navigationInconnue(ctx context.Context, id string) (bool, error) {
	if !estUUID(id) {
		return false, nil
	}
	var inconnue bool
	err := a.b.pool.QueryRow(ctx, "SELECT NOT EXISTS (SELECT 1 FROM navigations WHERE id = $1)", id).Scan(&inconnue)
	return inconnue, err
}

// rattacherAlertes : alertes reçues avant le démarrage de leur navigation,
// rattachées à elle et inscrites dans son journal de bord (RG-SOS-25).
func (a *app) rattacherAlertes(ctx context.Context, tx pgx.Tx, utilisateur, navigation string) error {
	lignes, err := tx.Query(ctx, `UPDATE alertes_sos SET navigation_id = $1, navigation_attendue = NULL
		WHERE navigation_attendue = $1 AND navigateur_id = $2
		RETURNING id, heure_declenchement, latitude, longitude, precision_metres, heure_position, nature_position, position_choisie`,
		navigation, utilisateur)
	if err != nil {
		return err
	}
	evenements, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (evenementJSON, error) {
		var id, nature string
		var heure time.Time
		var lat, lon, prec *float64
		var hp *time.Time
		var choisie bool
		if err := l.Scan(&id, &heure, &lat, &lon, &prec, &hp, &nature, &choisie); err != nil {
			return evenementJSON{}, err
		}
		var p *positionJSON
		if lat != nil && lon != nil && hp != nil {
			p = &positionJSON{Latitude: *lat, Longitude: *lon, PrecisionMetres: prec, HeureAcquisition: *hp, ChoisieSurCarte: choisie}
		}
		return evenementSos(id, heure, p, nature), nil
	})
	if err != nil {
		return err
	}
	for _, e := range evenements {
		if err := insererEvenement(ctx, tx, navigation, e); err != nil {
			return err
		}
	}
	return nil
}

// alerteDejaRecue : renvoi d'une alerte reçue (200) ou contenu différent sous
// le même identifiant (409) ; code 0 si l'alerte est inconnue.
func (a *app) alerteDejaRecue(ctx context.Context, utilisateur, id string, emp []byte) (int, alerteSosJSON, error) {
	var auteur string
	var deja []byte
	err := a.b.pool.QueryRow(ctx, "SELECT navigateur_id, empreinte FROM alertes_sos WHERE id = $1", id).Scan(&auteur, &deja)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, alerteSosJSON{}, nil
	}
	if err != nil {
		return 0, alerteSosJSON{}, err
	}
	if auteur != utilisateur || string(deja) != string(emp) {
		return 0, alerteSosJSON{}, errEvenementDifferent()
	}
	al, err := a.alerte(ctx, id)
	return http.StatusOK, al, err
}

const colonnesAlerte = `id, bateau_id, navigation_id::text, coalesce(appareil_id::text, ''), heure_declenchement, latitude, longitude,
	precision_metres, heure_position, nature_position, probleme, personnes_a_bord, emails_envoyes_a, position_choisie`

func lireAlerte(l pgx.Row) (alerteSosJSON, error) {
	var al alerteSosJSON
	var lat, lon, prec *float64
	var hp *time.Time
	var choisie bool
	err := l.Scan(&al.ID, &al.BateauID, &al.NavigationID, &al.AppareilID, &al.HeureDeclenchement, &lat, &lon, &prec, &hp,
		&al.NaturePosition, &al.ProblemeRencontre, &al.PersonnesABord, &al.EmailsEnvoyesA, &choisie)
	if lat != nil && lon != nil {
		al.Position = &positionJSON{Latitude: *lat, Longitude: *lon, PrecisionMetres: prec, HeureAcquisition: al.HeureDeclenchement, ChoisieSurCarte: choisie}
		if hp != nil {
			al.Position.HeureAcquisition = *hp
		}
	}
	if al.EmailsEnvoyesA == nil {
		al.EmailsEnvoyesA = []string{}
	}
	return al, err
}

func (a *app) alerte(ctx context.Context, id string) (alerteSosJSON, error) {
	al, err := lireAlerte(a.b.pool.QueryRow(ctx, "SELECT "+colonnesAlerte+" FROM alertes_sos WHERE id = $1", id))
	if err != nil {
		return al, err
	}
	al.Sms, err = a.statutsSmsDe(ctx, id)
	return al, err
}

func (a *app) statutsSmsDe(ctx context.Context, alerte string) ([]statutSmsJSON, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT contact_id::text, telephone, rang, statut, essais, mis_a_jour_le
		FROM statuts_sms WHERE alerte_id = $1 ORDER BY rang, telephone`, alerte)
	if err != nil {
		return nil, err
	}
	l, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (statutSmsJSON, error) {
		var s statutSmsJSON
		var m time.Time
		err := l.Scan(&s.ContactID, &s.Telephone, &s.Rang, &s.Statut, &s.Essais, &m)
		s.MisAJourLe = &m
		return s, err
	})
	if l == nil {
		l = []statutSmsJSON{}
	}
	return l, err
}

// ------------------------------------------------------------------ statuts des SMS SOS

// statutsSms : PUT /v1/alertes-sos/{alerteId}/sms (RG-SOS-12) : statut de
// chaque SMS SOS envoyé par le téléphone Android ; un statut plus ancien que
// celui déjà reçu ne le remplace pas.
func (a *app) statutsSms(ctx context.Context, utilisateur, id string, statuts []statutSmsJSON) error {
	if !estUUID(id) {
		return errIntrouvable()
	}
	var auteur string
	if err := a.b.pool.QueryRow(ctx, "SELECT navigateur_id FROM alertes_sos WHERE id = $1", id).Scan(&auteur); err != nil {
		return err
	}
	if auteur != utilisateur {
		return errIntrouvable()
	}
	for _, s := range statuts {
		s.Telephone = strings.TrimSpace(s.Telephone)
		if s.Telephone == "" || (s.Rang != 1 && s.Rang != 2) || !slices.Contains(statutsSmsPermis, s.Statut) || s.Essais < 0 {
			return errInvalide("Statut de SMS invalide : téléphone, rang 1 ou 2, statut en_attente, accepte_pour_envoi, livraison_confirmee ou echec.")
		}
		if s.ContactID != nil && *s.ContactID != "" && !estUUID(*s.ContactID) {
			return errInvalide("Contact invalide.")
		}
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, s := range statuts {
		m := a.maintenant()
		if s.MisAJourLe != nil {
			m = *s.MisAJourLe
		}
		if _, err := tx.Exec(ctx, `INSERT INTO statuts_sms (alerte_id, telephone, rang, contact_id, statut, essais, mis_a_jour_le)
			VALUES ($1, $2, $3, nullif($4, '')::uuid, $5, $6, $7)
			ON CONFLICT (alerte_id, telephone, rang) DO UPDATE SET contact_id = EXCLUDED.contact_id, statut = EXCLUDED.statut,
			essais = EXCLUDED.essais, mis_a_jour_le = EXCLUDED.mis_a_jour_le WHERE statuts_sms.mis_a_jour_le <= EXCLUDED.mis_a_jour_le`,
			id, s.Telephone, s.Rang, texteOuVide(s.ContactID), s.Statut, s.Essais, m); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func texteOuVide(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// ------------------------------------------------------------------ historique

// alertes : GET /v1/alertes-sos (RG-SOS-12, RG-SOS-13) : alertes du
// navigateur, et pour un ami celles des navigations qu'il voit
// (RG-PAR-07) et, hors navigation, celles des navigateurs qu'il suit avec
// le périmètre navigateur (RG-SOS-20).
func (a *app) alertes(ctx context.Context, utilisateur, bateau, navigation string) ([]alerteSosJSON, error) {
	if (bateau != "" && !estUUID(bateau)) || (navigation != "" && !estUUID(navigation)) {
		return []alerteSosJSON{}, nil
	}
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesAlerte+` FROM alertes_sos al
		WHERE (al.navigateur_id = $1
			OR (al.navigation_id IS NOT NULL AND EXISTS (SELECT 1 FROM navigations n WHERE n.id = al.navigation_id AND `+conditionAmi+`))
			OR (al.navigation_id IS NULL AND EXISTS (SELECT 1 FROM acces ac WHERE ac.ami_id = $1
				AND ac.navigateur_id = al.navigateur_id AND ac.perimetre = 'navigateur')))
		AND ($2 = '' OR al.bateau_id::text = $2) AND ($3 = '' OR al.navigation_id::text = $3)
		ORDER BY al.heure_declenchement DESC, al.id`, utilisateur, strings.ToLower(bateau), strings.ToLower(navigation))
	if err != nil {
		return nil, err
	}
	l, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (alerteSosJSON, error) { return lireAlerte(l) })
	if err != nil {
		return nil, err
	}
	for i := range l {
		if l[i].Sms, err = a.statutsSmsDe(ctx, l[i].ID); err != nil {
			return nil, err
		}
	}
	if l == nil {
		l = []alerteSosJSON{}
	}
	return l, nil
}

// ------------------------------------------------------------------ e-mails SOS

// verrouEmailsSos : un seul envoi des e-mails SOS à la fois, pour que la
// relance chaque minute ne double pas l'envoi qui suit la réception.
var verrouEmailsSos sync.Mutex

// lancerEmailsSos : e-mails de l'alerte, sans faire attendre la réponse au
// téléphone (dans les essais, avant la réponse).
func (a *app) lancerEmailsSos(adresse, id string) {
	envoi := func() {
		if err := a.emailsSos(context.Background(), adresse, id); err != nil {
			log.Printf("alerte SOS %s : e-mails : %v", id, err)
		}
	}
	if a.mailSynchrone {
		envoi()
	} else {
		go envoi()
	}
}

type donneesSos struct {
	al                        alerteSosJSON
	navigateur, emailNav, lng string
	telNav                    string // téléphone du profil du navigateur, pour la procédure (RG-SOS-07)
	decalage                  *int
	bateau                    bateauJSON
	nomNavigation             string
	chef                      string      // chef de bord, pendant une navigation (RG-NAV-36)
	debut                     *time.Time  // début de la navigation, pour le titre (RG-NOT-10) ; nul hors navigation
	reseau                    *reseauMail // couverture du réseau mobile (RG-NOT-11) ; nul sans cartes
	lienPublic                string      // lien public valable de la navigation (RG-PAR-15), donné à la place du lien avec connexion
	// navLien : navigation des liens : celle de l'alerte, sinon, hors
	// navigation, la dernière du bateau (RG-SMS-09, D-411) ; vide sans
	// navigation.
	navLien string
	// sansReponse : l'alerte en cours est « ne répond pas », envoyée par le
	// téléphone de la sortie (RG-VEI-03, RG-VEI-05 de Roadlink).
	sansReponse bool
}

// lien : lien vers la navigation des liens (lienDe), vide sans navigation
// ou sans adresse.
func (d donneesSos) lien(adresse string) string {
	if d.navLien == "" || adresse == "" {
		return ""
	}
	return d.lienDe(adresse, d.navLien)
}

// ligneSuivre : « Suivre la navigation : <lien> » des SMS (RG-SMS-09),
// vide sans lien.
func ligneSuivre(l, lien string) string {
	if lien == "" {
		return ""
	}
	return enLangue(l, "Suivre la navigation : ", "Follow the voyage: ", "Seguir la navegación: ", "Segui la navigazione: ", "Törn verfolgen: ") + lien
}

// lienDe : lien de l'e-mail vers la navigation : le lien public s'il y en a
// un (RG-PAR-15), sinon la page avec connexion.
func (d donneesSos) lienDe(adresse, navigation string) string {
	if d.lienPublic != "" {
		return d.lienPublic
	}
	return adresse + "/navigations/" + navigation
}

// destinatairesSos : amis qui suivent la navigation, ou de périmètre
// navigateur hors navigation (RG-SOS-06, RG-SOS-15), et tous les amis dont
// l'e-mail est connu (D-176), sans les personnes décochées « E-mail » au
// démarrage (RG-NAV-25) quand [alertees] n'est pas nul (le SOS passe nil :
// il part à tous les amis, D-298) ; un
// ami dont l'accès a été accordé après le démarrage n'a pas pu être
// décoché, de même qu'un ami créé après le démarrage : ils sont
// prévenus (RG-SOS-21, D-122). Une adresse ne reçoit qu'un e-mail. La copie
// au navigateur (RG-NOT-03) est à part.
func (a *app) destinatairesSos(ctx context.Context, navigateur string, navigation *string, alertees []string) ([]string, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT u.email FROM acces ac JOIN utilisateurs u ON u.id = ac.ami_id
		WHERE ac.navigateur_id = $1 AND u.id <> $1
		AND (ac.perimetre = 'navigateur' OR ($2::uuid IS NOT NULL AND ac.navigation_id = $2::uuid))
		AND NOT EXISTS (SELECT 1 FROM retraits_navigation r WHERE r.navigation_id = $2::uuid AND r.ami_id = u.id)
		AND ($3::text[] IS NULL OR ac.contact_id IS NULL OR ac.contact_id::text = ANY($3::text[])
			OR ac.accorde_le > (SELECT creee_le FROM navigations WHERE id = $2::uuid))
		UNION ALL
		SELECT c.email FROM contacts c WHERE c.navigateur_id = $1 AND c.supprime_le IS NULL
		AND coalesce(c.email, '') <> '' AND ($3::text[] IS NULL OR c.id::text = ANY($3::text[])
			OR c.creee_le > (SELECT creee_le FROM navigations WHERE id = $2::uuid))`, navigateur, navigation, alertees)
	if err != nil {
		return nil, err
	}
	adresses, err := pgx.CollectRows(lignes, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	return sansDoublon(adresses), nil
}

func sansDoublon(adresses []string) []string {
	vues := map[string]bool{}
	var l []string
	for _, x := range adresses {
		x = strings.TrimSpace(x)
		if k := strings.ToLower(x); x != "" && !vues[k] {
			vues[k] = true
			l = append(l, x)
		}
	}
	return l
}

// emailsSos : envoie les e-mails de l'alerte qui ne sont pas encore partis
// (emails_envoyes_a : adresses acceptées par le relais) ; un échec est
// relancé chaque minute (RG-SOS-18).
func (a *app) emailsSos(ctx context.Context, adresse, id string) error {
	verrouEmailsSos.Lock()
	defer verrouEmailsSos.Unlock()
	d, dests, err := a.donneesEtDestinatairesSos(ctx, id)
	if err != nil {
		return err
	}
	return a.emailsSosSuite(ctx, adresse, id, d, dests)
}

// donneesEtDestinatairesSos : contenu et destinataires de l'e-mail SOS.
func (a *app) donneesEtDestinatairesSos(ctx context.Context, id string) (donneesSos, []string, error) {
	al, err := a.alerte(ctx, id)
	if err != nil {
		return donneesSos{}, nil, err
	}
	d := donneesSos{al: al}
	var navigateur string
	if err := a.b.pool.QueryRow(ctx, "SELECT navigateur_id, u.nom, u.email, u.langue, coalesce(u.telephone, ''), alertes_sos.decalage_minutes FROM alertes_sos JOIN utilisateurs u ON u.id = navigateur_id WHERE alertes_sos.id = $1",
		id).Scan(&navigateur, &d.navigateur, &d.emailNav, &d.lng, &d.telNav, &d.decalage); err != nil {
		return d, nil, err
	}
	if d.bateau, err = lireBateau(a.b.pool.QueryRow(ctx, "SELECT "+colonnesBateau+" FROM bateaux WHERE id = $1", al.BateauID)); err != nil {
		return d, nil, err
	}
	if al.NavigationID != nil {
		n, err := a.navigation(ctx, a.b.pool, *al.NavigationID)
		if err != nil {
			return d, nil, err
		}
		d.nomNavigation, d.chef, d.debut = n.nom, chefDeBord(n, d.navigateur), &n.debut
		d.lienPublic, d.navLien = a.lienPublicValable(n), n.id
	} else {
		// SOS hors navigation : lien de la dernière navigation du bateau
		// (RG-SMS-09, D-411).
		var der string
		err := a.b.pool.QueryRow(ctx, `SELECT id::text FROM navigations WHERE bateau_id = $1 AND supprimee_le IS NULL
			ORDER BY debut DESC LIMIT 1`, al.BateauID).Scan(&der)
		if err == nil {
			if n, err := a.navigation(ctx, a.b.pool, der); err == nil {
				d.lienPublic, d.navLien = a.lienPublicValable(n), n.id
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return d, nil, err
		}
	}
	if p := al.Position; p != nil && !p.ChoisieSurCarte && al.NaturePosition != "derniere_connue" { // RG-NOT-11
		d.reseau = a.reseauPour(ctx, al.AppareilID, p.Latitude, p.Longitude, 0)
	}
	if strings.TrimSpace(d.navigateur) == "" { // compte par défaut sans nom (RG-CPT-20, D-266)
		d.navigateur = signatureSansNom
		if d.telNav != "" {
			d.navigateur += " (" + d.telNav + ")"
		}
	}
	if !a.sosEmailPermis(ctx, navigateur, id) { // RG-CPT-21
		return d, nil, nil
	}
	// Le SOS part à tous les amis, cochés ou non au démarrage (D-298).
	dests, err := a.destinatairesSos(ctx, navigateur, al.NavigationID, nil)
	return d, dests, err
}

// emailsSosSuite : suite de emailsSos, une fois les données lues ; chaque
// ami dans la langue de son compte, sinon celle du navigateur (D-227).
func (a *app) emailsSosSuite(ctx context.Context, adresse, id string, d donneesSos, dests []string) error {
	al := d.al
	deja := map[string]bool{}
	for _, x := range al.EmailsEnvoyesA {
		deja[strings.ToLower(x)] = true
	}
	var premiere error
	envoyer := func(dest, sujet string, m messageNL) {
		if deja[strings.ToLower(dest)] {
			return
		}
		if err := a.envoyer(dest, nil, sujet, m.texte(), m.html(), ""); err != nil {
			if premiere == nil {
				premiere = fmt.Errorf("%s : %w", dest, err)
			}
			return
		}
		deja[strings.ToLower(dest)] = true
		if _, err := a.b.pool.Exec(ctx, `UPDATE alertes_sos SET emails_envoyes_a = array_append(emails_envoyes_a, $2)
			WHERE id = $1 AND NOT ($2 = ANY(emails_envoyes_a))`, id, dest); err != nil && premiere == nil {
			premiere = err
		}
	}
	for _, x := range dests {
		if deja[strings.ToLower(x)] {
			continue
		}
		sujet, m := mailSos(d, a.langueCompte(ctx, x, d.lng), adresse)
		envoyer(x, sujet, m)
	}
	if d.emailNav != "" {
		sujet, m := copieSos(d, dests, adresse)
		envoyer(d.emailNav, sujet, m)
	}
	return premiere
}

// relanceEmailsSos : délai pendant lequel les e-mails SOS en échec sont
// relancés chaque minute (RG-SOS-18).
const relanceEmailsSos = 24 * time.Hour

// relancerEmailsSos : tâche de fond, chaque minute ; les alertes reçues
// depuis moins d'une minute sont laissées à l'envoi qui suit la réception.
func (a *app) relancerEmailsSos(ctx context.Context) error {
	t := a.maintenant()
	lignes, err := a.b.pool.Query(ctx, `SELECT id::text FROM alertes_sos WHERE recue_le > $1 AND recue_le <= $2
		ORDER BY recue_le`, t.Add(-relanceEmailsSos), t.Add(-time.Minute))
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(lignes, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := a.emailsSos(ctx, a.cfg.AdressePublique, id); err != nil {
			log.Printf("alerte SOS %s : relance des e-mails : %v", id, err)
		}
	}
	return nil
}

// ------------------------------------------------------------------ textes (RG-SOS-17)

func enLangue(lng, fr, en string, autres ...string) string {
	// autres : espagnol, italien, allemand (D-356) ; absents : texte du
	// catalogue de la langue (langue_textes_autres.go), sinon l'anglais.
	for i, l := range []string{"es", "it", "de"} {
		if lng == l {
			if i < len(autres) {
				return autres[i]
			}
			if t, ok := catalogues[l][fr]; ok {
				return t
			}
			return en
		}
	}
	if lng == "en" {
		return en
	}
	return fr
}

// heureEnvoyee : heure d'un message envoyé aux amis
// (RG-PRM-07, D-146) : heure locale du téléphone du navigateur ([decalage]
// en minutes), puis UTC entre parenthèses ; avec la date locale en tête si
// [avecDate], et la date UTC dans la parenthèse quand elle diffère. Sans
// décalage connu : UTC seule.
func heureEnvoyee(t time.Time, decalage *int, avecDate bool) string {
	u := t.UTC()
	format := "15:04"
	if avecDate {
		format = "2006-01-02 15:04"
	}
	if decalage == nil {
		return u.Format(format) + " UTC"
	}
	l := u.In(time.FixedZone("", *decalage*60))
	utc := u.Format("15:04")
	if avecDate && l.Format("2006-01-02") != u.Format("2006-01-02") {
		utc = u.Format("2006-01-02 15:04")
	}
	return l.Format(format) + " (" + utc + " UTC)"
}

// decalageHoraire : décalage horaire, en minutes, d'une heure reçue en RFC 3339.
func decalageHoraire(t time.Time) *int {
	_, s := t.Zone()
	m := s / 60
	return &m
}

func nombreTexte(v *float64, unite string) string {
	if v == nil {
		return ""
	}
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", *v), "0"), ".") + " " + unite
}

// texteSos : sujet et texte brut de l'e-mail SOS dans la langue du
// navigateur (mailSos).
func texteSos(d donneesSos, adresse string) (string, string) {
	sujet, m := mailSos(d, d.lng, adresse)
	return sujet, m.texte()
}

// mailSos : e-mail SOS (RG-SOS-17, RG-NOT-10) dans la langue [l] : titre
// « SOS SOS SOS », fond rouge ; en gras le texte du message (alerte,
// problème rencontré, état de la position) puis la procédure à suivre
// (RG-SOS-07, D-210, D-217, D-227) ; tableau du bateau avec le contenu des
// deux SMS SOS (RG-SOS-07, RG-SOS-08, RG-SOS-09 à RG-SOS-11) ; lien vers
// la page de la navigation.
func mailSos(d donneesSos, l, adresse string) (string, messageNL) {
	al, b := d.al, d.bateau
	depuis := enLangue(l, " depuis le bateau ", " from the boat ")
	if d.sortie() { // RG-SOS-03 de Roadlink : type de sortie, pas de bateau
		depuis = enLangue(l, " pendant une sortie : ", " during an outing: ", " durante una salida: ", " durante un'uscita: ", " während eines Ausflugs: ")
	}
	gras := []string{enLangue(l, "ALERTE SOS envoyée par ", "SOS ALERT sent by ") + d.navigateur +
		depuis + b.Nom + enLangue(l, ", le ", ", on ") + heureEnvoyee(al.HeureDeclenchement, d.decalage, true) + "."}
	if al.ProblemeRencontre != nil && strings.TrimSpace(*al.ProblemeRencontre) != "" {
		gras = append(gras, enLangue(l, "Problème rencontré : ", "Problem: ")+*al.ProblemeRencontre)
	}
	var pos *positionMail
	nomPos := enLangue(l, "Position", "Position")
	if p := al.Position; p == nil {
		gras = append(gras, enLangue(l, "GPS indisponible : aucune position connue.", "GPS unavailable: no known position."))
	} else {
		pos = &positionMail{lat: p.Latitude, lon: p.Longitude, heure: p.HeureAcquisition, choisie: p.ChoisieSurCarte}
		if p.ChoisieSurCarte { // RG-WEB-05, D-212
			nomPos = enLangue(l, "Dernière position connue", "Last known position")
			gras = append(gras, enLangue(l, "GPS indisponible. Dernière position connue, choisie sur la carte par "+d.navigateur+" : pas une position GPS, pas nécessairement la position actuelle.",
				"GPS unavailable. Last known position, picked on the map by "+d.navigateur+": not a GPS position, not necessarily the current position.", "GPS no disponible. Última posición conocida, elegida en el mapa por "+d.navigateur+": no es una posición GPS ni necesariamente la posición actual.", "GPS non disponibile. Ultima posizione nota, scelta sulla mappa da "+d.navigateur+": non è una posizione GPS né necessariamente la posizione attuale.", "GPS nicht verfügbar. Letzte bekannte Position, von "+d.navigateur+" auf der Karte gewählt: keine GPS-Position und nicht unbedingt die aktuelle Position."))
		} else if al.NaturePosition == "derniere_connue" {
			nomPos = enLangue(l, "Dernière position connue", "Last known position")
			gras = append(gras, enLangue(l, "GPS indisponible. Dernière position connue, pas nécessairement la position actuelle.",
				"GPS unavailable. Last known position, not necessarily the current position."))
		}
	}
	gras = append(gras, d.procedure(l))
	m := messageNL{langue: l, rouge: true, gras: gras, champs: d.champs(l, al.PersonnesABord, pos, nomPos),
		suite: nilSiVide(d.reseau.ligneSos(l)), essentiel: true} // RG-NOT-12
	m.lien = d.lien(adresse)
	return marqueSortie(d.sortie(), titreNavigation(l, false, b.Nom, d.debut, d.decalage, "SOS SOS SOS"), m)
}

// procedureSos : procédure à suivre en tête de l'e-mail SOS et de l'alerte
// de retard (RG-SOS-07, RG-SOS-17, RG-NOT-09, D-210, D-217) ; sans numéro
// connu, la phrase sans numéro.
func procedureSos(l, navigateur, telephone string) string {
	telephone = strings.TrimSpace(telephone)
	if telephone == "" {
		return enLangue(l, "Appelez d'abord "+navigateur+", puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).",
			"First call "+navigateur+", then, if there is no answer, alert the rescue services: VHF channel 16 or 196 (CROSS).", "Llame primero a "+navigateur+"; si no responde, avise a los servicios de rescate: canal 16 de VHF, 112, Salvamento Marítimo 900 202 202 (España) o 196 (CROSS, Francia).", "Chiami prima "+navigateur+"; senza risposta, avvisi i soccorsi: canale 16 VHF, 1530 (Guardia Costiera, Italia), 112 o 196 (CROSS, Francia).", "Rufen Sie zuerst "+navigateur+" an; ohne Antwort alarmieren Sie die Seenotrettung: UKW-Kanal 16, MRCC Bremen +49 421 53 68 70 (DGzRS, Deutschland), 112 oder 196 (CROSS, Frankreich).")
	}
	return enLangue(l, "Appelez d'abord "+navigateur+" au "+telephone+", puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).",
		"First call "+navigateur+" on "+telephone+", then, if there is no answer, alert the rescue services: VHF channel 16 or 196 (CROSS).", "Llame primero a "+navigateur+" al "+telephone+"; si no responde, avise a los servicios de rescate: canal 16 de VHF, 112, Salvamento Marítimo 900 202 202 (España) o 196 (CROSS, Francia).", "Chiami prima "+navigateur+" al "+telephone+"; senza risposta, avvisi i soccorsi: canale 16 VHF, 1530 (Guardia Costiera, Italia), 112 o 196 (CROSS, Francia).", "Rufen Sie zuerst "+navigateur+" unter "+telephone+" an; ohne Antwort alarmieren Sie die Seenotrettung: UKW-Kanal 16, MRCC Bremen +49 421 53 68 70 (DGzRS, Deutschland), 112 oder 196 (CROSS, Frankreich).")
}

// copieSos : copie au navigateur (RG-NOT-03), dans sa langue, titre
// « COPIE », avec en tête la liste des adresses prévenues (RG-SOS-17).
func copieSos(d donneesSos, dests []string, adresse string) (string, messageNL) {
	l := d.lng
	_, m := mailSos(d, l, adresse)
	m = avecListe(m, enLangue(l, "Copie de votre alerte SOS, envoyée par e-mail à : ", "Copy of your SOS alert, sent by e-mail to: "), dests)
	return marqueSortie(d.sortie(), titreNavigation(l, true, d.bateau.Nom, d.debut, d.decalage, "SOS SOS SOS"), m)
}

// avecListe : copie au navigateur : en tête, la liste des adresses
// prévenues (RG-NOT-03).
func avecListe(m messageNL, intro string, dests []string) messageNL {
	liste := strings.Join(dests, ", ")
	if liste == "" {
		liste = enLangue(m.langue, "aucun ami avec e-mail", "no friend with an e-mail address")
	}
	m.gras = append([]string{intro + liste}, m.gras...)
	return m
}

// ------------------------------------------------------------------ e-mail de début (RG-NOT-02)

// emailsDebut : e-mail de début de navigation aux amis qui suivent la
// navigation et ne s'en sont pas désinscrits (RG-NOT-02, RG-NOT-04), et aux
// amis sans compte (ou rattachés à un compte, RG-CTC-06, sans avoir encore
// accepté d'invitation), à l'adresse de leur fiche ; sauf les personnes
// décochées au démarrage (RG-NAV-25) ; copie au navigateur (RG-NOT-03).
func (a *app) emailsDebut(ctx context.Context, n navLigne) error {
	return a.emailsDebutA(ctx, n, nil, nil)
}

// infosDebut : navigateur et bateau des e-mails du début.
type infosDebut struct {
	nom, email, l string
	bateau        bateauJSON
	chef          string
	pos           *positionMail
}

func (a *app) infosDebut(ctx context.Context, n navLigne, actuelle *derniereConnue) (infosDebut, error) {
	var i infosDebut
	if err := a.b.pool.QueryRow(ctx, "SELECT nom, email, langue FROM utilisateurs WHERE id = $1", n.navigateur).Scan(&i.nom, &i.email, &i.l); err != nil {
		return i, err
	}
	var err error
	if i.bateau, err = lireBateau(a.b.pool.QueryRow(ctx, "SELECT "+colonnesBateau+" FROM bateaux WHERE id = $1", n.bateau)); err != nil {
		return i, err
	}
	i.chef = chefDeBord(n, i.nom)
	p := actuelle
	if p == nil {
		if p, err = a.derniereDe(ctx, n.id); err != nil {
			return i, err
		}
	}
	if p != nil {
		i.pos = &positionMail{lat: p.lat, lon: p.lon, heure: p.heure, choisie: p.choisie}
	}
	return i, nil
}

// emailsDebutA : e-mail de début aux seules adresses absentes de « deja »
// (ami ajouté aux personnes alertées en cours de navigation, RG-NAV-42),
// avec la position actuelle si elle est donnée.
func (a *app) emailsDebutA(ctx context.Context, n navLigne, deja []string, actuelle *derniereConnue) error {
	dests, sansCompte, err := a.destinatairesDebut(ctx, n)
	if err != nil {
		return err
	}
	if deja != nil {
		dejaLa := func(x string) bool {
			return slices.ContainsFunc(deja, func(d string) bool { return strings.EqualFold(d, x) })
		}
		dests, sansCompte = slices.DeleteFunc(dests, dejaLa), slices.DeleteFunc(sansCompte, dejaLa)
		if len(dests)+len(sansCompte) == 0 {
			return nil
		}
	}
	i, err := a.infosDebut(ctx, n, actuelle)
	if err != nil {
		return err
	}
	fabriquer := func(l string) messageNL {
		gras := []string{enLangue(l, "Bonjour,", "Hello,"),
			enLangue(l, i.nom+" a démarré la navigation « "+n.nom+" » avec le bateau "+i.bateau.Nom+", le ",
				i.nom+" has started the trip “"+n.nom+"” on the boat "+i.bateau.Nom+", on ", i.nom+" ha iniciado la navegación «"+n.nom+"» con el barco "+i.bateau.Nom+", el ", i.nom+" ha iniziato la navigazione «"+n.nom+"» con la barca "+i.bateau.Nom+", il ", i.nom+" hat den Törn „"+n.nom+"“ mit dem Boot "+i.bateau.Nom+" gestartet, am ") + heureEnvoyee(n.debutEnr, n.decalage, true) + "."}
		if n.destination != nil && n.destination.Texte != "" {
			gras = append(gras, enLangue(l, "Destination : ", "Destination: ")+n.destination.Texte)
		}
		nomPos := ""
		if actuelle != nil {
			nomPos = enLangue(l, "Position actuelle", "Current position")
		}
		return messageNL{langue: l, gras: gras, champs: champsBateau(l, i.bateau, &n.personnes, i.chef, i.pos, nomPos, n.decalage)}
	}
	a.envoyerAuxAmisDuDebut(ctx, n, dests, sansCompte, i, fabriquer,
		func(l string) string {
			return enLangue(l, "Copie de l'e-mail de début envoyé à : ", "Copy of the start e-mail sent to: ")
		}, nil)
	return nil
}

// emailsFin : e-mail de fin de navigation, avec les règles de l'e-mail de
// début : mêmes destinataires, même désinscription, même copie au
// navigateur (RG-NOT-02, RG-NOT-03, RG-NOT-05, D-366).
func (a *app) emailsFin(ctx context.Context, n navLigne) error {
	if n.finEnr == nil {
		return nil
	}
	dests, sansCompte, err := a.destinatairesDebut(ctx, n)
	if err != nil {
		return err
	}
	i, err := a.infosDebut(ctx, n, nil)
	if err != nil {
		return err
	}
	sortie := i.bateau.Application == appFilDeRoute
	fabriquer := func(l string) messageNL {
		if n.arretSansReponse() { // RG-NAV-87
			return a.messageArret(l, n, i, phraseArretSansReponse(l, i.nom, heureEnvoyee(*n.finEnr, n.decalage, true), sortie))
		}
		gras := []string{enLangue(l, "Bonjour,", "Hello,"),
			enLangue(l, i.nom+" a terminé la navigation « "+n.nom+" » avec le bateau "+i.bateau.Nom+", le ",
				i.nom+" has ended the trip “"+n.nom+"” on the boat "+i.bateau.Nom+", on ", i.nom+" ha terminado la navegación «"+n.nom+"» con el barco "+i.bateau.Nom+", el ", i.nom+" ha terminato la navigazione «"+n.nom+"» con la barca "+i.bateau.Nom+", il ", i.nom+" hat den Törn „"+n.nom+"“ mit dem Boot "+i.bateau.Nom+" beendet, am ") + heureEnvoyee(*n.finEnr, n.decalage, true) + "."}
		if n.destination != nil && n.destination.Texte != "" {
			gras = append(gras, enLangue(l, "Destination : ", "Destination: ")+n.destination.Texte)
		}
		return messageNL{langue: l, gras: gras, champs: champsBateau(l, i.bateau, &n.personnes, i.chef, i.pos, "", n.decalage)}
	}
	a.envoyerAuxAmisDuDebut(ctx, n, dests, sansCompte, i, fabriquer,
		func(l string) string {
			return enLangue(l, "Copie de l'e-mail de fin envoyé à : ", "Copy of the end-of-trip e-mail sent to: ")
		},
		func(l string) string {
			if n.arretSansReponse() {
				return titreArretSansReponse(l)
			}
			return enLangue(l, "Fin de navigation", "End of trip")
		})
	return nil
}

// messageArret : e-mail aux amis d'un arrêt sans réponse ou d'une reprise,
// avec la dernière position connue (RG-NAV-87).
func (a *app) messageArret(l string, n navLigne, i infosDebut, phrase string) messageNL {
	d := donneesSos{bateau: i.bateau, chef: i.chef, decalage: n.decalage}
	_, m := marqueSortie(d.sortie(), "", messageNL{langue: l, gras: []string{enLangue(l, "Bonjour,", "Hello,"), phrase},
		champs: d.champs(l, &n.personnes, i.pos, enLangue(l, "Dernière position connue", "Last known position"))})
	return m
}

// emailsReprise : réponse reçue après l'arrêt sans réponse : aux mêmes amis
// que l'e-mail de fin (RG-NAV-87).
func (a *app) emailsReprise(ctx context.Context, n navLigne) error {
	dests, sansCompte, err := a.destinatairesDebut(ctx, n)
	if err != nil {
		return err
	}
	i, err := a.infosDebut(ctx, n, nil)
	if err != nil {
		return err
	}
	a.envoyerAuxAmisDuDebut(ctx, n, dests, sansCompte, i,
		func(l string) messageNL {
			return a.messageArret(l, n, i, phraseReprise(l, i.nom, i.bateau.Application == appFilDeRoute))
		},
		func(l string) string {
			return enLangue(l, "Copie de l'e-mail de reprise envoyé à : ", "Copy of the e-mail sent to: ", "Copia del correo enviado a: ", "Copia dell'e-mail inviata a: ", "Kopie der E-Mail an: ")
		},
		func(l string) string {
			return enLangue(l, "Reprise", "Resumed", "Reanudación", "Ripresa", "Fortsetzung")
		})
	return nil
}

// envoyerAuxAmisDuDebut : e-mail aux amis de l'e-mail de début (RG-NOT-02,
// RG-NOT-05, RG-NOT-10), chacun dans la langue de son compte, sinon celle
// du navigateur (D-227), avec le lien vers la navigation, la façon de se
// désinscrire pour un ami qui a un compte et le lien « Comment se
// désabonner » ; puis copie au navigateur avec la liste des adresses, si un
// ami au moins reçoit l'e-mail (RG-NOT-03, D-361).
func (a *app) envoyerAuxAmisDuDebut(ctx context.Context, n navLigne, dests, sansCompte []string, i infosDebut,
	fabriquer func(l string) messageNL, introCopie func(l string) string, finTitre func(l string) string) {
	finir := func(m messageNL, avecCompte bool) messageNL {
		m.lien = a.lienVersNavigation(n) // RG-PAR-15
		if avecCompte {
			m.suite = append(m.suite, enLangue(m.langue, "Pour ne plus recevoir ces e-mails, décochez « E-mail au début d'une navigation » dans votre compte NautiLink.",
				"To stop receiving these e-mails, untick “E-mail at the start of a trip” in your NautiLink account."))
		}
		return m
	}
	sujet := func(l string, copie bool) string {
		fin := ""
		if finTitre != nil {
			fin = finTitre(l) // D-366
		}
		return titreNavigation(l, copie, i.bateau.Nom, &n.debut, n.decalage, fin)
	}
	a.limiterDestinataires(ctx, n.navigateur, &dests, &sansCompte) // RG-CPT-21
	for _, x := range dests {
		l := a.langueCompte(ctx, x, i.l)
		a.envoyerMessage(x, sujet(l, false), finir(fabriquer(l), true))
	}
	for _, x := range sansCompte {
		l := a.langueCompte(ctx, x, i.l)
		a.envoyerMessage(x, sujet(l, false), finir(fabriquer(l), false))
	}
	if i.email != "" && len(dests)+len(sansCompte) > 0 {
		m := avecListe(finir(fabriquer(i.l), true), introCopie(i.l), append(slices.Clone(dests), sansCompte...))
		a.envoyerMessage(i.email, sujet(i.l, true), m)
	}
}

// emailMeteoDebut : e-mail de la météo du départ (RG-NOT-07), pour une
// navigation démarrée sur l'iPhone, sur Android ou sur l'Application web
// (D-411 : plus de SMS météo sur Android) ; mêmes destinataires que l'e-mail
// de début.
func (a *app) emailMeteoDebut(ctx context.Context, id string, m meteoJSON) error {
	n, err := a.navigation(ctx, a.b.pool, id)
	if err != nil {
		return err
	}
	if n.supprimee != nil {
		return nil
	}
	dests, sansCompte, err := a.destinatairesDebut(ctx, n)
	if err != nil {
		return err
	}
	i, err := a.infosDebut(ctx, n, nil)
	if err != nil {
		return err
	}
	if texteMeteoDebut(i.l, i.bateau.Nom, m, n.decalage, true) == "" {
		return nil
	}
	fabriquer := func(l string) messageNL {
		return messageNL{langue: l, gras: []string{enLangue(l, "Bonjour,", "Hello,"),
			enLangue(l, "Météo au départ de la navigation « "+n.nom+" » de "+i.nom+" :", "Weather at the start of "+i.nom+"'s trip “"+n.nom+"”:", "Meteorología a la salida de la navegación «"+n.nom+"» de "+i.nom+":", "Meteo alla partenza della navigazione «"+n.nom+"» di "+i.nom+":", "Wetter beim Start des Törns „"+n.nom+"“ von "+i.nom+":"),
			texteMeteoDebut(l, i.bateau.Nom, m, n.decalage, true)},
			champs: champsBateau(l, i.bateau, &n.personnes, i.chef, i.pos, "", n.decalage)}
	}
	a.envoyerAuxAmisDuDebut(ctx, n, dests, sansCompte, i, fabriquer,
		func(l string) string {
			return enLangue(l, "Copie de l'e-mail météo du début envoyé à : ", "Copy of the start weather e-mail sent to: ")
		}, nil)
	return nil
}

// destinatairesDebut : adresses de l'e-mail de début (RG-NOT-02) : amis qui
// suivent la navigation et ne s'en sont pas désinscrits, puis amis sans
// compte à l'adresse de leur fiche.
func (a *app) destinatairesDebut(ctx context.Context, n navLigne) (dests, sansCompte []string, err error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT u.email FROM acces ac JOIN utilisateurs u ON u.id = ac.ami_id
		WHERE ac.navigateur_id = $1 AND u.id <> $1 AND u.emails_debut
		AND (ac.perimetre = 'navigateur' OR ac.navigation_id = $2)
		AND NOT EXISTS (SELECT 1 FROM retraits_navigation r WHERE r.navigation_id = $2 AND r.ami_id = u.id)
		AND ($3::text[] IS NULL OR ac.contact_id IS NULL OR ac.contact_id::text = ANY($3::text[]))`, n.navigateur, n.id, n.alertees)
	if err != nil {
		return nil, nil, err
	}
	dests, err = pgx.CollectRows(lignes, pgx.RowTo[string])
	if err != nil {
		return nil, nil, err
	}
	dests = sansDoublon(dests)
	lignes, err = a.b.pool.Query(ctx, `SELECT c.email FROM contacts c WHERE c.navigateur_id = $1 AND c.supprime_le IS NULL
		AND coalesce(c.email, '') <> ''
		AND NOT EXISTS (SELECT 1 FROM invitations i WHERE i.contact_id = c.id AND i.etat = 'acceptee')
		AND ($2::text[] IS NULL OR c.id::text = ANY($2::text[]))`, n.navigateur, n.alertees)
	if err != nil {
		return nil, nil, err
	}
	sansCompte, err = pgx.CollectRows(lignes, pgx.RowTo[string])
	if err != nil {
		return nil, nil, err
	}
	sansCompte = slices.DeleteFunc(sansDoublon(sansCompte), func(x string) bool {
		return slices.ContainsFunc(dests, func(d string) bool { return strings.EqualFold(d, x) })
	})
	return dests, sansCompte, nil
}

// ------------------------------------------------------------------ routes

// operationsSos : éléments alerte_sos et statuts_sms de la file d'attente
// du téléphone (POST /v1/synchronisation).
func (a *app) operationsSos() map[string]operation {
	return map[string]operation{
		"alerte_sos": func(ctx context.Context, r *http.Request, s *session, id, _ string, contenu json.RawMessage) (int, any, error) {
			var al alerteSosJSON
			if err := json.Unmarshal(contenu, &al); err != nil {
				return 0, nil, errInvalide("Alerte SOS illisible.")
			}
			return a.envoyerAlerte(ctx, r, s.utilisateur, id, al)
		},
		"statuts_sms": func(ctx context.Context, r *http.Request, s *session, id, _ string, contenu json.RawMessage) (int, any, error) {
			var l []statutSmsJSON
			if err := json.Unmarshal(contenu, &l); err != nil {
				return 0, nil, errInvalide("Statuts des SMS illisibles.")
			}
			return http.StatusNoContent, nil, a.statutsSms(ctx, s.utilisateur, id, l)
		},
		// RG-SMS-12, D-313 : SMS de début et de fin envoyés par le téléphone.
		"sms_navigation": func(ctx context.Context, r *http.Request, s *session, id, _ string, contenu json.RawMessage) (int, any, error) {
			var l []smsDeclareJSON
			if err := json.Unmarshal(contenu, &l); err != nil {
				return 0, nil, errInvalide("SMS illisibles.")
			}
			return http.StatusNoContent, nil, a.declarerSmsNavigation(ctx, s.utilisateur, id, l)
		},
	}
}

func (a *app) routesSos(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/alertes-sos", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		q := r.URL.Query()
		l, err := a.alertes(r.Context(), s.utilisateur, q.Get("bateauId"), q.Get("navigationId"))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
	mux.HandleFunc("PUT "+v+"/alertes-sos/{alerteId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var al alerteSosJSON
		if err := lireJSON(r, &al); err != nil {
			return err
		}
		if nom := strings.TrimSpace(al.NomNavigateur); nom != "" && len([]rune(nom)) <= 100 {
			_, _ = a.b.pool.Exec(r.Context(), "UPDATE utilisateurs SET nom = $2 WHERE id = $1 AND nom = ''", s.utilisateur, nom)
		}
		al.NomNavigateur = ""
		code, res, err := a.envoyerAlerte(r.Context(), r, s.utilisateur, r.PathValue("alerteId"), al)
		if err != nil {
			return err
		}
		ecrireJSON(w, code, res)
		return nil
	}))
	mux.HandleFunc("PUT "+v+"/alertes-sos/{alerteId}/sms", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var l []statutSmsJSON
		if err := lireJSON(r, &l); err != nil {
			return err
		}
		if err := a.statutsSms(r.Context(), s.utilisateur, r.PathValue("alerteId"), l); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	// Position du SOS donnée par le GPS après l'alerte (D-411).
	mux.HandleFunc("PUT "+v+"/alertes-sos/{alerteId}/position", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var p positionJSON
		if err := lireJSON(r, &p); err != nil {
			return err
		}
		if p.ChoisieSurCarte {
			// Position choisie sur la carte faute de GPS (TODO-5.100, RG-WEB-05, D-212).
			origine := ""
			_ = a.b.pool.QueryRow(r.Context(), `SELECT ap.plateforme FROM sessions se JOIN appareils ap ON ap.id = se.appareil_id AND ap.utilisateur_id = se.utilisateur_id
				WHERE se.id = $1::uuid`, s.id).Scan(&origine)
			if err := a.positionChoisieSos(r.Context(), a.adressePublique(r), s.utilisateur, r.PathValue("alerteId"), origine, p); err != nil {
				return err
			}
		} else if err := a.positionGpsSos(r.Context(), a.adressePublique(r), s.utilisateur, r.PathValue("alerteId"), p); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	// SMS envoyés par le serveur (RG-SMS-11 à RG-SMS-14, D-313).
	mux.HandleFunc("PUT "+v+"/navigations/{navigationId}/sms", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var l []smsDeclareJSON
		if err := lireJSON(r, &l); err != nil {
			return err
		}
		if err := a.declarerSmsNavigation(r.Context(), s.utilisateur, r.PathValue("navigationId"), l); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/sms-serveur", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		id := r.PathValue("navigationId")
		if !estUUID(id) {
			return errIntrouvable()
		}
		var auteur string
		if err := a.b.pool.QueryRow(r.Context(), "SELECT navigateur_id FROM navigations WHERE id = $1", id).Scan(&auteur); err != nil || auteur != s.utilisateur {
			return errIntrouvable()
		}
		l, err := a.smsServeurDeNavigation(r.Context(), id)
		if err != nil {
			return err
		}
		if l == nil {
			l = []smsServeurJSON{}
		}
		for i := range l {
			l[i].Texte = ""
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/octopush/livraison/{jeton}", a.accuseOctopush)
}

// ------------------------------------------------------------------ position choisie sur la carte (RG-WEB-05)

// positionChoisieSos : position choisie sur la carte après un SOS parti
// sans position du navigateur Internet ou du GPS du téléphone (RG-WEB-05,
// D-212, D-217, D-218) : l'alerte la reprend comme dernière position
// connue, marquée « choisie sur la carte » ; pendant une navigation en
// cours, elle entre aussi au journal comme position manuelle ; les amis
// alertés reçoivent un second e-mail « Position du SOS », avec copie au
// navigateur, la notification push et, pour un abonné, le SMS du serveur
// (RG-SOS-23). [origine] : « web », « android » ou « ios » pour l'entrée
// du journal (vide : téléphone inconnu, pas d'entrée au journal).
func (a *app) positionChoisieSos(ctx context.Context, adresse, utilisateur, id, origine string, p positionJSON) error {
	var auteur, nature string
	var navigation *string
	err := a.b.pool.QueryRow(ctx, "SELECT navigateur_id::text, nature_position, navigation_id::text FROM alertes_sos WHERE id = $1", id).
		Scan(&auteur, &nature, &navigation)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && auteur != utilisateur {
		return errIntrouvable()
	}
	if err != nil {
		return err
	}
	if nature == "actuelle" {
		return &erreurAPI{http.StatusConflict, "position_actuelle", "Cette alerte a déjà la position donnée par votre navigateur Internet.", 0}
	}
	p.ChoisieSurCarte, p.PrecisionMetres = true, nil
	if err := p.valider(); err != nil {
		return err
	}
	if _, err := a.b.pool.Exec(ctx, `UPDATE alertes_sos SET latitude = $2, longitude = $3, precision_metres = NULL, heure_position = $4,
		nature_position = 'derniere_connue', position_choisie = true WHERE id = $1`, id, p.Latitude, p.Longitude, p.HeureAcquisition); err != nil {
		return err
	}
	if navigation != nil && origine != "" {
		if n, err := a.navigationConduite(ctx, utilisateur, *navigation); err == nil {
			e := evenementJSON{ID: nouvelUUID(), Type: "position_manuelle", Origine: origine, HeureAcquisition: p.HeureAcquisition.In(zoneDe(n.decalage)), Position: &p}
			if _, _, err := a.envoyerEvenement(ctx, utilisateur, n.id, e); err != nil {
				return err
			}
		}
	}
	// Seconde alerte aussi par notification push et SMS (RG-SOS-23, D-411).
	a.notifierPositionSos(ctx, id)
	if err := a.smsPositionSos(ctx, id, utilisateur); err != nil {
		log.Printf("alerte SOS %s : SMS « Position du SOS » : %v", id, err)
	}
	envoi := func() {
		if err := a.emailPositionSos(context.Background(), adresse, id); err != nil {
			log.Printf("alerte SOS %s : e-mail « Position du SOS » : %v", id, err)
		}
	}
	if a.mailSynchrone {
		envoi()
	} else {
		go envoi()
	}
	return nil
}

// positionGpsSos : PUT /v1/alertes-sos/{id}/position (D-411) : position
// donnée par le GPS du téléphone après une alerte SOS de l'application
// mobile partie avec la dernière position connue. L'alerte la reprend comme
// position actuelle ; les amis alertés reçoivent le second e-mail « Position
// du SOS » (copie au navigateur), la notification push et, pour un
// navigateur abonné, le SMS du serveur. Une alerte qui a déjà sa position
// actuelle ne change plus : un envoi répété ne refait rien.
func (a *app) positionGpsSos(ctx context.Context, adresse, utilisateur, id string, p positionJSON) error {
	var auteur string
	err := a.b.pool.QueryRow(ctx, "SELECT navigateur_id::text FROM alertes_sos WHERE id = $1", id).Scan(&auteur)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && auteur != utilisateur {
		return errIntrouvable()
	}
	if err != nil {
		return err
	}
	p.ChoisieSurCarte = false
	if err := p.valider(); err != nil {
		return err
	}
	t, err := a.b.pool.Exec(ctx, `UPDATE alertes_sos SET latitude = $2, longitude = $3, precision_metres = $4, heure_position = $5,
		nature_position = 'actuelle', position_choisie = false WHERE id = $1 AND nature_position <> 'actuelle'`,
		id, p.Latitude, p.Longitude, p.PrecisionMetres, p.HeureAcquisition)
	if err != nil || t.RowsAffected() == 0 {
		return err
	}
	a.notifierPositionSos(ctx, id)
	if err := a.smsPositionSos(ctx, id, utilisateur); err != nil {
		log.Printf("alerte SOS %s : SMS « Position du SOS » : %v", id, err)
	}
	envoi := func() {
		if err := a.emailPositionSos(context.Background(), adresse, id); err != nil {
			log.Printf("alerte SOS %s : e-mail « Position du SOS » : %v", id, err)
		}
	}
	if a.mailSynchrone {
		envoi()
	} else {
		go envoi()
	}
	return nil
}

// emailPositionSos : second e-mail « Position du SOS » (D-218), par la file
// des e-mails (relancée, RG-NOT-08) ; chaque ami dans sa langue (D-227).
func (a *app) emailPositionSos(ctx context.Context, adresse, id string) error {
	d, dests, err := a.donneesEtDestinatairesSos(ctx, id)
	if err != nil || d.al.Position == nil {
		return err
	}
	for _, x := range dests {
		sujet, m := mailPositionSos(d, a.langueCompte(ctx, x, d.lng), adresse)
		a.envoyerMessage(x, sujet, m)
	}
	if d.emailNav != "" {
		l := d.lng
		_, m := mailPositionSos(d, l, adresse)
		m = avecListe(m, enLangue(l, "Copie de la position de votre alerte SOS, envoyée par e-mail à : ", "Copy of the position of your SOS alert, sent by e-mail to: "), dests)
		a.envoyerSortie(d.sortie(), d.emailNav, titreNavigation(l, true, d.bateau.Nom, d.debut, d.decalage, "SOS SOS SOS"), m)
	}
	return nil
}

// textePositionSos : sujet et texte brut de l'e-mail « Position du SOS »
// dans la langue du navigateur.
func textePositionSos(d donneesSos, adresse string) (string, string) {
	sujet, m := mailPositionSos(d, d.lng, adresse)
	return sujet, m.texte()
}

// mailPositionSos : e-mail « Position du SOS », présenté comme l'e-mail SOS
// (RG-SOS-17, RG-NOT-10) : texte et procédure en gras, tableau du bateau
// avec la position choisie sur la carte.
func mailPositionSos(d donneesSos, l, adresse string) (string, messageNL) {
	al, b, p := d.al, d.bateau, d.al.Position
	depuis := enLangue(l, " depuis le bateau ", " from the boat ")
	if d.sortie() {
		depuis = enLangue(l, " pendant une sortie : ", " during an outing: ", " durante una salida: ", " durante un'uscita: ", " während eines Ausflugs: ")
	}
	gras := []string{enLangue(l, "Position de l'alerte SOS envoyée par ", "Position of the SOS alert sent by ") + d.navigateur +
		depuis + b.Nom + enLangue(l, ", le ", ", on ") + heureEnvoyee(al.HeureDeclenchement, d.decalage, true) + ".",
		enLangue(l, "Position choisie sur la carte par "+d.navigateur+", pas une position GPS.", "Position picked on the map by "+d.navigateur+", not a GPS position.", "Posición elegida en el mapa por "+d.navigateur+", no es una posición GPS.", "Posizione scelta sulla mappa da "+d.navigateur+", non è una posizione GPS.", "Position von "+d.navigateur+" auf der Karte gewählt, keine GPS-Position."),
		d.procedure(l)}
	libelle := enLangue(l, "Position choisie", "Picked position")
	if !p.ChoisieSurCarte {
		// Position du GPS reçue après une alerte partie avec la dernière
		// position connue (application mobile, D-411).
		gras[1] = enLangue(l, "Position GPS du téléphone de "+d.navigateur+", reçue après l'envoi de l'alerte.", "GPS position from "+d.navigateur+"'s phone, received after the alert was sent.", "Posición GPS del teléfono de "+d.navigateur+", recibida después del envío de la alerta.", "Posizione GPS del telefono di "+d.navigateur+", ricevuta dopo l'invio dell'allarme.", "GPS-Position vom Telefon von "+d.navigateur+", nach dem Senden des Alarms empfangen.")
		libelle = enLangue(l, "Position GPS", "GPS position", "Posición GPS", "Posizione GPS", "GPS-Position")
	}
	pos := &positionMail{lat: p.Latitude, lon: p.Longitude, heure: p.HeureAcquisition, choisie: p.ChoisieSurCarte}
	m := messageNL{langue: l, rouge: true, gras: gras,
		champs:    d.champs(l, al.PersonnesABord, pos, libelle),
		essentiel: true} // RG-NOT-12
	m.lien = d.lien(adresse)
	return marqueSortie(d.sortie(), titreNavigation(l, false, b.Nom, d.debut, d.decalage, "SOS SOS SOS"), m)
}

// marqueChoisie : marque d'une position choisie sur la carte (RG-WEB-05).
func marqueChoisie(l string) string {
	return enLangue(l, "position choisie sur la carte", "position picked on the map")
}

// suffixeChoisie : « (position choisie sur la carte) » après une position
// choisie, rien sinon.
func suffixeChoisie(l string, choisie bool) string {
	if !choisie {
		return ""
	}
	return " (" + marqueChoisie(l) + ")"
}

// ------------------------------------------------------------------ textes modèles (D-211)

// modeleDetresse : texte modèle de « Problème rencontré » (RG-SOS-02).
func modeleDetresse(bateau string) string { return "Détresse sur " + bateau + " : " }

// modeleAvarie : texte modèle d'un incident ou d'une avarie (RG-JRN-11).
func modeleAvarie(bateau string) string { return "Avarie sur " + bateau + " : " }

// sansModele : texte sans espaces autour, nul s'il est vide ou réduit au
// texte modèle (RG-SOS-02, RG-JRN-11, D-211).
func sansModele(t *string, modele string) *string {
	t = texteOuNul(t)
	// Modèle français ou anglais (application mobile ou pages en anglais,
	// langue.go).
	if t != nil && (*t == strings.TrimSpace(modele) || *t == strings.TrimSpace(enAnglais(modele))) {
		return nil
	}
	return t
}

// nomBateau : nom d'un bateau.
func (a *app) nomBateau(ctx context.Context, bateau string) (string, error) {
	var nom string
	err := a.b.pool.QueryRow(ctx, "SELECT nom FROM bateaux WHERE id = $1", bateau).Scan(&nom)
	return nom, err
}
