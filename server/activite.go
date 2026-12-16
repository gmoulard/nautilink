package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Activité des comptes pour l'espace administrateur (RG-ADM-12, D-213) :
// dernière connexion, dernière activité, hits comptés par compte et par jour
// (gardés un an), actions métier de chaque compte (gardées 30 jours,
// RG-DON-02). Aucun détail des requêtes n'est gardé.

// ------------------------------------------------------------------ hits

type cleHit struct {
	utilisateur string
	jour        string // AAAA-MM-JJ, heure de Paris
}

// compteurHits : hits comptés en mémoire, écrits chaque minute par les
// tâches de fond (une écriture par compte actif et par minute au plus, et
// non une par requête).
type compteurHits struct {
	mu      sync.Mutex
	nombres map[cleHit]int
	dernier map[string]time.Time
}

// noter : une requête du compte (appel d'API ou page de l'Application web).
func (c *compteurHits) noter(utilisateur string, t time.Time) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.nombres == nil {
		c.nombres, c.dernier = map[cleHit]int{}, map[string]time.Time{}
	}
	c.nombres[cleHit{utilisateur, t.In(zoneParis()).Format(time.DateOnly)}]++
	if t.After(c.dernier[utilisateur]) {
		c.dernier[utilisateur] = t
	}
}

// vider : compteurs accumulés depuis le dernier appel.
func (c *compteurHits) vider() (map[cleHit]int, map[string]time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, d := c.nombres, c.dernier
	c.nombres, c.dernier = nil, nil
	return n, d
}

// enregistrerHits : ajoute les hits comptés en mémoire aux compteurs du jour
// et avance la dernière activité de chaque compte.
func (a *app) enregistrerHits(ctx context.Context) error {
	if a.hits == nil {
		return nil
	}
	nombres, derniers := a.hits.vider()
	var premiere error
	for k, n := range nombres {
		if _, err := a.b.pool.Exec(ctx, `INSERT INTO hits_jour (utilisateur_id, jour, nombre)
			SELECT $1, $2::date, $3 WHERE EXISTS (SELECT 1 FROM utilisateurs WHERE id = $1)
			ON CONFLICT (utilisateur_id, jour) DO UPDATE SET nombre = hits_jour.nombre + EXCLUDED.nombre`,
			k.utilisateur, k.jour, n); err != nil && premiere == nil {
			premiere = err
		}
	}
	for u, t := range derniers {
		if _, err := a.b.pool.Exec(ctx, `UPDATE utilisateurs SET derniere_activite = greatest(coalesce(derniere_activite, $2), $2)
			WHERE id = $1`, u, t); err != nil && premiere == nil {
			premiere = err
		}
	}
	return premiere
}

// purgerActivite : hits gardés un an, actions métier 30 jours (RG-DON-02).
func (a *app) purgerActivite(ctx context.Context) error {
	if _, err := a.b.pool.Exec(ctx, "DELETE FROM hits_jour WHERE jour < (now() AT TIME ZONE 'Europe/Paris')::date - interval '1 year'"); err != nil {
		return err
	}
	_, err := a.b.pool.Exec(ctx, "DELETE FROM actions_compte WHERE le < now() - interval '30 days'")
	return err
}

// ------------------------------------------------------------------ actions métier

type cleSessionContexte struct{}

func sessionDuContexte(ctx context.Context) *session {
	s, _ := ctx.Value(cleSessionContexte{}).(*session)
	return s
}

// noterAction : action métier du compte de la session de la requête, avec
// son support ; sans session (tâches du serveur), rien. Le support d'une
// session des applications mobiles est la plateforme de son téléphone,
// « mobile » tant qu'il n'est pas connu (complété à son enregistrement).
func (a *app) noterAction(ctx context.Context, action string) {
	if s := sessionDuContexte(ctx); s != nil {
		a.noterActionDe(ctx, s, action)
	}
}

func (a *app) noterActionDe(ctx context.Context, s *session, action string) {
	if _, err := a.b.pool.Exec(ctx, `INSERT INTO actions_compte (utilisateur_id, action, support, session_id)
		SELECT $1, $2, CASE WHEN $3 = 'mobile' THEN coalesce((SELECT ap.plateforme FROM sessions se
			JOIN appareils ap ON ap.id = se.appareil_id WHERE se.id = $4::uuid), 'mobile') ELSE $3 END, $4::uuid
		WHERE EXISTS (SELECT 1 FROM utilisateurs WHERE id = $1)`, s.utilisateur, action, s.support, s.id); err != nil {
		log.Printf("action « %s » : %v", action, err)
	}
}

