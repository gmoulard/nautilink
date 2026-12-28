package main

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"crypto/rand"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Compte par défaut, sans e-mail ni mot de passe (RG-CPT-18 à RG-CPT-25,
// D-265, D-266). En base : adresse vide (''), par_defaut vrai jusqu'à ce que
// l'adresse ajoutée par « Protéger mon compte » soit confirmée ou garantie
// par Google ou Apple.

const (
	maxCreationsParDefautParIP = 5  // RG-CPT-18 : par adresse IP et par jour
	maxAmisParDefaut           = 2  // RG-CPT-21
	maxEmailsParDefautParJour  = 20 // RG-CPT-21 : jour civil, heure de Paris
	maxSosParDefautParJour     = 5  // RG-CPT-21 : alertes SOS envoyées par e-mail
	maxEmailsParJour           = 50 // RG-PAR-16, D-434 : tout autre compte
	maxInvitationsParJour      = 10 // RG-PAR-16, D-434 : invitations par e-mail, renvois compris
	nomBateauParDefaut         = "Mon bateau"
	signatureSansNom           = "Un utilisateur de NautiLink" // RG-CPT-20, D-266
	purgeCompteVide            = 30 * 24 * time.Hour           // RG-CPT-25
	purgeCompteParDefaut       = 365 * 24 * time.Hour
)

var (
	errNomRequis = &erreurAPI{http.StatusUnprocessableEntity, "nom_requis",
		"Indiquez votre nom : vos amis le verront dans les messages.", 0}
	errCreationsParDefaut = &erreurAPI{http.StatusTooManyRequests, "trop_de_comptes",
		"Trop de comptes créés depuis ce réseau aujourd'hui : connectez-vous ou créez un compte avec un mot de passe.", 0}
	errAbonnementParDefaut = &erreurAPI{http.StatusForbidden, "compte_a_proteger",
		"Protégez d'abord votre compte (mot de passe, Google ou Apple) : l'abonnement ne doit pas être perdu avec le téléphone.", 0}
)

func errLimiteParDefaut(msg string) error {
	return &erreurAPI{http.StatusForbidden, "limite_compte_par_defaut",
		msg + " Protégez votre compte (« Protéger mon compte ») pour lever cette limite.", 0}
}

// etatParDefaut : vrai pour un compte par défaut, avec son nom (vide tant
// qu'il n'est pas saisi).
func (a *app) etatParDefaut(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, utilisateur string) (parDefaut bool, nom string, err error) {
	err = q.QueryRow(ctx, "SELECT par_defaut, nom FROM utilisateurs WHERE id = $1", utilisateur).Scan(&parDefaut, &nom)
	return
}

// peutEnvoyerAuxAmis : démarrage d'une navigation et invitation (RG-CPT-09,
// RG-CPT-20, RG-CPT-21) : adresse confirmée, ou compte par défaut qui a un
// nom. Au démarrage (demarrage vrai), un compte par défaut sans ami n'a pas
// besoin de nom : personne n'est prévenu (D-397). refus : erreur rendue à un
// compte ordinaire non confirmé.
func (a *app) peutEnvoyerAuxAmis(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, utilisateur string, demarrage bool, refus error) error {
	var confirmee, parDefaut bool
	var nom string
	var amis int
	if err := q.QueryRow(ctx, `SELECT email_verifie_le IS NOT NULL, par_defaut, nom,
		(SELECT count(*) FROM contacts WHERE navigateur_id = $1 AND supprime_le IS NULL)
		FROM utilisateurs WHERE id = $1`,
		utilisateur).Scan(&confirmee, &parDefaut, &nom, &amis); err != nil {
		return err
	}
	switch {
	case parDefaut && strings.TrimSpace(nom) == "" && (!demarrage || amis > 0):
		return errNomRequis
	case parDefaut, confirmee:
		return nil
	}
	return refus
}

// nouveauLibelle : anonyme_<6 chiffres> (RG-CPT-19).
func nouveauLibelle() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	return fmt.Sprintf("anonyme_%06d", n.Int64())
}

