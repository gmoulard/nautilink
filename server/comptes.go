package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Comptes et connexion (TODO-4.1) : RG-CPT-01, RG-CPT-02, RG-CPT-06,
// RG-CPT-07 à RG-CPT-11, RG-SMS-01, RG-PRM-03, RG-NOT-04.

// Avertissement bêta en vigueur (docs/textes/avertissement-beta.md, recopié
// sur le site de présentation). Le changer fait de nouveau accepter le texte
// à la connexion suivante (RG-CPT-07).
const (
	versionAvertissement = "2026-11-24"
	adresseAvertissement = "https://nautilink.org/index.html#avertissement" // section du site, page unique (D-192)
	// Validité du lien de vérification de l'adresse e-mail (RG-CPT-09) et
	// de celui du mot de passe oublié (RG-CPT-10).
	dureeLienVerification = 7 * 24 * time.Hour
	dureeLienMotDePasse   = time.Hour
)

var (
	errEmailDejaUtilise = &erreurAPI{http.StatusConflict, "email_deja_utilise",
		"Un compte existe déjà avec cette adresse e-mail.", 0}
	errIdentifiants = &erreurAPI{http.StatusUnauthorized, "non_authentifie",
		"E-mail, nom ou mot de passe incorrect.", 0}
	errAvertissement = &erreurAPI{http.StatusPreconditionRequired, "avertissement_a_accepter",
		"Lisez et acceptez l'avertissement bêta pour continuer.", 0}
	reTelephone = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)
)

func normaliserEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	adr, err := mail.ParseAddress(s)
	if err != nil || adr.Address != s || len(s) > 254 || strings.ContainsAny(s, " \r\n") {
		return "", errInvalide("Adresse e-mail invalide.")
	}
	return s, nil
}

// normaliserTelephone : numéro au format international E.164 (+33612345678),
// espaces, points et tirets retirés ; un numéro français 06… devient +336….
func normaliserTelephone(s string) (string, error) {
	s = strings.NewReplacer(" ", "", ".", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(s))
	if strings.HasPrefix(s, "00") {
		s = "+" + s[2:]
	} else if len(s) == 10 && strings.HasPrefix(s, "0") {
		s = "+33" + s[1:]
	}
	if !reTelephone.MatchString(s) {
		return "", errInvalide("Numéro de téléphone invalide : écrivez-le au format international, par exemple +33 6 12 34 56 78.")
	}
	return s, nil
}

// telephoneLisible : numéro E.164 français (+33 suivi de 9 chiffres) groupé
// « +33 6 10 99 23 56 » ; tout autre texte est rendu tel quel (D-309).
func telephoneLisible(s string) string {
	if len(s) != 12 || !strings.HasPrefix(s, "+33") || strings.Trim(s[1:], "0123456789") != "" {
		return s
	}
	return "+33 " + s[3:4] + " " + s[4:6] + " " + s[6:8] + " " + s[8:10] + " " + s[10:12]
}

func validerMotDePasse(mdp string) error {
	if len([]rune(mdp)) < 8 || len(mdp) > 256 {
		return errInvalide("Le mot de passe doit faire au moins 8 caractères.")
	}
	if motDePasseCourant(mdp) {
		return errInvalide("Ce mot de passe est trop courant : choisissez-en un autre.")
	}
	return nil
}

func validerNom(nom string) (string, error) {
	nom = strings.TrimSpace(nom)
	if nom == "" || len([]rune(nom)) > 100 || strings.ContainsAny(nom, "\r\n") {
		return "", errInvalide("Indiquez votre nom (100 caractères au plus).")
	}
	return nom, nil
}

// langueDe : langue demandée, sinon celle du navigateur Internet ou du
// téléphone (en-tête Accept-Language), sinon le français (RG-PRM-03, D-93).
func langueDe(demandee string, r *http.Request) string {
	if langueConnue(demandee) {
		return demandee
	}
	return langueNavigateur(r)
}

