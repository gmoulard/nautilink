package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// app : état partagé par l'API (/api/v1/…) et l'Application web.
type app struct {
	cfg           config
	b             *base
	charge        *portillon // file d'attente de l'entrée (TODO-4.84)
	toursSautes   int        // tâches de fond différées de suite (TODO-4.88)
	pdfs          *pdfGarde  // PDF bornés et gardés (TODO-4.86)
	envoyer       func(a string, copie []string, sujet, texte, html, desab string) error
	mailSynchrone bool // tests : e-mails envoyés avant la réponse
	// verifSMTP : vérification d'un serveur d'envoi (RG-ADM-11) ; remplacée
	// par les essais.
	verifSMTP func(reglageSMTP) error

	limConnexionEmail *limiteur
	limConnexionIP    *limiteur
	limInscription    *limiteur
	limParDefaut      *limiteur // RG-CPT-18 : créations de comptes par défaut par IP
	limEnvoi          *limiteur
	limSitesMeteo     *limiteur // RG-NAV-45 : sites météo vérifiés par compte
	limEchecs         *limiteur // échecs de connexion signalés par le téléphone, par IP

	verificateurs map[string]*verificateurIdentite

	// Connexion par Google et par Apple depuis l'Application web (web_identites.go).
	fournisseursWeb map[string]*fournisseurWeb
	attentesOIDC    attentesOIDC

	// maintenant : horloge du serveur (quota, clôture automatique, corbeille) ;
	// remplacée dans les essais.
	maintenant func() time.Time

	// hits : requêtes de chaque compte, comptées en mémoire par jour et
	// écrites chaque minute (activite.go, RG-ADM-12).
	hits *compteurHits

	// Achats intégrés et notifications push (achats.go, push.go) : services
	// externes, adresses remplacées dans les essais.
	achats *achatsIntegres
	stripe *stripe
	push   *envoiPush
	meteo  *meteoFrance // météo des navigations (meteo.go)
	eau    *serviceEau  // température de l'eau (temperature_eau.go)
	// Dernière demande au service de mise à jour (mise_a_jour.go, D-292).
	miseAJour etatMiseAJour
	dalles    *fournisseurDalles // fond de carte du PDF (dalles.go)
	trousLe   time.Time          // dernier recomptage des trous de réseau (couverture_trous.go)
	couv      *couvertures       // couverture du réseau mobile (couverture.go) ; nil : pas de carte

	// Route à la voile (route_voile_api.go, RG-NAV-89) : côtes et calculs
	// simultanés.
	cotes       *serviceCotes
	placesRoute chan struct{}

	// Vérification des sites météo (sites_meteo.go), remplacé dans les essais.
	clientSites *http.Client

	// Consommation du système (systeme.go) : sources remplacées dans les essais.
	systeme *mesureurSysteme
}

func nouvelleApp(cfg config, b *base) *app {
	if cfg.CleSecrets != "" { // D-437
		c, err := nouveauChiffreur(cfg.CleSecrets)
		if err != nil {
			log.Fatal(err)
		}
		coffreSecrets = c
	}
	a := &app{
		cfg: cfg, b: b, pdfs: nouveauPDFGarde(),
		// Protection contre les essais répétés : 5 mots de passe faux par
		// compte ou 20 par adresse IP en 15 minutes ; 10 inscriptions par
		// adresse IP par heure ; 5 e-mails de vérification par compte par heure.
		limConnexionEmail: nouveauLimiteurBlocage(3, 15*time.Minute, time.Minute),
		limConnexionIP:    nouveauLimiteur(20, 15*time.Minute),
		limInscription:    nouveauLimiteur(10, time.Hour),
		limParDefaut:      nouveauLimiteur(maxCreationsParDefautParIP, 24*time.Hour),
		limEnvoi:          nouveauLimiteur(5, time.Hour),
		limEchecs:         nouveauLimiteur(30, time.Hour),
		limSitesMeteo:     nouveauLimiteur(10, time.Hour),
		clientSites:       clientSitesMeteo(),
		verificateurs:     nouveauxVerificateurs(cfg),
		fournisseursWeb:   fournisseursWebDe(cfg),
		maintenant:        time.Now,
		systeme:           nouveauMesureur(),
		hits:              &compteurHits{},
	}
	// Serveur d'envoi de l'espace administrateur, sinon les variables (D-205).
	a.envoyer = func(dest string, copie []string, sujet, texte, html, desab string) error {
		return envoyerSMTP(a.reglageSMTPEnService(), dest, copie, sujet, texte, html, desab)
	}
	a.verifSMTP = verifierSMTP
	a.achats = nouveauxAchats(cfg)
	a.stripe = nouveauStripe(cfg)
	a.push = nouvelEnvoiPush(cfg)
	a.meteo = nouvelleMeteoFrance(cfg)
	a.eau = nouveauServiceEau(cfg)
	if b != nil && b.pool != nil {
		a.meteo.cache = cacheMeteoBase{b} // D-374 : cache gardé en base
	}
	a.dalles = nouveauxDalles()
	if b != nil && b.pool != nil {
		a.dalles.cache = cacheDallesBase{b} // D-424 : dalles gardées en base
	}
	a.cotes = nouvellesCotes(cfg.Overpass, &cacheCotesMemoire{})
	if b != nil && b.pool != nil {
		a.cotes.cache = cacheCotesBase{b}
	}
	a.placesRoute = make(chan struct{}, 2)
	if c, err := chargerCouvertures(cfg.Couverture); err != nil {
		log.Printf("couverture du réseau mobile : %v", err)
		a.couv = c
	} else if c != nil {
		if !c.sansCarte() {
			log.Print(c.enService())
		}
		a.couv = c
	}
	return a
}

