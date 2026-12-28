package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Notifications push des amis (RG-IOS-06, RG-AND-08, D-44, D-84, D-86,
// D-92) : alerte SOS (en plus de l'e-mail), début et fin de navigation,
// nouvelle photo, position en retard. Firebase Cloud Messaging pour Android,
// APNs pour l'iPhone. L'ami peut désactiver chaque type, sauf le SOS
// (préférences `push` du profil). Sans identifiants, rien n'est envoyé.

type envoiPush struct {
	fcm     *compteService
	urlFCM  string
	cle     *ecdsa.PrivateKey
	cleID   string
	equipe  string
	bundle  string
	urlAPNs string
	client  *http.Client

	mu        sync.Mutex
	jetonAPNs string
	jetonLe   time.Time

	// vapid : clé des notifications Web Push (webpush.go) ; adresse :
	// adresse publique de l'Application web, pour le lien de la notification.
	vapid   *cleVapid
	adresse string

	// synchrone : essais, envoi avant la réponse.
	synchrone bool
}

func nouvelEnvoiPush(cfg config) *envoiPush {
	p := &envoiPush{
		urlFCM:  "https://fcm.googleapis.com",
		cleID:   cfg.APNsCleID,
		equipe:  cfg.APNsEquipe,
		bundle:  cfg.AppleBundle,
		urlAPNs: "https://api.push.apple.com",
		client:  &http.Client{Timeout: 15 * time.Second},
	}
	if cfg.APNsSandbox {
		p.urlAPNs = "https://api.sandbox.push.apple.com"
	}
	var err error
	if p.fcm, err = lireCompteService(cfg.FCMCompte); err != nil {
		log.Printf("notifications push Android désactivées : %v", err)
	}
	if p.cle, err = lireCleP8(cfg.APNsCle); err != nil {
		log.Printf("notifications push iPhone désactivées : %v", err)
	}
	if p.vapid, err = lireCleVapid(cfg.VapidPrivee, cfg.VapidSujet); err != nil {
		log.Printf("notifications Web Push désactivées : %v", err)
	}
	p.adresse = cfg.AdressePublique
	return p
}

func (p *envoiPush) actif() bool {
	return p != nil && (p.fcm != nil || (p.cle != nil && p.cleID != "" && p.equipe != "") || p.vapid != nil)
}

// messagePush : contenu d'une notification ; type et navigation servent à
// ouvrir la navigation dans l'application (RG-AND-09).
type messagePush struct {
	Titre, Texte, Type, NavigationID string
}

// errJetonPerime : jeton refusé par FCM ou APNs (application désinstallée) ;
// il est oublié.
var errJetonPerime = fmt.Errorf("jeton push périmé")

func (p *envoiPush) envoyer(ctx context.Context, plateforme, jeton string, m messagePush) error {
	switch plateforme {
	case "android":
		return p.envoyerFCM(ctx, jeton, m)
	case "ios":
		return p.envoyerAPNs(ctx, jeton, m)
	case "web":
		return p.envoyerWebPush(ctx, jeton, m)
	}
	return nil
}

func (p *envoiPush) poster(req *http.Request) (int, []byte, error) {
	rep, err := p.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer rep.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(rep.Body, 1<<16))
	return rep.StatusCode, b, nil
}

func (p *envoiPush) envoyerFCM(ctx context.Context, jeton string, m messagePush) error {
	if p.fcm == nil {
		return nil
	}
	acces, err := p.fcm.jeton(ctx, "https://www.googleapis.com/auth/firebase.messaging")
	if err != nil {
		return err
	}
	priorite := "normal"
	if m.Type == "sos" || m.Type == "quota" || m.Type == typeNavigationLongue { // sans délai, même téléphone en veille
		priorite = "high"
	}
	corps, _ := json.Marshal(map[string]any{"message": map[string]any{
		"token":        jeton,
		"notification": map[string]string{"title": m.Titre, "body": m.Texte},
		"data":         map[string]string{"type": m.Type, "navigationId": m.NavigationID},
		"android":      map[string]any{"priority": priorite},
	}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		p.urlFCM+"/v1/projects/"+url.PathEscape(p.fcm.Projet)+"/messages:send", bytes.NewReader(corps))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+acces)
	req.Header.Set("Content-Type", "application/json")
	code, b, err := p.poster(req)
	if err != nil {
		return err
	}
	if code == http.StatusNotFound || (code == http.StatusBadRequest && bytes.Contains(b, []byte("UNREGISTERED"))) {
		return errJetonPerime
	}
	if code/100 != 2 {
		return fmt.Errorf("FCM : %d %s", code, b)
	}
	return nil
}