func estDoublon(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// creerCompte : compte par e-mail et mot de passe ; refusé sans acceptation
// de la version en vigueur de l'avertissement bêta (RG-CPT-06).
func (a *app) creerCompte(ctx context.Context, r *http.Request, email, mdp, nom, langue, avertissement string) (string, error) {
	if avertissement != versionAvertissement {
		return "", &erreurAPI{http.StatusUnprocessableEntity, "avertissement_a_accepter",
			"Lisez et acceptez l'avertissement bêta pour créer votre compte.", 0}
	}
	email, err := normaliserEmail(email)
	if err != nil {
		return "", err
	}
	if nom, err = validerNom(nom); err != nil {
		return "", err
	}
	if err := validerMotDePasse(mdp); err != nil {
		return "", err
	}
	ip := "ip:" + adresseClient(r)
	if attente := a.limInscription.bloque(ip); attente > 0 {
		return "", errTropDEssais(attente)
	}
	a.limInscription.noter(ip)
	var id string
	err = a.b.pool.QueryRow(ctx, `WITH u AS (INSERT INTO utilisateurs (email, mot_de_passe, nom, langue, avertissement_version, avertissement_accepte_le)
		VALUES ($1, $2, $3, $4, $5, now()) RETURNING id), p AS (`+parametresNouveauCompte+`)
		SELECT id FROM u`, email, hacherMotDePasse(mdp), nom, langueDe(langue, r), avertissement).Scan(&id)
	if estDoublon(err) {
		return "", errEmailDejaUtilise
	}
	if err != nil {
		return "", err
	}
	return id, a.envoyerVerification(ctx, r, id)
}

// envoyerVerification : e-mail portant le lien de vérification de l'adresse.
func (a *app) envoyerVerification(ctx context.Context, r *http.Request, utilisateur string) error {
	var email, nom, l string
	var verifie *time.Time
	if err := a.b.pool.QueryRow(ctx, "SELECT email, nom, email_verifie_le, langue FROM utilisateurs WHERE id = $1",
		utilisateur).Scan(&email, &nom, &verifie, &l); err != nil {
		return err
	}
	if verifie != nil {
		return nil
	}
	cle := "verif:" + utilisateur
	if attente := a.limEnvoi.bloque(cle); attente > 0 {
		return errTropDEssais(attente)
	}
	a.limEnvoi.noter(cle)
	jeton := nouveauJeton()
	if _, err := a.b.pool.Exec(ctx, `INSERT INTO jetons_email (jeton, utilisateur_id, objet, email, expire_le)
		VALUES ($1, $2, 'verification', $3, $4)`, empreinte(jeton), utilisateur, email, time.Now().Add(dureeLienVerification)); err != nil {
		return err
	}
	lien := a.adressePublique(r) + "/verification?jeton=" + jeton
	a.courrielEssentiel(email, l, titreMail(l, false, enLangue(l, "Confirmez votre adresse e-mail", "Confirm your e-mail address")),
		enLangue(l, "Bonjour "+nom+",\n\nPour confirmer l'adresse e-mail de votre compte NautiLink, ouvrez ce lien :\n\n"+lien+"\n\n"+
			"Ce lien est valable 7 jours. Si vous n'avez pas créé de compte NautiLink, ignorez cet e-mail.",
			"Hello "+nom+",\n\nTo confirm the e-mail address of your NautiLink account, open this link:\n\n"+lien+"\n\n"+
				"This link is valid for 7 days. If you did not create a NautiLink account, ignore this e-mail.", "Hola, "+nom+":\n\nPara confirmar la dirección de correo electrónico de su cuenta NautiLink, abra este enlace:\n\n"+lien+"\n\nEste enlace es válido durante 7 días. Si no ha creado una cuenta NautiLink, ignore este correo.", "Buongiorno "+nom+",\n\nper confermare l'indirizzo e-mail del suo account NautiLink, apra questo link:\n\n"+lien+"\n\nQuesto link è valido 7 giorni. Se non ha creato un account NautiLink, ignori questa e-mail.", "Hallo "+nom+",\n\num die E-Mail-Adresse Ihres NautiLink-Kontos zu bestätigen, öffnen Sie diesen Link:\n\n"+lien+"\n\nDieser Link ist 7 Tage gültig. Wenn Sie kein NautiLink-Konto erstellt haben, ignorieren Sie diese E-Mail."))
	return nil
}

// verifierEmail : consomme le jeton du lien et marque l'adresse vérifiée.
func (a *app) verifierEmail(ctx context.Context, jeton string) (string, error) {
	var id string
	err := a.b.pool.QueryRow(ctx, `WITH j AS (
			UPDATE jetons_email SET utilise_le = now()
			WHERE jeton = $1 AND objet = 'verification' AND utilise_le IS NULL AND expire_le > now()
			RETURNING utilisateur_id, email)
		UPDATE utilisateurs u SET email_verifie_le = coalesce(u.email_verifie_le, now()), par_defaut = false
		FROM j WHERE u.id = j.utilisateur_id AND u.email = j.email RETURNING u.id`, empreinte(jeton)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", &erreurAPI{http.StatusNotFound, "introuvable",
			"Ce lien n'est plus valable. Connectez-vous pour en recevoir un nouveau.", 0}
	}
	if err == nil {
		a.accepterInvitationsDeLAdresse(ctx, id)
	}
	return id, err
}

