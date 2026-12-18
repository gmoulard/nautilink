package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Sites météo du bouton « Météo » de l'écran de navigation (RG-NAV-45,
// D-338, D-346 : chacun choisit dans « Paramètres » celui qui s'ouvre) : liste commune à tous les navigateurs, rangée par nombre de
// navigateurs qui ont choisi chaque site. Une adresse peut porter
// {latitude}, {longitude} et {commune}, remplacés à l'ouverture. Le serveur
// vérifie une adresse (réponse 200) avant de l'enregistrer.

const (
	maxNomSiteMeteo     = 60
	maxAdresseSiteMeteo = 500
)

type siteMeteo struct {
	ID      string `json:"id"`
	Nom     string `json:"nom"`
	Adresse string `json:"adresse"`           // telle qu'enregistrée, variables comprises
	Lien    string `json:"lien"`              // à ouvrir, variables remplacées
	Choix   int    `json:"choix"`             // navigateurs qui l'ont choisi
	Choisi  bool   `json:"choisi"`            // ouvert par « Météo » pour ce compte (D-346)
	ARelire bool   `json:"aRelire,omitempty"` // ajouté par un navigateur, pas encore accepté (D-435)
	Auteur  string `json:"-"`                 // nom de son auteur, pour l'administrateur
	secours string
}

// Hote : nom du site affiché sous son nom, pour savoir ce qu'on ouvre.
func (s siteMeteo) Hote() string {
	u, err := url.Parse(s.Lien)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

// lienSiteMeteo : adresse à ouvrir au lieu donné. Une variable sans valeur
// (pas de position, commune inconnue) : l'adresse de secours du site, sinon
// sa page d'accueil.
func lienSiteMeteo(adresse, secours string, l *lieuJSON) string {
	valeurs := map[string]string{}
	if l != nil && l.Position != nil {
		valeurs["{latitude}"] = strconv.FormatFloat(l.Position.Latitude, 'f', 4, 64)
		valeurs["{longitude}"] = strconv.FormatFloat(l.Position.Longitude, 'f', 4, 64)
	}
	if l != nil && l.Nom != nil && strings.TrimSpace(*l.Nom) != "" {
		valeurs["{commune}"] = strings.ReplaceAll(url.QueryEscape(strings.TrimSpace(*l.Nom)), "+", "%20")
	}
	r := adresse
	for _, v := range []string{"{latitude}", "{longitude}", "{commune}"} {
		if !strings.Contains(adresse, v) {
			continue
		}
		x, ok := valeurs[v]
		if !ok {
			if secours != "" {
				return secours
			}
			schema, reste, _ := strings.Cut(adresse, "://")
			if i := strings.IndexAny(reste, "/?#"); i >= 0 {
				reste = reste[:i]
			}
			return schema + "://" + reste + "/"
		}
		r = strings.ReplaceAll(r, v, x)
	}
	return r
}

// lieuEssaiMeteo : lieu qui remplace les variables pendant la vérification.
func lieuEssaiMeteo() *lieuJSON {
	nom := "Lorient"
	return &lieuJSON{Nom: &nom, Position: &positionJSON{Latitude: 47.7, Longitude: -3.36}}
}

// normaliserSiteMeteo : nom et adresse saisis ; « https:// » ajouté s'il
// manque, schéma et nom du site en minuscules.
func normaliserSiteMeteo(nom, adresse string) (string, string, error) {
	nom = strings.Join(strings.Fields(nom), " ")
	if nom == "" {
		return "", "", errInvalide("Donnez un nom au site météo.")
	}
	if utf8.RuneCountInString(nom) > maxNomSiteMeteo {
		return "", "", errInvalide("Le nom du site météo est trop long (60 caractères au plus).")
	}
	adresse = strings.TrimSpace(adresse)
	invalide := errInvalide("Cette adresse n'est pas valide : elle commence par https:// ou http://.")
	if adresse == "" || len(adresse) > maxAdresseSiteMeteo ||
		strings.ContainsFunc(nom+adresse, unicode.IsControl) || strings.ContainsFunc(adresse, unicode.IsSpace) {
		return "", "", invalide
	}
	if !strings.Contains(adresse, "://") {
		adresse = "https://" + adresse
	}
	schema, reste, _ := strings.Cut(adresse, "://")
	hote := reste
	suite := ""
	if i := strings.IndexAny(reste, "/?#"); i >= 0 {
		hote, suite = reste[:i], reste[i:]
	}
	if suite == "" {
		suite = "/"
	}
	schema, hote = strings.ToLower(schema), strings.ToLower(hote)
	adresse = schema + "://" + hote + suite
	u, err := url.Parse(lienSiteMeteo(adresse, "", lieuEssaiMeteo()))
	if err != nil || (schema != "https" && schema != "http") || u.User != nil ||
		!strings.Contains(u.Hostname(), ".") || strings.ContainsAny(hote, "{}@\\") {
		return "", "", invalide
	}
	return nom, adresse, nil
}

var errAdresseInterne = errors.New("adresse du réseau local refusée")

// plagesReservees : plages qui ne désignent pas un site public, en plus de
// celles que netip.Addr reconnaît.
var plagesReservees = func() (l []netip.Prefix) {
	for _, p := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15",
		"198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64",
		"2001::/23", "2001:db8::/32", "2002::/16", "fec0::/10"} {
		l = append(l, netip.MustParsePrefix(p))
	}
	return l
}()

