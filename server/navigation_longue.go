package main

import (
	"context"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Navigation longue (RG-NAV-85 à RG-NAV-87, D-27dec26-15:20-118) : 8 heures
// après le début, le serveur demande au navigateur si c'est une navigation
// longue. Confirmée (élément « navigation_longue » du journal), elle dure
// encore une semaine, puis la question est posée de nouveau. Sans réponse
// 1 heure après la question, la navigation est arrêtée automatiquement, sans
// lever une alerte de retard en cours : personne ne sait si le bateau est
// arrivé. Vaut aussi pour les sorties de Roadlink.
const (
	delaiQuestionLongue = 8 * time.Hour
	dureeNavLongue      = 7 * 24 * time.Hour
	delaiReponseLongue  = time.Hour        // de la question à l'arrêt
	delaiRappelLongue   = 30 * time.Minute // de la question au rappel
)

const typeNavigationLongue = "navigation_longue"

// navigationLongueJSON : prochaine question, puis, une fois posée, son heure
// et celle de l'arrêt sans réponse ; pour le navigateur seul.
type navigationLongueJSON struct {
	ProchaineQuestionLe time.Time  `json:"prochaineQuestionLe"`
	QuestionLe          *time.Time `json:"questionLe"`
	ArretLe             *time.Time `json:"arretLe"`
	// DejaConfirmee : la question est « Faut-il continuer la navigation ? »
	// (après une semaine) et non « Est-ce une navigation longue ? ».
	DejaConfirmee bool `json:"dejaConfirmee"`
}

func (n navLigne) prochaineQuestion() time.Time {
	if n.longueProchaine != nil {
		return *n.longueProchaine
	}
	return n.debutEnr.Add(delaiQuestionLongue)
}

// arretSansReponse : navigation arrêtée automatiquement faute de réponse
// (et non par l'ancien quota, RG-ECO-12).
func (n navLigne) arretSansReponse() bool { return n.cloture != nil && n.longueQuestion != nil }

func (n navLigne) navigationLongue() *navigationLongueJSON {
	if !n.enCours() || n.supprimee != nil {
		return nil
	}
	r := &navigationLongueJSON{ProchaineQuestionLe: n.prochaineQuestion(), QuestionLe: n.longueQuestion, DejaConfirmee: n.longueProchaine != nil}
	if n.longueQuestion != nil {
		arret := n.longueQuestion.Add(delaiReponseLongue)
		r.ArretLe = &arret
	}
	return r
}

// navigationsLongues : tâche de chaque minute : arrêts sans réponse, rappels,
// puis nouvelles questions. Le délai de réponse court depuis l'envoi de la
// question : une navigation reçue tard, ou un serveur arrêté, laisse
// toujours 1 heure au navigateur.
func (a *app) navigationsLongues(ctx context.Context) error {
	t := a.maintenant()
	choisir := func(condition string, args ...any) ([]string, error) {
		lignes, err := a.b.pool.Query(ctx, `SELECT id::text FROM navigations
			WHERE fin_enregistree IS NULL AND supprimee_le IS NULL AND `+condition, args...)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(lignes, pgx.RowTo[string])
	}
	ids, err := choisir("longue_question_le <= $1", t.Add(-delaiReponseLongue))
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := a.arreterSansReponse(ctx, id, t); err != nil {
			log.Printf("navigation %s : arrêt sans réponse : %v", id, err)
		}
	}
	for _, e := range []struct {
		condition, marque string
		avant             time.Duration
		avis              avisLongue
	}{
		{"longue_rappel_le IS NULL AND longue_question_le <= $1", "longue_rappel_le = $2", delaiRappelLongue, avisRappel},
		{"longue_question_le IS NULL AND coalesce(longue_prochaine_le, debut_enregistre + interval '8 hours') <= $1",
			"longue_question_le = $2, longue_rappel_le = NULL", 0, avisQuestion},
	} {
		if ids, err = choisir(e.condition, t.Add(-e.avant)); err != nil {
			return err
		}
		for _, id := range ids {
			// Marquée d'abord : un seul avis, même si un envoi échoue.
			if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET "+e.marque+" WHERE id = $1", id, t); err != nil {
				return err
			}
			if err := a.avertirNavigateur(ctx, id, e.avis); err != nil {
				log.Printf("navigation %s : question « navigation longue » : %v", id, err)
			}
		}
	}
	return nil
}