// creerCompteParDefaut : compte sans e-mail ni mot de passe, avec ses
// paramètres et le bateau « Mon bateau » (RG-CPT-18, RG-CPT-20). bateauID,
// tiré par le téléphone au premier lancement sans Internet, devient
// l'identifiant de ce bateau ; déjà pris ou invalide : identifiant du
// serveur (D-267).
func (a *app) creerCompteParDefaut(ctx context.Context, r *http.Request, langue, avertissement, bateauID string) (id, libelle string, err error) {
	if avertissement != versionAvertissement {
		return "", "", &erreurAPI{http.StatusUnprocessableEntity, "avertissement_a_accepter",
			"Lisez et acceptez l'avertissement bêta pour continuer.", 0}
	}
	ip := "ip:" + adresseClient(r)
	if a.limParDefaut.bloque(ip) > 0 {
		return "", "", errCreationsParDefaut
	}
	for essai := 0; essai < 10; essai++ {
		libelle = nouveauLibelle()
		tx, err := a.b.pool.Begin(ctx)
		if err != nil {
			return "", "", err
		}
		err = tx.QueryRow(ctx, `WITH u AS (INSERT INTO utilisateurs (email, nom, par_defaut, libelle, langue, avertissement_version, avertissement_accepte_le)
			VALUES ('', '', true, $1, $2, $3, now()) RETURNING id), p AS (`+parametresNouveauCompte+`)
			SELECT id FROM u`, libelle, langueDe(langue, r), avertissement).Scan(&id)
		if estDoublon(err) {
			tx.Rollback(ctx)
			continue
		}
		if err == nil {
			var t pgconn.CommandTag
			if estUUID(bateauID) {
				t, err = tx.Exec(ctx, "INSERT INTO bateaux (id, proprietaire_id, nom, type) VALUES ($3, $1, $2, 'voilier') ON CONFLICT (id) DO NOTHING",
					id, nomBateauParDefaut, bateauID)
			}
			if err == nil && t.RowsAffected() == 0 {
				_, err = tx.Exec(ctx, "INSERT INTO bateaux (proprietaire_id, nom, type) VALUES ($1, $2, 'voilier')", id, nomBateauParDefaut)
			}
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err != nil {
			tx.Rollback(ctx)
			return "", "", err
		}
		a.limParDefaut.noter(ip)
		return id, libelle, nil
	}
	return "", "", errors.New("libellé de compte par défaut introuvable")
}

// emailsRestants : e-mails qu'un compte par défaut peut encore faire
// envoyer aujourd'hui (RG-CPT-21), pour que l'application signale la limite.
func (a *app) emailsRestants(ctx context.Context, utilisateur string) int {
	var deja int
	_ = a.b.pool.QueryRow(ctx, `SELECT coalesce(sum(emails), 0) FROM envois_par_defaut
		WHERE utilisateur_id = $1 AND jour = (now() AT TIME ZONE 'Europe/Paris')::date`, utilisateur).Scan(&deja)
	return max(0, maxEmailsParDefautParJour-deja)
}

var errLimiteEnvoi = &erreurAPI{http.StatusTooManyRequests, "limite_envoi",
	"Limite d'envoi atteinte pour aujourd'hui. Réessayez demain.", 0}

// reserverEmails : nombre d'e-mails, parmi n, qu'un compte peut encore faire
// envoyer aujourd'hui : 20 pour un compte par défaut (RG-CPT-21), 50 pour un
// autre (RG-PAR-16, D-434). Les e-mails SOS n'y passent pas.
func (a *app) reserverEmails(ctx context.Context, utilisateur string, n int) int {
	if n <= 0 {
		return n
	}
	limite := maxEmailsParJour
	if a.estParDefaut(ctx, utilisateur) {
		limite = maxEmailsParDefautParJour
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return 0
	}
	defer tx.Rollback(ctx)
	const jour = "(now() AT TIME ZONE 'Europe/Paris')::date"
	var deja int
	if err := tx.QueryRow(ctx, `INSERT INTO envois_par_defaut (utilisateur_id, jour) VALUES ($1, `+jour+`)
		ON CONFLICT (utilisateur_id, jour) DO UPDATE SET emails = envois_par_defaut.emails RETURNING emails`, utilisateur).Scan(&deja); err != nil {
		return 0
	}
	permis := max(0, min(n, limite-deja))
	if _, err := tx.Exec(ctx, "UPDATE envois_par_defaut SET emails = emails + $2 WHERE utilisateur_id = $1 AND jour = "+jour,
		utilisateur, permis); err != nil || tx.Commit(ctx) != nil {
		return 0
	}
	return permis
}

// reserverInvitation : vrai si le compte peut encore envoyer une invitation
// par e-mail aujourd'hui, renvois compris (RG-PAR-16, D-434).
func (a *app) reserverInvitation(ctx context.Context, utilisateur string) bool {
	var n int
	if err := a.b.pool.QueryRow(ctx, `INSERT INTO envois_par_defaut (utilisateur_id, jour, invitations)
		VALUES ($1, (now() AT TIME ZONE 'Europe/Paris')::date, 1)
		ON CONFLICT (utilisateur_id, jour) DO UPDATE SET invitations = envois_par_defaut.invitations + 1
		WHERE envois_par_defaut.invitations < $2 RETURNING invitations`, utilisateur, maxInvitationsParJour).Scan(&n); err != nil {
		return false
	}
	return true
}

func (a *app) estParDefaut(ctx context.Context, utilisateur string) bool {
	var p bool
	_ = a.b.pool.QueryRow(ctx, "SELECT par_defaut FROM utilisateurs WHERE id = $1", utilisateur).Scan(&p)
	return p
}

// limiterDestinataires : garde les premiers destinataires permis.
func (a *app) limiterDestinataires(ctx context.Context, utilisateur string, dests ...*[]string) {
	total := 0
	for _, d := range dests {
		total += len(*d)
	}
	permis := a.reserverEmails(ctx, utilisateur, total)
	for _, d := range dests {
		if permis >= len(*d) {
			permis -= len(*d)
			continue
		}
		*d = (*d)[:permis]
		permis = 0
	}
}

// sosEmailPermis : une alerte SOS d'un compte par défaut part par e-mail
// s'il en a envoyé moins de 5 aujourd'hui ; décidé une fois par alerte
// (relances et « Position du SOS » comprises) (RG-CPT-21).
func (a *app) sosEmailPermis(ctx context.Context, navigateur, alerte string) bool {
	var decision string
	if err := a.b.pool.QueryRow(ctx, "SELECT limite_par_defaut FROM alertes_sos WHERE id = $1", alerte).Scan(&decision); err != nil {
		return true
	}
	if decision != "" {
		return decision == "ok"
	}
	decision = "ok"
	if a.estParDefaut(ctx, navigateur) {
		var n int
		_ = a.b.pool.QueryRow(ctx, `INSERT INTO envois_par_defaut (utilisateur_id, jour, sos)
			VALUES ($1, (now() AT TIME ZONE 'Europe/Paris')::date, 1)
			ON CONFLICT (utilisateur_id, jour) DO UPDATE SET sos = envois_par_defaut.sos + 1 RETURNING sos`, navigateur).Scan(&n)
		if n > maxSosParDefautParJour {
			decision = "bloque"
		}
	}
	_, _ = a.b.pool.Exec(ctx, "UPDATE alertes_sos SET limite_par_defaut = $2 WHERE id = $1", alerte, decision)
	return decision == "ok"
}

// verifierLimiteAmis : un compte par défaut a au plus 2 amis (RG-CPT-21).
func (a *app) verifierLimiteAmis(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, navigateur string) error {
	var parDefaut bool
	var n int
	if err := q.QueryRow(ctx, `SELECT par_defaut, (SELECT count(*) FROM contacts WHERE navigateur_id = $1 AND supprime_le IS NULL)
		FROM utilisateurs WHERE id = $1`, navigateur).Scan(&parDefaut, &n); err != nil {
		return err
	}
	if parDefaut && n >= maxAmisParDefaut {
		return errLimiteParDefaut(fmt.Sprintf("Un compte sans mot de passe a au plus %d amis.", maxAmisParDefaut))
	}
	return nil
}

// ------------------------------------------------------------------ protéger le compte (RG-CPT-22)

var errAdresseDejaPrise = &erreurAPI{http.StatusConflict, "email_deja_utilise_lien_envoye",
	"Cette adresse a déjà un compte : un lien vient d'y être envoyé. Ouvrez-le pour choisir de fusionner vos comptes ou de garder l'ancien seul.", 0}

// protegerParEmail : ajoute e-mail et mot de passe au compte par défaut. Si
// l'adresse a déjà un compte, envoie à cette adresse le lien de fusion.
func (a *app) protegerParEmail(ctx context.Context, r *http.Request, utilisateur, email, mdp string) error {
	parDefaut, _, err := a.etatParDefaut(ctx, a.b.pool, utilisateur)
	if err != nil {
		return err
	}
	if !parDefaut {
		return errInvalide("Ce compte est déjà protégé.")
	}
	if email, err = normaliserEmail(email); err != nil {
		return err
	}
	if err := validerMotDePasse(mdp); err != nil {
		return err
	}
	var autre, l string
	err = a.b.pool.QueryRow(ctx, "SELECT id, langue FROM utilisateurs WHERE lower(email) = $1 AND email <> ''", email).Scan(&autre, &l)
	if err == nil {
		if autre == utilisateur {
			return a.envoyerVerification(ctx, r, utilisateur)
		}
		return a.envoyerLienFusion(ctx, r, utilisateur, autre, email, l)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = a.b.pool.Exec(ctx, "UPDATE utilisateurs SET email = $2, mot_de_passe = $3 WHERE id = $1 AND par_defaut",
		utilisateur, email, hacherMotDePasse(mdp))
	if estDoublon(err) {
		return errEmailDejaUtilise
	}
	if err != nil {
		return err
	}
	return a.envoyerVerification(ctx, r, utilisateur)
}

// protegerParFournisseur : identité Google ou Apple ajoutée au compte par
// défaut ; l'adresse garantie vérifiée lève les limites (RG-CPT-22).
func (a *app) protegerParFournisseur(ctx context.Context, r *http.Request, utilisateur, fournisseur, jeton string) error {
	v, ok := a.verificateurs[fournisseur]
	if !ok {
		return &erreurAPI{http.StatusNotImplemented, "fournisseur_indisponible",
			"La connexion par ce fournisseur n'est pas encore disponible.", 0}
	}
	idt, err := v.verifier(ctx, jeton)
	if err != nil {
		return errNonAuthentifie()
	}
	email, err := normaliserEmail(idt.Email)
	if err != nil {
		return errInvalide("Le fournisseur n'a pas donné d'adresse e-mail.")
	}
	var autre, l string
	err = a.b.pool.QueryRow(ctx, `SELECT u.id, u.langue FROM utilisateurs u WHERE (lower(u.email) = $1 AND u.email <> '')
		OR u.id = (SELECT utilisateur_id FROM identites_externes WHERE fournisseur = $2 AND sujet = $3)`,
		email, fournisseur, idt.Sujet).Scan(&autre, &l)
	if err == nil && autre != utilisateur {
		return a.envoyerLienFusion(ctx, r, utilisateur, autre, email, l)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO identites_externes (fournisseur, sujet, utilisateur_id) VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, fournisseur, idt.Sujet, utilisateur); err != nil {
		return err
	}
	if idt.EmailVerifie {
		_, err = tx.Exec(ctx, `UPDATE utilisateurs SET email = $2, email_verifie_le = now(), par_defaut = false,
			nom = CASE WHEN nom = '' THEN $3 ELSE nom END WHERE id = $1`, utilisateur, email, idt.Nom)
	} else {
		_, err = tx.Exec(ctx, "UPDATE utilisateurs SET email = $2 WHERE id = $1", utilisateur, email)
	}
	if estDoublon(err) {
		return errEmailDejaUtilise
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if !idt.EmailVerifie {
		return a.envoyerVerification(ctx, r, utilisateur)
	}
	a.accepterInvitationsDeLAdresse(ctx, utilisateur)
	return nil
}

// envoyerLienFusion : lien envoyé à l'adresse du compte existant ; il porte
// le compte par défaut à fusionner (RG-CPT-22).
func (a *app) envoyerLienFusion(ctx context.Context, r *http.Request, parDefaut, autre, email, l string) error {
	cle := "fusion:" + parDefaut
	if attente := a.limEnvoi.bloque(cle); attente > 0 {
		return errTropDEssais(attente)
	}
	a.limEnvoi.noter(cle)
	jeton := nouveauJeton()
	if _, err := a.b.pool.Exec(ctx, `INSERT INTO jetons_email (jeton, utilisateur_id, objet, email, expire_le)
		VALUES ($1, $2, 'fusion:'||$3, $4, $5)`, empreinte(jeton), autre, parDefaut, email, time.Now().Add(dureeLienVerification)); err != nil {
		return err
	}
	lien := a.adressePublique(r) + "/fusion?jeton=" + jeton
	a.courrielEssentiel(email, l, titreMail(l, false, enLangue(l, "Réunir vos comptes NautiLink", "Merge your NautiLink accounts")),
		enLangue(l, "Bonjour,\n\nUn téléphone ou un navigateur Internet veut protéger son compte NautiLink sans mot de passe avec cette adresse, qui a déjà un compte. "+
			"Ouvrez ce lien pour choisir de fusionner ce compte dans le vôtre, ou de garder votre compte seul :\n\n"+lien+"\n\n"+
			"Ce lien est valable 7 jours. Si vous n'êtes pas à l'origine de cette demande, ignorez cet e-mail.",
			"Hello,\n\nA phone or web browser wants to protect its NautiLink account without a password with this address, which already has an account. "+
				"Open this link to choose whether to merge that account into yours, or to keep your account alone:\n\n"+lien+"\n\n"+
				"This link is valid for 7 days. If you did not make this request, ignore this e-mail.", "Hola:\n\nUn teléfono o un navegador de Internet quiere proteger su cuenta NautiLink sin contraseña con esta dirección, que ya tiene una cuenta. Abra este enlace para elegir entre fusionar esa cuenta con la suya o mantener su cuenta sola:\n\n"+lien+"\n\nEste enlace es válido durante 7 días. Si usted no ha hecho esta solicitud, ignore este correo.", "Buongiorno,\n\nun telefono o un browser vuole proteggere il suo account NautiLink senza password con questo indirizzo, che ha già un account. Apra questo link per scegliere se unire quell'account al suo o mantenere il suo account da solo:\n\n"+lien+"\n\nQuesto link è valido 7 giorni. Se non ha fatto lei questa richiesta, ignori questa e-mail.", "Hallo,\n\nein Telefon oder Webbrowser möchte sein NautiLink-Konto ohne Passwort mit dieser Adresse schützen, zu der bereits ein Konto besteht. Öffnen Sie diesen Link, um zu wählen, ob Sie dieses Konto mit Ihrem zusammenführen oder Ihr Konto allein behalten:\n\n"+lien+"\n\nDieser Link ist 7 Tage gültig. Wenn Sie diese Anfrage nicht gestellt haben, ignorieren Sie diese E-Mail."))
	return errAdresseDejaPrise
}

// lienFusion : comptes désignés par un lien de fusion encore valable, sans
// le consommer.
func (a *app) lienFusion(ctx context.Context, jeton string) (autre, parDefaut string, err error) {
	var objet string
	err = a.b.pool.QueryRow(ctx, `SELECT utilisateur_id, objet FROM jetons_email WHERE jeton = $1 AND objet LIKE 'fusion:%'
		AND utilise_le IS NULL AND expire_le > now()`, empreinte(jeton)).Scan(&autre, &objet)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", &erreurAPI{http.StatusNotFound, "introuvable", "Ce lien n'est plus valable.", 0}
	}
	return autre, strings.TrimPrefix(objet, "fusion:"), err
}

// repriseFusion : ce que la fusion fait passer dans l'autre compte, montré
// sur la page « Réunir vos comptes » (D-426).
type repriseFusion struct{ Bateaux, Navigations, Amis int }

func (a *app) aReprendre(ctx context.Context, parDefaut string) (repriseFusion, error) {
	var r repriseFusion
	err := a.b.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM bateaux b WHERE b.proprietaire_id = $1 AND NOT (b.nom = '`+nomBateauParDefaut+`'
			AND NOT EXISTS (SELECT 1 FROM navigations n WHERE n.bateau_id = b.id)
			AND NOT EXISTS (SELECT 1 FROM alertes_sos s WHERE s.bateau_id = b.id))),
		(SELECT count(*) FROM navigations WHERE navigateur_id = $1),
		(SELECT count(*) FROM contacts WHERE navigateur_id = $1 AND supprime_le IS NULL)`, parDefaut).Scan(&r.Bateaux, &r.Navigations, &r.Amis)
	return r, err
}

// choisirFusion : « fusionner » ou « ancien » (garder l'ancien compte seul,
// le compte par défaut étant supprimé) (RG-CPT-22, RG-CPT-24). Le lien est
// consommé par une seule requête : deux envois simultanés n'en font qu'un.
func (a *app) choisirFusion(ctx context.Context, jeton, choix string) error {
	if choix != "fusionner" && choix != "ancien" {
		return errInvalide("Choix invalide : fusionner ou ancien.")
	}
	var autre, objet string
	err := a.b.pool.QueryRow(ctx, `UPDATE jetons_email SET utilise_le = now() WHERE jeton = $1 AND objet LIKE 'fusion:%'
		AND utilise_le IS NULL AND expire_le > now() RETURNING utilisateur_id, objet`, empreinte(jeton)).Scan(&autre, &objet)
	if errors.Is(err, pgx.ErrNoRows) {
		return &erreurAPI{http.StatusNotFound, "introuvable", "Ce lien n'est plus valable.", 0}
	}
	if err != nil {
		return err
	}
	parDefaut := strings.TrimPrefix(objet, "fusion:")
	if choix == "fusionner" {
		return a.fusionner(ctx, parDefaut, autre, true)
	}
	_, err = a.b.pool.Exec(ctx, "DELETE FROM utilisateurs WHERE id = $1 AND par_defaut", parDefaut)
	return err
}

// ------------------------------------------------------------------ fusion (RG-CPT-24)

// compteVide : sans ami ni navigation ; le bateau créé d'office ne compte
// pas (RG-CPT-23).
func (a *app) compteVide(ctx context.Context, utilisateur string) (bool, error) {
	var vide bool
	err := a.b.pool.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM contacts WHERE navigateur_id = $1 AND supprime_le IS NULL)
		AND NOT EXISTS (SELECT 1 FROM navigations WHERE navigateur_id = $1)`, utilisateur).Scan(&vide)
	return vide, err
}