// cleNomSQL : nom d'un compte sans majuscules, sans accents et sans espaces
// en trop, pour la connexion par le nom (RG-CPT-16) ; appliquée en SQL au nom
// gardé comme au nom saisi, pour que les deux soient normalisés pareil.
const cleNomSQL = `translate(lower(regexp_replace(btrim(%s), '\s+', ' ', 'g')),
	'àáâãäåçèéêëìíîïñòóôõöøùúûüýÿ', 'aaaaaaceeeeiiiinoooooouuuuyy')`

// connexionEmail : vérifie l'identifiant (adresse e-mail, ou nom du compte
// quand il n'a pas de « @ », RG-CPT-16) et le mot de passe, avec la
// protection contre les essais répétés ; demande l'acceptation de
// l'avertissement s'il a changé depuis la dernière acceptation (RG-CPT-07).
// Plusieurs comptes portant le même nom : le mot de passe est essayé sur
// chacun, du plus ancien au plus récent, et le premier qui correspond s'ouvre.
func (a *app) connexionEmail(ctx context.Context, r *http.Request, email, mdp, avertissement string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	parNom := !strings.Contains(email, "@")
	if parNom {
		email = strings.Join(strings.Fields(email), " ")
	}
	cleEmail, cleIP := "email:"+email, "ip:"+adresseClient(r)
	if parNom {
		cleEmail = "nom:" + email
	}
	for _, l := range []struct {
		l *limiteur
		c string
	}{{a.limConnexionEmail, cleEmail}, {a.limConnexionIP, cleIP}} {
		if attente := l.l.bloque(l.c); attente > 0 {
			return "", errTropDEssais(attente)
		}
	}
	type candidat struct{ id, hache, version string }
	var candidats []candidat
	requete := "SELECT id, mot_de_passe, avertissement_version FROM utilisateurs WHERE email = $1"
	if parNom {
		requete = "SELECT id, mot_de_passe, avertissement_version FROM utilisateurs WHERE " +
			fmt.Sprintf(cleNomSQL, "nom") + " = " + fmt.Sprintf(cleNomSQL, "$1") + " ORDER BY cree_le, id LIMIT 5"
	}
	lignes, err := a.b.pool.Query(ctx, requete, email)
	if err != nil {
		return "", err
	}
	for lignes.Next() {
		var c candidat
		if err := lignes.Scan(&c.id, &c.hache, &c.version); err != nil {
			lignes.Close()
			return "", err
		}
		candidats = append(candidats, c)
	}
	if err := lignes.Err(); err != nil {
		return "", err
	}
	if len(candidats) == 0 {
		candidats = []candidat{{}} // même durée de réponse qu'un compte existant
	}
	for _, c := range candidats {
		if verifierMotDePasse(c.hache, mdp) {
			a.limConnexionEmail.oublier(cleEmail)
			return c.id, a.accepterAvertissementSiBesoin(ctx, c.id, c.version, avertissement)
		}
	}
	a.limConnexionEmail.noter(cleEmail)
	a.limConnexionIP.noter(cleIP)
	return "", errIdentifiants
}

func (a *app) accepterAvertissementSiBesoin(ctx context.Context, id, accepte, avertissement string) error {
	if accepte == versionAvertissement {
		return nil
	}
	if avertissement != versionAvertissement {
		return errAvertissement
	}
	_, err := a.b.pool.Exec(ctx, `UPDATE utilisateurs SET avertissement_version = $2, avertissement_accepte_le = now()
		WHERE id = $1`, id, versionAvertissement)
	return err
}

