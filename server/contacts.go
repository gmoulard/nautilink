package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Contacts, invitations et accès (TODO-4.3) : RG-CTC-01 à RG-CTC-05,
// RG-PAR-01 à RG-PAR-08, RG-NOT-02, RG-NOT-03, RG-COM-04.

type contactJSON struct {
	ID             string    `json:"id"`
	Nom            string    `json:"nom"`
	Telephone      *string   `json:"telephone"`
	Email          *string   `json:"email"`
	Perimetre      *string   `json:"perimetre"`
	NavigationID   *string   `json:"navigationId"`
	Version        int       `json:"version"`
	UtilisateurID  *string   `json:"utilisateurId"`
	EtatInvitation string    `json:"etatInvitation"`
	ModifieLe      time.Time `json:"modifieLe"`
	// RecevoirSms : faux quand l'ami a refusé les SMS dans son profil
	// (« Recevoir les SMS », RG-SMS-01) ; vrai sans compte rattaché.
	RecevoirSms bool `json:"recevoirSms"`
	// InvitationNonEnvoyee : l'e-mail de l'invitation en attente n'est pas
	// encore accepté par le serveur d'envoi (RG-NOT-08, D-209) : « Invitation
	// non envoyée » au lieu de « Invitation envoyée ».
	InvitationNonEnvoyee bool `json:"invitationNonEnvoyee"`
	// Invite : colonne `invite` de la base, gardée pour le serveur seul
	// (D-186) : faux quand l'ami a été ajouté sans invitation
	// (`inviter: false`) ou que ses accès ont été retirés (RG-PAR-06) ;
	// l'API ne la montre plus.
	Invite     bool `json:"-"`
	navigateur string
	supprime   bool
}

type personneJSON struct {
	ID        string  `json:"id"`
	Nom       string  `json:"nom"`
	Telephone *string `json:"telephone"`
	Email     *string `json:"email"`
}

type invitationJSON struct {
	ID           string    `json:"id"`
	ContactID    *string   `json:"contactId"`
	Canal        string    `json:"canal"`
	Email        *string   `json:"email,omitempty"`
	Telephone    *string   `json:"telephone,omitempty"`
	Perimetre    string    `json:"perimetre"`
	NavigationID *string   `json:"navigationId,omitempty"`
	Lien         string    `json:"lien"`
	Etat         string    `json:"etat"`
	CreeeLe      time.Time `json:"creeeLe"`
	ExpireLe     time.Time `json:"expireLe"`
	// NonEnvoyee : invitation par e-mail dont l'e-mail n'est pas encore
	// accepté par le serveur d'envoi (RG-NOT-08).
	NonEnvoyee bool `json:"nonEnvoyee"`
}

// etatInvitationI : état de l'invitation « i », « expiree » pour une
// invitation en attente dont le mois est passé (RG-PAR-05, D-197).
const etatInvitationI = "CASE WHEN i.etat = 'envoyee' AND i.expire_le <= now() THEN 'expiree' ELSE i.etat END"

type accesJSON struct {
	ID           string       `json:"id"`
	Navigateur   personneJSON `json:"navigateur"`
	Ami          personneJSON `json:"ami"`
	Perimetre    string       `json:"perimetre"`
	NavigationID *string      `json:"navigationId"`
	AccordeLe    time.Time    `json:"accordeLe"`
}

// colonnesContact : sans invitation active (ami ajouté sans invitation ou
// accès retirés), l'état de l'invitation est « aucune » (D-186).
const colonnesContact = `c.id, c.navigateur_id, c.nom, c.telephone, c.email, c.invite, c.perimetre,
	c.navigation_id, c.version, c.utilisateur_id, c.modifie_le, c.supprime_le IS NOT NULL,
	CASE WHEN c.invite THEN coalesce((SELECT ` + etatInvitationI + ` FROM invitations i WHERE i.contact_id = c.id ORDER BY i.creee_le DESC LIMIT 1), 'aucune')
		ELSE 'aucune' END,
	coalesce((SELECT u.telephone IS NULL OR u.recevoir_sms FROM utilisateurs u WHERE u.id = c.utilisateur_id), true),
	c.invite AND coalesce((SELECT i.etat = 'envoyee' AND i.canal = 'email' AND i.email_parti_le IS NULL
		FROM invitations i WHERE i.contact_id = c.id ORDER BY i.creee_le DESC LIMIT 1), false)`

// compteDeLAdresse : une adresse e-mail désigne une seule personne : un ami
// ajouté avec l'adresse d'un compte existant est rattaché à ce compte
// (RG-CTC-06, D-197) ; nul sans adresse ou sans compte. Un ami invité
// rattaché à un compte existant suit d'office les navigations (D-305) ; un
// compte créé ensuite à cette adresse les suit dès sa confirmation
// (partagerAvecLesAmis, D-256).
func compteDeLAdresse(parametre string) string {
	return "(SELECT u.id FROM utilisateurs u WHERE u.email <> '' AND lower(u.email) = lower(" + parametre + "::text))"
}

func lireContact(l pgx.Row) (contactJSON, error) {
	var c contactJSON
	err := l.Scan(&c.ID, &c.navigateur, &c.Nom, &c.Telephone, &c.Email, &c.Invite, &c.Perimetre,
		&c.NavigationID, &c.Version, &c.UtilisateurID, &c.ModifieLe, &c.supprime, &c.EtatInvitation, &c.RecevoirSms, &c.InvitationNonEnvoyee)
	return c, err
}

func (a *app) contact(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, navigateur, id string) (contactJSON, error) {
	if !estUUID(id) {
		return contactJSON{}, errIntrouvable()
	}
	return lireContact(q.QueryRow(ctx, "SELECT "+colonnesContact+` FROM contacts c
		WHERE c.id = $1 AND c.navigateur_id = $2 AND c.supprime_le IS NULL`, id, navigateur))
}

// validerPerimetre : périmètre navigation (une navigation) ou navigateur
// (toutes ses navigations présentes et futures) (RG-PAR-02).
func validerPerimetre(perimetre *string, navigation *string) error {
	if perimetre == nil || (*perimetre != "navigation" && *perimetre != "navigateur") {
		return errInvalide("Choisissez ce que votre ami verra : une navigation ou toutes vos navigations.")
	}
	if *perimetre == "navigation" && (navigation == nil || !estUUID(*navigation)) {
		return errInvalide("Choisissez la navigation que votre ami verra.")
	}
	if *perimetre == "navigateur" && navigation != nil {
		*navigation = ""
	}
	return nil
}

func texteOuNul(p *string) *string {
	if p == nil || strings.TrimSpace(*p) == "" {
		return nil
	}
	t := strings.TrimSpace(*p)
	return &t
}

// champsAmi : seuls champs d'un ami ; tout autre champ, dont les anciens
// champs de rôle des applications d'avant la 0.5.0, est refusé (D-186).
var champsAmi = map[string]bool{"id": true, "nom": true, "telephone": true, "email": true,
	"perimetre": true, "navigationId": true, "inviter": true}

// appliquerContact : champs présents dans c (RG-CTC-01, RG-CTC-05). Chaque
// contact est un ami, sans rôle à choisir (D-176, D-186) : à la création il
// est invité, sauf avec « inviter: false » (adresse du navigateur pas encore
// confirmée, D-185) ; « inviter » ne sert qu'à l'ajout.
func appliquerContact(k *contactJSON, c champs, creation bool) error {
	for nom := range c {
		if !champsAmi[nom] {
			return errInvalide("Champ « " + nom + " » inconnu : cette version de l'application NautiLink n'est plus " +
				"prise en charge, mettez-la à jour (version 0.5.1 ou suivante).")
		}
	}
	for nom, v := range map[string]**string{"telephone": &k.Telephone, "email": &k.Email, "perimetre": &k.Perimetre, "navigationId": &k.NavigationID} {
		if c.a(nom) {
			var t *string
			if err := c.lire(nom, &t); err != nil {
				return err
			}
			*v = texteOuNul(t)
		}
	}
	if c.a("nom") {
		var t *string
		if err := c.lire("nom", &t); err != nil {
			return err
		}
		k.Nom = ""
		if t != nil {
			k.Nom = strings.TrimSpace(*t)
		}
	}
	if len([]rune(k.Nom)) > 100 || strings.ContainsAny(k.Nom, "\r\n") {
		return errInvalide("Nom trop long (100 caractères au plus).")
	}
	if k.Telephone != nil {
		t, err := normaliserTelephone(*k.Telephone)
		if err != nil {
			return err
		}
		k.Telephone = &t
	}
	if k.Email != nil {
		e, err := normaliserEmail(*k.Email)
		if err != nil {
			return err
		}
		k.Email = &e
	}
	if k.Telephone == nil && k.Email == nil {
		return errInvalide("Indiquez un numéro de téléphone ou une adresse e-mail.")
	}
	if creation {
		k.Invite = true
		if c.a("inviter") {
			if err := c.lire("inviter", &k.Invite); err != nil {
				return err
			}
		}
	} else if c.a("inviter") {
		return errInvalide("« inviter » ne sert qu'à l'ajout d'un ami ; pour l'inviter ensuite : POST /v1/invitations.")
	}
	if k.Nom == "" {
		if k.Email != nil {
			k.Nom = *k.Email
		} else {
			k.Nom = *k.Telephone
		}
	}
	return nil
}