// fusionner : tout le compte par défaut passe à l'autre compte, puis il est
// supprimé ; « Mon bateau » vide ne passe pas ; un ami présent dans les deux
// comptes (même e-mail ou même téléphone) garde la fiche de l'autre compte,
// complétée. Par le lien envoyé à l'adresse de l'autre compte (parLien), les
// accès donnés par le compte par défaut, ses invitations en attente et ses
// téléphones ne passent pas : ils sont supprimés (D-426).
func (a *app) fusionner(ctx context.Context, parDefaut, autre string, parLien bool) error {
	if parDefaut == autre {
		return nil
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var ok bool
	if err := tx.QueryRow(ctx, "SELECT par_defaut FROM utilisateurs WHERE id = $1 FOR UPDATE", parDefaut).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return errInvalide("Seul un compte sans mot de passe peut être fusionné.")
	}
	var etapes []string
	if parLien {
		etapes = append(etapes,
			`DELETE FROM navigations_rejointes WHERE appareil_id IN (SELECT id FROM appareils WHERE utilisateur_id = $1)
				AND navigation_id IN (SELECT id FROM navigations WHERE navigateur_id = $1)`,
			`DELETE FROM acces WHERE navigateur_id = $1`,
			`DELETE FROM invitations WHERE navigateur_id = $1 AND acceptee_le IS NULL`,
			`DELETE FROM appareils WHERE utilisateur_id = $1`)
	}
	etapes = append(etapes, []string{
		// Bateau « Mon bateau » sans navigation ni alerte : supprimé.
		`DELETE FROM bateaux b WHERE b.proprietaire_id = $1 AND b.nom = '` + nomBateauParDefaut + `'
			AND NOT EXISTS (SELECT 1 FROM navigations n WHERE n.bateau_id = b.id)
			AND NOT EXISTS (SELECT 1 FROM alertes_sos s WHERE s.bateau_id = b.id)`,
		`UPDATE bateaux SET proprietaire_id = $2 WHERE proprietaire_id = $1`,
		`UPDATE navigations SET navigateur_id = $2 WHERE navigateur_id = $1`,
		`UPDATE alertes_sos SET navigateur_id = $2 WHERE navigateur_id = $1`,
		// Amis en double : la fiche de l'autre compte, complétée.
		`UPDATE contacts k SET telephone = coalesce(k.telephone, d.telephone), email = coalesce(k.email, d.email)
			FROM contacts d WHERE k.navigateur_id = $2 AND d.navigateur_id = $1 AND k.supprime_le IS NULL AND d.supprime_le IS NULL
			AND ((k.email IS NOT NULL AND lower(k.email) = lower(d.email)) OR (k.telephone IS NOT NULL AND k.telephone = d.telephone))`,
		`DELETE FROM contacts d WHERE d.navigateur_id = $1 AND EXISTS (SELECT 1 FROM contacts k WHERE k.navigateur_id = $2
			AND k.supprime_le IS NULL AND ((k.email IS NOT NULL AND lower(k.email) = lower(d.email)) OR (k.telephone IS NOT NULL AND k.telephone = d.telephone)))`,
		`UPDATE contacts SET navigateur_id = $2 WHERE navigateur_id = $1`,
		`UPDATE contacts SET utilisateur_id = $2 WHERE utilisateur_id = $1`,
		`UPDATE invitations SET navigateur_id = $2 WHERE navigateur_id = $1`,
		`UPDATE invitations SET acceptee_par = $2 WHERE acceptee_par = $1`,
		`DELETE FROM acces a WHERE (a.navigateur_id = $1 OR a.ami_id = $1) AND EXISTS (SELECT 1 FROM acces b
			WHERE b.navigateur_id = CASE WHEN a.navigateur_id = $1 THEN $2 ELSE a.navigateur_id END
			AND b.ami_id = CASE WHEN a.ami_id = $1 THEN $2 ELSE a.ami_id END
			AND b.navigation_id IS NOT DISTINCT FROM a.navigation_id)`,
		`UPDATE acces SET navigateur_id = $2 WHERE navigateur_id = $1`,
		`UPDATE acces SET ami_id = $2 WHERE ami_id = $1`,
		`DELETE FROM acces WHERE navigateur_id = ami_id`,
		// Téléphone connu des deux comptes : une seule fiche, avec la
		// connexion la plus récente (RG-BAT-08).
		`UPDATE appareils k SET connecte_le = greatest(k.connecte_le, d.connecte_le), quitte = k.quitte AND d.quitte FROM appareils d
			WHERE k.utilisateur_id = $2 AND d.utilisateur_id = $1 AND k.id = d.id`,
		`DELETE FROM appareils d WHERE d.utilisateur_id = $1 AND EXISTS (SELECT 1 FROM appareils k
			WHERE k.utilisateur_id = $2 AND k.id = d.id)`,
		`UPDATE appareils SET utilisateur_id = $2 WHERE utilisateur_id = $1`,
		`UPDATE forum_sujets SET auteur_id = $2 WHERE auteur_id = $1`,
		`UPDATE forum_messages SET auteur_id = $2 WHERE auteur_id = $1`,
		`DELETE FROM forum_notes WHERE utilisateur_id = $1 AND EXISTS (SELECT 1 FROM forum_notes WHERE utilisateur_id = $2)`,
		`UPDATE forum_notes SET utilisateur_id = $2 WHERE utilisateur_id = $1`,
		`UPDATE sites_meteo_choix x SET utilisateur_id = $2 WHERE utilisateur_id = $1 AND NOT EXISTS (SELECT 1 FROM sites_meteo_choix y
			WHERE y.site_id = x.site_id AND y.utilisateur_id = $2)`,
		`UPDATE utilisateurs u SET nom = d.nom FROM utilisateurs d WHERE u.id = $2 AND d.id = $1 AND u.nom = ''`,
		`DELETE FROM utilisateurs WHERE id = $1`,
	}...)
	for _, e := range etapes {
		args := []any{parDefaut, autre}
		switch {
		case !strings.Contains(e, "$1"):
			args = nil
		case !strings.Contains(e, "$2"):
			args = args[:1]
		}
		if _, err := tx.Exec(ctx, e, args...); err != nil {
			return fmt.Errorf("fusion : %w", err)
		}
	}
	return tx.Commit(ctx)
}