// adressePubliqueIP : vrai pour une adresse d'Internet.
func adressePubliqueIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, p := range plagesReservees {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// clientSitesMeteo : client de la vérification. L'adresse vient d'un
// utilisateur et le serveur est sur un réseau privé : la connexion est
// refusée, après la résolution du nom et à chaque redirection, vers tout ce
// qui n'est pas un site public sur les ports 80 et 443.
func clientSitesMeteo() *http.Client {
	d := &net.Dialer{Timeout: 8 * time.Second, Control: func(_, adresse string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(adresse)
		if err != nil || !adressePubliqueIP(ap.Addr()) || (ap.Port() != 80 && ap.Port() != 443) {
			return errAdresseInterne
		}
		return nil
	}}
	return &http.Client{
		Timeout:   12 * time.Second,
		Transport: &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 8 * time.Second, DisableKeepAlives: true, MaxResponseHeaderBytes: 64 << 10},
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("trop de redirections")
			}
			return nil
		},
	}
}

// verifierSiteMeteo : le site répond 200, redirections suivies.
func (a *app) verifierSiteMeteo(ctx context.Context, adresse string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, lienSiteMeteo(adresse, "", lieuEssaiMeteo()), nil)
	if err != nil {
		return errInvalide("Cette adresse n'est pas valide : elle commence par https:// ou http://.")
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NautiLink/"+version+"; +"+depot+")")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
	req.Header.Set("Accept-Language", "fr,en;q=0.8")
	rep, err := a.clientSites.Do(req)
	if err != nil {
		log.Printf("site météo refusé, sans réponse : %v", err)
		return errInvalide("Ce site ne répond pas : vérifiez son adresse. Il n'a pas été enregistré.")
	}
	rep.Body.Close()
	if rep.StatusCode != http.StatusOK {
		return errInvalide(fmt.Sprintf("Ce site répond par le code %d au lieu de 200 : il n'a pas été enregistré.", rep.StatusCode))
	}
	return nil
}

