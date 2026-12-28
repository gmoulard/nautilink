package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Alerte de retard des positions automatiques (RG-NOT-09, D-210, D-217,
// D-218, D-343) : pendant une navigation, sans position reçue depuis une
// heure (au début, depuis le début ; une position « GPS non disponible » ne
// compte pas), le serveur envoie une seule alerte jusqu'à la position
// suivante : e-mail à tous les amis, copie au navigateur, SMS du serveur et
// notification push non désactivable aux amis qui suivent la navigation.
// Quand une position est de nouveau reçue ou que le navigateur termine la
// navigation, ceux qui ont reçu l'alerte, et eux seuls, sont prévenus par les
// mêmes moyens que l'alerte est levée. Une navigation arrêtée sans réponse du
// navigateur ne la lève pas (RG-NAV-87, navigation_longue.go).

// delaiRetard : durée sans position reçue avant l'alerte (RG-NOT-09).
const delaiRetard = time.Hour

// retard : alerte à envoyer ou à lever ; derniere : réception de la
// dernière position (au début, du début).
type retard struct {
	id       string
	derniere time.Time
}

// destinatairesRetard : ceux qui ont reçu l'alerte en cours, gardés avec la
// navigation (retard_destinataires) jusqu'à la fin de l'alerte.
type destinatairesRetard struct {
	Emails     []string `json:"emails"`
	Copie      string   `json:"copie"`      // adresse du navigateur
	Telephones []string `json:"telephones"` // appareils notifiés
	Comptes    []string `json:"comptes"`    // « appareil compte » notifiés (RG-BAT-08)
	Sms        string   `json:"sms"`        // clé des SMS de l'alerte (cleSmsRetard)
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
		AND n.veille AND d.derniere + make_interval(secs => coalesce(n.delai_sans_point_minutes * 60, $2)) < $1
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
		if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET retard_push_le = $2, retard_destinataires = '{}', retard_sans_reponse = false WHERE id = $1", r.id, t); err != nil {
			return err
		}
		if err := a.alerteDeRetard(ctx, r.id, r.derniere); err != nil {
			log.Printf("navigation %s : alerte de retard : %v", r.id, err)
		}
	}
	return nil
}

// alerteSansReponse : « ne répond pas » (RG-VEI-03, RG-VEI-05 de Roadlink) :
// le téléphone d'une sortie n'a pas eu de réponse à « Tout va bien ? » ;
// mêmes destinataires et mêmes moyens que l'alerte de retard, texte propre.
// La fin vient de leverLesRetards (« Tout va bien », fin de la sortie,
// position reçue). Une seule alerte à la fois : sans effet si une est en cours.
func (a *app) alerteSansReponse(ctx context.Context, id string, depuis time.Time) {
	t := a.maintenant()
	r, err := a.b.pool.Exec(ctx, `UPDATE navigations SET retard_push_le = $2, retard_destinataires = '{}', retard_sans_reponse = true
		WHERE id = $1 AND (retard_push_le IS NULL OR retard_leve_le >= retard_push_le)`, id, t)
	if err != nil || r.RowsAffected() == 0 {
		if err != nil {
			log.Printf("navigation %s : alerte « ne répond pas » : %v", id, err)
		}
		return
	}
	if err := a.alerteDeRetard(ctx, id, depuis); err != nil {
		log.Printf("navigation %s : alerte « ne répond pas » : %v", id, err)
	}
}