// courriel : envoie un e-mail sans bateau (invitation, nouvel accès,
// confirmation d'adresse, mot de passe oublié…) sans faire attendre la
// réponse, par la file des e-mails (file_emails.go) : réessayé chaque
// minute pendant 24 heures si le serveur d'envoi refuse ou ne répond pas
// (RG-NOT-08). Chaque envoi est inscrit dans les journaux techniques
// (TODO-4.22). Présentation de RG-NOT-10 : fond bleu, texte en gras, un
// paragraphe par bloc séparé d'une ligne vide, langue [l].
func (a *app) courriel(dest, l, sujet, texte string) {
	a.envoyerMessage(dest, sujet, messageNL{langue: l, gras: strings.Split(strings.TrimSpace(texte), "\n\n")})
}

// courrielEssentiel : e-mail demandé par la personne elle-même (confirmation
// d'adresse, mot de passe oublié) : envoyé même à une adresse désabonnée,
// sans lien « Se désabonner » (RG-NOT-12).
func (a *app) courrielEssentiel(dest, l, sujet, texte string) {
	a.envoyerMessage(dest, sujet, messageNL{langue: l, gras: strings.Split(strings.TrimSpace(texte), "\n\n"), essentiel: true})
}

// adressePublique : base des liens envoyés par e-mail (chemin compris).
func (a *app) adressePublique(r *http.Request) string {
	if a.cfg.AdressePublique != "" {
		return a.cfg.AdressePublique
	}
	schema := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		schema = "https"
	}
	return schema + "://" + r.Host + a.cfg.Chemin
}

// ------------------------------------------------------------------ erreurs

// erreurAPI : erreur rendue au client, avec un code stable (schéma Erreur
// de docs/api/openapi.yaml).
type erreurAPI struct {
	statut  int
	code    string
	message string
	attente time.Duration
}

func (e *erreurAPI) Error() string { return e.message }

func errInvalide(msg string) error {
	return &erreurAPI{http.StatusUnprocessableEntity, "invalide", msg, 0}
}
func errIntrouvable() error {
	return &erreurAPI{http.StatusNotFound, "introuvable", "Introuvable.", 0}
}
func errInterdit(code, msg string) error { return &erreurAPI{http.StatusForbidden, code, msg, 0} }
func errNonAuthentifie() error {
	return &erreurAPI{http.StatusUnauthorized, "non_authentifie", "Connectez-vous pour continuer.", 0}
}
func errTropDEssais(attente time.Duration) error {
	msg := "Trop d'essais. Réessayez dans 1 minute."
	if n := int(attente.Minutes()) + 1; n > 1 {
		msg = fmt.Sprintf("Trop d'essais. Réessayez dans %d minutes.", n)
	}
	return &erreurAPI{http.StatusTooManyRequests, "trop_d_essais", msg, attente}
}

var errIndisponible = &erreurAPI{http.StatusServiceUnavailable, "service_indisponible",
	"Le service est momentanément indisponible. Réessayez dans quelques minutes.", 0}