// connexionExterne : connexion par Google ou par Apple ; la première crée le
// compte, avec la même acceptation de l'avertissement. L'adresse d'un compte
// NautiLink existant y est rattachée si le fournisseur la garantit vérifiée,
// sinon refusée (RG-CPT-11).
// Chaque essai est écrit dans le journal du serveur (journalConnexionExterne).
func (a *app) connexionExterne(ctx context.Context, r *http.Request, fournisseur, jeton, avertissement, nom string) (string, error) {
	id, cause, err := a.connexionExterneSansJournal(ctx, r, fournisseur, jeton, avertissement, nom)
	journalConnexionExterne(r, fournisseur, jeton, avertissement, a.verificateurs[fournisseur], id, cause, err)
	return id, err
}

// journalConnexionExterne : une ligne par essai de connexion par Google ou
// par Apple (application mobile ou Web) : issue, compte, et ce que dit le
// jeton (lu sans vérification : émetteur, destinataire, sujet, adresse), pour
// comprendre un refus sans le téléphone de l'utilisateur.
func journalConnexionExterne(r *http.Request, fournisseur, jeton, avertissement string, v *verificateurIdentite, id string, cause, err error) {
	canal := "Web"
	if strings.Contains(r.URL.Path, "/v1/") {
		canal = "application mobile"
	}
	var c struct {
		Iss      string          `json:"iss"`
		Aud      json.RawMessage `json:"aud"`
		Azp      string          `json:"azp"`
		Sub      string          `json:"sub"`
		Email    string          `json:"email"`
		Verifie  any             `json:"email_verified"`
		Expire   int64           `json:"exp"`
		Delivree int64           `json:"iat"`
	}
	lu := "illisible"
	if p := strings.Split(jeton, "."); len(p) == 3 && decoderPartie(p[1], &c) == nil {
		lu = fmt.Sprintf("émetteur %s, destinataire %s, azp %s, sujet %s, adresse %s (vérifiée : %v), délivré %s, expire %s",
			c.Iss, c.Aud, c.Azp, c.Sub, c.Email, c.Verifie,
			time.Unix(c.Delivree, 0).UTC().Format(time.RFC3339), time.Unix(c.Expire, 0).UTC().Format(time.RFC3339))
	} else if jeton == "" {
		lu = "absent"
	}
	issue := "réussie, compte " + id
	switch {
	case errors.Is(err, errAvertissement):
		issue = "avertissement bêta à accepter (version reçue « " + avertissement + " »)"
	case err != nil:
		issue = "refusée : " + err.Error()
		if cause != nil {
			issue += " (" + cause.Error() + ")"
		}
	}
	clients := []string{}
	if v != nil {
		clients = v.clients
	}
	log.Printf("connexion %s depuis %s (IP %s, %s) : %s ; jeton : %s ; clients attendus %v",
		fournisseur, canal, adresseClient(r), r.UserAgent(), issue, lu, clients)
}

// connexionExterneSansJournal : connexion elle-même ; cause : raison
// détaillée d'un jeton refusé, pour le journal seulement.
func (a *app) connexionExterneSansJournal(ctx context.Context, r *http.Request, fournisseur, jeton, avertissement, nom string) (string, error, error) {
	id, err := a.connexionExterneVerifiee(ctx, r, fournisseur, jeton, avertissement, nom)
	var cause error
	var refus *jetonRefuse
	if errors.As(err, &refus) {
		cause, err = refus.cause, errNonAuthentifie()
	}
	return id, cause, err
}

// jetonRefuse : jeton d'identité refusé par le vérificateur, avec sa raison.
type jetonRefuse struct{ cause error }

func (e *jetonRefuse) Error() string { return "jeton d'identité refusé : " + e.cause.Error() }

