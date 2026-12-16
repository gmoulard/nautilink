package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

// Alerte de retard des positions automatiques (RG-NOT-09, D-210, D-217,
// D-218, D-343) : pendant une navigation, sans position reçue depuis une
// heure (au début, depuis le début ; une position « GPS non disponible » ne
// compte pas), le serveur envoie une seule alerte jusqu'à la position
// suivante : e-mail à tous les amis, copie au navigateur, SMS du serveur et
// notification push non désactivable aux amis qui suivent la navigation.
// Quand une position est de nouveau reçue, ou que le navigateur termine la
// navigation, les mêmes personnes sont prévenues par les mêmes moyens que
// l'alerte est levée. La fin et la clôture automatique arrêtent l'alerte.

// delaiRetard : durée sans position reçue avant l'alerte (RG-NOT-09).
const delaiRetard = time.Hour

// retard : alerte à envoyer ou à lever ; derniere : réception de la
// dernière position (au début, du début).
type retard struct {
	id       string
	derniere time.Time
	finie    bool
}

// alertesDeRetard : tâche de chaque minute : alertes levées, puis nouvelles
// alertes.
func (a *app) alertesDeRetard(ctx context.Context) error {
	if err := a.leverLesRetards(ctx); err != nil {
		return err
	}
	t := a.maintenant()
	lignes, err := a.b.pool.Query(ctx, `SELECT n.id::text, d.derniere FROM navigations n
		CROSS JOIN LATERAL (SELECT coalesce(max(e.recu_le), n.creee_le) AS derniere FROM evenements e
			WHERE e.navigation_id = n.id AND e.latitude IS NOT NULL AND e.supprime_le IS NULL) d
		WHERE n.fin_enregistree IS NULL AND n.supprimee_le IS NULL AND n.cloture_automatique_le IS NULL
		AND d.derniere + make_interval(secs => $2) < $1
		AND (n.retard_push_le IS NULL OR n.retard_push_le < d.derniere)`, t, delaiRetard.Seconds())
	if err != nil {
		return err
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

// leverLesRetards : alertes envoyées puis suivies d'une position reçue ou de
// la fin de la navigation par le navigateur : message de fin d'alerte, une
// seule fois.
func (a *app) leverLesRetards(ctx context.Context) error {
	lignes, err := a.b.pool.Query(ctx, `SELECT n.id::text, n.retard_push_le, n.fin_enregistree IS NOT NULL FROM navigations n
		WHERE n.retard_push_le IS NOT NULL AND (n.retard_leve_le IS NULL OR n.retard_leve_le < n.retard_push_le)
		AND n.supprimee_le IS NULL AND n.cloture_automatique_le IS NULL
		AND (n.fin_enregistree IS NOT NULL OR EXISTS (SELECT 1 FROM evenements e WHERE e.navigation_id = n.id
			AND e.latitude IS NOT NULL AND e.supprime_le IS NULL AND e.recu_le > n.retard_push_le))`)
	if err != nil {
		return err
	}
	leves, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (r retard, err error) {
		return r, l.Scan(&r.id, &r.derniere, &r.finie)
	})
	if err != nil {
		return err
	}
	for _, r := range leves {
		// retard_push_le plutôt que l'heure : une alerte suivante est plus récente.
		if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET retard_leve_le = retard_push_le WHERE id = $1", r.id); err != nil {
			return err
		}
		if err := a.finAlerteDeRetard(ctx, r); err != nil {
			log.Printf("navigation %s : fin d'alerte de retard : %v", r.id, err)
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

// donneesRetard : ce que les messages d'une alerte, ou de sa fin, partagent :
// navigateur, bateau, dernière position connue et destinataires des e-mails.
func (a *app) donneesRetard(ctx context.Context, id string) (n navLigne, d donneesSos, pos *derniereConnue, dests []string, err error) {
	if n, err = a.navigation(ctx, a.b.pool, id); err != nil {
		return
	}
	d = donneesSos{decalage: n.decalage, nomNavigation: n.nom}
	if err = a.b.pool.QueryRow(ctx, "SELECT nom, email, langue, coalesce(telephone, '') FROM utilisateurs WHERE id = $1", n.navigateur).
		Scan(&d.navigateur, &d.emailNav, &d.lng, &d.telNav); err != nil {
		return
	}
	d.chef = chefDeBord(n, d.navigateur)
	d.lienPublic = a.lienPublicValable(n)
	if d.bateau, err = lireBateau(a.b.pool.QueryRow(ctx, "SELECT "+colonnesBateau+" FROM bateaux WHERE id = $1", n.bateau)); err != nil {
		return
	}
	if pos, err = a.derniereDe(ctx, id); err != nil {
		return
	}
	// Comme le SOS : à tous les amis, cochés « E-mail » ou non (D-301).
	if dests, err = a.destinatairesSos(ctx, n.navigateur, &n.id, nil); err != nil {
		return
	}
	d.debut = &n.debut
	a.limiterDestinataires(ctx, n.navigateur, &dests) // RG-CPT-21
	return
}

// alerteDeRetard : e-mails, SMS et notifications push d'une alerte.
func (a *app) alerteDeRetard(ctx context.Context, id string, derniere time.Time) error {
	n, d, pos, dests, err := a.donneesRetard(ctx, id)
	if err != nil {
		return err
	}
	a.noterActionServeur(ctx, n.navigateur, "Alerte de retard envoyée") // RG-ADM-12, D-222
	for _, x := range dests {                                           // langue du compte de l'ami, sinon celle du navigateur (D-227)
		sujet, m := mailRetard(d, n, derniere, pos, a.langueCompte(ctx, x, d.lng), a.cfg.AdressePublique)
		a.envoyerMessage(x, sujet, m)
	}
	if d.emailNav != "" {
		_, m := mailRetard(d, n, derniere, pos, d.lng, a.cfg.AdressePublique)
		m = avecListe(m, enLangue(d.lng, "Copie de l'alerte de retard, envoyée par e-mail à : ", "Copy of the overdue alert, sent by e-mail to: "), dests)
		a.envoyerMessage(d.emailNav, titreNavigation(d.lng, true, d.bateau.Nom, d.debut, d.decalage, "PAN PAN PAN"), m)
	}
	// Par SMS aussi, le téléphone ne l'envoyant jamais (RG-SMS-11, D-313).
	if err := a.smsRetard(ctx, n, fmt.Sprintf("retard:%s:%d", n.id, derniere.Unix()), texteSmsRetard(d, n, derniere, pos, a.cfg.AdressePublique)); err != nil {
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

// finAlerteDeRetard : fin d'alerte (D-343), aux mêmes personnes et par les
// mêmes moyens que l'alerte.
func (a *app) finAlerteDeRetard(ctx context.Context, r retard) error {
	n, d, pos, dests, err := a.donneesRetard(ctx, r.id)
	if err != nil {
		return err
	}
	a.noterActionServeur(ctx, n.navigateur, "Fin d'alerte de retard envoyée") // RG-ADM-12, D-222
	for _, x := range dests {
		sujet, m := mailFinRetard(d, n, r.finie, pos, a.langueCompte(ctx, x, d.lng), a.cfg.AdressePublique)
		a.envoyerMessage(x, sujet, m)
	}
	if d.emailNav != "" {
		_, m := mailFinRetard(d, n, r.finie, pos, d.lng, a.cfg.AdressePublique)
		m = avecListe(m, enLangue(d.lng, "Copie de la fin d'alerte, envoyée par e-mail à : ", "Copy of the end of alert, sent by e-mail to: "), dests)
		a.envoyerMessage(d.emailNav, titreNavigation(d.lng, true, d.bateau.Nom, d.debut, d.decalage, titreFinRetard(d.lng)), m)
	}
	texte := "NautiLink " + d.bateau.Nom + enLangue(d.lng, " : ", ": ") + texteFinRetard(d.lng, d.navigateur, r.finie, pos, n.decalage, false)
	if pos != nil {
		texte += "\n" + lienCarteSms(pos.lat, pos.lon)
	}
	if a.cfg.AdressePublique != "" {
		texte += "\n" + d.lienDe(a.cfg.AdressePublique, n.id)
	}
	if err := a.smsRetard(ctx, n, fmt.Sprintf("fin_retard:%s:%d", n.id, r.derniere.Unix()), texte); err != nil {
		log.Printf("navigation %s : SMS de fin d'alerte : %v", n.id, err)
	}
	if a.push.actif() {
		bateau, qui := d.bateau.Nom, d.navigateur
		a.notifier(n.navigateur, &n.id, "retard", func(l string) (string, string) {
			return enLangue(l, "Fin d'alerte — ", "End of alert — ") + bateau, texteFinRetard(l, qui, r.finie, pos, n.decalage, false)
		})
	}
	return nil
}

func titreFinRetard(l string) string { return enLangue(l, "FIN D'ALERTE", "END OF ALERT") }

// texteFinRetard : signal revenu, ou navigation terminée par le navigateur.
func texteFinRetard(l, qui string, finie bool, pos *derniereConnue, decalage *int, date bool) string {
	t := titreFinRetard(l) + enLangue(l, " : ", ": ")
	if finie {
		return t + enLangue(l, "l'alerte de retard est levée, "+qui+" a terminé la navigation.", "the overdue alert is lifted, "+qui+" has ended the trip.")
	}
	t += enLangue(l, "l'alerte de retard est levée, le signal est revenu et "+qui+" a renvoyé sa position", "the overdue alert is lifted, the signal is back and "+qui+" has sent a position again")
	if pos != nil {
		t += enLangue(l, " (position de ", " (position of ") + heureEnvoyee(pos.heure, decalage, date) + ")"
	}
	return t + "."
}

// mailFinRetard : e-mail de fin d'alerte, sur fond bleu (RG-NOT-10), avec le
// tableau du bateau et la dernière position.
func mailFinRetard(d donneesSos, n navLigne, finie bool, pos *derniereConnue, l, adresse string) (string, messageNL) {
	var p *positionMail
	if pos != nil {
		p = &positionMail{lat: pos.lat, lon: pos.lon, heure: pos.heure, choisie: pos.choisie}
	}
	personnes := n.personnes
	m := messageNL{langue: l, gras: []string{texteFinRetard(l, d.navigateur, finie, pos, d.decalage, true)},
		champs:        champsBateau(l, d.bateau, &personnes, d.chef, p, enLangue(l, "Dernière position connue", "Last known position"), d.decalage),
		desabonnement: lienDesabonnement(adresse, l)}
	if adresse != "" {
		m.lien = d.lienDe(adresse, n.id)
	}
	debut := n.debut
	return titreNavigation(l, false, d.bateau.Nom, &debut, d.decalage, titreFinRetard(l)), m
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
		enLangue(l, " reçue depuis ", " received since ") + h + "."}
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