// arreterSansReponse : la navigation finit à l'échéance de la réponse, ou à
// son dernier élément s'il est plus récent.
func (a *app) arreterSansReponse(ctx context.Context, id string, t time.Time) error {
	r, err := a.b.pool.Exec(ctx, `UPDATE navigations n SET fin_enregistree = x.fin, fin = coalesce(n.fin, x.fin),
		cloture_automatique_le = x.fin, fin_recue_le = $2, version = version + 1, modifiee_le = now()
		FROM (SELECT least($2, greatest(coalesce(m.longue_prochaine_le, m.debut_enregistre + interval '8 hours') + make_interval(secs => $3),
			(SELECT max(e.heure_acquisition) FROM evenements e WHERE e.navigation_id = m.id AND e.supprime_le IS NULL))) AS fin
			FROM navigations m WHERE m.id = $1) x
		WHERE n.id = $1 AND n.fin_enregistree IS NULL AND n.longue_question_le <= $4`,
		id, t, delaiReponseLongue.Seconds(), t.Add(-delaiReponseLongue))
	if err != nil || r.RowsAffected() == 0 { // confirmée ou terminée entre-temps
		return err
	}
	n, err := a.navigation(ctx, a.b.pool, id)
	if err != nil {
		return err
	}
	a.noterActionServeur(ctx, n.navigateur, "Navigation arrêtée sans réponse")
	// Le téléphone n'envoie pas de SMS pour un arrêt qu'il n'a pas fait : ceux
	// du serveur partent tout de suite.
	if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET sms_fin_traite_le = $2 WHERE id = $1", id, t); err != nil {
		return err
	}
	// Alerte de retard en cours, ou SOS de cette navigation : l'alerte reste
	// ouverte (leverLesRetards) ; ceux qui l'ont reçue apprennent l'arrêt, sans
	// « fin d'alerte ».
	var retard *time.Time
	var alerteSos *string
	if err := a.b.pool.QueryRow(ctx, `SELECT CASE WHEN retard_leve_le IS NULL OR retard_leve_le < retard_push_le THEN retard_push_le END,
		s.id::text FROM navigations n
		LEFT JOIN LATERAL (SELECT id FROM alertes_sos WHERE navigation_id = n.id ORDER BY heure_declenchement DESC LIMIT 1) s ON true
		WHERE n.id = $1`, id).Scan(&retard, &alerteSos); err != nil {
		return err
	}
	if retard != nil || alerteSos != nil {
		if err := a.alerteMaintenue(ctx, n, retard, alerteSos); err != nil {
			log.Printf("navigation %s : alerte maintenue : %v", id, err)
		}
	} else {
		if err := a.emailsFin(ctx, n); err != nil {
			log.Printf("navigation %s : e-mails de l'arrêt : %v", id, err)
		}
		if err := a.smsNavigation(ctx, id, "fin"); err != nil {
			log.Printf("navigation %s : SMS de l'arrêt : %v", id, err)
		}
		a.notifierNavigation(ctx, id, "fin", *n.finEnr)
	}
	a.recapitulatifNavigation(ctx, id)
	return a.avertirNavigateur(ctx, id, avisArret)
}

// confirmerNavigationLongue : réponse du navigateur, dans la transaction qui
// inscrit l'élément au journal. Une navigation déjà arrêtée sans réponse est
// rouverte : la réponse d'un téléphone sans réseau arrive après l'arrêt.
func confirmerNavigationLongue(ctx context.Context, tx pgx.Tx, id string, heure, maintenant time.Time) (rouverte bool, err error) {
	n, err := lireNav(tx.QueryRow(ctx, "SELECT "+colonnesNav+" FROM navigations WHERE id = $1", id))
	if err != nil {
		return false, err
	}
	if heure.After(maintenant) {
		heure = maintenant
	}
	prochaine := heure.Add(dureeNavLongue)
	switch {
	case n.enCours():
		_, err = tx.Exec(ctx, `UPDATE navigations SET longue_prochaine_le = greatest(longue_prochaine_le, $2),
			longue_question_le = NULL, longue_rappel_le = NULL WHERE id = $1`, id, prochaine)
	case n.arretSansReponse() && n.supprimee == nil:
		_, err = tx.Exec(ctx, `UPDATE navigations SET fin = CASE WHEN fin = fin_enregistree THEN NULL ELSE fin END,
			fin_enregistree = NULL, cloture_automatique_le = NULL, fin_recue_le = NULL, sms_fin_traite_le = NULL, meteo_arrivee = NULL,
			longue_prochaine_le = $2, longue_question_le = NULL, longue_rappel_le = NULL,
			version = version + 1, modifiee_le = now() WHERE id = $1`, id, prochaine)
		if estDoublon(err) { // le bateau ou le téléphone a une autre navigation en cours (RG-NAV-03)
			return false, errArreteeSansReponse()
		}
		rouverte = true
	}
	return rouverte, err
}