func (a *app) contacts(ctx context.Context, navigateur string, depuis int64) (liste []contactJSON, supprimes []string, curseur int64, err error) {
	if err = a.b.pool.QueryRow(ctx, "SELECT coalesce(max(modification), 0) FROM contacts WHERE navigateur_id = $1",
		navigateur).Scan(&curseur); err != nil {
		return
	}
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesContact+` FROM contacts c
		WHERE c.navigateur_id = $1 AND c.modification > $2 AND ($2 > 0 OR c.supprime_le IS NULL)
		ORDER BY lower(c.nom)`, navigateur, depuis)
	if err != nil {
		return
	}
	tous, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (contactJSON, error) { return lireContact(l) })
	if err != nil {
		return
	}
	liste, supprimes = []contactJSON{}, []string{}
	for _, c := range tous {
		if c.supprime {
			supprimes = append(supprimes, c.ID)
		} else {
			liste = append(liste, c)
		}
	}
	return
}

// creerContact : ajout depuis le Web, l'application mobile ou l'écran de
// démarrage (RG-CTC-02, RG-NAV-26). L'ami reçoit une invitation avec le
// périmètre choisi (RG-CTC-04), sauf avec « inviter: false » (D-186). L'identifiant peut être tiré par le
// client pour un ajout hors connexion : un renvoi ne crée pas de doublon.
func (a *app) creerContact(ctx context.Context, r *http.Request, navigateur string, c champs) (contactJSON, bool, error) {
	var k contactJSON
	if c.a("id") {
		if err := c.lire("id", &k.ID); err != nil || !estUUID(k.ID) {
			return k, false, errInvalide("Identifiant de contact invalide.")
		}
		if existant, err := a.contact(ctx, a.b.pool, navigateur, k.ID); err == nil {
			return existant, false, nil
		}
	}
	if err := appliquerContact(&k, c, true); err != nil {
		return k, false, err
	}
	if k.Invite {
		if err := a.perimetreValide(ctx, navigateur, k.Perimetre, k.NavigationID); err != nil {
			return k, false, err
		}
	}
	if err := a.verifierLimiteAmis(ctx, a.b.pool, navigateur); err != nil { // RG-CPT-21
		return k, false, err
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return k, false, err
	}
	defer tx.Rollback(ctx)
	var id string
	// avec_telephone : colonne qui ne sert plus (D-186), remplie pour sa
	// contrainte NOT NULL. Ami rattaché au compte de son adresse (RG-CTC-06).
	err = tx.QueryRow(ctx, `INSERT INTO contacts (id, navigateur_id, nom, telephone, email, invite, avec_telephone, perimetre, navigation_id, utilisateur_id)
		VALUES (coalesce(nullif($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, $6, $4::text IS NOT NULL, $7, $8, `+compteDeLAdresse("$5")+`) RETURNING id`,
		k.ID, navigateur, k.Nom, k.Telephone, k.Email, k.Invite, k.Perimetre, texteOuNul(k.NavigationID)).Scan(&id)
	if estDoublon(err) {
		return k, false, &erreurAPI{http.StatusConflict, "invalide", "Cet identifiant de contact est déjà pris.", 0}
	}
	if err != nil {
		return k, false, err
	}
	var envoi func()
	if k.Invite {
		if _, envoi, err = a.inviterContact(ctx, tx, r, navigateur, id); err != nil {
			return k, false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return k, false, err
	}
	if envoi != nil {
		envoi()
	}
	k, err = a.contact(ctx, a.b.pool, navigateur, id)
	return k, true, err
}

// modifierContact : seuls les champs présents changent (RG-COM-04). Les
// accès se changent par les invitations et les accès (RG-PAR-02 à
// RG-PAR-06), plus par le contact (D-186).
func (a *app) modifierContact(ctx context.Context, r *http.Request, navigateur, id string, c champs) (contactJSON, error) {
	return a.modifierContactRattache(ctx, navigateur, id, c, false)
}

// modifierContactRattache : avec rattacher, une adresse e-mail changée
// rattache l'ami au compte de la nouvelle adresse (ou à aucun) au lieu de
// garder l'ancien ; les accès de l'ancien compte venus de cet ami sont retirés,
// ceux du nouveau compte donnés d'office (RG-ADM-15, D-337).
func (a *app) modifierContactRattache(ctx context.Context, navigateur, id string, c champs, rattacher bool) (contactJSON, error) {
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return contactJSON{}, err
	}
	defer tx.Rollback(ctx)
	if !estUUID(id) {
		return contactJSON{}, errIntrouvable()
	}
	if _, err := tx.Exec(ctx, "SELECT 1 FROM contacts WHERE id = $1 FOR UPDATE", id); err != nil {
		return contactJSON{}, err
	}
	k, err := a.contact(ctx, tx, navigateur, id)
	if err != nil {
		return k, err
	}
	ancienne := k.Email
	if err := appliquerContact(&k, c, false); err != nil {
		return k, err
	}
	compte := "coalesce(utilisateur_id, " + compteDeLAdresse("$5") + ")"
	if rattacher && !memeAdresse(ancienne, k.Email) {
		compte = compteDeLAdresse("$5")
		if k.UtilisateurID != nil {
			if _, err := tx.Exec(ctx, `DELETE FROM acces WHERE navigateur_id = $1 AND (contact_id = $2 OR ami_id = $3)`,
				navigateur, id, *k.UtilisateurID); err != nil {
				return k, err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE contacts SET nom = $3, telephone = $4, email = $5, avec_telephone = $4::text IS NOT NULL,
		perimetre = $6, navigation_id = $7, utilisateur_id = `+compte+`, version = version + 1, modification = nextval('modifications'), modifie_le = now()
		WHERE id = $1 AND navigateur_id = $2`, id, navigateur, k.Nom, k.Telephone, k.Email,
		k.Perimetre, texteOuNul(k.NavigationID)); err != nil {
		return k, err
	}
	// Adresse d'un compte existant saisie après l'invitation : l'ami suit
	// d'office les navigations (RG-CTC-06, D-305).
	nouveaux, err := partagerAvecLesAmis(ctx, tx, "c.id = $1", id)
	if err != nil {
		return k, err
	}
	if err := tx.Commit(ctx); err != nil {
		return k, err
	}
	if envoi := a.annoncerLesAcces(nouveaux); envoi != nil {
		envoi()
	}
	return a.contact(ctx, a.b.pool, navigateur, id)
}

// memeAdresse : deux adresses e-mail facultatives égales, casse ignorée.
func memeAdresse(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return strings.EqualFold(*a, *b)
}

// retirerAccesDuContact : retrait immédiat de toutes les navigations présentes et
// futures, invitations en attente annulées (RG-PAR-06).
// Des accès retirés ne sont pas redonnés par une invitation que l'ami fait
// accepter ensuite au navigateur (acces_retire, RG-PAR-14, D-207).
func retirerAccesDuContact(ctx context.Context, tx pgx.Tx, navigateur string, k contactJSON) error {
	t, err := tx.Exec(ctx, `DELETE FROM acces WHERE navigateur_id = $1 AND (contact_id = $2 OR ami_id = $3)`,
		navigateur, k.ID, k.UtilisateurID)
	if err != nil {
		return err
	}
	if t.RowsAffected() > 0 {
		if _, err := tx.Exec(ctx, "UPDATE contacts SET acces_retire = true WHERE id = $1", k.ID); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE invitations SET etat = 'annulee' WHERE contact_id = $1 AND etat = 'envoyee'`, k.ID)
	return err
}

// supprimerContact : retire aussi ses accès ; la suppression est transmise
// aux téléphones par `depuis` (RG-CTC-03).
func (a *app) supprimerContact(ctx context.Context, navigateur, id string) error {
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	k, err := a.contact(ctx, tx, navigateur, id)
	if err != nil {
		return err
	}
	if err := retirerAccesDuContact(ctx, tx, navigateur, k); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE contacts SET supprime_le = now(), modification = nextval('modifications'),
		modifie_le = now() WHERE id = $1`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ------------------------------------------------------------------ invitations

func (a *app) lienInvitation(r *http.Request, jeton string) string {
	return a.adressePublique(r) + "/invitation?jeton=" + jeton
}

const colonnesInvitation = `id, contact_id, canal, email, telephone, perimetre, navigation_id, jeton,
	CASE WHEN etat = 'envoyee' AND expire_le <= now() THEN 'expiree' ELSE etat END, creee_le, expire_le,
	canal = 'email' AND email_parti_le IS NULL`

func (a *app) lireInvitation(r *http.Request, l pgx.Row) (invitationJSON, error) {
	var i invitationJSON
	var jeton string
	err := l.Scan(&i.ID, &i.ContactID, &i.Canal, &i.Email, &i.Telephone, &i.Perimetre, &i.NavigationID, &jeton, &i.Etat, &i.CreeeLe, &i.ExpireLe, &i.NonEnvoyee)
	if err == nil {
		jeton, err = dechiffrer(jeton) // D-437
	}
	i.Lien = a.lienInvitation(r, jeton)
	return i, err
}

// inviterContact : invitation du contact avec son périmètre ; par e-mail si
// l'adresse est connue (envoyée par le serveur, copie au navigateur), sinon
// par téléphone : le lien est rendu, l'application Android l'envoie par SMS,
// le Web l'affiche (RG-PAR-03, RG-PAR-04, RG-NOT-03). L'envoi de l'e-mail
// est rendu à part, pour partir après la validation de la transaction.
func (a *app) inviterContact(ctx context.Context, tx pgx.Tx, r *http.Request, navigateur, contactID string) (invitationJSON, func(), error) {
	k, err := a.contact(ctx, tx, navigateur, contactID)
	if err != nil {
		return invitationJSON{}, nil, err
	}
	canal := "telephone"
	if k.Email != nil {
		canal = "email"
	}
	return a.inviter(ctx, tx, r, navigateur, k, canal)
}

// errInvitationEmail : un compte dont l'adresse n'est pas confirmée n'envoie
// pas d'invitation, par aucun canal (RG-CPT-09, D-105).
var errInvitationEmail = &erreurAPI{http.StatusForbidden, "email_non_verifie",
	"Confirmez d'abord votre adresse e-mail : ouvrez le lien que NautiLink vous a envoyé, puis invitez vos amis.", 0}

func (a *app) inviter(ctx context.Context, tx pgx.Tx, r *http.Request, navigateur string, k contactJSON, canal string) (invitationJSON, func(), error) {
	if err := a.peutEnvoyerAuxAmis(ctx, tx, navigateur, false, errInvitationEmail); err != nil { // RG-CPT-09, RG-CPT-20
		return invitationJSON{}, nil, err
	}
	if canal == "email" {
		if a.reserverEmails(ctx, navigateur, 1) == 0 { // RG-CPT-21, RG-PAR-16
			if a.estParDefaut(ctx, navigateur) {
				return invitationJSON{}, nil, errLimiteParDefaut(fmt.Sprintf("Un compte sans mot de passe fait envoyer au plus %d e-mails par jour.", maxEmailsParDefautParJour))
			}
			return invitationJSON{}, nil, errLimiteEnvoi
		}
		if !a.reserverInvitation(ctx, navigateur) { // RG-PAR-16, D-434
			return invitationJSON{}, nil, errLimiteEnvoi
		}
	}
	if err := a.perimetreValide(ctx, navigateur, k.Perimetre, k.NavigationID); err != nil {
		return invitationJSON{}, nil, err
	}
	if (canal == "email" && k.Email == nil) || (canal == "telephone" && k.Telephone == nil) {
		return invitationJSON{}, nil, errInvalide("Indiquez l'adresse e-mail ou le numéro de téléphone de la personne invitée.")
	}
	if _, err := tx.Exec(ctx, `UPDATE invitations SET etat = 'annulee' WHERE contact_id = $1 AND etat = 'envoyee'`, k.ID); err != nil {
		return invitationJSON{}, nil, err
	}
	jeton := nouveauJeton()
	var email, telephone *string
	if canal == "email" {
		email = k.Email
	} else {
		telephone = k.Telephone
	}
	i, err := a.lireInvitation(r, tx.QueryRow(ctx, `INSERT INTO invitations (navigateur_id, contact_id, canal, email, telephone,
		perimetre, navigation_id, jeton, jeton_empreinte) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING `+colonnesInvitation,
		navigateur, k.ID, canal, email, telephone, *k.Perimetre, texteOuNul(k.NavigationID), chiffrer(jeton), empreinte(jeton)))
	if err != nil {
		return i, nil, err
	}
	if _, err := tx.Exec(ctx, "UPDATE contacts SET modification = nextval('modifications') WHERE id = $1", k.ID); err != nil {
		return i, nil, err
	}
	// Ami rattaché à un compte existant, à l'adresse confirmée : il suit
	// d'office les navigations, sans invitation à accepter ni accès en
	// retour ; e-mails « nouvel accès » au lieu de l'invitation (RG-CTC-06,
	// D-305).
	nouveaux, err := partagerAvecLesAmis(ctx, tx, "c.id = $1", k.ID)
	if err != nil {
		return i, nil, err
	}
	if len(nouveaux) > 0 {
		i, err = a.lireInvitation(r, tx.QueryRow(ctx, "SELECT "+colonnesInvitation+" FROM invitations WHERE id = $1", i.ID))
		return i, a.annoncerLesAcces(nouveaux), err
	}
	if canal != "email" {
		return i, a.smsInvitationWeb(ctx, navigateur, i), nil
	}
	p, err := a.profil(ctx, navigateur)
	if err != nil {
		return i, nil, err
	}
	envoi := func() {
		// Langue de l'invité : celle de son compte s'il en a un, sinon
		// celle du navigateur (D-227).
		l := a.langueCompte(context.Background(), *k.Email, p.Langue)
		portee := enLangue(l, "toutes ses navigations, présentes et futures", "all their trips, present and future")
		if *k.Perimetre == "navigation" {
			portee = enLangue(l, "une de ses navigations", "one of their trips")
		}
		m := messageNL{langue: l, gras: []string{enLangue(l, "Bonjour,", "Hello,"),
			enLangue(l, p.Nom+" vous invite à suivre "+portee+" sur NautiLink : position, journal de bord et alertes.",
				p.Nom+" invites you to follow "+portee+" on NautiLink: position, logbook and alerts.", p.Nom+" le invita a seguir "+portee+" en NautiLink: posición, cuaderno de bitácora y alertas.", p.Nom+" la invita a seguire "+portee+" su NautiLink: posizione, giornale di bordo e allerte.", p.Nom+" lädt Sie ein, "+portee+" auf NautiLink zu folgen: Position, Logbuch und Alarme."),
			enLangue(l, "Pour accepter, ouvrez ce lien puis connectez-vous ou créez votre compte NautiLink :\n",
				"To accept, open this link, then sign in or create your NautiLink account:\n") + i.Lien,
			enLangue(l, "Ce lien est valable un mois.", "This link is valid for one month."),
			enLangue(l, "Si vous ne connaissez pas cette personne, ignorez cet e-mail.", "If you do not know this person, ignore this e-mail.")},
			desabonnement: a.lienDesabonnementSigne(ctx, *k.Email, l)}
		a.mettreEnFile(*k.Email, nil, titreMail(l, false, enLangue(l, "Invitation de "+p.Nom, "Invitation from "+p.Nom, "Invitación de "+p.Nom, "Invito da "+p.Nom, "Einladung von "+p.Nom)), m.texte(), m.html(), &i.ID, m.desabonnement)
		ln := p.Langue
		porteeNav := enLangue(ln, "toutes vos navigations, présentes et futures", "all your trips, present and future")
		if *k.Perimetre == "navigation" {
			porteeNav = enLangue(ln, "une de vos navigations", "one of your trips")
		}
		a.courriel(p.Email, ln, titreMail(ln, true, enLangue(ln, "Invitation à "+k.Nom, "Invitation to "+k.Nom, "Invitación a "+k.Nom, "Invito a "+k.Nom, "Einladung an "+k.Nom)),
			enLangue(ln, "Bonjour "+p.Nom+",\n\nCopie de l'invitation envoyée à "+k.Nom+" ("+*k.Email+") pour suivre "+porteeNav+".",
				"Hello "+p.Nom+",\n\nCopy of the invitation sent to "+k.Nom+" ("+*k.Email+") to follow "+porteeNav+".", "Hola, "+p.Nom+":\n\nCopia de la invitación enviada a "+k.Nom+" ("+*k.Email+") para seguir "+porteeNav+".", "Buongiorno "+p.Nom+",\n\ncopia dell'invito inviato a "+k.Nom+" ("+*k.Email+") per seguire "+porteeNav+".", "Hallo "+p.Nom+",\n\nKopie der Einladung an "+k.Nom+" ("+*k.Email+"), "+porteeNav+" zu folgen."))
	}
	return i, envoi, nil
}

// accesNouveau : accès nouveau, pour ses e-mails « nouvel accès ».
type accesNouveau struct {
	navigateur, ami, perimetre string
	navigation                 *string
}

// sqlPartageDesAmis : accès des amis rattachés à un compte, à l'adresse
// confirmée, que le navigateur a invités, sans annuler leur dernière
// invitation (RG-PAR-05) ni retirer leurs accès (RG-PAR-06), avec le
// périmètre de leur fiche (D-256). %s : amis concernés.
const sqlPartageDesAmis = `INSERT INTO acces (navigateur_id, ami_id, perimetre, navigation_id, contact_id)
	SELECT c.navigateur_id, c.utilisateur_id, coalesce(c.perimetre, 'navigateur'),
		CASE WHEN c.perimetre = 'navigation' THEN c.navigation_id END, c.id FROM contacts c
	WHERE %s AND c.utilisateur_id <> c.navigateur_id AND c.invite AND NOT c.acces_retire AND c.supprime_le IS NULL
		AND (c.perimetre IS DISTINCT FROM 'navigation' OR c.navigation_id IS NOT NULL)
		AND EXISTS (SELECT 1 FROM utilisateurs u WHERE u.id = c.utilisateur_id AND u.email_verifie_le IS NOT NULL)
		AND coalesce((SELECT i.etat FROM invitations i WHERE i.contact_id = c.id ORDER BY i.creee_le DESC LIMIT 1), '') <> 'annulee'
	ON CONFLICT DO NOTHING RETURNING navigateur_id, ami_id, perimetre, navigation_id, contact_id`

// partagerAvecLesAmis : par défaut, les amis partagent les navigations
// (D-256) : à la création d'un compte (adresse confirmée), les amis
// rattachés à ce compte (RG-CTC-06) suivent les navigations de leur
// navigateur, même sans invitation valable (compte supprimé puis recréé,
// invitation expirée…) ; de même quand le navigateur invite l'adresse d'un
// compte existant (D-305). Leurs invitations en attente sont acceptées. Pas
// d'accès en retour (RG-PAR-14) : l'ami n'a rien accepté.
func partagerAvecLesAmis(ctx context.Context, tx pgx.Tx, condition string, args ...any) ([]accesNouveau, error) {
	lignes, err := tx.Query(ctx, fmt.Sprintf(sqlPartageDesAmis, condition), args...)
	if err != nil {
		return nil, err
	}
	var nouveaux []accesNouveau
	var contacts []string
	for lignes.Next() {
		var n accesNouveau
		var c string
		if err := lignes.Scan(&n.navigateur, &n.ami, &n.perimetre, &n.navigation, &c); err != nil {
			lignes.Close()
			return nil, err
		}
		nouveaux = append(nouveaux, n)
		contacts = append(contacts, c)
	}
	if err := lignes.Err(); err != nil {
		return nil, err
	}
	if len(contacts) == 0 {
		return nil, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE invitations i SET etat = 'acceptee', acceptee_le = now(), acceptee_par = c.utilisateur_id
		FROM contacts c WHERE i.contact_id = c.id AND c.id = ANY($1::uuid[]) AND i.etat = 'envoyee'`, contacts); err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE contacts SET modification = nextval('modifications'), modifie_le = now()
		WHERE id = ANY($1::uuid[])`, contacts)
	return nouveaux, err
}

// annoncerLesAcces : envoi, après la validation de la transaction, des
// e-mails « nouvel accès » d'accès donnés d'office (D-256, D-305).
func (a *app) annoncerLesAcces(nouveaux []accesNouveau) func() {
	if len(nouveaux) == 0 {
		return nil
	}
	return func() {
		for _, n := range nouveaux {
			a.annoncerAcces(context.Background(), n, false)
		}
	}
}

// annoncerAcces : e-mails « nouvel accès » à l'ami et copie au navigateur
// (RG-NOT-02, RG-NOT-03), chacun dans la langue de son compte (D-227) ;
// accepte : par une invitation que l'ami a acceptée.
func (a *app) annoncerAcces(ctx context.Context, n accesNouveau, accepte bool) {
	ac, err := a.accesDeLAmi(ctx, n.navigateur, n.ami, n.navigation)
	if err != nil {
		log.Printf("accès de %s à %s : %v", n.ami, n.navigateur, err)
		return
	}
	if ac.Ami.Email != nil {
		l := a.langueCompte(ctx, *ac.Ami.Email, "fr")
		portee := enLangue(l, "toutes ses navigations, présentes et futures", "all their trips, present and future")
		if n.perimetre == "navigation" {
			portee = enLangue(l, "une de ses navigations", "one of their trips")
		}
		a.courriel(*ac.Ami.Email, l, titreMail(l, false, enLangue(l, "Vous suivez maintenant "+ac.Navigateur.Nom, "You now follow "+ac.Navigateur.Nom, "Ahora sigue a "+ac.Navigateur.Nom, "Ora segue "+ac.Navigateur.Nom, "Sie folgen jetzt "+ac.Navigateur.Nom)),
			enLangue(l, "Bonjour "+ac.Ami.Nom+",\n\n"+ac.Navigateur.Nom+" vous a donné accès à "+portee+" sur NautiLink.",
				"Hello "+ac.Ami.Nom+",\n\n"+ac.Navigateur.Nom+" has given you access to "+portee+" on NautiLink.", "Hola, "+ac.Ami.Nom+":\n\n"+ac.Navigateur.Nom+" le ha dado acceso a "+portee+" en NautiLink.", "Buongiorno "+ac.Ami.Nom+",\n\n"+ac.Navigateur.Nom+" le ha dato accesso a "+portee+" su NautiLink.", "Hallo "+ac.Ami.Nom+",\n\n"+ac.Navigateur.Nom+" hat Ihnen Zugriff auf "+portee+" auf NautiLink gegeben."))
	}
	if ac.Navigateur.Email != nil {
		l := a.langueCompte(ctx, *ac.Navigateur.Email, "fr")
		portee := enLangue(l, "toutes vos navigations, présentes et futures", "all your trips, present and future")
		if n.perimetre == "navigation" {
			portee = enLangue(l, "une de vos navigations", "one of your trips")
		}
		fr, en := " a accepté votre invitation et suit ", " has accepted your invitation and follows "
		autres := []string{" ha aceptado su invitación y sigue ", " ha accettato il suo invito e segue ", " hat Ihre Einladung angenommen und folgt "}
		if !accepte {
			fr, en = ", votre ami, suit maintenant ", ", your friend, now follows "
			autres = []string{", su amigo, sigue ahora ", ", suo amico, segue ora ", ", Ihr Freund, folgt jetzt "}
		}
		a.courriel(*ac.Navigateur.Email, l, titreMail(l, true, enLangue(l, ac.Ami.Nom+" suit maintenant vos navigations", ac.Ami.Nom+" now follows your trips", ac.Ami.Nom+" sigue ahora sus navegaciones", ac.Ami.Nom+" segue ora le sue navigazioni", ac.Ami.Nom+" folgt jetzt Ihren Törns")),
			enLangue(l, "Bonjour "+ac.Navigateur.Nom+",\n\nCopie : "+ac.Ami.Nom+fr+portee+".",
				"Hello "+ac.Navigateur.Nom+",\n\nCopy: "+ac.Ami.Nom+en+portee+".", "Hola, "+ac.Navigateur.Nom+":\n\nCopia: "+ac.Ami.Nom+autres[0]+portee+".", "Buongiorno "+ac.Navigateur.Nom+",\n\ncopia: "+ac.Ami.Nom+autres[1]+portee+".", "Hallo "+ac.Navigateur.Nom+",\n\nKopie: "+ac.Ami.Nom+autres[2]+portee+"."))
	}
}

// nouvelleInvitation : POST /v1/invitations. Sans contact donné, l'invité est
// ajouté à la liste de contacts, les deux cases cochées (RG-CTC-04, RG-PAR-03).
func (a *app) nouvelleInvitation(ctx context.Context, r *http.Request, navigateur string, c champs) (invitationJSON, error) {
	var corps struct {
		ContactID, Canal, Email, Telephone, Perimetre, NavigationID string
	}
	for nom, v := range map[string]*string{"contactId": &corps.ContactID, "canal": &corps.Canal, "email": &corps.Email,
		"telephone": &corps.Telephone, "perimetre": &corps.Perimetre, "navigationId": &corps.NavigationID} {
		if c.a(nom) {
			var t *string
			if err := c.lire(nom, &t); err != nil {
				return invitationJSON{}, err
			}
			if t != nil {
				*v = *t
			}
		}
	}
	if corps.Canal != "email" && corps.Canal != "telephone" {
		return invitationJSON{}, errInvalide("Canal invalide : email ou telephone.")
	}
	modif := champs{"perimetre": enJSON(corps.Perimetre), "navigationId": enJSON(texteOuNul(&corps.NavigationID))}
	if corps.Email != "" {
		modif["email"] = enJSON(corps.Email)
	}
	if corps.Telephone != "" {
		modif["telephone"] = enJSON(corps.Telephone)
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return invitationJSON{}, err
	}
	defer tx.Rollback(ctx)
	var k contactJSON
	if corps.ContactID != "" {
		if k, err = a.contact(ctx, tx, navigateur, corps.ContactID); err != nil {
			return invitationJSON{}, err
		}
		if err := appliquerContact(&k, modif, false); err != nil {
			return invitationJSON{}, err
		}
	} else if err := appliquerContact(&k, modif, true); err != nil {
		return invitationJSON{}, err
	}
	k.Invite = true
	if err := a.perimetreValide(ctx, navigateur, k.Perimetre, k.NavigationID); err != nil {
		return invitationJSON{}, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO contacts (id, navigateur_id, nom, telephone, email, invite, avec_telephone, perimetre, navigation_id, utilisateur_id)
		VALUES (coalesce(nullif($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, true, $4::text IS NOT NULL, $6, $7, `+compteDeLAdresse("$5")+`)
		ON CONFLICT (id) DO UPDATE SET telephone = EXCLUDED.telephone, email = EXCLUDED.email, avec_telephone = EXCLUDED.avec_telephone,
			utilisateur_id = coalesce(contacts.utilisateur_id, EXCLUDED.utilisateur_id), invite = true, perimetre = EXCLUDED.perimetre, navigation_id = EXCLUDED.navigation_id, version = contacts.version + 1,
			modification = nextval('modifications'), modifie_le = now()
		RETURNING id`, k.ID, navigateur, k.Nom, k.Telephone, k.Email, k.Perimetre, texteOuNul(k.NavigationID)).Scan(&k.ID); err != nil {
		return invitationJSON{}, err
	}
	i, envoi, err := a.inviter(ctx, tx, r, navigateur, k, corps.Canal)
	if err != nil {
		return i, err
	}
	if err := tx.Commit(ctx); err != nil {
		return i, err
	}
	if envoi != nil {
		envoi()
	}
	return i, nil
}

