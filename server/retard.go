package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

// Alerte de retard des positions automatiques (RG-NOT-09, D-210, D-217,
// D-218, TODO-4.27) : pendant une navigation, le serveur attend chaque
// position à son échéance, l'heure de réception de la dernière position
// (au début, celle du début) plus la fréquence en vigueur ; 10 minutes
// après l'échéance sans position reçue (une position « GPS non disponible »
// ne compte pas), il envoie une seule alerte jusqu'à la position suivante :
// e-mail aux amis cochés « E-mail » (mêmes destinataires que l'e-mail SOS),
// copie au navigateur, et notification push non désactivable aux amis qui
// suivent la navigation. Elle remplace la notification « position en
// retard » de D-84. La fin et la clôture automatique l'arrêtent.

// margeRetard : délai après l'échéance (RG-NOT-09).
const margeRetard = 10 * time.Minute

// alertesDeRetard : tâche de chaque minute.
func (a *app) alertesDeRetard(ctx context.Context) error {
	t := a.maintenant()
	lignes, err := a.b.pool.Query(ctx, `SELECT n.id::text, d.derniere FROM navigations n
		CROSS JOIN LATERAL (SELECT coalesce(max(e.recu_le), n.creee_le) AS derniere FROM evenements e
			WHERE e.navigation_id = n.id AND e.latitude IS NOT NULL AND e.supprime_le IS NULL) d
		WHERE n.fin_enregistree IS NULL AND n.supprimee_le IS NULL AND n.cloture_automatique_le IS NULL
		AND d.derniere + make_interval(mins => n.frequence_minutes + $2) < $1
		AND (n.retard_push_le IS NULL OR n.retard_push_le < d.derniere)`, t, int(margeRetard/time.Minute))
	if err != nil {
		return err
	}
	type retard struct {
		id       string
		derniere time.Time
	}
	retards, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (retard, error) {
		var r retard
		err := l.Scan(&r.id, &r.derniere)
		return r, err
	})
	if err != nil {
		return err
	}
	for _, r := range retards {
		// Marquée d'abord : une seule alerte, même si un envoi échoue (les
		// e-mails sont relancés par leur file, RG-NOT-08).
		if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET retard_push_le = $2 WHERE id = $1", r.id, t); err != nil {
			return err
		}
		if err := a.alerteDeRetard(ctx, r.id, r.derniere); err != nil {
			log.Printf("navigation %s : alerte de retard : %v", r.id, err)
		}
	}
	return nil
}

// derniereConnue : dernière position connue d'une navigation, pour l'alerte.
type derniereConnue struct {
	lat, lon float64
	heure    time.Time
	choisie  bool // choisie sur la carte (RG-WEB-05, D-212)
}