func errArreteeSansReponse() error {
	return &erreurAPI{http.StatusConflict, "navigation_cloturee",
		"Cette navigation a été arrêtée automatiquement, faute de réponse à « Est-ce une navigation longue ? ».", 0}
}

// ------------------------------------------------------------------ messages

type avisLongue int

const (
	avisQuestion avisLongue = iota
	avisRappel
	avisArret
)

// avertirNavigateur : question, rappel ou arrêt, par notification push sur
// ses téléphones et par e-mail (une application d'avant n'affiche pas la
// question : l'e-mail mène à la page de la navigation, où l'on répond).
func (a *app) avertirNavigateur(ctx context.Context, id string, avis avisLongue) error {
	n, d, pos, err := a.donneesRetard(ctx, id)
	if err != nil {
		return err
	}
	titre, texte := texteAvisLongue(d, n, avis)
	if d.emailNav != "" {
		var p *positionMail
		if pos != nil {
			p = &positionMail{lat: pos.lat, lon: pos.lon, heure: pos.heure, choisie: pos.choisie}
		}
		personnes := n.personnes
		// Page du navigateur, où il répond : jamais le lien public.
		m := messageNL{langue: d.lng, gras: []string{texte}, lien: a.lienNavigation(n.id),
			champs: d.champs(d.lng, &personnes, p, enLangue(d.lng, "Dernière position connue", "Last known position"))}
		a.envoyerSortie(d.sortie(), d.emailNav, titreNavigation(d.lng, false, d.bateau.Nom, d.debut, d.decalage, titre), m)
	}
	envoi := func(ctx context.Context) {
		if err := a.notifierUtilisateur(ctx, n.navigateur, messagePush{titre + " — " + d.bateau.Nom, texte, typeNavigationLongue, n.id}); err != nil {
			log.Printf("notification push « navigation longue » : %v", err)
		}
	}
	if a.push.synchrone {
		envoi(ctx)
	} else if a.push.actif() {
		go func() {
			ctx, fin := context.WithTimeout(context.Background(), time.Minute)
			defer fin()
			envoi(ctx)
		}()
	}
	return nil
}