// noterActionServeur : action faite par le serveur seul pour ce compte
// (clôture automatique, alerte de retard…), support « serveur » (D-222).
func (a *app) noterActionServeur(ctx context.Context, utilisateur, action string) {
	if _, err := a.b.pool.Exec(ctx, `INSERT INTO actions_compte (utilisateur_id, action, support)
		SELECT $1, $2, 'serveur' WHERE EXISTS (SELECT 1 FROM utilisateurs WHERE id = $1)`, utilisateur, action); err != nil {
		log.Printf("action « %s » : %v", action, err)
	}
}

// noterConnexion : ouverture de session (« Dernière connexion »).
func (a *app) noterConnexion(ctx context.Context, s *session) error {
	if _, err := a.b.pool.Exec(ctx, "UPDATE utilisateurs SET derniere_connexion = now() WHERE id = $1", s.utilisateur); err != nil {
		return err
	}
	a.noterActionDe(ctx, s, "Connexion")
	return nil
}

// actionsEvenement : événements du journal de bord notés comme actions
// (notes et photos) ; les positions ne le sont pas.
var actionsEvenement = map[string]string{
	"note":        "Note ajoutée",
	"photo":       "Photo ajoutée",
	"note_vocale": "Note vocale ajoutée",
	"incident":    "Incident - avarie ajouté",
	"ajout":       "Ajout au journal de bord",
}

// actionsRoutes : actions notées à la réussite d'une requête, par route
// (méthode et chemin sans le préfixe, API et Application web) ; démarrage,
// fin, SOS, notes et photos sont notés par leurs fonctions, communes à
// l'API, à la synchronisation et à l'Application web.
var actionsRoutes = map[string]string{
	// Connexions.
	"DELETE /sessions/courante": "Déconnexion",
	"POST /deconnexion":         "Déconnexion",
	// Notes et photos.
	"PATCH /navigations/{navigationId}/evenements/{evenementId}":  "Journal de bord modifié",
	"DELETE /navigations/{navigationId}/evenements/{evenementId}": "Élément du journal de bord supprimé",
	"POST /navigations/{id}/evenements/{evenement}":               "Journal de bord modifié",
	"POST /navigations/{id}/evenements/{evenement}/suppression":   "Élément du journal de bord supprimé",
	// Amis et invitations.
	"POST /contacts":                                          "Ami ajouté",
	"PATCH /contacts/{contactId}":                             "Ami modifié",
	"POST /contacts/{id}":                                     "Ami modifié",
	"DELETE /contacts/{contactId}":                            "Ami supprimé",
	"POST /contacts/{id}/suppression":                         "Ami supprimé",
	"POST /invitations":                                       "Invitation envoyée",
	"DELETE /invitations/{invitationId}":                      "Invitation annulée",
	"POST /invitations/{id}/annulation":                       "Invitation annulée",
	"POST /contacts/{contactId}/renvoi-invitation":            "Invitation renvoyée",
	"POST /contacts/{id}/renvoi":                              "Invitation renvoyée",
	"POST /contacts/{id}/acces":                               "Invitation envoyée",
	"POST /invitations/acceptation":                           "Invitation acceptée",
	"POST /invitation":                                        "Invitation acceptée",
	"PATCH /acces/{accesId}":                                  "Accès modifié",
	"DELETE /acces/{accesId}":                                 "Accès retiré",
	"POST /acces/{id}/retrait":                                "Accès retiré",
	"DELETE /navigations/{navigationId}/amis/{utilisateurId}": "Ami retiré d'une navigation",
	"POST /navigations/{id}/amis/{ami}/retrait":               "Ami retiré d'une navigation",
	// Paramètres.
	"PATCH /parametres":                            "Paramètres modifiés",
	"POST /parametres":                             "Paramètres modifiés",
	"PUT /sites-meteo/{id}/choix":                  "Site météo choisi",
	"POST /parametres/meteo":                       "Site météo choisi",
	"PATCH /compte":                                "Compte modifié",
	"POST /compte":                                 "Compte modifié",
	"POST /compte/mot-de-passe":                    "Mot de passe changé",
	"PUT /fond-ecran":                              "Fond d'écran changé",
	"POST /parametres/fond-ecran":                  "Fond d'écran changé",
	"DELETE /fond-ecran":                           "Fond d'écran retiré",
	"POST /parametres/fond-ecran/retrait":          "Fond d'écran retiré",
	"PATCH /navigations/{navigationId}/parametres": "Paramètres navigation modifiés",
	"POST /navigations/{id}/parametres":            "Paramètres navigation modifiés",
	// Bateaux.
	"POST /bateaux":                     "Bateau ajouté",
	"PATCH /bateaux/{bateauId}":         "Bateau modifié",
	"POST /bateaux/{id}":                "Bateau modifié",
	"PUT /bateaux/{bateauId}/photo":     "Photo du bateau changée",
	"POST /bateaux/{id}/photo":          "Photo du bateau changée",
	"PUT /bateaux/{bateauId}/telephone": "Téléphone associé changé",
	"POST /bateaux/{id}/telephone":      "Téléphone associé changé",
	// Abonnement.
	"POST /abonnement/google-play": "Abonnement acheté (Google Play)",
	"POST /abonnement/app-store":   "Abonnement acheté (App Store)",
	"POST /abonnement/stripe":      "Paiement de l'abonnement par carte commencé",
	"POST /quota/abonnement":       "Paiement de l'abonnement par carte commencé",
}