// absorber : connexion à un autre compte sur un appareil qui porte un compte
// par défaut (RG-CPT-23) : vide, il est supprimé ; sinon selon le choix
// (« fusionner » ou « abandonner »). Le compte par défaut est désigné par
// son jeton d'accès, que seul l'appareil connaît.
// Avec garder (application mobile, D-289), le téléphone garde le compte par
// défaut de côté : vide ou choix « garder », il n'est pas supprimé.
func (a *app) absorber(ctx context.Context, utilisateur, jetonParDefaut, choix string, garder bool) (string, error) {
	var parDefaut string
	var estDefaut bool
	err := a.b.pool.QueryRow(ctx, `SELECT u.id, u.par_defaut FROM sessions s JOIN utilisateurs u ON u.id = s.utilisateur_id
		WHERE s.jeton_acces = $1`, empreinte(jetonParDefaut)).Scan(&parDefaut, &estDefaut)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (!estDefaut || parDefaut == utilisateur) {
		return "", errIntrouvable()
	}
	if err != nil {
		return "", err
	}
	vide, err := a.compteVide(ctx, parDefaut)
	if err != nil {
		return "", err
	}
	if garder && (vide || choix == "garder") {
		return "garde", nil
	}
	if vide || choix == "abandonner" {
		_, err = a.b.pool.Exec(ctx, "DELETE FROM utilisateurs WHERE id = $1 AND par_defaut", parDefaut)
		return "supprime", err
	}
	if choix != "fusionner" {
		return "", &erreurAPI{http.StatusConflict, "choix_requis",
			"Ce téléphone porte un compte sans mot de passe qui a des données : fusionnez-le ou abandonnez-le.", 0}
	}
	return "fusionne", a.fusionner(ctx, parDefaut, utilisateur, false)
}