// texteAvisLongue : titre et texte au navigateur, dans sa langue.
func texteAvisLongue(d donneesSos, n navLigne, avis avisLongue) (titre, texte string) {
	l := d.lng
	if avis == avisArret {
		h := heureEnvoyee(*n.finEnr, n.decalage, true)
		if d.sortie() {
			return enLangue(l, "Sortie arrêtée", "Outing stopped", "Salida detenida", "Uscita interrotta", "Ausflug gestoppt"),
				enLangue(l, "Sans réponse de votre part, la sortie a été arrêtée automatiquement le "+h+".",
					"Without an answer from you, the outing was stopped automatically on "+h+".",
					"Sin respuesta por su parte, la salida se detuvo automáticamente el "+h+".",
					"Senza una sua risposta, l'uscita è stata interrotta automaticamente il "+h+".",
					"Ohne Ihre Antwort wurde der Ausflug automatisch gestoppt am "+h+".")
		}
		return enLangue(l, "Navigation arrêtée", "Trip stopped", "Navegación detenida", "Navigazione interrotta", "Törn gestoppt"),
			enLangue(l, "Sans réponse de votre part, la navigation a été arrêtée automatiquement le "+h+". Ouvrez-la pour confirmer que vous êtes arrivé.",
				"Without an answer from you, the trip was stopped automatically on "+h+". Open it to confirm that you have arrived.",
				"Sin respuesta por su parte, la navegación se detuvo automáticamente el "+h+". Ábrala para confirmar que ha llegado.",
				"Senza una sua risposta, la navigazione è stata interrotta automaticamente il "+h+". La apra per confermare che è arrivato.",
				"Ohne Ihre Antwort wurde der Törn automatisch gestoppt am "+h+". Öffnen Sie ihn, um Ihre Ankunft zu bestätigen.")
	}
	h := heureEnvoyee(n.longueQuestion.Add(delaiReponseLongue), n.decalage, false)
	switch {
	case d.sortie() && n.longueProchaine != nil:
		titre = enLangue(l, "Faut-il continuer la sortie ?", "Continue the outing?", "¿Continuar la salida?", "Continuare l'uscita?", "Ausflug fortsetzen?")
	case d.sortie():
		titre = enLangue(l, "Est-ce une sortie longue ?", "Is this a long outing?", "¿Es una salida larga?", "È un'uscita lunga?", "Ist das ein langer Ausflug?")
	case n.longueProchaine != nil:
		titre = enLangue(l, "Faut-il continuer la navigation ?", "Continue the trip?", "¿Continuar la navegación?", "Continuare la navigazione?", "Törn fortsetzen?")
	default:
		titre = enLangue(l, "Est-ce une navigation longue ?", "Is this a long trip?", "¿Es una navegación larga?", "È una navigazione lunga?", "Ist das ein langer Törn?")
	}
	if d.sortie() {
		texte = enLangue(l, "Sans réponse de votre part, la sortie sera arrêtée à "+h+".", "Without an answer from you, the outing will be stopped at "+h+".",
			"Sin respuesta por su parte, la salida se detendrá a las "+h+".", "Senza una sua risposta, l'uscita sarà interrotta alle "+h+".", "Ohne Ihre Antwort wird der Ausflug gestoppt um "+h+".")
	} else {
		texte = enLangue(l, "Sans réponse de votre part, la navigation sera arrêtée à "+h+".", "Without an answer from you, the trip will be stopped at "+h+".",
			"Sin respuesta por su parte, la navegación se detendrá a las "+h+".", "Senza una sua risposta, la navigazione sarà interrotta alle "+h+".", "Ohne Ihre Antwort wird der Törn gestoppt um "+h+".")
	}
	if avis == avisRappel {
		texte = enLangue(l, "Rappel : ", "Reminder: ", "Recordatorio: ", "Promemoria: ", "Erinnerung: ") + texte
	}
	return titre, texte
}

func titreArretSansReponse(l string) string {
	return enLangue(l, "Arrêt sans réponse", "Stopped without an answer", "Detenida sin respuesta", "Interrotta senza risposta", "Ohne Antwort gestoppt")
}

// phraseArretSansReponse : aux amis ; ne dit jamais que le navigateur a
// terminé ni qu'il est arrivé, ce que personne ne sait (RG-NAV-87).
func phraseArretSansReponse(l, qui, heure string, sortie bool) string {
	if sortie {
		return enLangue(l,
			"La sortie de "+qui+" a été arrêtée automatiquement, sans réponse de "+qui+", à "+heure+". Son arrivée n'est pas confirmée.",
			qui+"'s outing was stopped automatically, without an answer from "+qui+", at "+heure+". The arrival is not confirmed.",
			"La salida de "+qui+" se detuvo automáticamente, sin respuesta de "+qui+", a las "+heure+". Su llegada no está confirmada.",
			"L'uscita di "+qui+" è stata interrotta automaticamente, senza risposta di "+qui+", alle "+heure+". Il suo arrivo non è confermato.",
			"Der Ausflug von "+qui+" wurde automatisch gestoppt, ohne Antwort von "+qui+", um "+heure+". Die Ankunft ist nicht bestätigt.")
	}
	return enLangue(l,
		"La navigation de "+qui+" a été arrêtée automatiquement, sans réponse de "+qui+", à "+heure+". Son arrivée n'est pas confirmée.",
		qui+"'s trip was stopped automatically, without an answer from "+qui+", at "+heure+". The arrival is not confirmed.",
		"La navegación de "+qui+" se detuvo automáticamente, sin respuesta de "+qui+", a las "+heure+". Su llegada no está confirmada.",
		"La navigazione di "+qui+" è stata interrotta automaticamente, senza risposta di "+qui+", alle "+heure+". Il suo arrivo non è confermato.",
		"Der Törn von "+qui+" wurde automatisch gestoppt, ohne Antwort von "+qui+", um "+heure+". Die Ankunft ist nicht bestätigt.")
}