// statutReponse : statut de la réponse, pour ne noter que les réussites.
type statutReponse struct {
	http.ResponseWriter
	statut int
}

func (s *statutReponse) WriteHeader(code int) {
	if s.statut == 0 {
		s.statut = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statutReponse) Write(b []byte) (int, error) {
	if s.statut == 0 {
		s.statut = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *statutReponse) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// suivreAction : met la session dans le contexte de la requête et, pour une
// route de actionsRoutes, note l'action à la fin si elle a réussi (API :
// réponse 2xx ; Application web : renvoi 3xx après un formulaire accepté).
func (a *app) suivreAction(w http.ResponseWriter, r *http.Request, s *session, web bool) (http.ResponseWriter, *http.Request, func()) {
	rien := func() {}
	if s == nil {
		return w, r, rien
	}
	r = r.WithContext(context.WithValue(r.Context(), cleSessionContexte{}, s))
	methode, chemin, _ := strings.Cut(r.Pattern, " ")
	chemin = strings.TrimPrefix(strings.TrimPrefix(chemin, a.cfg.Chemin), "/api/v1")
	action := actionsRoutes[methode+" "+chemin]
	if action == "" || methode == http.MethodGet {
		return w, r, rien
	}
	sr := &statutReponse{ResponseWriter: w}
	return sr, r, func() {
		ok := sr.statut >= 200 && sr.statut < 300
		if web {
			ok = sr.statut >= 300 && sr.statut < 400
		}
		if ok {
			a.noterActionDe(r.Context(), s, action)
		}
	}
}

// ------------------------------------------------------------------ page de détail

// barreSemaine : une semaine d'un graphe en barres ; Zone : toute la hauteur,
// pour la bulle au survol.
type barreSemaine struct {
	X, Y, Largeur, Hauteur float64
	ZoneX, ZoneLargeur     float64
	Bulle                  string
}

type graphiqueSemaines struct {
	Titre, Total string
	Barres       []barreSemaine
	Graduations  []graduation
	Dates        []graduation
}

type actionCompte struct {
	Le      string
	Action  string
	Support string
}

type donneesAdminActivite struct {
	Profil                              profilJSON
	DerniereConnexion, DerniereActivite *time.Time
	Hits, Navigations                   graphiqueSemaines
	Actions                             []actionCompte
}

var libellesSupport = map[string]string{"web": "Application web", "android": "Android", "ios": "iPhone", "mobile": "Application mobile", "serveur": "Serveur"}

// lundi : début (lundi 0 h, heure de Paris) de la semaine de t.
func lundi(t time.Time) time.Time {
	t = t.In(zoneParis())
	j := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return j.AddDate(0, 0, -((int(j.Weekday()) + 6) % 7))
}

const semainesGraphe = 53 // un an, semaine en cours comprise

// grapheSemaines : barres des 53 dernières semaines (nombres par lundi).
func grapheSemaines(titre, unite string, nombres map[string]int, premier time.Time) graphiqueSemaines {
	g := graphiqueSemaines{Titre: titre}
	larg := largeurGraphique - margeGauche - margeDroite
	haut := hauteurGraphique - margeBas - margeHaut
	pas := larg / semainesGraphe
	total, maxi := 0, 0
	for _, n := range nombres {
		total += n
		maxi = max(maxi, n)
	}
	g.Total = strconv.Itoa(total) + " " + unite + " sur un an"
	echelle := max(maxi, 1)
	y := func(v int) float64 { return margeHaut + haut - haut*float64(v)/float64(echelle) }
	for _, v := range []int{0, echelle / 2, echelle} {
		if v == 0 && len(g.Graduations) > 0 {
			continue
		}
		g.Graduations = append(g.Graduations, graduation{y(v), strconv.Itoa(v)})
	}
	for i := 0; i < semainesGraphe; i++ {
		s := premier.AddDate(0, 0, 7*i)
		n := nombres[s.Format(time.DateOnly)]
		x := margeGauche + pas*float64(i)
		g.Barres = append(g.Barres, barreSemaine{X: x + pas*0.15, Y: y(n), Largeur: pas * 0.7, Hauteur: y(0) - y(n),
			ZoneX: x, ZoneLargeur: pas, Bulle: fmt.Sprintf("Semaine du %s : %d %s", s.Format("02/01/2006"), n, unite)})
		if i%13 == 0 {
			g.Dates = append(g.Dates, graduation{x + pas/2, s.Format("02/01/06")})
		}
	}
	return g
}

// nombresParSemaine : requête rendant (lundi, nombre).
func (a *app) nombresParSemaine(ctx context.Context, requete string, args ...any) (map[string]int, error) {
	lignes, err := a.b.pool.Query(ctx, requete, args...)
	if err != nil {
		return nil, err
	}
	defer lignes.Close()
	m := map[string]int{}
	for lignes.Next() {
		var s string
		var n int
		if err := lignes.Scan(&s, &n); err != nil {
			return nil, err
		}
		m[s] = n
	}
	return m, lignes.Err()
}

// activiteUtilisateur : page de détail d'un compte (RG-ADM-12).
func (a *app) activiteUtilisateur(ctx context.Context, id string) (donneesAdminActivite, error) {
	var d donneesAdminActivite
	p, err := a.profil(ctx, id)
	if err != nil {
		return d, err
	}
	d.Profil = p
	if err := a.b.pool.QueryRow(ctx, "SELECT derniere_connexion, derniere_activite FROM utilisateurs WHERE id = $1", id).Scan(
		&d.DerniereConnexion, &d.DerniereActivite); err != nil {
		return d, err
	}
	premier := lundi(a.maintenant()).AddDate(0, 0, -7*(semainesGraphe-1))
	hits, err := a.nombresParSemaine(ctx, `SELECT to_char(date_trunc('week', jour), 'YYYY-MM-DD'), sum(nombre)::int
		FROM hits_jour WHERE utilisateur_id = $1 AND jour >= $2::date GROUP BY 1`, id, premier.Format(time.DateOnly))
	if err != nil {
		return d, err
	}
	navs, err := a.nombresParSemaine(ctx, `SELECT to_char(date_trunc('week', debut AT TIME ZONE 'Europe/Paris'), 'YYYY-MM-DD'), count(*)::int
		FROM navigations WHERE navigateur_id = $1 AND debut >= $2 GROUP BY 1`, id, premier)
	if err != nil {
		return d, err
	}
	d.Hits = grapheSemaines("Hits par semaine", "hits", hits, premier)
	d.Navigations = grapheSemaines("Navigations par semaine", "navigations", navs, premier)
	lignes, err := a.b.pool.Query(ctx, `SELECT le, action, support FROM actions_compte
		WHERE utilisateur_id = $1 AND le >= now() - interval '30 days' ORDER BY le DESC, id DESC LIMIT 1000`, id)
	if err != nil {
		return d, err
	}
	defer lignes.Close()
	for lignes.Next() {
		var t time.Time
		var ac actionCompte
		if err := lignes.Scan(&t, &ac.Action, &ac.Support); err != nil {
			return d, err
		}
		ac.Le, ac.Support = t.In(zoneParis()).Format("02/01/2006 15:04"), libellesSupport[ac.Support]
		d.Actions = append(d.Actions, ac)
	}
	return d, lignes.Err()
}