// sitesMeteo : la liste commune, les plus choisis d'abord, liens au lieu l ;
// utilisateur vide : sans site choisi, sites à relire compris, en tête
// (espace administrateur, D-435) ; un site à relire n'est montré qu'à son
// auteur, qui peut l'utiliser avant l'acceptation (D-439).
func (a *app) sitesMeteo(ctx context.Context, utilisateur string, l *lieuJSON) ([]siteMeteo, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT s.id, s.nom, s.adresse, coalesce(s.adresse_secours, ''), s.choix,
		$1 <> '' AND s.id IS NOT DISTINCT FROM coalesce(
			(SELECT site_meteo_id FROM parametres WHERE utilisateur_id = nullif($1, '')::uuid),
			(SELECT id FROM sites_meteo WHERE par_defaut LIMIT 1)),
		s.a_relire, coalesce(u.nom, '')
		FROM sites_meteo s LEFT JOIN utilisateurs u ON u.id = s.createur_id
		WHERE $1 = '' OR NOT s.a_relire OR s.createur_id = nullif($1, '')::uuid ORDER BY s.a_relire DESC, s.choix DESC, lower(s.nom), s.id`, utilisateur)
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]siteMeteo{}, lignes, func(r pgx.CollectableRow) (s siteMeteo, err error) {
		err = r.Scan(&s.ID, &s.Nom, &s.Adresse, &s.secours, &s.Choix, &s.Choisi, &s.ARelire, &s.Auteur)
		s.Lien = lienSiteMeteo(s.Adresse, s.secours, l)
		return s, err
	})
}

// siteMeteoDejaLa : refus d'une adresse déjà dans la liste, sauf celle du
// site sauf (modification).
func (a *app) siteMeteoDejaLa(ctx context.Context, adresse, sauf string) error {
	var nom string
	err := a.b.pool.QueryRow(ctx, "SELECT nom FROM sites_meteo WHERE adresse = $1 AND id::text <> $2", adresse, sauf).Scan(&nom)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return errInvalide("Ce site est déjà dans la liste : « " + nom + " ».")
}

// ajouterSiteMeteo : nouveau site, vérifié, gardé à relire par un
// administrateur avant d'entrer dans la liste commune (D-435).
func (a *app) ajouterSiteMeteo(ctx context.Context, utilisateur, nom, adresse string) (siteMeteo, error) {
	nom, adresse, err := normaliserSiteMeteo(nom, adresse)
	if err != nil {
		return siteMeteo{}, err
	}
	if err := a.siteMeteoDejaLa(ctx, adresse, ""); err != nil {
		return siteMeteo{}, err
	}
	if attente := a.limSitesMeteo.bloque(utilisateur); attente > 0 {
		return siteMeteo{}, errTropDEssais(attente)
	}
	a.limSitesMeteo.noter(utilisateur)
	if err := a.verifierSiteMeteo(ctx, adresse); err != nil {
		return siteMeteo{}, err
	}
	s := siteMeteo{Nom: nom, Adresse: adresse, Lien: lienSiteMeteo(adresse, "", nil), ARelire: true}
	err = a.b.pool.QueryRow(ctx, `INSERT INTO sites_meteo (nom, adresse, createur_id, a_relire) VALUES ($1, $2, $3, true)
		ON CONFLICT (adresse) DO NOTHING RETURNING id`, nom, adresse, utilisateur).Scan(&s.ID)
	if errors.Is(err, pgx.ErrNoRows) { // ajouté par un autre pendant la vérification
		return s, a.siteMeteoDejaLa(ctx, adresse, "")
	}
	return s, err
}

// essaisSiteProposeMax : essais d'un site proposé, un par heure ; au-delà,
// il reste affiché dans l'espace administrateur avec la raison du refus.
const essaisSiteProposeMax = 24

// proposerSitesMeteo : vérifie les sites météo proposés par NautiLink
// (D-341), à part des tâches de la minute, que l'attente d'un site
// retarderait.
func (a *app) proposerSitesMeteo(ctx context.Context) {
	for {
		if a.b.prete() {
			if err := a.verifierSitesProposes(ctx); err != nil && ctx.Err() == nil {
				log.Printf("sites météo proposés : %v", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
		}
	}
}

// verifierSitesProposes : un essai de chaque site proposé pas essayé depuis
// une heure ; inscrit dans la liste commune s'il répond 200.
func (a *app) verifierSitesProposes(ctx context.Context) error {
	lignes, err := a.b.pool.Query(ctx, `SELECT nom, adresse FROM sites_meteo_proposes
		WHERE essais < $1 AND (essai_le IS NULL OR essai_le <= now() - interval '1 hour') ORDER BY nom`, essaisSiteProposeMax)
	if err != nil {
		return err
	}
	liste, err := pgx.CollectRows(lignes, func(r pgx.CollectableRow) (s siteMeteo, err error) {
		return s, r.Scan(&s.Nom, &s.Adresse)
	})
	if err != nil {
		return err
	}
	for _, s := range liste {
		if refus := a.verifierSiteMeteo(ctx, s.Adresse); refus != nil {
			if ctx.Err() != nil {
				return ctx.Err() // arrêt du serveur : essai non compté
			}
			if _, err := a.b.pool.Exec(ctx, "UPDATE sites_meteo_proposes SET essais = essais + 1, essai_le = now(), raison = $2 WHERE adresse = $1",
				s.Adresse, refus.Error()); err != nil {
				return err
			}
			log.Printf("site météo proposé « %s » : %v", s.Nom, refus)
			continue
		}
		if _, err := a.b.pool.Exec(ctx, `WITH retire AS (DELETE FROM sites_meteo_proposes WHERE adresse = $1 RETURNING nom, adresse)
			INSERT INTO sites_meteo (nom, adresse) SELECT nom, adresse FROM retire ON CONFLICT (adresse) DO NOTHING`, s.Adresse); err != nil {
			return err
		}
	}
	return nil
}

// sitePropose : site proposé pas encore inscrit, pour l'administrateur.
type sitePropose struct {
	Nom, Adresse, Raison string
	Essais               int
}

func (a *app) sitesProposes(ctx context.Context) ([]sitePropose, error) {
	lignes, err := a.b.pool.Query(ctx, "SELECT nom, adresse, coalesce(raison, ''), essais FROM sites_meteo_proposes ORDER BY lower(nom)")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[sitePropose])
}

// choisirSiteMeteo : compte le choix d'un navigateur, une fois par site ;
// regler : le site devient aussi celui de son bouton « Météo » (D-346).
func (a *app) choisirSiteMeteo(ctx context.Context, utilisateur, id string, regler bool) error {
	if !estUUID(id) {
		return errIntrouvable()
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := tx.QueryRow(ctx, "SELECT id FROM sites_meteo WHERE id = $1 AND (NOT a_relire OR createur_id = $2) FOR UPDATE", id, utilisateur).Scan(&id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `WITH nouveau AS (INSERT INTO sites_meteo_choix (site_id, utilisateur_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING RETURNING site_id)
		UPDATE sites_meteo SET choix = choix + 1 WHERE id IN (SELECT site_id FROM nouveau)`, id, utilisateur); err != nil {
		return err
	}
	if regler {
		if _, err := tx.Exec(ctx, `INSERT INTO parametres (utilisateur_id, site_meteo_id) VALUES ($1, $2)
			ON CONFLICT (utilisateur_id) DO UPDATE SET site_meteo_id = excluded.site_meteo_id`, utilisateur, id); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// lienMeteoDuCompte : adresse ouverte par « Météo » au lieu l : le site
// choisi dans « Paramètres », sinon le site par défaut ; si l'administrateur
// l'a supprimé, la page générale de Météo-France.
func (a *app) lienMeteoDuCompte(ctx context.Context, utilisateur string, l *lieuJSON) (string, error) {
	sites, err := a.sitesMeteo(ctx, utilisateur, l)
	if err != nil {
		return "", err
	}
	for _, s := range sites {
		if s.Choisi {
			return s.Lien, nil
		}
	}
	return adresseMeteoMarine, nil
}

// lieuMeteo : position envoyée par le téléphone (latitude et longitude,
// facultatives) et sa commune si le journal de bord l'a déjà fait chercher
// (RG-JRN-10) ; Nominatim n'est pas interrogé ici.
func (a *app) lieuMeteo(ctx context.Context, r *http.Request) (*lieuJSON, error) {
	q := r.URL.Query()
	if q.Get("latitude") == "" && q.Get("longitude") == "" {
		return nil, nil
	}
	lat, e1 := strconv.ParseFloat(q.Get("latitude"), 64)
	lon, e2 := strconv.ParseFloat(q.Get("longitude"), 64)
	if e1 != nil || e2 != nil || !(lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180) {
		return nil, errInvalide("Latitude et longitude attendues, en degrés décimaux.")
	}
	l := &lieuJSON{Position: &positionJSON{Latitude: lat, Longitude: lon}}
	la, lo := cleLieu(lat, lon)
	err := a.b.pool.QueryRow(ctx, "SELECT nom FROM lieux WHERE latitude = $1 AND longitude = $2", la, lo).Scan(&l.Nom)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return l, nil
}

func (a *app) routesSitesMeteo(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/sites-meteo", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		lieu, err := a.lieuMeteo(r.Context(), r)
		if err != nil {
			return err
		}
		l, err := a.sitesMeteo(r.Context(), s.utilisateur, lieu)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/sites-meteo", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c struct{ Nom, Adresse string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		x, err := a.ajouterSiteMeteo(r.Context(), s.utilisateur, c.Nom, c.Adresse)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusCreated, x)
		return nil
	}))
	// POST : applications 0.6.7 à 0.6.9, qui ouvrent la liste à chaque fois :
	// le choix est compté, sans changer le site du compte.
	for methode, regler := range map[string]bool{"POST": false, "PUT": true} {
		mux.HandleFunc(methode+" "+v+"/sites-meteo/{id}/choix", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
			if err := a.choisirSiteMeteo(r.Context(), s.utilisateur, r.PathValue("id"), regler); err != nil {
				return err
			}
			w.WriteHeader(http.StatusNoContent)
			return nil
		}))
	}
}

// Application web : le bouton « Météo » d'une navigation en cours ouvre le
// site du compte dans un autre onglet (la page de la navigation, qui envoie
// les positions automatiques, reste ouverte) ; le site se choisit et la liste
// se complète dans « Paramètres » (D-346).
func (a *app) routesWebSitesMeteo(mux *http.ServeMux, c string) {
	// Lien et non formulaire : form-action (routes.go) interdirait le renvoi
	// vers un autre site.
	mux.HandleFunc("GET "+c+"/navigations/{id}/meteo", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		l, err := a.navigationConduite(r.Context(), s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		n, err := a.detailler(r.Context(), l, "navigateur")
		if err != nil {
			return err
		}
		lien, err := a.lienMeteoDuCompte(r.Context(), s.utilisateur, n.DernierePosition)
		if err != nil {
			return err
		}
		http.Redirect(w, r, lien, http.StatusSeeOther)
		return nil
	}))
	refus := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage, err error) error {
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		return a.pageParametres(w, r, s, d)
	}
	mux.HandleFunc("POST "+c+"/parametres/meteo", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := a.choisirSiteMeteo(r.Context(), s.utilisateur, r.FormValue("site"), true); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/parametres?ok=meteo#meteo", http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/parametres/meteo/ajout", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		d.F["nom"], d.F["adresse"] = r.FormValue("nom"), r.FormValue("adresse")
		if _, err := a.ajouterSiteMeteo(r.Context(), s.utilisateur, d.F["nom"], d.F["adresse"]); err != nil {
			return refus(w, r, s, d, err)
		}
		http.Redirect(w, r, c+"/parametres?ok=site_meteo#meteo", http.StatusSeeOther)
		return nil
	}))
}

// Espace administrateur (RG-ADM-16) : corriger ou supprimer un site.
func (a *app) routesSitesMeteoAdmin(mux *http.ServeMux, ca string,
	tracer func(*http.Request, *sessionAdmin, string, string, string, any) error,
	vers func(http.ResponseWriter, *http.Request, string, string) error) {
	page := func(w http.ResponseWriter, r *http.Request, d *donneesAdmin, statut int) error {
		l, err := a.sitesMeteo(r.Context(), "", lieuEssaiMeteo())
		if err != nil {
			return err
		}
		p, err := a.sitesProposes(r.Context())
		if err != nil {
			return err
		}
		d.Titre, d.D = "Sites météo", struct {
			Sites    []siteMeteo
			Proposes []sitePropose
		}{l, p}
		w.WriteHeader(statut)
		a.rendreAdmin(w, "admin-sites-meteo.html", d)
		return nil
	}
	mux.HandleFunc("GET "+ca+"/sites-meteo", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		if err := tracer(r, s, "consultation", "sites-meteo", "", nil); err != nil {
			return err
		}
		return page(w, r, d, http.StatusOK)
	}))
	mux.HandleFunc("POST "+ca+"/sites-meteo/{id}", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		id := r.PathValue("id")
		nom, adresse, err := a.modifierSiteMeteo(r.Context(), id, r.FormValue("nom"), r.FormValue("adresse"))
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			return page(w, r, d, http.StatusUnprocessableEntity)
		}
		if err := tracer(r, s, "modification", "sites-meteo", id, map[string]string{"nom": nom, "adresse": adresse}); err != nil {
			return err
		}
		return vers(w, r, "/sites-meteo", "enregistre")
	}))
	mux.HandleFunc("POST "+ca+"/sites-meteo/{id}/acceptation", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		id := r.PathValue("id")
		if !estUUID(id) {
			return errIntrouvable()
		}
		if _, err := a.b.pool.Exec(r.Context(), "UPDATE sites_meteo SET a_relire = false WHERE id = $1", id); err != nil {
			return err
		}
		if err := tracer(r, s, "modification", "sites-meteo", id, map[string]string{"acceptation": "oui"}); err != nil {
			return err
		}
		return vers(w, r, "/sites-meteo", "enregistre")
	}))
	mux.HandleFunc("POST "+ca+"/sites-meteo/{id}/suppression", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		id := r.PathValue("id")
		if r.FormValue("confirmation") == "" {
			d.Erreur = "Cochez la case de confirmation pour supprimer le site."
			return page(w, r, d, http.StatusUnprocessableEntity)
		}
		if err := a.supprimerAdmin(r.Context(), "sites_meteo", id); err != nil {
			return err
		}
		if err := tracer(r, s, "suppression", "sites-meteo", id, nil); err != nil {
			return err
		}
		return vers(w, r, "/sites-meteo", "supprime")
	}))
}

// modifierSiteMeteo : l'adresse n'est vérifiée que si elle change ; son
// adresse de secours ne vaut plus rien alors.
func (a *app) modifierSiteMeteo(ctx context.Context, id, nom, adresse string) (string, string, error) {
	if !estUUID(id) {
		return "", "", errIntrouvable()
	}
	nom, adresse, err := normaliserSiteMeteo(nom, adresse)
	if err != nil {
		return "", "", err
	}
	var avant string
	if err := a.b.pool.QueryRow(ctx, "SELECT adresse FROM sites_meteo WHERE id = $1", id).Scan(&avant); err != nil {
		return "", "", err
	}
	if adresse != avant {
		if err := a.siteMeteoDejaLa(ctx, adresse, id); err != nil {
			return "", "", err
		}
		if err := a.verifierSiteMeteo(ctx, adresse); err != nil {
			return "", "", err
		}
	}
	_, err = a.b.pool.Exec(ctx, `UPDATE sites_meteo SET nom = $2, adresse = $3,
		adresse_secours = CASE WHEN adresse = $3 THEN adresse_secours END WHERE id = $1`, id, nom, adresse)
	return nom, adresse, err
}