func phraseReprise(l, qui string, sortie bool) string {
	if sortie {
		return enLangue(l, qui+" a répondu : la sortie continue.", qui+" has answered: the outing goes on.", qui+" ha respondido: la salida continúa.", qui+" ha risposto: l'uscita continua.", qui+" hat geantwortet: Der Ausflug geht weiter.")
	}
	return enLangue(l, qui+" a répondu : la navigation continue.", qui+" has answered: the trip goes on.", qui+" ha respondido: la navegación continúa.", qui+" ha risposto: la navigazione continua.", qui+" hat geantwortet: Der Törn geht weiter.")
}

// alerteMaintenue : navigation arrêtée sans réponse pendant une alerte de
// retard partie à [retard], ou après l'alerte SOS [sos] : à ceux qui ont reçu
// l'une ou l'autre, par les mêmes moyens. La liste des prévenus du retard est
// gardée pour la vraie fin d'alerte.
func (a *app) alerteMaintenue(ctx context.Context, n navLigne, retard *time.Time, sos *string) error {
	_, d, pos, err := a.donneesRetard(ctx, n.id)
	if err != nil {
		return err
	}
	var dests, clesSms []string
	var tels []telephonePush
	if retard != nil {
		var p destinatairesRetard
		if p, tels, err = a.prevenusDuRetard(ctx, n, d, *retard); err != nil {
			return err
		}
		dests, clesSms = p.Emails, append(clesSms, p.Sms)
	}
	if sos != nil {
		tous, err := a.destinatairesSos(ctx, n.navigateur, &n.id, nil)
		if err != nil {
			return err
		}
		for _, x := range tous {
			if !slices.ContainsFunc(dests, func(y string) bool { return strings.EqualFold(x, y) }) {
				dests = append(dests, x)
			}
		}
		suivi, err := a.telephonesANotifier(ctx, n.navigateur, &n.id, "sos")
		if err != nil {
			return err
		}
		for _, x := range suivi {
			if !slices.ContainsFunc(tels, func(y telephonePush) bool { return x.id == y.id }) {
				tels = append(tels, x)
			}
		}
		clesSms = append(clesSms, "sos:"+*sos)
	}
	titre := func(l string) string {
		return enLangue(l, "ALERTE MAINTENUE", "ALERT STILL OPEN", "ALERTA MANTENIDA", "ALLERTA MANTENUTA", "ALARM BLEIBT BESTEHEN")
	}
	texte := func(l string, date bool) string {
		return phraseArretSansReponse(l, d.navigateur, heureEnvoyee(*n.finEnr, n.decalage, date), d.sortie()) + " " +
			enLangue(l, d.navigateur+" n'a pas donné de nouvelles : l'alerte reste en cours.", "There is no news from "+d.navigateur+": the alert is still open.",
				"No hay noticias de "+d.navigateur+": la alerta sigue abierta.", "Nessuna notizia di "+d.navigateur+": l'allerta resta aperta.", "Keine Nachricht von "+d.navigateur+": Der Alarm bleibt bestehen.")
	}
	message := func(l string) messageNL {
		var p *positionMail
		if pos != nil {
			p = &positionMail{lat: pos.lat, lon: pos.lon, heure: pos.heure, choisie: pos.choisie}
		}
		personnes := n.personnes
		return messageNL{langue: l, rouge: true, gras: []string{texte(l, true), d.procedure(l)}, lien: d.lienDe(a.cfg.AdressePublique, n.id),
			champs: d.champs(l, &personnes, p, enLangue(l, "Dernière position connue", "Last known position"))}
	}
	a.limiterDestinataires(ctx, n.navigateur, &dests) // RG-CPT-21
	for _, x := range dests {
		l := a.langueCompte(ctx, x, d.lng)
		a.envoyerSortie(d.sortie(), x, titreNavigation(l, false, d.bateau.Nom, d.debut, d.decalage, titre(l)), message(l))
	}
	sms := d.marque() + " " + d.bateau.Nom + enLangue(d.lng, " : ", ": ") + texte(d.lng, false)
	if pos != nil {
		sms += "\n" + lienCarteSms(pos.lat, pos.lon)
	}
	for _, cle := range clesSms { // un seul SMS par numéro et par arrêt
		if err := a.smsSuiteRetard(ctx, n, "alerte_maintenue", cle, *n.finEnr, sms); err != nil {
			log.Printf("navigation %s : SMS de l'alerte maintenue : %v", n.id, err)
		}
	}
	a.notifierRetard(tels, n.id, func(l string) (string, string) { return titre(l) + " — " + d.bateau.Nom, texte(l, false) })
	return nil
}