// derniereDe : dernière position connue de la navigation ; nulle sans
// position.
func (a *app) derniereDe(ctx context.Context, navigation string) (*derniereConnue, error) {
	var p derniereConnue
	err := a.b.pool.QueryRow(ctx, `SELECT latitude, longitude, coalesce(heure_position, heure_acquisition), position_choisie FROM evenements
		WHERE navigation_id = $1 AND latitude IS NOT NULL AND longitude IS NOT NULL AND supprime_le IS NULL
		ORDER BY coalesce(heure_position, heure_acquisition) DESC LIMIT 1`, navigation).Scan(&p.lat, &p.lon, &p.heure, &p.choisie)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// alerteDeRetard : e-mails et notifications push d'une alerte.
func (a *app) alerteDeRetard(ctx context.Context, id string, derniere time.Time) error {
	n, err := a.navigation(ctx, a.b.pool, id)
	if err != nil {
		return err
	}
	a.noterActionServeur(ctx, n.navigateur, "Alerte de retard envoyée") // RG-ADM-12, D-222
	d := donneesSos{decalage: n.decalage, nomNavigation: n.nom}
	if err := a.b.pool.QueryRow(ctx, "SELECT nom, email, langue, coalesce(telephone, '') FROM utilisateurs WHERE id = $1", n.navigateur).
		Scan(&d.navigateur, &d.emailNav, &d.lng, &d.telNav); err != nil {
		return err
	}
	d.chef = chefDeBord(n, d.navigateur)
	d.lienPublic = a.lienPublicValable(n)
	if d.bateau, err = lireBateau(a.b.pool.QueryRow(ctx, "SELECT "+colonnesBateau+" FROM bateaux WHERE id = $1", n.bateau)); err != nil {
		return err
	}
	pos, err := a.derniereDe(ctx, id)
	if err != nil {
		return err
	}
	// Comme le SOS : à tous les amis, cochés « E-mail » ou non (D-301).
	dests, err := a.destinatairesSos(ctx, n.navigateur, &n.id, nil)
	if err != nil {
		return err
	}
	d.debut = &n.debut
	a.limiterDestinataires(ctx, n.navigateur, &dests) // RG-CPT-21
	for _, x := range dests {                         // langue du compte de l'ami, sinon celle du navigateur (D-227)
		sujet, m := mailRetard(d, n, derniere, pos, a.langueCompte(ctx, x, d.lng), a.cfg.AdressePublique)
		a.envoyerMessage(x, sujet, m)
	}
	if d.emailNav != "" {
		_, m := mailRetard(d, n, derniere, pos, d.lng, a.cfg.AdressePublique)
		m = avecListe(m, enLangue(d.lng, "Copie de l'alerte de retard, envoyée par e-mail à : ", "Copy of the overdue alert, sent by e-mail to: "), dests)
		a.envoyerMessage(d.emailNav, titreNavigation(d.lng, true, d.bateau.Nom, d.debut, d.decalage, "PAN PAN PAN"), m)
	}
	// Par SMS aussi, le téléphone ne l'envoyant jamais (RG-SMS-11, D-313).
	if err := a.smsRetard(ctx, n, d, derniere, pos); err != nil {
		log.Printf("navigation %s : SMS de retard : %v", n.id, err)
	}
	if a.push.actif() {
		h := heureEnvoyee(derniere, n.decalage, false)
		bateau, qui := d.bateau.Nom, d.navigateur
		a.notifier(n.navigateur, &n.id, "retard", func(l string) (string, string) {
			return enLangue(l, "Retard — ", "Overdue — ") + bateau,
				enLangue(l, "Aucune position de "+qui+" depuis "+h+".", "No position from "+qui+" since "+h+".")
		})
	}
	return nil
}

// texteRetard : sujet et texte brut de l'alerte de retard dans la langue
// du navigateur (mailRetard).
func texteRetard(d donneesSos, n navLigne, derniere time.Time, pos *derniereConnue, adresse string) (string, string) {
	sujet, m := mailRetard(d, n, derniere, pos, d.lng, adresse)
	return sujet, m.texte()
}

// mailRetard : e-mail de l'alerte de retard, au format adapté de l'e-mail
// SOS (RG-NOT-09, RG-NOT-10) dans la langue [l] : titre « PAN PAN PAN »,
// fond rouge ; en gras le texte du message puis la procédure (D-227) ;
// tableau du bateau avec personnes à bord, chef de bord, dernière position
// connue avec son heure et son lien Google Maps ; lien vers la page de la
// navigation.
func mailRetard(d donneesSos, n navLigne, derniere time.Time, pos *derniereConnue, l, adresse string) (string, messageNL) {
	b := d.bateau
	h := heureEnvoyee(derniere, d.decalage, true)
	gras := []string{enLangue(l, "ALERTE DE RETARD : aucune position de ", "OVERDUE ALERT: no position from ") + d.navigateur +
		enLangue(l, " reçue depuis ", " received since ") + h + enLangue(l, " (fréquence prévue : ", " (planned frequency: ") +
		libelleFrequenceLangue(l, n.frequence) + ")."}
	var p *positionMail
	if pos == nil {
		gras = append(gras, enLangue(l, "Aucune position connue.", "No known position."))
	} else {
		p = &positionMail{lat: pos.lat, lon: pos.lon, heure: pos.heure, choisie: pos.choisie}
	}
	gras = append(gras, procedureSos(l, d.navigateur, d.telNav))
	personnes := n.personnes
	m := messageNL{langue: l, rouge: true, gras: gras,
		champs:        champsBateau(l, b, &personnes, d.chef, p, enLangue(l, "Dernière position connue", "Last known position"), d.decalage),
		desabonnement: lienDesabonnement(adresse, l)}
	if adresse != "" {
		m.lien = d.lienDe(adresse, n.id)
	}
	debut := n.debut
	return titreNavigation(l, false, b.Nom, &debut, d.decalage, "PAN PAN PAN"), m
}

// libelleFrequenceLangue : fréquence en clair, en français (RG-NAV-05) ou
// en minutes en anglais.
func libelleFrequenceLangue(l string, minutes int) string {
	if l == "en" {
		return fmt.Sprintf("%d min", minutes)
	}
	return libelleFrequence(minutes)
}