// errAmiAvecCompte : une invitation ne se renvoie que tant que l'ami n'a
// pas de compte (RG-PAR-05, D-197).
var errAmiAvecCompte = &erreurAPI{http.StatusConflict, "ami_avec_compte",
	"Cet ami a un compte NautiLink : invitez-le de nouveau depuis sa fiche.", 0}

// renvoyerInvitation : « Renvoyer l'invitation » de la liste des amis, tant
// que l'ami n'a pas de compte : nouvelle invitation, valable un mois, par le
// même canal que la dernière et avec le périmètre de l'ami ; celle en
// attente est annulée (RG-PAR-05, D-197). Par e-mail, le serveur l'envoie ;
// par téléphone, le lien est rendu (SMS sur Android, RG-PAR-11).
func (a *app) renvoyerInvitation(ctx context.Context, r *http.Request, navigateur, contactID string) (invitationJSON, error) {
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return invitationJSON{}, err
	}
	defer tx.Rollback(ctx)
	k, err := a.contact(ctx, tx, navigateur, contactID)
	if err != nil {
		return invitationJSON{}, err
	}
	var avecCompte bool
	if err := tx.QueryRow(ctx, "SELECT $1::uuid IS NOT NULL OR "+compteDeLAdresse("$2")+" IS NOT NULL",
		k.UtilisateurID, k.Email).Scan(&avecCompte); err != nil {
		return invitationJSON{}, err
	}
	if avecCompte {
		return invitationJSON{}, errAmiAvecCompte
	}
	var canal string
	err = tx.QueryRow(ctx, "SELECT canal FROM invitations WHERE contact_id = $1 ORDER BY creee_le DESC LIMIT 1", k.ID).Scan(&canal)
	if errors.Is(err, pgx.ErrNoRows) {
		return invitationJSON{}, &erreurAPI{http.StatusConflict, "sans_invitation",
			"Cet ami n'a pas encore été invité : invitez-le depuis sa fiche.", 0}
	}
	if err != nil {
		return invitationJSON{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE contacts SET invite = true, version = version + 1, modification = nextval('modifications'),
		modifie_le = now() WHERE id = $1 AND NOT invite`, k.ID); err != nil {
		return invitationJSON{}, err
	}
	i, envoi, err := a.inviter(ctx, tx, r, navigateur, k, canal)
	if err != nil {
		return i, err
	}
	if err := tx.Commit(ctx); err != nil {
		return i, err
	}
	if envoi != nil {
		envoi()
	}
	return i, nil
}

func (a *app) invitations(ctx context.Context, r *http.Request, navigateur, contact string) ([]invitationJSON, error) {
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesInvitation+` FROM invitations
		WHERE navigateur_id = $1 AND ($2 = '' OR contact_id::text = $2) ORDER BY creee_le DESC`, navigateur, contact)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (invitationJSON, error) { return a.lireInvitation(r, l) })
}

// annulerInvitation : tant qu'elle n'est pas acceptée, expirée comprise
// (RG-PAR-05).
func (a *app) annulerInvitation(ctx context.Context, navigateur, id string) error {
	if !estUUID(id) {
		return errIntrouvable()
	}
	var etat string
	var contact *string
	err := a.b.pool.QueryRow(ctx, "SELECT etat, contact_id FROM invitations WHERE id = $1 AND navigateur_id = $2",
		id, navigateur).Scan(&etat, &contact)
	if err != nil {
		return err
	}
	if etat == "acceptee" {
		return &erreurAPI{http.StatusConflict, "invitation_deja_acceptee", "Cette invitation a déjà été acceptée.", 0}
	}
	if _, err := a.b.pool.Exec(ctx, "UPDATE invitations SET etat = 'annulee' WHERE id = $1", id); err != nil {
		return err
	}
	_, err = a.b.pool.Exec(ctx, "UPDATE contacts SET modification = nextval('modifications') WHERE id = $1", contact)
	return err
}

// invitationParJeton : invitation en attente ou acceptée, avec le nom du
// navigateur (page d'invitation) ; une invitation expirée est refusée
// (RG-PAR-05).
func (a *app) invitationParJeton(ctx context.Context, jeton string) (id, navigateur, nomNavigateur, etat string, acceptePar *string, err error) {
	err = a.b.pool.QueryRow(ctx, `SELECT i.id, i.navigateur_id, u.nom, `+etatInvitationI+`, i.acceptee_par FROM invitations i
		JOIN utilisateurs u ON u.id = i.navigateur_id WHERE i.jeton_empreinte = $1 AND i.etat <> 'annulee'`, empreinte(jeton)).Scan(
		&id, &navigateur, &nomNavigateur, &etat, &acceptePar)
	if errors.Is(err, pgx.ErrNoRows) {
		err = &erreurAPI{http.StatusNotFound, "introuvable", "Cette invitation n'existe pas ou a été annulée.", 0}
	} else if err == nil && etat == "expiree" {
		err = errInvitationExpiree(nomNavigateur)
	}
	return
}

// inviteDeLInvitation : nom, téléphone et e-mail que l'invitant a saisis
// pour l'ami invité (fiche de l'ami, sinon adresse ou numéro de
// l'invitation), pour préremplir « Créer un compte » (RG-PAR-13, D-207).
func (a *app) inviteDeLInvitation(ctx context.Context, jeton string) (nom, telephone, email string, err error) {
	err = a.b.pool.QueryRow(ctx, `SELECT coalesce(c.nom, ''), coalesce(c.telephone, i.telephone, ''), coalesce(c.email, i.email, '')
		FROM invitations i LEFT JOIN contacts c ON c.id = i.contact_id WHERE i.jeton_empreinte = $1`, empreinte(jeton)).Scan(&nom, &telephone, &email)
	return
}

// errInvitationExpiree : lien d'une invitation non acceptée au bout d'un
// mois (RG-PAR-05, D-197).
func errInvitationExpiree(navigateur string) error {
	return &erreurAPI{http.StatusGone, "invitation_expiree", "Cette invitation a expiré : elle était valable un mois. " +
		"Demandez à " + navigateur + " de vous en envoyer une nouvelle.", 0}
}

// accepterInvitation : l'accès est accordé dès que l'invité est connecté
// (RG-PAR-01, RG-PAR-05) ; e-mail « nouvel accès » à l'ami, copie au
// navigateur (RG-NOT-02, RG-NOT-03).
func (a *app) accepterInvitation(ctx context.Context, ami, jeton string) (accesJSON, error) {
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return accesJSON{}, err
	}
	defer tx.Rollback(ctx)
	var id, navigateur, perimetre, etat string
	var contact, navigation, acceptePar *string
	err = tx.QueryRow(ctx, `SELECT id, navigateur_id, contact_id, perimetre, navigation_id, `+etatInvitationI+`, acceptee_par
		FROM invitations i WHERE jeton_empreinte = $1 AND etat <> 'annulee' FOR UPDATE`, empreinte(jeton)).Scan(
		&id, &navigateur, &contact, &perimetre, &navigation, &etat, &acceptePar)
	if errors.Is(err, pgx.ErrNoRows) {
		return accesJSON{}, &erreurAPI{http.StatusNotFound, "introuvable", "Cette invitation n'existe pas ou a été annulée.", 0}
	}
	if err != nil {
		return accesJSON{}, err
	}
	if navigateur == ami {
		return accesJSON{}, errInvalide("Vous ne pouvez pas accepter votre propre invitation.")
	}
	if etat == "acceptee" {
		if acceptePar != nil && *acceptePar == ami {
			return a.accesDeLAmi(ctx, navigateur, ami, navigation)
		}
		return accesJSON{}, &erreurAPI{http.StatusConflict, "invitation_deja_acceptee", "Cette invitation a déjà été acceptée.", 0}
	}
	if etat == "expiree" {
		var nom string
		if err := tx.QueryRow(ctx, "SELECT nom FROM utilisateurs WHERE id = $1", navigateur).Scan(&nom); err != nil {
			return accesJSON{}, err
		}
		return accesJSON{}, errInvitationExpiree(nom)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO acces (navigateur_id, ami_id, perimetre, navigation_id, contact_id)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`, navigateur, ami, perimetre, navigation, contact); err != nil {
		return accesJSON{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE invitations SET etat = 'acceptee', acceptee_le = now(), acceptee_par = $2 WHERE id = $1`,
		id, ami); err != nil {
		return accesJSON{}, err
	}
	// Le navigateur redonne un accès à l'ami : ses accès ne sont plus
	// « retirés » (RG-PAR-14).
	if _, err := tx.Exec(ctx, `UPDATE contacts SET utilisateur_id = $2, acces_retire = false, modification = nextval('modifications'), modifie_le = now()
		WHERE id = $1`, contact, ami); err != nil {
		return accesJSON{}, err
	}
	if _, err := tx.Exec(ctx, "UPDATE contacts SET acces_retire = false WHERE navigateur_id = $1 AND utilisateur_id = $2",
		navigateur, ami); err != nil {
		return accesJSON{}, err
	}
	retour, err := invitantDevientAmi(ctx, tx, ami, navigateur)
	if err != nil {
		return accesJSON{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return accesJSON{}, err
	}
	ac, err := a.accesDeLAmi(ctx, navigateur, ami, navigation)
	if err != nil {
		return ac, err
	}
	if retour {
		// E-mail « nouvel accès » à l'invitant, copie à l'invité (RG-NOT-02,
		// RG-NOT-03), chacun dans la langue de son compte (D-227).
		if r, err := a.accesDeLAmi(ctx, ami, navigateur, nil); err != nil {
			log.Printf("accès de l'invitant %s : %v", navigateur, err)
		} else {
			if r.Ami.Email != nil {
				l := a.langueCompte(ctx, *r.Ami.Email, "fr")
				a.courriel(*r.Ami.Email, l, titreMail(l, false, enLangue(l, "Vous suivez maintenant "+r.Navigateur.Nom, "You now follow "+r.Navigateur.Nom, "Ahora sigue a "+r.Navigateur.Nom, "Ora segue "+r.Navigateur.Nom, "Sie folgen jetzt "+r.Navigateur.Nom)),
					enLangue(l, "Bonjour "+r.Ami.Nom+",\n\n"+r.Navigateur.Nom+" a accepté votre invitation : vous êtes maintenant son ami et "+
						"avez accès à toutes ses navigations, présentes et futures, sur NautiLink.",
						"Hello "+r.Ami.Nom+",\n\n"+r.Navigateur.Nom+" has accepted your invitation: you are now their friend and "+
							"have access to all their trips, present and future, on NautiLink.", "Hola, "+r.Ami.Nom+":\n\n"+r.Navigateur.Nom+" ha aceptado su invitación: ahora es su amigo y tiene acceso a todas sus navegaciones, presentes y futuras, en NautiLink.", "Buongiorno "+r.Ami.Nom+",\n\n"+r.Navigateur.Nom+" ha accettato il suo invito: ora è suo amico e ha accesso a tutte le sue navigazioni, presenti e future, su NautiLink.", "Hallo "+r.Ami.Nom+",\n\n"+r.Navigateur.Nom+" hat Ihre Einladung angenommen: Sie sind jetzt befreundet und haben Zugriff auf alle Törns, aktuelle und künftige, auf NautiLink."))
			}
			if r.Navigateur.Email != nil {
				l := a.langueCompte(ctx, *r.Navigateur.Email, "fr")
				a.courriel(*r.Navigateur.Email, l, titreMail(l, true, enLangue(l, r.Ami.Nom+" suit maintenant vos navigations", r.Ami.Nom+" now follows your trips", r.Ami.Nom+" sigue ahora sus navegaciones", r.Ami.Nom+" segue ora le sue navigazioni", r.Ami.Nom+" folgt jetzt Ihren Törns")),
					enLangue(l, "Bonjour "+r.Navigateur.Nom+",\n\nCopie : "+r.Ami.Nom+", qui vous a invité, est maintenant votre ami et suit "+
						"toutes vos navigations, présentes et futures. Vous pouvez lui retirer cet accès dans « Amis ».",
						"Hello "+r.Navigateur.Nom+",\n\nCopy: "+r.Ami.Nom+", who invited you, is now your friend and follows "+
							"all your trips, present and future. You can remove this access in “Friends”.", "Hola, "+r.Navigateur.Nom+":\n\nCopia: "+r.Ami.Nom+", que le invitó, es ahora su amigo y sigue todas sus navegaciones, presentes y futuras. Puede retirarle este acceso en «Amigos».", "Buongiorno "+r.Navigateur.Nom+",\n\ncopia: "+r.Ami.Nom+", che l'ha invitata, è ora suo amico e segue tutte le sue navigazioni, presenti e future. Può revocargli questo accesso in «Amici».", "Hallo "+r.Navigateur.Nom+",\n\nKopie: "+r.Ami.Nom+", der Sie eingeladen hat, ist jetzt Ihr Freund und folgt allen Ihren Törns, aktuellen und künftigen. Sie können ihm diesen Zugriff unter „Freunde“ entziehen."))
			}
		}
	}
	a.annoncerAcces(ctx, accesNouveau{navigateur: navigateur, ami: ami, perimetre: perimetre, navigation: navigation}, true)
	return ac, nil
}

// invitantDevientAmi : quand une invitation est acceptée (lien, création du
// compte, compte existant), l'invitant devient ami de l'invité, avec son
// nom, son téléphone et son e-mail, et un accès de périmètre navigateur
// accepté d'office ; déjà ami, il reçoit cet accès (un seul ami par
// personne, RG-CTC-06) ; si l'invité lui avait retiré ses accès
// (RG-PAR-06), rien n'est redonné (RG-PAR-14, D-207). Vrai si l'accès est
// nouveau.
func invitantDevientAmi(ctx context.Context, tx pgx.Tx, invite, invitant string) (bool, error) {
	var nom string
	var telephone, email *string
	if err := tx.QueryRow(ctx, "SELECT nom, telephone, email FROM utilisateurs WHERE id = $1", invitant).Scan(
		&nom, &telephone, &email); err != nil {
		return false, err
	}
	// Ami de l'invité qui désigne l'invitant : rattaché à son compte, ou à
	// la même adresse (RG-CTC-06), suppression comprise pour les retraits.
	const ses = "navigateur_id = $1 AND (utilisateur_id = $2 OR lower(email) = lower($3::text))"
	var retire bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM contacts WHERE "+ses+" AND acces_retire)",
		invite, invitant, email).Scan(&retire); err != nil || retire {
		return false, err
	}
	var contact string
	err := tx.QueryRow(ctx, "SELECT id FROM contacts WHERE "+ses+` AND supprime_le IS NULL
		ORDER BY utilisateur_id = $2 DESC NULLS LAST, modifie_le DESC LIMIT 1 FOR UPDATE`, invite, invitant, email).Scan(&contact)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		err = tx.QueryRow(ctx, `INSERT INTO contacts (id, navigateur_id, nom, telephone, email, invite, avec_telephone, perimetre, utilisateur_id)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, true, $3::text IS NOT NULL, 'navigateur', $5) RETURNING id`,
			invite, nom, telephone, email, invitant).Scan(&contact)
	case err == nil:
		_, err = tx.Exec(ctx, `UPDATE contacts SET utilisateur_id = $2, telephone = coalesce(telephone, $3), email = coalesce(email, $4),
			avec_telephone = coalesce(telephone, $3) IS NOT NULL, invite = true, perimetre = 'navigateur', navigation_id = NULL,
			version = version + 1, modification = nextval('modifications'), modifie_le = now() WHERE id = $1`,
			contact, invitant, telephone, email)
	}
	if err != nil {
		return false, err
	}
	// Invitation de l'invité à l'invitant encore en attente : l'accès donné
	// d'office la remplace.
	if _, err := tx.Exec(ctx, `UPDATE invitations SET etat = 'acceptee', acceptee_le = now(), acceptee_par = $2
		WHERE contact_id = $1 AND etat = 'envoyee' AND perimetre = 'navigateur'`, contact, invitant); err != nil {
		return false, err
	}
	t, err := tx.Exec(ctx, `INSERT INTO acces (navigateur_id, ami_id, perimetre, navigation_id, contact_id)
		VALUES ($1, $2, 'navigateur', NULL, $3) ON CONFLICT DO NOTHING`, invite, invitant, contact)
	if err != nil {
		return false, err
	}
	return t.RowsAffected() == 1, nil
}

// accepterInvitationsDeLAdresse : à la création d'un compte, dès que son
// adresse est confirmée (lien de RG-CPT-09, ou compte Google ou Apple à
// l'adresse vérifiée), les invitations en attente envoyées par e-mail à
// cette adresse, ni expirées ni annulées, sont acceptées : le compte devient
// ami des navigateurs qui l'ont invité, avec le périmètre de chaque
// invitation, comme par le lien (e-mails « nouvel accès », RG-NOT-02). Les
// amis enregistrés à cette adresse sont rattachés au compte (RG-CTC-06,
// RG-PAR-12, D-197). Sans adresse confirmée, rien : une adresse saisie par
// un autre ne donne aucun accès. Les erreurs sont notées au journal, sans
// faire échouer la connexion.
func (a *app) accepterInvitationsDeLAdresse(ctx context.Context, utilisateur string) {
	var email string
	err := a.b.pool.QueryRow(ctx, "SELECT email FROM utilisateurs WHERE id = $1 AND email_verifie_le IS NOT NULL",
		utilisateur).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err == nil {
		_, err = a.b.pool.Exec(ctx, `UPDATE contacts SET utilisateur_id = $1, version = version + 1,
			modification = nextval('modifications'), modifie_le = now()
			WHERE utilisateur_id IS NULL AND supprime_le IS NULL AND lower(email) = lower($2)`, utilisateur, email)
	}
	var jetons []string
	if err == nil {
		var lignes pgx.Rows
		lignes, err = a.b.pool.Query(ctx, `SELECT jeton FROM invitations WHERE canal = 'email' AND lower(email) = lower($1)
			AND etat = 'envoyee' AND expire_le > now() AND navigateur_id <> $2 ORDER BY creee_le`, email, utilisateur)
		if err == nil {
			jetons, err = pgx.CollectRows(lignes, func(l pgx.CollectableRow) (string, error) {
				var j string
				if err := l.Scan(&j); err != nil {
					return j, err
				}
				return dechiffrer(j) // D-437
			})
		}
	}
	if err != nil {
		log.Printf("invitations en attente de %s : %v", utilisateur, err)
		return
	}
	for _, j := range jetons {
		if _, err := a.accepterInvitation(ctx, utilisateur, j); err != nil {
			log.Printf("invitation en attente acceptée pour %s : %v", utilisateur, err)
		}
	}
	// Amis rattachés sans invitation en attente (expirée, compte supprimé
	// puis recréé…) : ils suivent aussi les navigations (D-256).
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		log.Printf("amis de %s : %v", utilisateur, err)
		return
	}
	defer tx.Rollback(ctx)
	nouveaux, err := partagerAvecLesAmis(ctx, tx, "c.utilisateur_id = $1", utilisateur)
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		log.Printf("amis de %s : %v", utilisateur, err)
		return
	}
	for _, n := range nouveaux {
		a.annoncerAcces(ctx, n, false)
	}
}

// ------------------------------------------------------------------ accès

const selectAcces = `SELECT a.id, n.id, n.nom, n.telephone, n.email, s.id, s.nom, s.telephone, s.email,
	a.perimetre, a.navigation_id, a.accorde_le FROM acces a
	JOIN utilisateurs n ON n.id = a.navigateur_id JOIN utilisateurs s ON s.id = a.ami_id `

func lireAcces(l pgx.Row) (accesJSON, error) {
	var ac accesJSON
	err := l.Scan(&ac.ID, &ac.Navigateur.ID, &ac.Navigateur.Nom, &ac.Navigateur.Telephone, &ac.Navigateur.Email,
		&ac.Ami.ID, &ac.Ami.Nom, &ac.Ami.Telephone, &ac.Ami.Email, &ac.Perimetre, &ac.NavigationID, &ac.AccordeLe)
	return ac, err
}

func (a *app) accesDeLAmi(ctx context.Context, navigateur, ami string, navigation *string) (accesJSON, error) {
	return lireAcces(a.b.pool.QueryRow(ctx, selectAcces+`WHERE a.navigateur_id = $1 AND a.ami_id = $2
		AND a.navigation_id IS NOT DISTINCT FROM $3`, navigateur, ami, navigation))
}

// listeAcces : accès donnés (role navigateur) ou reçus (role ami).
func (a *app) listeAcces(ctx context.Context, utilisateur, role string) ([]accesJSON, error) {
	colonne := "a.navigateur_id"
	if role == "ami" {
		colonne = "a.ami_id"
	}
	lignes, err := a.b.pool.Query(ctx, selectAcces+"WHERE "+colonne+" = $1 ORDER BY a.accorde_le", utilisateur)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (accesJSON, error) { return lireAcces(l) })
}

func (a *app) accesDonne(ctx context.Context, navigateur, id string) (accesJSON, error) {
	if !estUUID(id) {
		return accesJSON{}, errIntrouvable()
	}
	return lireAcces(a.b.pool.QueryRow(ctx, selectAcces+"WHERE a.id = $1 AND a.navigateur_id = $2", id, navigateur))
}

// changerPerimetre : le navigateur change le périmètre à tout moment (RG-PAR-02).
func (a *app) changerPerimetre(ctx context.Context, navigateur, id string, perimetre, navigation *string) (accesJSON, error) {
	if _, err := a.accesDonne(ctx, navigateur, id); err != nil {
		return accesJSON{}, err
	}
	if err := a.perimetreValide(ctx, navigateur, perimetre, navigation); err != nil {
		return accesJSON{}, err
	}
	_, err := a.b.pool.Exec(ctx, "UPDATE acces SET perimetre = $2, navigation_id = $3 WHERE id = $1", id, *perimetre, texteOuNul(navigation))
	if estDoublon(err) {
		return accesJSON{}, &erreurAPI{http.StatusConflict, "invalide", "Cet ami a déjà cet accès.", 0}
	}
	if err != nil {
		return accesJSON{}, err
	}
	return a.accesDonne(ctx, navigateur, id)
}

// retirerAcces : retrait de l'ami de toutes les navigations présentes et
// futures, effet immédiat (RG-PAR-06) ; son contact reste dans la liste,
// sans invitation active (RG-CTC-04, D-186).
func (a *app) retirerAcces(ctx context.Context, navigateur, id string) error {
	ac, err := a.accesDonne(ctx, navigateur, id)
	if err != nil {
		return err
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "DELETE FROM acces WHERE navigateur_id = $1 AND ami_id = $2", navigateur, ac.Ami.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE contacts SET invite = false, version = version + 1, modification = nextval('modifications'),
		modifie_le = now() WHERE navigateur_id = $1 AND utilisateur_id = $2 AND invite`, navigateur, ac.Ami.ID); err != nil {
		return err
	}
	// Accès retirés exprès : pas redonnés par une invitation que l'ami fait
	// accepter ensuite au navigateur (RG-PAR-14, D-207).
	if _, err := tx.Exec(ctx, "UPDATE contacts SET acces_retire = true WHERE navigateur_id = $1 AND utilisateur_id = $2",
		navigateur, ac.Ami.ID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// suitLeNavigateur : vrai si l'ami a un accès de périmètre navigateur
// donné par navigateur (RG-PAR-02) : il voit alors ses fiches de bateau
// (RG-PAR-08).
func (a *app) suitLeNavigateur(ctx context.Context, ami, navigateur string) bool {
	var ok bool
	_ = a.b.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM acces WHERE ami_id = $1 AND navigateur_id = $2
		AND perimetre = 'navigateur')`, ami, navigateur).Scan(&ok)
	return ok
}

// ------------------------------------------------------------------ routes de l'API

func (a *app) routesContacts(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/contacts", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var depuis int64
		if d := r.URL.Query().Get("depuis"); d != "" {
			var err error
			if depuis, err = strconv.ParseInt(d, 10, 64); err != nil || depuis < 0 {
				return errInvalide("Curseur « depuis » invalide.")
			}
		}
		l, sup, curseur, err := a.contacts(r.Context(), s.utilisateur, depuis)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, map[string]any{"contacts": l, "supprimes": sup, "curseur": strconv.FormatInt(curseur, 10)})
		return nil
	}))
	mux.HandleFunc("POST "+v+"/contacts", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		k, cree, err := a.creerContact(r.Context(), r, s.utilisateur, c)
		if err != nil {
			return err
		}
		statut := http.StatusCreated
		if !cree {
			statut = http.StatusOK
		}
		ecrireJSON(w, statut, k)
		return nil
	}))
	mux.HandleFunc("PATCH "+v+"/contacts/{contactId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		k, err := a.modifierContact(r.Context(), r, s.utilisateur, r.PathValue("contactId"), c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, k)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/contacts/{contactId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.supprimerContact(r.Context(), s.utilisateur, r.PathValue("contactId")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))

	mux.HandleFunc("GET "+v+"/invitations", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		l, err := a.invitations(r.Context(), r, s.utilisateur, "")
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/invitations", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		i, err := a.nouvelleInvitation(r.Context(), r, s.utilisateur, c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusCreated, i)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/invitations/{invitationId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.annulerInvitation(r.Context(), s.utilisateur, r.PathValue("invitationId")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/contacts/{contactId}/renvoi-invitation", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		i, err := a.renvoyerInvitation(r.Context(), r, s.utilisateur, r.PathValue("contactId"))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusCreated, i)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/invitations/acceptation", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c struct{ JetonInvitation string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		ac, err := a.accepterInvitation(r.Context(), s.utilisateur, c.JetonInvitation)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, ac)
		return nil
	}))

	mux.HandleFunc("GET "+v+"/acces", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		role := r.URL.Query().Get("role")
		if role != "" && role != "navigateur" && role != "ami" {
			return errInvalide("Rôle invalide : navigateur ou ami.")
		}
		l, err := a.listeAcces(r.Context(), s.utilisateur, role)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
	mux.HandleFunc("PATCH "+v+"/acces/{accesId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c struct {
			Perimetre    *string
			NavigationID *string
		}
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		ac, err := a.changerPerimetre(r.Context(), s.utilisateur, r.PathValue("accesId"), c.Perimetre, c.NavigationID)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, ac)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/acces/{accesId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.retirerAcces(r.Context(), s.utilisateur, r.PathValue("accesId")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
}

// smsInvitationWeb : invitation par téléphone faite sur l'Application web
// (TODO-4.64, RG-PAR-04, D-411) : pour un navigateur abonné, le serveur
// envoie le SMS d'invitation par Octopush, sans attendre (la page n'ouvre
// pas de SMS prérempli), selon l'interrupteur SMS de « Paramètres » ; sans
// abonnement, la ligne gardée dit qu'il n'est pas parti (RG-ECO-15). Rien
// pour les applications mobiles, qui l'envoient elles-mêmes. Rendue à part,
// pour partir après la validation de la transaction.
func (a *app) smsInvitationWeb(ctx context.Context, navigateur string, i invitationJSON) func() {
	if s := sessionDuContexte(ctx); s == nil || s.support != "web" || i.Telephone == nil {
		return nil
	}
	return func() {
		c := context.Background()
		if p, err := a.parametres(c, navigateur); err != nil || p.SmsActifs != nil && !*p.SmsActifs {
			return
		}
		p, err := a.profil(c, navigateur)
		if err != nil {
			log.Printf("invitation %s : SMS du serveur : %v", i.ID, err)
			return
		}
		nom, contact := "", ""
		if i.ContactID != nil {
			contact = *i.ContactID
			if k, err := a.contact(c, a.b.pool, navigateur, contact); err == nil {
				nom = k.Nom
			}
		}
		if err := a.mettreSmsEnFile(c, navigateur, nil, nil, "invitation", "invitation:"+i.ID, texteSmsInvitation(p.Langue, p.Nom, i.Lien),
			[]destinataireSms{{contact: contact, nom: nom, telephone: *i.Telephone}}); err != nil {
			log.Printf("invitation %s : SMS du serveur : %v", i.ID, err)
		}
	}
}

// texteSmsInvitation : texte du SMS d'invitation, comme celui du téléphone.
func texteSmsInvitation(l, nom, lien string) string {
	return enLangue(l, nom+" vous invite à suivre ses navigations sur NautiLink : ", nom+" invites you to follow their trips on NautiLink: ",
		nom+" le invita a seguir sus navegaciones en NautiLink: ", nom+" la invita a seguire le sue navigazioni su NautiLink: ",
		nom+" lädt Sie ein, Törns auf NautiLink zu folgen: ") + lien
}