// jetonFournisseur : JWT ES256 d'APNs, renouvelé toutes les 50 minutes
// (Apple le refuse au-delà d'une heure).
func (p *envoiPush) jetonFournisseur() (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.jetonAPNs != "" && time.Since(p.jetonLe) < 50*time.Minute {
		return p.jetonAPNs, nil
	}
	t := time.Now()
	j, err := jwtSigne(map[string]any{"alg": "ES256", "kid": p.cleID}, map[string]any{"iss": p.equipe, "iat": t.Unix()}, p.cle)
	if err != nil {
		return "", err
	}
	p.jetonAPNs, p.jetonLe = j, t
	return j, nil
}

func (p *envoiPush) envoyerAPNs(ctx context.Context, jeton string, m messagePush) error {
	if p.cle == nil || p.cleID == "" || p.equipe == "" {
		return nil
	}
	fournisseur, err := p.jetonFournisseur()
	if err != nil {
		return err
	}
	aps := map[string]any{"alert": map[string]string{"title": m.Titre, "body": m.Texte}, "sound": "default"}
	if m.Type == "sos" || m.Type == typeNavigationLongue {
		aps["interruption-level"] = "time-sensitive"
	}
	corps, _ := json.Marshal(map[string]any{"aps": aps, "type": m.Type, "navigationId": m.NavigationID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.urlAPNs+"/3/device/"+url.PathEscape(jeton), bytes.NewReader(corps))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "bearer "+fournisseur)
	req.Header.Set("apns-topic", p.bundle)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")
	code, b, err := p.poster(req)
	if err != nil {
		return err
	}
	if code == http.StatusGone || (code == http.StatusBadRequest && bytes.Contains(b, []byte("BadDeviceToken"))) {
		return errJetonPerime
	}
	if code/100 != 2 {
		return fmt.Errorf("APNs : %d %s", code, b)
	}
	return nil
}

// colonnePush : préférence du profil pour chaque type ; le SOS ne se
// désactive pas, ni l'alerte de retard (RG-IOS-06, D-218).
var colonnePush = map[string]string{
	"debut":              "u.push_debut",
	"fin":                "u.push_fin",
	"reprise":            "u.push_fin", // réponse reçue après un arrêt sans réponse (RG-NAV-87)
	"photo":              "u.push_photo",
	"tout_va_bien":       "u.push_tout_va_bien",       // Fil de Route (RG-SOR-05), désactivable par l'ami
	"position_en_retard": "u.push_position_en_retard", // plus envoyée : remplacée par l'alerte de retard (D-217)
	"retard":             "true",                      // alerte de retard, non désactivable (RG-NOT-09, D-218)
	"sos":                "true",
}

// notifier : notification [typ] aux amis d'une navigation (ou, hors
// navigation, aux amis de périmètre navigateur, RG-SOS-15), sur chacun
// de leurs téléphones, sans les personnes décochées « E-mail » au démarrage
// (RG-NAV-25), sauf pour le SOS et l'alerte de retard, qui partent à tous
// les amis (D-298, D-301). Lancé sans faire attendre l'appelant.
func (a *app) notifier(navigateur string, navigation *string, typ string, texte func(langue string) (string, string)) {
	a.notifierVers(navigateur, navigation, navigation, typ, texte)
}

// notifierVers : comme notifier, la notification ouvrant la navigation
// [ouvre] (SOS hors navigation : dernière navigation du bateau, RG-SMS-09,
// D-419) ; [navigation] choisit les destinataires.
func (a *app) notifierVers(navigateur string, navigation, ouvre *string, typ string, texte func(langue string) (string, string)) {
	if !a.push.actif() {
		return
	}
	envoi := func() {
		ctx, fin := context.WithTimeout(context.Background(), time.Minute)
		defer fin()
		dests, err := a.telephonesANotifier(ctx, navigateur, navigation, typ)
		if err == nil {
			a.notifierTelephones(ctx, dests, ouvre, typ, texte)
		} else {
			log.Printf("notifications push %s : %v", typ, err)
		}
	}
	if a.push.synchrone {
		envoi()
	} else {
		go envoi()
	}
}

func (a *app) notifierMaintenant(ctx context.Context, navigateur string, navigation *string, typ string,
	texte func(langue string) (string, string)) error {
	dests, err := a.telephonesANotifier(ctx, navigateur, navigation, typ)
	if err != nil {
		return err
	}
	a.notifierTelephones(ctx, dests, navigation, typ, texte)
	return nil
}

// telephonePush : téléphone à notifier, compte destinataire et sa langue.
type telephonePush struct{ id, plateforme, jeton, langue, compte string }