func (a *app) connexionExterneVerifiee(ctx context.Context, r *http.Request, fournisseur, jeton, avertissement, nom string) (string, error) {
	v, ok := a.verificateurs[fournisseur]
	if !ok {
		return "", &erreurAPI{http.StatusNotImplemented, "fournisseur_indisponible",
			"La connexion par ce fournisseur n'est pas encore disponible.", 0}
	}
	idt, err := v.verifier(ctx, jeton)
	if err != nil {
		return "", &jetonRefuse{err}
	}
	var id, version string
	err = a.b.pool.QueryRow(ctx, `SELECT u.id, u.avertissement_version FROM identites_externes i
		JOIN utilisateurs u ON u.id = i.utilisateur_id WHERE i.fournisseur = $1 AND i.sujet = $2`,
		fournisseur, idt.Sujet).Scan(&id, &version)
	if err == nil {
		return id, a.accepterAvertissementSiBesoin(ctx, id, version, avertissement)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	email, err := normaliserEmail(idt.Email)
	if err != nil {
		return "", errInvalide("Le fournisseur n'a pas donné d'adresse e-mail.")
	}
	var parDefaut, confirme bool
	err = a.b.pool.QueryRow(ctx, "SELECT id, avertissement_version, par_defaut, email_verifie_le IS NOT NULL FROM utilisateurs WHERE email = $1",
		email).Scan(&id, &version, &parDefaut, &confirme)
	if err == nil {
		if parDefaut {
			return "", errEmailDejaUtilise
		}
		return id, a.rattacherIdentite(ctx, fournisseur, idt, id, version, avertissement, confirme)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if avertissement != versionAvertissement {
		return "", errAvertissement
	}
	if strings.TrimSpace(nom) == "" {
		nom = idt.Nom
	}
	if strings.TrimSpace(nom) == "" {
		nom = strings.SplitN(email, "@", 2)[0]
	}
	if nom, err = validerNom(nom); err != nil {
		return "", err
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var verifie *time.Time
	if idt.EmailVerifie {
		maint := time.Now()
		verifie = &maint
	}
	err = tx.QueryRow(ctx, `WITH u AS (INSERT INTO utilisateurs (email, email_verifie_le, nom, langue, avertissement_version, avertissement_accepte_le)
		VALUES ($1, $2, $3, $4, $5, now()) RETURNING id), p AS (`+parametresNouveauCompte+`)
		SELECT id FROM u`, email, verifie, nom, langueDe("", r), avertissement).Scan(&id)
	if estDoublon(err) {
		return "", errEmailDejaUtilise
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, "INSERT INTO identites_externes (fournisseur, sujet, utilisateur_id) VALUES ($1, $2, $3)",
		fournisseur, idt.Sujet, id); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	a.accepterInvitationsDeLAdresse(ctx, id)
	return id, nil
}

// rattacherIdentite : identité Google ou Apple rattachée au compte existant
// de même adresse, seulement si le fournisseur garantit l'adresse vérifiée
// (RG-CPT-11) ; l'adresse du compte est alors tenue pour confirmée. Adresse
// pas encore confirmée : mot de passe effacé et sessions fermées avant le
// rattachement (D-425).
func (a *app) rattacherIdentite(ctx context.Context, fournisseur string, idt identiteExterne, id, version, avertissement string, confirme bool) error {
	if !idt.EmailVerifie {
		return &erreurAPI{http.StatusConflict, "email_deja_utilise",
			"Un compte existe déjà avec cette adresse e-mail : connectez-vous avec votre adresse e-mail et votre mot de passe.", 0}
	}
	if err := a.accepterAvertissementSiBesoin(ctx, id, version, avertissement); err != nil {
		return err
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if !confirme {
		if _, err := tx.Exec(ctx, "UPDATE utilisateurs SET mot_de_passe = '' WHERE id = $1", id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE utilisateur_id = $1", id); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO identites_externes (fournisseur, sujet, utilisateur_id) VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, fournisseur, idt.Sujet, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE utilisateurs SET email_verifie_le = coalesce(email_verifie_le, now()) WHERE id = $1", id); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	a.accepterInvitationsDeLAdresse(ctx, id)
	return nil
}

// ------------------------------------------------------------------ profil

type pushJSON struct {
	Debut            bool `json:"debut"`
	Fin              bool `json:"fin"`
	Photo            bool `json:"photo"`
	PositionEnRetard bool `json:"positionEnRetard"`
	ToutVaBien       bool `json:"toutVaBien"` // « Tout va bien » d'une sortie de Fil de Route (RG-SOR-05)
}

type profilJSON struct {
	ID                           string    `json:"id"`
	Email                        string    `json:"email"`
	EmailVerifie                 bool      `json:"emailVerifie"`
	AvecMotDePasse               bool      `json:"avecMotDePasse"` // confirmation de « Supprimer mon compte » (RG-CPT-14)
	Nom                          string    `json:"nom"`
	Telephone                    *string   `json:"telephone"`
	RecevoirSms                  bool      `json:"recevoirSms"`
	Langue                       string    `json:"langue"`
	EmailsDebut                  bool      `json:"emailsDebut"`
	LienPublic                   bool      `json:"lienPublic"`            // RG-PAR-15 : lien public des nouvelles navigations
	ContribuerTrousReseau        bool      `json:"contribuerTrousReseau"` // RG-PRM-11 : positions comptées dans la carte des trous de réseau
	Push                         pushJSON  `json:"push"`
	AvertissementVersionAcceptee string    `json:"avertissementVersionAcceptee"`
	AvertissementAccepteLe       time.Time `json:"avertissementAccepteLe"`
	ParDefaut                    bool      `json:"parDefaut"`                // compte par défaut, sans mot de passe (RG-CPT-18)
	Libelle                      string    `json:"libelle,omitempty"`        // anonyme_<6 chiffres> (RG-CPT-19)
	EmailsRestants               *int      `json:"emailsRestants,omitempty"` // compte par défaut : e-mails encore permis aujourd'hui (RG-CPT-21)
	Desabonne                    bool      `json:"desabonne"`                // adresse désabonnée par le lien des e-mails (RG-NOT-12)
}

func (a *app) profil(ctx context.Context, id string) (profilJSON, error) {
	var p profilJSON
	var verifie *time.Time
	err := a.b.pool.QueryRow(ctx, `SELECT id, email, email_verifie_le, mot_de_passe <> '', nom, telephone, recevoir_sms, langue,
		emails_debut, push_debut, push_fin, push_photo, push_position_en_retard, push_tout_va_bien,
		avertissement_version, avertissement_accepte_le, lien_public, par_defaut, coalesce(libelle, ''), trous_reseau FROM utilisateurs WHERE id = $1`, id).Scan(
		&p.ID, &p.Email, &verifie, &p.AvecMotDePasse, &p.Nom, &p.Telephone, &p.RecevoirSms, &p.Langue, &p.EmailsDebut,
		&p.Push.Debut, &p.Push.Fin, &p.Push.Photo, &p.Push.PositionEnRetard, &p.Push.ToutVaBien,
		&p.AvertissementVersionAcceptee, &p.AvertissementAccepteLe, &p.LienPublic, &p.ParDefaut, &p.Libelle, &p.ContribuerTrousReseau)
	p.EmailVerifie = verifie != nil
	if err == nil && p.Email != "" {
		p.Desabonne = a.desabonne(ctx, p.Email)
	}
	if err == nil && p.ParDefaut {
		n := a.emailsRestants(ctx, id)
		p.EmailsRestants = &n
	}
	return p, err
}

// modifierProfil : seuls les champs présents changent (RG-COM-04). « Recevoir
// les SMS » passe à vrai quand un numéro est renseigné pour la première fois
// (RG-SMS-01). Les désinscriptions valent pour tous les navigateurs suivis
// (RG-NOT-04) ; le SOS n'est pas désactivable (RG-NOT-02, RG-IOS-06).
func (a *app) modifierProfil(ctx context.Context, id string, c champs) (profilJSON, error) {
	p, err := a.profil(ctx, id)
	if err != nil {
		return p, err
	}
	if c.a("nom") {
		if err := c.lire("nom", &p.Nom); err != nil {
			return p, err
		}
		if p.Nom, err = validerNom(p.Nom); err != nil {
			return p, err
		}
	}
	if c.a("telephone") {
		var t *string
		if err := c.lire("telephone", &t); err != nil {
			return p, err
		}
		if t != nil && strings.TrimSpace(*t) == "" {
			t = nil
		}
		if t != nil {
			n, err := normaliserTelephone(*t)
			if err != nil {
				return p, err
			}
			if p.Telephone == nil && !c.a("recevoirSms") {
				p.RecevoirSms = true
			}
			t = &n
		}
		p.Telephone = t
	}
	if c.a("recevoirSms") {
		if err := c.lire("recevoirSms", &p.RecevoirSms); err != nil {
			return p, err
		}
	}
	if c.a("langue") {
		if err := c.lire("langue", &p.Langue); err != nil || !langueConnue(p.Langue) {
			return p, errInvalide("Langue invalide : fr, en, es, it ou de.")
		}
	}
	if c.a("emailsDebut") {
		if err := c.lire("emailsDebut", &p.EmailsDebut); err != nil {
			return p, err
		}
	}
	if c.a("lienPublic") {
		if err := c.lire("lienPublic", &p.LienPublic); err != nil {
			return p, err
		}
	}
	if c.a("contribuerTrousReseau") {
		if err := c.lire("contribuerTrousReseau", &p.ContribuerTrousReseau); err != nil {
			return p, err
		}
	}
	if c.a("push") {
		var push champs
		if err := c.lire("push", &push); err != nil {
			return p, err
		}
		for nom, v := range map[string]*bool{"debut": &p.Push.Debut, "fin": &p.Push.Fin,
			"photo": &p.Push.Photo, "positionEnRetard": &p.Push.PositionEnRetard, "toutVaBien": &p.Push.ToutVaBien} {
			if push.a(nom) {
				if err := push.lire(nom, v); err != nil {
					return p, err
				}
			}
		}
	}
	_, err = a.b.pool.Exec(ctx, `UPDATE utilisateurs SET nom = $2, telephone = $3, recevoir_sms = $4, langue = $5,
		emails_debut = $6, push_debut = $7, push_fin = $8, push_photo = $9, push_position_en_retard = $10,
		lien_public = $11, push_tout_va_bien = $12, trous_reseau = $13
		WHERE id = $1`, id, p.Nom, p.Telephone, p.RecevoirSms, p.Langue, p.EmailsDebut,
		p.Push.Debut, p.Push.Fin, p.Push.Photo, p.Push.PositionEnRetard, p.LienPublic, p.Push.ToutVaBien, p.ContribuerTrousReseau)
	return p, err
}

// ------------------------------------------------------------------ routes de l'API

func (a *app) routesComptes(mux *http.ServeMux, v string) {
	a.routesMotDePasse(mux, v)
	a.routesSuppressionCompte(mux, v)

	mux.HandleFunc("GET "+v+"/avertissement", a.api(false, func(w http.ResponseWriter, r *http.Request, _ *session) error {
		ecrireJSON(w, http.StatusOK, map[string]string{"version": versionAvertissement, "adresseTexte": adresseAvertissement})
		return nil
	}))

	mux.HandleFunc("POST "+v+"/comptes", a.api(false, func(w http.ResponseWriter, r *http.Request, _ *session) error {
		var c struct{ Email, MotDePasse, Nom, Langue, AvertissementVersion string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		id, err := a.creerCompte(r.Context(), r, c.Email, c.MotDePasse, c.Nom, c.Langue, c.AvertissementVersion)
		if err != nil {
			return err
		}
		acces, renouv, err := a.ouvrirSession(r.Context(), id, "mobile", true)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusCreated, nouvelleSessionJSON(acces, renouv))
		return nil
	}))

	mux.HandleFunc("POST "+v+"/sessions", a.api(false, func(w http.ResponseWriter, r *http.Request, _ *session) error {
		var c struct{ Email, MotDePasse, Fournisseur, JetonIdentite, AvertissementVersion, Nom string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		var id string
		var err error
		if c.Fournisseur != "" {
			id, err = a.connexionExterne(r.Context(), r, c.Fournisseur, c.JetonIdentite, c.AvertissementVersion, c.Nom)
		} else {
			id, err = a.connexionEmail(r.Context(), r, c.Email, c.MotDePasse, c.AvertissementVersion)
		}
		if err != nil {
			return err
		}
		acces, renouv, err := a.ouvrirSession(r.Context(), id, "mobile", true)
		if err != nil {
			return err
		}
		// Adresse du compte ouvert : le téléphone y reconnaît un changement de
		// compte même après une connexion par le nom (RG-CPT-13, RG-CPT-16).
		var email string
		if err := a.b.pool.QueryRow(r.Context(), "SELECT email FROM utilisateurs WHERE id = $1", id).Scan(&email); err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, struct {
			sessionJSON
			Email string `json:"email"`
		}{nouvelleSessionJSON(acces, renouv), email})
		return nil
	}))

	// Échec de la connexion par Google ou par Apple sur le téléphone, avant
	// tout appel à POST /v1/sessions (abandon, configuration refusée par
	// Google) : le téléphone en envoie la raison, écrite dans le journal du
	// serveur (RG-CPT-27). Sans compte ; 30 par heure et par adresse IP.
	mux.HandleFunc("POST "+v+"/sessions/echecs-fournisseur", a.api(false, func(w http.ResponseWriter, r *http.Request, _ *session) error {
		ip := adresseClient(r)
		if attente := a.limEchecs.bloque(ip); attente > 0 {
			return errTropDEssais(attente)
		}
		a.limEchecs.noter(ip)
		var c struct{ Fournisseur, Code, Description, Version, Plateforme string }
		if err := lireJSONTaille(r, &c, 8<<10); err != nil {
			return err
		}
		court := func(t string) string {
			t = strings.Map(func(r rune) rune {
				if r < ' ' {
					return ' '
				}
				return r
			}, t)
			if len([]rune(t)) > 300 {
				t = string([]rune(t)[:300]) + "…"
			}
			return t
		}
		log.Printf("connexion %s sur le téléphone (IP %s, %s, application %s) : échec avant le serveur : code %q, %q",
			court(c.Fournisseur), ip, court(c.Plateforme), court(c.Version), court(c.Code), court(c.Description))
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))

	mux.HandleFunc("POST "+v+"/sessions/renouvellement", a.api(false, func(w http.ResponseWriter, r *http.Request, _ *session) error {
		var c struct{ JetonRenouvellement string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		acces, renouv := nouveauJeton(), nouveauJeton()
		var derniere time.Time
		var appareil *string
		var id string
		var parDefaut bool
		err := a.b.pool.QueryRow(r.Context(), `SELECT s.id, s.derniere_utilisation, s.appareil_id, u.par_defaut FROM sessions s
			JOIN utilisateurs u ON u.id = s.utilisateur_id
			WHERE s.jeton_renouvellement = $1`, empreinte(c.JetonRenouvellement)).Scan(&id, &derniere, &appareil, &parDefaut)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNonAuthentifie()
		}
		if err != nil {
			return err
		}
		if !parDefaut && time.Since(derniere) > dureeSansUsage && !(appareil != nil && a.navigationEnCoursSurAppareil(r.Context(), *appareil)) {
			_, _ = a.b.pool.Exec(r.Context(), "DELETE FROM sessions WHERE id = $1", id)
			return errNonAuthentifie()
		}
		if _, err := a.b.pool.Exec(r.Context(), `UPDATE sessions SET jeton_acces = $2, jeton_renouvellement = $3,
			derniere_utilisation = now() WHERE id = $1`, id, empreinte(acces), empreinte(renouv)); err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, nouvelleSessionJSON(acces, renouv))
		return nil
	}))

	mux.HandleFunc("DELETE "+v+"/sessions/courante", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		// La file d'attente du téléphone n'est pas touchée (RG-CPT-08).
		if err := a.quitterTelephone(r.Context(), s.id, s.utilisateur); err != nil {
			return err
		}
		if _, err := a.b.pool.Exec(r.Context(), "DELETE FROM sessions WHERE id = $1", s.id); err != nil {
			return err
		}
		if s.parCookie {
			a.effacerCookie(w)
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))

	mux.HandleFunc("GET "+v+"/compte", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		p, err := a.profil(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, p)
		return nil
	}))

	mux.HandleFunc("PATCH "+v+"/compte", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		p, err := a.modifierProfil(r.Context(), s.utilisateur, c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, p)
		return nil
	}))

	mux.HandleFunc("POST "+v+"/compte/avertissement", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c struct{ Version string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		if c.Version != versionAvertissement {
			return &erreurAPI{http.StatusConflict, "avertissement_a_accepter",
				"Cette version de l'avertissement n'est plus en vigueur.", 0}
		}
		if err := a.accepterAvertissementSiBesoin(r.Context(), s.utilisateur, "", c.Version); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))

	mux.HandleFunc("POST "+v+"/compte/verification", a.api(false, func(w http.ResponseWriter, r *http.Request, _ *session) error {
		var c struct{ Jeton string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		if _, err := a.verifierEmail(r.Context(), c.Jeton); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))

	mux.HandleFunc("POST "+v+"/compte/verification/envoi", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.envoyerVerification(r.Context(), r, s.utilisateur); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
}
