package main

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// File des e-mails à envoyer (RG-NOT-08, D-209, TODO-4.25) : tout e-mail du
// serveur passe par la table emails_a_envoyer, gardée par la base
// (redémarrage compris). Il est essayé aussitôt, puis, si le serveur d'envoi
// refuse ou ne répond pas, chaque minute pendant 24 heures après sa première
// remise, comme l'alerte SOS (RG-SOS-18). Un e-mail accepté est retiré de la
// file : jamais renvoyé. Un e-mail d'invitation accepté marque l'invitation
// partie (« Invitation envoyée » au lieu de « Invitation non envoyée »).
// Les e-mails SOS gardent leur propre relance (sos.go, RG-SOS-18).

// relanceEmails : durée des essais d'un e-mail (RG-NOT-08).
const relanceEmails = 24 * time.Hour

// essaiEnCours : un e-mail pris par un essai n'est repris par un autre
// qu'après ce délai (plus long qu'un envoi : 2 × delaiSMTP).
const essaiEnCours = 50 * time.Second

// mettreEnFile : inscrit l'e-mail dans la file puis l'essaie (sans faire
// attendre la réponse, sauf dans les essais). Sans base prête, envoi direct
// sans relance. copie : adresses en copie (Cc). desab : lien « Se
// désabonner » (en-tête List-Unsubscribe) ; non vide, l'e-mail ne part pas
// vers une adresse désabonnée ; vide pour les e-mails essentiels (RG-NOT-12).
func (a *app) mettreEnFile(dest string, copie []string, sujet, texte, html string, invitation *string, desab string) {
	if strings.TrimSpace(dest) == "" { // compte par défaut, sans adresse (RG-CPT-18)
		return
	}
	if desab != "" && a.desabonne(context.Background(), dest) {
		log.Printf("e-mail « %s » (@%s) non envoyé : adresse désabonnée", sujet, domaineEmail(dest))
		return
	}
	if a.b == nil || !a.b.prete() {
		a.essaiDirect(dest, copie, sujet, texte, html, desab)
		return
	}
	var id int64
	if err := a.b.pool.QueryRow(context.Background(), `INSERT INTO emails_a_envoyer (destinataire, sujet, texte, html, invitation_id, cree_le, copie, desabonnement)
		VALUES ($1, $2, $3, nullif($4, ''), $5, $6, $7, nullif($8, '')) RETURNING id`, dest, sujet, texte, html, invitation, a.maintenant(), append([]string{}, copie...), desab).Scan(&id); err != nil {
		log.Printf("e-mail « %s » (@%s) non mis en file : %v", sujet, domaineEmail(dest), err)
		a.essaiDirect(dest, copie, sujet, texte, html, desab)
		return
	}
	envoi := func() { a.essayerEmail(context.Background(), id) }
	if a.mailSynchrone {
		envoi()
	} else {
		go envoi()
	}
}

// essaiDirect : envoi sans file (base absente), inscrit dans les journaux.
func (a *app) essaiDirect(dest string, copie []string, sujet, texte, html, desab string) {
	envoi := func() { a.journaliserEnvoi(dest, sujet, a.envoyer(dest, copie, sujet, texte, html, desab)) }
	if a.mailSynchrone {
		envoi()
	} else {
		go envoi()
	}
}

// journaliserEnvoi : chaque envoi est inscrit dans les journaux techniques,
// réussi ou refusé avec la réponse du relais (TODO-4.22) ; seul le domaine
// du destinataire y figure.
func (a *app) journaliserEnvoi(dest, sujet string, err error) {
	if err != nil {
		log.Printf("e-mail « %s » (@%s) non envoyé : %v", sujet, domaineEmail(dest), err)
		return
	}
	log.Printf("e-mail « %s » (@%s) remis au relais", sujet, domaineEmail(dest))
}

// essayerEmail : un essai de l'e-mail « id » s'il est encore dans la file et
// qu'aucun autre essai n'est en cours.
func (a *app) essayerEmail(ctx context.Context, id int64) {
	t := a.maintenant()
	var dest, sujet, texte, html, desab string
	var copie []string
	var invitation *string
	err := a.b.pool.QueryRow(ctx, `UPDATE emails_a_envoyer SET essai_le = $2, essais = essais + 1
		WHERE id = $1 AND (essai_le IS NULL OR essai_le <= $3)
		RETURNING destinataire, sujet, texte, coalesce(html, ''), invitation_id::text, copie, coalesce(desabonnement, '')`, id, t, t.Add(-essaiEnCours)).Scan(&dest, &sujet, &texte, &html, &invitation, &copie, &desab)
	if err == pgx.ErrNoRows {
		return
	}
	if err != nil {
		log.Printf("e-mail %d : %v", id, err)
		return
	}
	errEnvoi := a.envoyer(dest, copie, sujet, texte, html, desab)
	a.journaliserEnvoi(dest, sujet, errEnvoi)
	if errEnvoi != nil {
		// Essai suivant à la minute qui suit (tâche relancerEmails).
		if _, err := a.b.pool.Exec(ctx, "UPDATE emails_a_envoyer SET erreur = $2, essai_le = $3 WHERE id = $1",
			id, errEnvoi.Error(), t.Add(-essaiEnCours)); err != nil {
			log.Printf("e-mail %d : %v", id, err)
		}
		return
	}
	if _, err := a.b.pool.Exec(ctx, "DELETE FROM emails_a_envoyer WHERE id = $1", id); err != nil {
		log.Printf("e-mail %d : %v", id, err)
	}
	if invitation != nil {
		if _, err := a.b.pool.Exec(ctx, `WITH i AS (UPDATE invitations SET email_parti_le = $2 WHERE id = $1 AND email_parti_le IS NULL RETURNING contact_id)
			UPDATE contacts SET modification = nextval('modifications') WHERE id IN (SELECT contact_id FROM i)`, *invitation, t); err != nil {
			log.Printf("invitation %s : %v", *invitation, err)
		}
	}
}

// relancerEmails : tâche de fond, chaque minute : nouvel essai des e-mails
// de la file remis depuis moins de 24 heures (les e-mails remis depuis moins
// d'une minute sont laissés au premier essai) ; au-delà, l'e-mail est
// abandonné et retiré de la file.
func (a *app) relancerEmails(ctx context.Context) error {
	t := a.maintenant()
	lignes, err := a.b.pool.Query(ctx, `DELETE FROM emails_a_envoyer WHERE cree_le <= $1 RETURNING sujet, destinataire`, t.Add(-relanceEmails))
	if err != nil {
		return err
	}
	abandons, err := pgx.CollectRows(lignes, pgx.RowToStructByPos[struct{ Sujet, Dest string }])
	if err != nil {
		return err
	}
	for _, x := range abandons {
		log.Printf("e-mail « %s » (@%s) abandonné après 24 heures d'essais", x.Sujet, domaineEmail(x.Dest))
	}
	lignes, err = a.b.pool.Query(ctx, `SELECT id FROM emails_a_envoyer WHERE cree_le <= $1 ORDER BY id`, t.Add(-time.Minute))
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(lignes, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		a.essayerEmail(ctx, id)
	}
	return nil
}