// enErreurAPI : toute autre erreur devient une erreur interne, inscrite
// dans les journaux techniques sans être montrée.
func enErreurAPI(err error) *erreurAPI {
	var e *erreurAPI
	if errors.As(err, &e) {
		return e
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return errIntrouvable().(*erreurAPI)
	}
	if errors.Is(err, context.DeadlineExceeded) { // base saturée : connexion non obtenue à temps (TODO-4.88)
		return &erreurAPI{http.StatusServiceUnavailable, "service_charge", "Serveur très chargé : réessayez dans quelques secondes.", time.Duration(chargeReessai) * time.Second}
	}
	log.Printf("erreur interne : %v", err)
	return &erreurAPI{http.StatusInternalServerError, "erreur_interne", "Erreur interne. Réessayez plus tard.", 0}
}

// ------------------------------------------------------------------ JSON

func ecrireJSON(w http.ResponseWriter, statut int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(statut)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func ecrireErreurJSON(w http.ResponseWriter, err error) {
	e := enErreurAPI(err)
	if e.attente > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(e.attente.Seconds())+1))
	}
	corps := map[string]string{"code": e.code, "message": e.message}
	ecrireJSON(w, e.statut, corps)
}

func lireJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		return errInvalide("Corps de la requête illisible.")
	}
	return nil
}

// champs : corps d'une modification partielle (PATCH) ; seuls les champs
// présents sont modifiés, la dernière modification reçue l'emporte, champ
// par champ (RG-COM-04).
type champs map[string]json.RawMessage

func (c champs) a(nom string) bool { _, ok := c[nom]; return ok }

func (c champs) lire(nom string, v any) error {
	if err := json.Unmarshal(c[nom], v); err != nil {
		return errInvalide("Champ « " + nom + " » invalide.")
	}
	return nil
}

// ------------------------------------------------------------------ sessions

// session : session ouverte, avec son utilisateur.
type session struct {
	id          string
	utilisateur string
	support     string // "mobile" ou "web"
	parCookie   bool
	persistante bool // Application web : « Rester connecté » coché (D-160)
}

const (
	nomCookie         = "nautilink_session"
	dureeSansUsage    = 90 * 24 * time.Hour // applications mobiles et Application web, RG-CPT-08, D-412
	dureeSansUsageWeb = dureeSansUsage      // Application web, RG-CPT-08, D-412 (TODO-6.83)
)

// jetonDe : jeton porteur (applications mobiles) ou cookie (Application web).
func jetonDe(r *http.Request) (string, bool) {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(h[7:]), false
	}
	if c, err := r.Cookie(nomCookie); err == nil && c.Value != "" {
		return c.Value, true
	}
	return "", false
}

// sessionDe : session de la requête, ou nil. Une session des applications
// mobiles expire après 90 jours sans usage, jamais sur un téléphone
// qui a une navigation en cours ; une session de l'Application web de même,
// jamais pendant une navigation en cours du compte (RG-CPT-08, D-412). Chaque
// usage repousse l'expiration.
func (a *app) sessionDe(ctx context.Context, r *http.Request) (*session, error) {
	jeton, parCookie := jetonDe(r)
	if jeton == "" || !a.b.prete() {
		return nil, nil
	}
	s := &session{parCookie: parCookie}
	var derniere time.Time
	var appareil *string
	var parDefaut bool
	err := a.b.pool.QueryRow(ctx, `SELECT s.id, s.utilisateur_id, s.support, s.persistante, s.appareil_id, s.derniere_utilisation, u.par_defaut
		FROM sessions s JOIN utilisateurs u ON u.id = s.utilisateur_id WHERE s.jeton_acces = $1`, empreinte(jeton)).Scan(&s.id, &s.utilisateur, &s.support, &s.persistante, &appareil, &derniere, &parDefaut)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	duree := dureeSansUsage
	if s.support != "mobile" {
		duree = dureeSansUsageWeb
	}
	if !parDefaut && time.Since(derniere) > duree && !(appareil != nil && a.navigationEnCoursSurAppareil(ctx, *appareil)) &&
		!(s.support != "mobile" && a.navigationEnCoursDuCompte(ctx, s.utilisateur)) {
		_, err := a.b.pool.Exec(ctx, "DELETE FROM sessions WHERE id = $1", s.id)
		a.noterActionServeur(ctx, s.utilisateur, "Session expirée") // RG-ADM-12, D-222
		return nil, err
	}
	a.hits.noter(s.utilisateur, a.maintenant()) // RG-ADM-12
	if time.Since(derniere) > time.Minute {
		if _, err := a.b.pool.Exec(ctx, "UPDATE sessions SET derniere_utilisation = now() WHERE id = $1", s.id); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// navigationEnCoursSurAppareil : vrai si une navigation est en cours sur ce
// téléphone (RG-CPT-08).
func (a *app) navigationEnCoursSurAppareil(ctx context.Context, appareil string) bool {
	var ok bool
	_ = a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM navigations WHERE appareil_id = $1 AND fin_enregistree IS NULL)",
		appareil).Scan(&ok)
	return ok
}