func lireTelephonePush(l pgx.CollectableRow) (telephonePush, error) {
	var d telephonePush
	err := l.Scan(&d.id, &d.plateforme, &d.jeton, &d.langue, &d.compte)
	return d, err
}

// telephonesANotifier : téléphones des amis qui reçoivent la notification
// [typ] (notifier).
func (a *app) telephonesANotifier(ctx context.Context, navigateur string, navigation *string, typ string) ([]telephonePush, error) {
	col, ok := colonnePush[typ]
	if !ok {
		return nil, fmt.Errorf("type inconnu %q", typ)
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT DISTINCT ap.id, ap.plateforme, ap.jeton_push, u.langue, u.id::text
		FROM acces ac JOIN utilisateurs u ON u.id = ac.ami_id JOIN (`+appareilsPush+`) ap ON ap.utilisateur_id = u.id
		WHERE ac.navigateur_id = $1 AND u.id <> $1 AND coalesce(ap.jeton_push, '') <> '' AND `+col+`
		AND (ac.perimetre = 'navigateur' OR ($2::uuid IS NOT NULL AND ac.navigation_id = $2::uuid))
		AND NOT EXISTS (SELECT 1 FROM retraits_navigation r WHERE r.navigation_id = $2::uuid AND r.ami_id = u.id)
		AND ($2::uuid IS NULL OR $3 IN ('sos', 'retard') OR ac.contact_id IS NULL OR NOT EXISTS (SELECT 1 FROM navigations n
			WHERE n.id = $2::uuid AND n.personnes_alertees IS NOT NULL AND NOT ac.contact_id = ANY(n.personnes_alertees)
			AND ac.accorde_le <= n.creee_le))`, navigateur, navigation, typ)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, lireTelephonePush)
}

// notifierTelephones : envoi à ces téléphones ; un jeton périmé est oublié.
func (a *app) notifierTelephones(ctx context.Context, dests []telephonePush, navigation *string, typ string,
	texte func(langue string) (string, string)) {
	nav := ""
	if navigation != nil {
		nav = *navigation
	}
	envoyes := map[telephonePush]bool{} // un seul envoi par téléphone et langue
	for _, d := range dests {
		d.compte = ""
		if envoyes[d] {
			continue
		}
		envoyes[d] = true
		titre, corps := texte(d.langue)
		err := a.push.envoyer(ctx, d.plateforme, d.jeton, messagePush{titre, corps, typ, nav})
		if err == errJetonPerime {
			a.oublierJetonPush(ctx, d.plateforme, d.id, d.jeton)
		} else if err != nil {
			log.Printf("notification push %s vers %s : %v", typ, d.id, err)
		}
	}
}

// infosPush : nom du navigateur, du bateau et de la navigation, et décalage
// horaire du téléphone (RG-PRM-07), pour les textes.
func (a *app) infosPush(ctx context.Context, navigation string) (navigateur, nomNav, bateau, nomNavigateur string, decalage *int, err error) {
	err = a.b.pool.QueryRow(ctx, `SELECT n.navigateur_id, n.nom, b.nom, u.nom, n.decalage_minutes FROM navigations n
		JOIN bateaux b ON b.id = n.bateau_id JOIN utilisateurs u ON u.id = n.navigateur_id WHERE n.id = $1`, navigation).
		Scan(&navigateur, &nomNav, &bateau, &nomNavigateur, &decalage)
	return
}

// notifierNavigation : début, fin ou nouvelle photo d'une navigation, avec
// l'heure de l'événement (RG-PRM-07).
func (a *app) notifierNavigation(ctx context.Context, navigation, typ string, heure time.Time) {
	if !a.push.actif() {
		return
	}
	navigateur, nomNav, bateau, qui, decalage, err := a.infosPush(ctx, navigation)
	if err != nil {
		log.Printf("notification push %s : %v", typ, err)
		return
	}
	h := heureEnvoyee(heure, decalage, false)
	var arret, sortie bool // arrêt sans réponse (RG-NAV-87)
	if typ == "fin" || typ == "reprise" {
		n, err := a.navigation(ctx, a.b.pool, navigation)
		if err != nil {
			log.Printf("notification push %s : %v", typ, err)
			return
		}
		arret, sortie = n.arretSansReponse(), esFilDeRoute(ctx, a.b.pool, n.bateau)
	}
	a.notifier(navigateur, &navigation, typ, func(l string) (string, string) {
		if arret {
			return titreArretSansReponse(l) + " — " + bateau, phraseArretSansReponse(l, qui, h, sortie)
		}
		switch typ {
		case "reprise":
			return nomNav, phraseReprise(l, qui, sortie)
		case "debut":
			return enLangue(l, qui+" a démarré une navigation", qui+" has started a trip", qui+" ha iniciado una navegación", qui+" ha iniziato una navigazione", qui+" hat einen Törn gestartet"), nomNav + " · " + bateau + " · " + h
		case "fin":
			return enLangue(l, qui+" a terminé sa navigation", qui+" has ended the trip", qui+" ha terminado su navegación", qui+" ha terminato la navigazione", qui+" hat den Törn beendet"), nomNav + " · " + bateau + " · " + h
		case "photo":
			return enLangue(l, "Nouvelle photo", "New photo"), nomNav + " · " + qui + " · " + h
		case "tout_va_bien": // sortie de Fil de Route : sans « navigation » ni « bateau » (RG-SOR-05)
			return qui + " : " + enLangue(l, "Tout va bien", "All is well", "Todo va bien", "Tutto bene", "Alles in Ordnung"), nomNav + " · " + h
		}
		return nomNav, bateau
	})
}

// navigationOuverteSos : navigation qu'ouvre la notification d'un SOS : la
// sienne, sinon (SOS hors navigation) la dernière navigation du bateau,
// comme le lien de ses SMS et e-mails (RG-SMS-09, D-419).
func (a *app) navigationOuverteSos(ctx context.Context, alerte string, navigation *string) *string {
	if navigation != nil {
		return navigation
	}
	var der string
	if err := a.b.pool.QueryRow(ctx, `SELECT n.id::text FROM navigations n JOIN alertes_sos al ON al.bateau_id = n.bateau_id
		WHERE al.id = $1 AND n.supprimee_le IS NULL ORDER BY n.debut DESC LIMIT 1`, alerte).Scan(&der); err != nil {
		return nil
	}
	return &der
}

// notifierSos : alerte SOS, en plus de l'e-mail (RG-IOS-06, RG-AND-08).
func (a *app) notifierSos(ctx context.Context, alerte string) {
	if !a.push.actif() {
		return
	}
	var navigateur, bateau, qui string
	var navigation, probleme *string
	var heure time.Time
	var decalage *int
	if err := a.b.pool.QueryRow(ctx, `SELECT al.navigateur_id, al.navigation_id::text, b.nom, u.nom, al.probleme,
		al.heure_declenchement, al.decalage_minutes
		FROM alertes_sos al JOIN bateaux b ON b.id = al.bateau_id JOIN utilisateurs u ON u.id = al.navigateur_id
		WHERE al.id = $1`, alerte).Scan(&navigateur, &navigation, &bateau, &qui, &probleme, &heure, &decalage); err != nil {
		log.Printf("notification push SOS : %v", err)
		return
	}
	a.notifierVers(navigateur, navigation, a.navigationOuverteSos(ctx, alerte, navigation), "sos", func(l string) (string, string) {
		h := heureEnvoyee(heure, decalage, false)
		t := enLangue(l, qui+" a déclenché une alerte SOS à "+h+".", qui+" raised an SOS alert at "+h+".", qui+" ha activado una alerta SOS a las "+h+".", qui+" ha lanciato un allarme SOS alle "+h+".", qui+" hat um "+h+" einen SOS-Alarm ausgelöst.")
		if probleme != nil && *probleme != "" {
			t += " " + *probleme
		}
		return "SOS — " + bateau, t
	})
}

// notifierPositionSos : seconde alerte « Position du SOS » (RG-SOS-23,
// D-411) : position du GPS, ou choisie sur la carte (Web et applications),
// aux mêmes amis que la notification SOS.
func (a *app) notifierPositionSos(ctx context.Context, alerte string) {
	if !a.push.actif() {
		return
	}
	var navigateur, bateau, qui string
	var navigation *string
	var heure time.Time
	var decalage *int
	var choisie bool
	if err := a.b.pool.QueryRow(ctx, `SELECT al.navigateur_id, al.navigation_id::text, b.nom, u.nom, coalesce(al.heure_position, al.heure_declenchement),
		al.decalage_minutes, al.position_choisie
		FROM alertes_sos al JOIN bateaux b ON b.id = al.bateau_id JOIN utilisateurs u ON u.id = al.navigateur_id
		WHERE al.id = $1`, alerte).Scan(&navigateur, &navigation, &bateau, &qui, &heure, &decalage, &choisie); err != nil {
		log.Printf("notification push « Position du SOS » : %v", err)
		return
	}
	a.notifierVers(navigateur, navigation, a.navigationOuverteSos(ctx, alerte, navigation), "sos", func(l string) (string, string) {
		h := heureEnvoyee(heure, decalage, false)
		if choisie {
			return "SOS — " + bateau, enLangue(l, "Position de l'alerte SOS de "+qui+" à "+h, "Position of "+qui+"'s SOS alert at "+h,
				"Posición de la alerta SOS de "+qui+" a las "+h, "Posizione dell'allarme SOS di "+qui+" alle "+h, "Position des SOS-Alarms von "+qui+" um "+h) +
				suffixeChoisie(l, true) + "."
		}
		return "SOS — " + bateau, enLangue(l, "Position GPS de l'alerte SOS de "+qui+" à "+h+".", "GPS position of "+qui+"'s SOS alert at "+h+".",
			"Posición GPS de la alerta SOS de "+qui+" a las "+h+".", "Posizione GPS dell'allarme SOS di "+qui+" alle "+h+".", "GPS-Position des SOS-Alarms von "+qui+" um "+h+".")
	})
}

// notifierUtilisateur : notification sur chacun des téléphones d'un
// utilisateur (avis de purge d'un compte par défaut, RG-CPT-25 ; avis de
// clôture automatique au navigateur, RG-ECO-05), non désactivable.
func (a *app) notifierUtilisateur(ctx context.Context, utilisateur string, m messagePush) error {
	if !a.push.actif() {
		return nil
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT id, plateforme, jeton_push FROM (`+appareilsPush+`) ap
		WHERE utilisateur_id = $1 AND coalesce(jeton_push, '') <> ''`, utilisateur)
	if err != nil {
		return err
	}
	type dest struct{ id, plateforme, jeton string }
	dests, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (dest, error) {
		var d dest
		err := l.Scan(&d.id, &d.plateforme, &d.jeton)
		return d, err
	})
	if err != nil {
		return err
	}
	for _, d := range dests {
		if err := a.push.envoyer(ctx, d.plateforme, d.jeton, m); err == errJetonPerime {
			a.oublierJetonPush(ctx, d.plateforme, d.id, d.jeton)
		} else if err != nil {
			log.Printf("notification push %s vers %s : %v", m.Type, d.id, err)
		}
	}
	return nil
}