// leverLesRetards : alertes envoyées puis suivies d'une position reçue ou de
// la fin de la navigation par le navigateur : message de fin d'alerte, une
// seule fois.
func (a *app) leverLesRetards(ctx context.Context) error {
	lignes, err := a.b.pool.Query(ctx, `SELECT n.id::text, n.retard_push_le FROM navigations n
		WHERE n.retard_push_le IS NOT NULL AND (n.retard_leve_le IS NULL OR n.retard_leve_le < n.retard_push_le)
		AND n.supprimee_le IS NULL
		AND ((n.fin_enregistree IS NOT NULL AND n.cloture_automatique_le IS NULL) OR EXISTS (SELECT 1 FROM evenements e WHERE e.navigation_id = n.id
			AND e.latitude IS NOT NULL AND e.supprime_le IS NULL AND e.recu_le > n.retard_push_le)
			OR (n.retard_sans_reponse AND EXISTS (SELECT 1 FROM evenements e WHERE e.navigation_id = n.id
				AND e.type = 'tout_va_bien' AND e.supprime_le IS NULL AND e.recu_le > n.retard_push_le)))`)
	if err != nil {
		return err
	}
	leves, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (r retard, err error) {
		return r, l.Scan(&r.id, &r.derniere)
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
// navigateur, bateau et dernière position connue.
func (a *app) donneesRetard(ctx context.Context, id string) (n navLigne, d donneesSos, pos *derniereConnue, err error) {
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
	d.debut = &n.debut
	if err = a.b.pool.QueryRow(ctx, "SELECT retard_sans_reponse FROM navigations WHERE id = $1", id).Scan(&d.sansReponse); err != nil {
		return
	}
	pos, err = a.derniereDe(ctx, id)
	return
}

// reseauDeRetard : couverture du réseau mobile au dernier point connu de
// l'alerte de retard (RG-NOT-11) ; nul sans cartes ni position.
func (a *app) reseauDeRetard(ctx context.Context, n navLigne, pos *derniereConnue, derniere time.Time) *reseauMail {
	if pos == nil || pos.choisie {
		return nil
	}
	r := a.reseauPour(ctx, n.appareil, pos.lat, pos.lon, a.rayonDeNavigation(ctx, n, derniere))
	if r != nil && a.cfg.AdressePublique != "" { // page « couverture » de la navigation (RG-NAV-58)
		r.lienCarte = a.cfg.AdressePublique + a.cfg.Chemin + "/navigations/" + n.id + "/couverture"
	}
	return r
}

// alerteDeRetard : e-mails, SMS et notifications push d'une alerte.
func (a *app) alerteDeRetard(ctx context.Context, id string, derniere time.Time) error {
	n, d, pos, err := a.donneesRetard(ctx, id)
	if err != nil {
		return err
	}
	if !d.sansReponse {
		d.reseau = a.reseauDeRetard(ctx, n, pos, derniere)
		if d.reseau != nil {
			d.reseau.sortie = d.sortie()
		}
	}
	// Comme le SOS : à tous les amis, cochés « E-mail » ou non (D-301).
	dests, err := a.destinatairesSos(ctx, n.navigateur, &n.id, nil)
	if err != nil {
		return err
	}
	a.limiterDestinataires(ctx, n.navigateur, &dests) // RG-CPT-21
	var tels []telephonePush
	if a.push.actif() {
		if tels, err = a.telephonesANotifier(ctx, n.navigateur, &n.id, "retard"); err != nil {
			log.Printf("navigation %s : téléphones à notifier : %v", n.id, err)
		}
	}
	// Gardés avant les envois : la fin d'alerte ira aux mêmes.
	prevenus := destinatairesRetard{Emails: dests, Copie: d.emailNav, Sms: cleSmsRetard(n.id, derniere)}
	for _, x := range tels {
		prevenus.Telephones = append(prevenus.Telephones, x.id)
		prevenus.Comptes = append(prevenus.Comptes, x.id+" "+x.compte)
	}
	if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET retard_destinataires = $2 WHERE id = $1", n.id, prevenus); err != nil {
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
		a.envoyerSortie(d.sortie(), d.emailNav, titreNavigation(d.lng, true, d.bateau.Nom, d.debut, d.decalage, d.titreRetard(d.lng)), m)
	}
	// Par SMS aussi, le téléphone ne l'envoyant jamais (RG-SMS-11, D-313).
	if err := a.smsRetard(ctx, n, derniere, texteSmsRetard(d, n, derniere, pos, a.cfg.AdressePublique)); err != nil {
		log.Printf("navigation %s : SMS de retard : %v", n.id, err)
	}
	h := heureEnvoyee(derniere, n.decalage, false)
	bateau, qui, reseau, sortie, sansReponse := d.bateau.Nom, d.navigateur, d.reseau, d.sortie(), d.sansReponse
	a.notifierRetard(tels, n.id, func(l string) (string, string) {
		titre := enLangue(l, "Retard — ", "Overdue — ")
		if sortie { // RG-VEI-05 de Roadlink
			titre = enLangue(l, "Aucune position — ", "No position — ", "Sin posición — ", "Nessuna posizione — ", "Keine Position — ")
		}
		if sansReponse {
			return enLangue(l, "Ne répond pas — ", "Not answering — ", "No responde — ", "Non risponde — ", "Antwortet nicht — ") + bateau, texteNeRepondPas(l, qui, h)
		}
		return titre + bateau,
			strings.TrimSpace(enLangue(l, "Aucune position de "+qui+" depuis "+h+".", "No position from "+qui+" since "+h+".", "Ninguna posición de "+qui+" desde las "+h+".", "Nessuna posizione di "+qui+" dalle "+h+".", "Keine Position von "+qui+" seit "+h+".") + " " + reseau.phrasePush(l))
	})
	return nil
}

// notifierRetard : notification de l'alerte, ou de sa fin, à ces téléphones,
// sans faire attendre la tâche de fond (sauf dans les essais).
func (a *app) notifierRetard(tels []telephonePush, navigation string, texte func(langue string) (string, string)) {
	if len(tels) == 0 || !a.push.actif() {
		return
	}
	envoi := func() {
		ctx, fin := context.WithTimeout(context.Background(), time.Minute)
		defer fin()
		a.notifierTelephones(ctx, tels, &navigation, "retard", texte)
	}
	if a.push.synchrone {
		envoi()
	} else {
		go envoi()
	}
}

// prevenusDuRetard : ceux qui ont reçu l'alerte en cours. Pour une alerte
// partie avant le serveur 0.2.107, qui ne les gardait pas : les amis
// d'aujourd'hui pour les e-mails et les notifications, comme avant ; les SMS
// de l'alerte sont retrouvés par leur clé.
func (a *app) prevenusDuRetard(ctx context.Context, n navLigne, d donneesSos, alerte time.Time) (p destinatairesRetard, tels []telephonePush, err error) {
	var garde *destinatairesRetard
	if err = a.b.pool.QueryRow(ctx, "SELECT retard_destinataires FROM navigations WHERE id = $1", n.id).Scan(&garde); err != nil {
		return
	}
	if garde != nil {
		p = *garde
		// Listes gardées sans les comptes : les amis d'aujourd'hui.
		filtre, valeur := "ap.id || ' ' || ap.utilisateur_id::text = ANY($2)", any(p.Comptes)
		if len(p.Comptes) == 0 {
			filtre = `(EXISTS (SELECT 1 FROM acces ac WHERE ac.navigateur_id = $2 AND ac.ami_id = ap.utilisateur_id)
				OR (SELECT count(*) FROM appareils x WHERE x.id::text = ap.id) = 1)`
			valeur = n.navigateur
		}
		var lignes pgx.Rows
		if lignes, err = a.b.pool.Query(ctx, `SELECT DISTINCT ON (ap.id) ap.id, ap.plateforme, ap.jeton_push, u.langue, u.id::text
			FROM (`+appareilsPush+`) ap JOIN utilisateurs u ON u.id = ap.utilisateur_id
			WHERE ap.plateforme <> 'web' AND ap.id = ANY($1) AND coalesce(ap.jeton_push, '') <> ''
			AND `+filtre+` ORDER BY ap.id`, p.Telephones, valeur); err != nil {
			return
		}
		tels, err = pgx.CollectRows(lignes, lireTelephonePush)
		return
	}
	var derniere time.Time
	if err = a.b.pool.QueryRow(ctx, `SELECT coalesce(max(e.recu_le), n.creee_le) FROM navigations n LEFT JOIN evenements e
		ON e.navigation_id = n.id AND e.latitude IS NOT NULL AND e.supprime_le IS NULL AND e.recu_le <= $2
		WHERE n.id = $1 GROUP BY n.id`, n.id, alerte).Scan(&derniere); err != nil {
		return
	}
	p = destinatairesRetard{Copie: d.emailNav, Sms: cleSmsRetard(n.id, derniere)}
	if p.Emails, err = a.destinatairesSos(ctx, n.navigateur, &n.id, nil); err != nil {
		return
	}
	tels, err = a.telephonesANotifier(ctx, n.navigateur, &n.id, "retard")
	return
}

// finAlerteDeRetard : fin d'alerte (D-343), à ceux qui ont reçu l'alerte et
// par les mêmes moyens.
func (a *app) finAlerteDeRetard(ctx context.Context, r retard) error {
	n, d, pos, err := a.donneesRetard(ctx, r.id)
	if err != nil {
		return err
	}
	prevenus, tels, err := a.prevenusDuRetard(ctx, n, d, r.derniere)
	if err != nil {
		return err
	}
	dests := prevenus.Emails
	a.limiterDestinataires(ctx, n.navigateur, &dests) // RG-CPT-21
	cause := signalRevenu
	if !n.enCours() && n.cloture == nil {
		cause = navigationFinie
	} else if d.sansReponse {
		var repondu bool
		if err := a.b.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM evenements WHERE navigation_id = $1 AND type = 'tout_va_bien'
			AND supprime_le IS NULL AND recu_le > $2)`, n.id, r.derniere).Scan(&repondu); err == nil && repondu {
			cause = reponseRecue
		}
	}
	a.noterActionServeur(ctx, n.navigateur, "Fin d'alerte de retard envoyée") // RG-ADM-12, D-222
	for _, x := range dests {
		sujet, m := mailFinRetard(d, n, cause, pos, a.langueCompte(ctx, x, d.lng), a.cfg.AdressePublique)
		a.envoyerMessage(x, sujet, m)
	}
	if prevenus.Copie != "" {
		_, m := mailFinRetard(d, n, cause, pos, d.lng, a.cfg.AdressePublique)
		m = avecListe(m, enLangue(d.lng, "Copie de la fin d'alerte, envoyée par e-mail à : ", "Copy of the end of alert, sent by e-mail to: "), dests)
		a.envoyerSortie(d.sortie(), prevenus.Copie, titreNavigation(d.lng, true, d.bateau.Nom, d.debut, d.decalage, titreFinRetard(d.lng)), m)
	}
	texte := d.marque() + " " + d.bateau.Nom + enLangue(d.lng, " : ", ": ") + d.texteFin(d.lng, cause, pos, n.decalage, false)
	if pos != nil {
		texte += "\n" + lienCarteSms(pos.lat, pos.lon)
	}
	if a.cfg.AdressePublique != "" {
		texte += "\n" + d.lienDe(a.cfg.AdressePublique, n.id)
	}
	if err := a.smsFinRetard(ctx, n, prevenus.Sms, r.derniere, texte); err != nil {
		log.Printf("navigation %s : SMS de fin d'alerte : %v", n.id, err)
	}
	bateau := d.bateau.Nom
	a.notifierRetard(tels, n.id, func(l string) (string, string) {
		return enLangue(l, "Fin d'alerte — ", "End of alert — ") + bateau, d.texteFin(l, cause, pos, n.decalage, false)
	})
	// Adresses et téléphones de l'alerte : plus utiles une fois la fin envoyée.
	_, err = a.b.pool.Exec(ctx, "UPDATE navigations SET retard_destinataires = NULL WHERE id = $1", n.id)
	return err
}

// causeFinRetard : ce qui a levé l'alerte de retard.
type causeFinRetard int

const (
	signalRevenu    causeFinRetard = iota // position de nouveau reçue
	navigationFinie                       // par le navigateur
	reponseRecue                          // « Tout va bien » reçu après « ne répond pas » (RG-VEI-06 de Roadlink)
)

func titreFinRetard(l string) string { return enLangue(l, "FIN D'ALERTE", "END OF ALERT") }

// texteFinRetard : signal revenu ou navigation terminée par le navigateur.
func texteFinRetard(l, qui string, cause causeFinRetard, pos *derniereConnue, decalage *int, date bool) string {
	t := titreFinRetard(l) + enLangue(l, " : ", ": ")
	switch cause {
	case navigationFinie:
		return t + enLangue(l, "l'alerte de retard est levée, "+qui+" a terminé la navigation.", "the overdue alert is lifted, "+qui+" has ended the trip.", "la alerta de retraso se ha levantado, "+qui+" ha terminado la navegación.", "l'allerta di ritardo è revocata, "+qui+" ha terminato la navigazione.", "der Verspätungsalarm ist aufgehoben, "+qui+" hat den Törn beendet.")
	}
	t += enLangue(l, "l'alerte de retard est levée, le signal est revenu et "+qui+" a renvoyé sa position", "the overdue alert is lifted, the signal is back and "+qui+" has sent a position again", "la alerta de retraso se ha levantado, la señal ha vuelto y "+qui+" ha enviado de nuevo su posición", "l'allerta di ritardo è revocata, il segnale è tornato e "+qui+" ha inviato di nuovo la sua posizione", "der Verspätungsalarm ist aufgehoben, das Signal ist zurück und "+qui+" hat wieder eine Position gesendet")
	if pos != nil {
		t += enLangue(l, " (position de ", " (position of ") + heureEnvoyee(pos.heure, decalage, date) + ")"
	}
	return t + "."
}

// mailFinRetard : e-mail de fin d'alerte, sur fond bleu (RG-NOT-10), avec le
// tableau du bateau et la dernière position.
func mailFinRetard(d donneesSos, n navLigne, cause causeFinRetard, pos *derniereConnue, l, adresse string) (string, messageNL) {
	var p *positionMail
	if pos != nil {
		p = &positionMail{lat: pos.lat, lon: pos.lon, heure: pos.heure, choisie: pos.choisie}
	}
	personnes := n.personnes
	m := messageNL{langue: l, gras: []string{d.texteFin(l, cause, pos, d.decalage, true)},
		champs:        d.champs(l, &personnes, p, enLangue(l, "Dernière position connue", "Last known position")),
		desabonnement: lienDesabonnement(adresse, l)}
	if adresse != "" {
		m.lien = d.lienDe(adresse, n.id)
	}
	debut := n.debut
	return marqueSortie(d.sortie(), titreNavigation(l, false, d.bateau.Nom, &debut, d.decalage, titreFinRetard(l)), m)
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
	if d.sortie() { // RG-VEI-05 de Roadlink
		gras = []string{enLangue(l, "Aucune position de ", "No position from ", "Ninguna posición de ", "Nessuna posizione di ", "Keine Position von ") + d.navigateur + enLangue(l, " depuis ", " since ") + h + ".", sansReseau(l)}
		if d.sansReponse { // RG-VEI-05, RG-VEI-03
			gras = []string{texteNeRepondPas(l, d.navigateur, h)}
		}
	}
	if pos == nil {
		gras = append(gras, enLangue(l, "Aucune position connue.", "No known position."))
	} else {
		p = &positionMail{lat: pos.lat, lon: pos.lon, heure: pos.heure, choisie: pos.choisie}
	}
	gras = append(gras, d.procedure(l))
	personnes := n.personnes
	m := messageNL{langue: l, rouge: true, gras: gras,
		champs:        d.champs(l, &personnes, p, enLangue(l, "Dernière position connue", "Last known position")),
		suite:         d.reseau.paragrapheRetard(l), // RG-NOT-11
		desabonnement: lienDesabonnement(adresse, l)}
	if adresse != "" {
		m.lien = d.lienDe(adresse, n.id)
	}
	debut := n.debut
	return marqueSortie(d.sortie(), titreNavigation(l, false, b.Nom, &debut, d.decalage, d.titreRetard(l)), m)
}

// libelleFrequenceLangue : fréquence en clair, en français (RG-NAV-05) ou
// en minutes en anglais.
func libelleFrequenceLangue(l string, minutes int) string {
	if l != "fr" && langueConnue(l) {
		return fmt.Sprintf("%d min", minutes)
	}
	return libelleFrequence(minutes)
}