// navigationEnCoursDuCompte : vrai si le compte mène une navigation en
// cours (session de l'Application web, RG-CPT-08).
func (a *app) navigationEnCoursDuCompte(ctx context.Context, utilisateur string) bool {
	var ok bool
	_ = a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM navigations WHERE navigateur_id = $1 AND fin_enregistree IS NULL AND supprimee_le IS NULL)",
		utilisateur).Scan(&ok)
	return ok
}

// ouvrirSession : crée une session et rend le jeton d'accès et celui de
// renouvellement (ce dernier pour les applications mobiles seulement).
// persistante : « Rester connecté » coché sur l'Application web (D-160).
func (a *app) ouvrirSession(ctx context.Context, utilisateur, support string, persistante bool) (acces, renouvellement string, err error) {
	acces = nouveauJeton()
	var empRenouv []byte
	if support == "mobile" {
		renouvellement = nouveauJeton()
		empRenouv = empreinte(renouvellement)
	}
	var id string
	if err = a.b.pool.QueryRow(ctx, `INSERT INTO sessions (utilisateur_id, jeton_acces, jeton_renouvellement, support, persistante)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, utilisateur, empreinte(acces), empRenouv, support, persistante).Scan(&id); err != nil {
		return "", "", err
	}
	return acces, renouvellement, a.noterConnexion(ctx, &session{id: id, utilisateur: utilisateur, support: support})
}

type sessionJSON struct {
	JetonAcces          string    `json:"jetonAcces"`
	JetonRenouvellement string    `json:"jetonRenouvellement,omitempty"`
	ExpireLe            time.Time `json:"expireLe"`
}

func nouvelleSessionJSON(acces, renouvellement string) sessionJSON {
	return sessionJSON{acces, renouvellement, time.Now().Add(dureeSansUsage).UTC().Truncate(time.Second)}
}

// poserCookie : cookie de l'Application web, prolongé à chaque page.
// « Rester connecté » coché : cookie persistant de 90 jours, qui survit à la
// fermeture du navigateur Internet ; décoché : cookie de session, sans date
// d'expiration (RG-CPT-08, D-160).
func (a *app) poserCookie(w http.ResponseWriter, jeton string, persistante bool) {
	http.SetCookie(w, &http.Cookie{Name: nomCookie, Value: jeton, Path: a.cfg.Chemin + "/",
		MaxAge: maxAgeCookie(persistante, dureeSansUsageWeb), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

// maxAgeCookie : durée d'un cookie persistant, 0 pour un cookie de session
// (ni Max-Age ni Expires).
func maxAgeCookie(persistant bool, duree time.Duration) int {
	if persistant {
		return int(duree.Seconds())
	}
	return 0
}

func (a *app) effacerCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: nomCookie, Value: "", Path: a.cfg.Chemin + "/",
		MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

// ------------------------------------------------------------------ API

// gestionnaire : opération de l'API ; s est nil pour une opération publique.
type gestionnaire func(w http.ResponseWriter, r *http.Request, s *session) error

// api : enveloppe commune des opérations : base prête, session exigée si
// connecte, refus des envois par cookie venus d'un autre site, erreurs en JSON.
func (a *app) api(connecte bool, g gestionnaire) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.b.prete() {
			ecrireErreurJSON(w, errIndisponible)
			return
		}
		s, err := a.sessionDe(r.Context(), r)
		if err != nil {
			ecrireErreurJSON(w, err)
			return
		}
		if connecte && s == nil {
			ecrireErreurJSON(w, errNonAuthentifie())
			return
		}
		if s != nil && s.parCookie && r.Method != http.MethodGet && memeOrigine(r) != nil {
			ecrireErreurJSON(w, errInterdit("interdit", "Requête refusée."))
			return
		}
		w, r, fin := a.suivreAction(w, r, s, false)
		defer fin()
		if err := g(w, r, s); err != nil {
			ecrireErreurJSON(w, err)
		}
	}
}