// ------------------------------------------------------------------ purge (RG-CPT-25)

// purgerComptesParDefaut : tâche de fond ; avis push 30 puis 7 jours avant,
// aucun pour un compte vide (D-349). avis_purge : dernier avis envoyé, remis à
// zéro quand le compte n'est plus à moins de 30 jours de sa suppression
// (redevenu actif) : il est alors prévenu de nouveau avant d'être supprimé.
func (a *app) purgerComptesParDefaut(ctx context.Context) error {
	t := a.maintenant()
	activite := `coalesce((SELECT max(s.derniere_utilisation) FROM sessions s WHERE s.utilisateur_id = u.id), u.cree_le)`
	vide := `(NOT EXISTS (SELECT 1 FROM contacts c WHERE c.navigateur_id = u.id AND c.supprime_le IS NULL)
		AND NOT EXISTS (SELECT 1 FROM navigations n WHERE n.navigateur_id = u.id))`
	delai := `CASE WHEN ` + vide + ` THEN $2::interval ELSE $3::interval END`
	if _, err := a.b.pool.Exec(ctx, `DELETE FROM utilisateurs u WHERE u.par_defaut AND `+activite+` + `+delai+` < $1::timestamptz`,
		t, fmt.Sprintf("%d hours", int(purgeCompteVide.Hours())), fmt.Sprintf("%d hours", int(purgeCompteParDefaut.Hours()))); err != nil {
		return err
	}
	bientot := `(NOT ` + vide + ` AND ` + activite + ` + $2::interval < $1::timestamptz + make_interval(days => $3))`
	delaiNonVide := fmt.Sprintf("%d hours", int(purgeCompteParDefaut.Hours()))
	if _, err := a.b.pool.Exec(ctx, `UPDATE utilisateurs u SET avis_purge = 0 WHERE u.par_defaut AND u.avis_purge > 0 AND NOT `+bientot,
		t, delaiNonVide, 30); err != nil {
		return err
	}
	for _, avis := range []struct{ jours, niveau int }{{30, 1}, {7, 2}} {
		lignes, err := a.b.pool.Query(ctx, `SELECT u.id, u.langue FROM utilisateurs u WHERE u.par_defaut AND u.avis_purge < $4
			AND `+bientot, t, delaiNonVide, avis.jours, avis.niveau)
		if err != nil {
			return err
		}
		type cible struct{ id, l string }
		var cibles []cible
		for lignes.Next() {
			var c cible
			if err := lignes.Scan(&c.id, &c.l); err == nil {
				cibles = append(cibles, c)
			}
		}
		lignes.Close()
		for _, c := range cibles {
			_ = a.notifierUtilisateur(ctx, c.id, messagePush{Type: "compte", Titre: enLangue(c.l, "Compte NautiLink bientôt supprimé", "NautiLink account soon deleted"),
				Texte: enLangue(c.l, fmt.Sprintf("Sans activité, votre compte sans mot de passe sera supprimé dans %d jours. Ouvrez NautiLink ou protégez votre compte.", avis.jours),
					fmt.Sprintf("Without activity, your account without a password will be deleted in %d days. Open NautiLink or protect your account.", avis.jours), fmt.Sprintf("Sin actividad, su cuenta sin contraseña se eliminará dentro de %d días. Abra NautiLink o proteja su cuenta.", avis.jours), fmt.Sprintf("Senza attività, il suo account senza password sarà eliminato tra %d giorni. Apra NautiLink o protegga il suo account.", avis.jours), fmt.Sprintf("Ohne Aktivität wird Ihr Konto ohne Passwort in %d Tagen gelöscht. Öffnen Sie NautiLink oder schützen Sie Ihr Konto.", avis.jours))})
			_, _ = a.b.pool.Exec(ctx, "UPDATE utilisateurs SET avis_purge = $2 WHERE id = $1", c.id, avis.niveau)
		}
	}
	return nil
}