// appareilsPush : téléphones et navigateurs Internet abonnés aux
// notifications Web Push (plateforme « web », jeton : abonnement, webpush.go)
// à notifier (RG-BAT-08) : la fiche du dernier compte connecté (les comptes
// déconnectés passant derrière les autres), et celle d'un compte qui a une
// navigation en cours sur ce téléphone (démarrée ou rejointe). Un navigateur
// Internet n'est pas lié à une navigation : toute navigation en cours du
// compte compte ; un compte qui y a désactivé les notifications est ignoré.
const appareilsPush = `SELECT id::text AS id, plateforme, jeton_push, utilisateur_id FROM appareils f
	WHERE NOT EXISTS (SELECT 1 FROM appareils x WHERE x.id = f.id
		AND (NOT x.quitte, x.connecte_le, x.utilisateur_id) > (NOT f.quitte, f.connecte_le, f.utilisateur_id))
	OR EXISTS (SELECT 1 FROM navigations n WHERE n.navigateur_id = f.utilisateur_id AND n.fin_enregistree IS NULL
		AND n.supprimee_le IS NULL AND (n.appareil_id = f.id
		OR EXISTS (SELECT 1 FROM navigations_rejointes r WHERE r.navigation_id = n.id AND r.appareil_id = f.id)))
	UNION ALL SELECT endpoint, 'web', endpoint || chr(10) || p256dh || chr(10) || auth, utilisateur_id FROM abonnements_web_push w
	WHERE NOT w.desactive AND (NOT EXISTS (SELECT 1 FROM abonnements_web_push x WHERE x.endpoint = w.endpoint AND NOT x.desactive
		AND (NOT x.quitte, x.connecte_le, x.utilisateur_id) > (NOT w.quitte, w.connecte_le, w.utilisateur_id))
	OR EXISTS (SELECT 1 FROM navigations n WHERE n.navigateur_id = w.utilisateur_id AND n.fin_enregistree IS NULL
		AND n.supprimee_le IS NULL))`

// oublierJetonPush : jeton refusé (application désinstallée, abonnement
// du navigateur Internet retiré).
func (a *app) oublierJetonPush(ctx context.Context, plateforme, id, jeton string) {
	if plateforme == "web" {
		_, _ = a.b.pool.Exec(ctx, "DELETE FROM abonnements_web_push WHERE endpoint = $1", id)
		return
	}
	_, _ = a.b.pool.Exec(ctx, "UPDATE appareils SET jeton_push = NULL WHERE id = $1 AND jeton_push = $2", id, jeton)
}