// ------------------------------------------------------------------ routes de l'API

type compteParDefautJSON struct {
	ParDefaut bool   `json:"parDefaut"`
	Libelle   string `json:"libelle,omitempty"`
	Vide      bool   `json:"vide"`
}

func (a *app) routesComptesParDefaut(mux *http.ServeMux, v string) {
	mux.HandleFunc("POST "+v+"/comptes/par-defaut", a.api(false, func(w http.ResponseWriter, r *http.Request, _ *session) error {
		var c struct{ Langue, AvertissementVersion, BateauID string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		id, libelle, err := a.creerCompteParDefaut(r.Context(), r, c.Langue, c.AvertissementVersion, c.BateauID)
		if err != nil {
			return err
		}
		acces, renouv, err := a.ouvrirSession(r.Context(), id, "mobile", true)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusCreated, struct {
			sessionJSON
			Libelle string `json:"libelle"`
		}{nouvelleSessionJSON(acces, renouv), libelle})
		return nil
	}))
	mux.HandleFunc("GET "+v+"/compte/par-defaut", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c compteParDefautJSON
		var libelle *string
		if err := a.b.pool.QueryRow(r.Context(), "SELECT par_defaut, libelle FROM utilisateurs WHERE id = $1", s.utilisateur).
			Scan(&c.ParDefaut, &libelle); err != nil {
			return err
		}
		if libelle != nil {
			c.Libelle = *libelle
		}
		var err error
		if c.Vide, err = a.compteVide(r.Context(), s.utilisateur); err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, c)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/compte/protection", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c struct{ Email, MotDePasse, Fournisseur, JetonIdentite string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		var err error
		if c.Fournisseur != "" {
			err = a.protegerParFournisseur(r.Context(), r, s.utilisateur, c.Fournisseur, c.JetonIdentite)
		} else {
			err = a.protegerParEmail(r.Context(), r, s.utilisateur, c.Email, c.MotDePasse)
		}
		if err != nil {
			return err
		}
		p, err := a.profil(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, p)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/compte/fusion", a.api(false, func(w http.ResponseWriter, r *http.Request, _ *session) error {
		var c struct{ Jeton, Choix string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		if err := a.choisirFusion(r.Context(), c.Jeton, c.Choix); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/compte/absorption", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c struct {
			JetonCompteParDefaut, Choix string
			Garder                      bool
		}
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		res, err := a.absorber(r.Context(), s.utilisateur, c.JetonCompteParDefaut, c.Choix, c.Garder)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, map[string]string{"resultat": res})
		return nil
	}))
}

// purgeHoraireComptesParDefaut : purge une fois par heure (minute 7).
func (a *app) purgeHoraireComptesParDefaut(ctx context.Context) error {
	if a.maintenant().Minute() != 7 {
		return nil
	}
	return a.purgerComptesParDefaut(ctx)
}
