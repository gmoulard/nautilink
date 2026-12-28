package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Navigations, journaux de bord, positions et alertes SOS dans l'espace
// administrateur (RG-ADM-03, TODO-7.1) : l'administrateur consulte toutes les
// navigations, corbeille comprise, leur journal de bord avec les positions et
// les alertes SOS ; il met une navigation terminée dans la corbeille, l'en
// restaure ou la supprime définitivement. Chaque action est tracée.

// navigationAdmin : ligne d'une liste de navigations de l'administration.
type navigationAdmin struct {
	navigationJSON
	NavigateurID, Email  string
	DebutParis, FinParis string
	CorbeilleJusquau     string // fin du séjour dans la corbeille, heure de Paris
	Distance             string // en milles nautiques
	Place                int64  // octets pris en base, index non compris
}

// tailleTexte : « 850 o », « 12,3 Ko », « 4,1 Mo » ; « — » pour zéro.
func tailleTexte(n int64) string {
	switch {
	case n == 0:
		return "—"
	case n < 1024:
		return fmt.Sprintf("%d o", n)
	case n < 1<<20:
		return strings.Replace(fmt.Sprintf("%.1f Ko", float64(n)/1024), ".", ",", 1)
	}
	return strings.Replace(fmt.Sprintf("%.1f Mo", float64(n)/(1<<20)), ".", ",", 1)
}

// placeDeNavigation : octets rangés en base pour une navigation : ses lignes
// et celles de son journal, de ses alertes SOS et de ses SMS, et ses fichiers.
func (a *app) placeDeNavigation(ctx context.Context, id string) (total int64, err error) {
	err = a.b.pool.QueryRow(ctx, `SELECT
		(SELECT coalesce(sum(pg_column_size(n.*)), 0) FROM navigations n WHERE n.id = $1)
		+ (SELECT coalesce(sum(pg_column_size(e.*)), 0) FROM evenements e WHERE e.navigation_id = $1)
		+ (SELECT coalesce(sum(pg_column_size(s.*)), 0) FROM alertes_sos s WHERE s.navigation_id = $1)
		+ (SELECT coalesce(sum(pg_column_size(d.*)), 0) FROM sms_declares d WHERE d.navigation_id = $1)
		+ (SELECT coalesce(sum(pg_column_size(m.*)), 0) FROM sms_serveur m WHERE m.navigation_id = $1)
		+ (SELECT coalesce(sum(pg_column_size(f.contenu)), 0) FROM fichiers f
			JOIN evenements v ON v.id = f.evenement_id WHERE v.navigation_id = $1)`, id).
		Scan(&total)
	return total, err
}

// evenementAdmin : ligne du journal de bord vue par l'administrateur.
type evenementAdmin struct {
	evenementJSON
	HeureParis, Position, Texte string
}

// alerteAdmin : alerte SOS vue par l'administrateur.
type alerteAdmin struct {
	alerteSosJSON
	HeureParis, Position string
}

type donneesAdminNavigations struct {
	Profil      *profilJSON // nul : toutes les navigations
	Navigations []navigationAdmin
	Alertes     []alerteAdmin
}

type donneesAdminNavigation struct {
	N         navigationAdmin
	Positions int
	// Page du log de nav (RG-WEB-12), lue comme par son navigateur, sans ses
	// formulaires.
	Page    donneesNavigation
	Polaire *donneesPolaire
	Tailles []ligneTaille
}

// ligneTaille : place prise en base par un type de données d'une navigation.
type ligneTaille struct {
	Type   string
	Nombre int64
	Taille int64
}

// taillesParType : détail de placeDeNavigation, par type de données.
func (a *app) taillesParType(ctx context.Context, id string) ([]ligneTaille, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT sorte, nombre, taille FROM (
		SELECT 1 AS rang, 'fiche' AS sorte, count(*) AS nombre, coalesce(sum(pg_column_size(n.*)), 0) AS taille FROM navigations n WHERE n.id = $1
		UNION ALL SELECT 2, e.type, count(*), sum(pg_column_size(e.*)) FROM evenements e WHERE e.navigation_id = $1 GROUP BY e.type
		UNION ALL SELECT 3, f.type_media, count(*), sum(pg_column_size(f.contenu)) FROM fichiers f
			JOIN evenements v ON v.id = f.evenement_id WHERE v.navigation_id = $1 GROUP BY f.type_media
		UNION ALL SELECT 4, 'alertes_sos', count(*), coalesce(sum(pg_column_size(s.*)), 0) FROM alertes_sos s WHERE s.navigation_id = $1
		UNION ALL SELECT 5, 'sms_declares', count(*), coalesce(sum(pg_column_size(d.*)), 0) FROM sms_declares d WHERE d.navigation_id = $1
		UNION ALL SELECT 6, 'sms_serveur', count(*), coalesce(sum(pg_column_size(m.*)), 0) FROM sms_serveur m WHERE m.navigation_id = $1
		) t WHERE nombre > 0 ORDER BY rang, taille DESC, sorte`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (ligneTaille, error) {
		var t ligneTaille
		err := l.Scan(&t.Type, &t.Nombre, &t.Taille)
		t.Type = libelleTaille(t.Type)
		return t, err
	})
}

func libelleTaille(sorte string) string {
	switch sorte {
	case "fiche":
		return "Fiche de la navigation"
	case "image/jpeg":
		return "Photos (fichiers)"
	case "audio/mp4":
		return "Notes vocales (fichiers)"
	case "alertes_sos":
		return "Alertes SOS"
	case "sms_declares":
		return "SMS envoyés par le téléphone"
	case "sms_serveur":
		return "SMS envoyés par NautiLink"
	}
	if l, ok := libellesEvenement[sorte]; ok {
		return "Journal : " + l
	}
	return sorte
}

const maxNavigationsAdmin = 200

func enParis(t time.Time) string { return t.In(zoneParis()).Format("02/01/2006 15:04") }

func positionTexte(p *positionJSON) string {
	if p == nil {
		return ""
	}
	return fmt.Sprintf("%.5f, %.5f", p.Latitude, p.Longitude)
}

func (a *app) navigationEnAdmin(ctx context.Context, n navLigne) (navigationAdmin, error) {
	r, err := a.resumer(ctx, n, "navigateur")
	if err != nil {
		return navigationAdmin{}, err
	}
	l := navigationAdmin{navigationJSON: r, NavigateurID: n.navigateur, DebutParis: enParis(r.Debut), FinParis: "—",
		Distance: fmt.Sprintf("%.1f M", r.DistanceMetres/1852)}
	if r.Fin != nil {
		l.FinParis = enParis(*r.Fin)
	}
	if n.supprimee != nil {
		l.CorbeilleJusquau = enParis(n.supprimee.Add(dureeCorbeille))
	}
	if err := a.b.pool.QueryRow(ctx, "SELECT email FROM utilisateurs WHERE id = $1", n.navigateur).Scan(&l.Email); err != nil {
		return navigationAdmin{}, err
	}
	if l.Place, err = a.placeDeNavigation(ctx, r.ID); err != nil {
		return navigationAdmin{}, err
	}
	return l, nil
}

// navigationsAdmin : navigations d'un compte (utilisateur non vide) ou de
// tous les comptes, corbeille comprise, en cours d'abord puis les plus
// récentes ; recherche sur le nom de la navigation, du bateau, du compte ou
// son adresse e-mail.
func (a *app) navigationsAdmin(ctx context.Context, utilisateur, recherche string) ([]navigationAdmin, error) {
	conditions, args := []string{"true"}, []any{}
	if utilisateur != "" {
		args = append(args, utilisateur)
		conditions = append(conditions, fmt.Sprintf("n.navigateur_id = $%d", len(args)))
	}
	if r := strings.TrimSpace(recherche); r != "" {
		args = append(args, "%"+strings.ToLower(r)+"%")
		i := len(args)
		conditions = append(conditions, fmt.Sprintf("(lower(n.nom) LIKE $%[1]d OR lower(b.nom) LIKE $%[1]d OR lower(u.nom) LIKE $%[1]d OR lower(u.email) LIKE $%[1]d)", i))
	}
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesNav+` FROM navigations WHERE id IN (
			SELECT n.id FROM navigations n JOIN utilisateurs u ON u.id = n.navigateur_id JOIN bateaux b ON b.id = n.bateau_id
			WHERE `+strings.Join(conditions, " AND ")+`)
		ORDER BY fin_enregistree IS NULL DESC, debut DESC, id LIMIT `+fmt.Sprint(maxNavigationsAdmin), args...)
	if err != nil {
		return nil, err
	}
	navs, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (navLigne, error) { return lireNav(l) })
	if err != nil {
		return nil, err
	}
	liste := []navigationAdmin{}
	for _, n := range navs {
		l, err := a.navigationEnAdmin(ctx, n)
		if err != nil {
			return nil, err
		}
		liste = append(liste, l)
	}
	return liste, nil
}

func alertesEnAdmin(l []alerteSosJSON, navigation string) []alerteAdmin {
	r := []alerteAdmin{}
	for _, x := range l {
		if navigation != "" && (x.NavigationID == nil || *x.NavigationID != navigation) {
			continue
		}
		r = append(r, alerteAdmin{x, enParis(x.HeureDeclenchement), positionTexte(x.Position)})
	}
	return r
}

// navigationAdminDetail : la navigation, son journal de bord (masqués
// compris) et ses alertes SOS.
func (a *app) navigationAdminDetail(ctx context.Context, id string) (donneesAdminNavigation, error) {
	var d donneesAdminNavigation
	if !estUUID(id) {
		return d, errIntrouvable()
	}
	n, err := a.navigation(ctx, a.b.pool, id)
	if err != nil {
		return d, err
	}
	if d.N, err = a.navigationEnAdmin(ctx, n); err != nil {
		return d, err
	}
	if d.Page, err = a.donneesVues(ctx, n, "navigateur", n.navigateur, heureWeb, "fr"); err != nil {
		return d, err
	}
	for _, l := range d.Page.Journal {
		if l.E.Position != nil {
			d.Positions++
		}
	}
	d.Tailles, err = a.taillesParType(ctx, id)
	return d, err
}

// supprimerNavigationAdmin : suppression définitive, comme la purge de la
// corbeille (purgerLaCorbeille) : journal, positions et fichiers en cascade,
// accès de périmètre navigation retirés ; les alertes SOS restent dans
// l'historique du bateau (RG-SOS-12, RG-SOS-13). Une navigation en cours est
// supprimée aussi ; son identifiant est retenu pour arrêter le téléphone qui
// la mène (errSupprimeeAdmin).
func (a *app) supprimerNavigationAdmin(ctx context.Context, id string) error {
	tag, err := a.b.pool.Exec(ctx, `WITH supprimee AS (
			DELETE FROM navigations WHERE id = $1 RETURNING id, navigateur_id
		), retraits AS (
			DELETE FROM acces WHERE perimetre = 'navigation' AND navigation_id IN (SELECT id FROM supprimee)
		), retenue AS (
			INSERT INTO navigations_supprimees (id, navigateur_id) SELECT id, navigateur_id FROM supprimee
			ON CONFLICT (id) DO NOTHING
		)
		INSERT INTO actions_compte (utilisateur_id, action, support)
		SELECT navigateur_id, 'Navigation supprimée par l''administration', 'serveur' FROM supprimee`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errIntrouvable()
	}
	a.pdfs.effacer(id)
	return nil
}

// errSupprimeeAdmin : envoi pour une navigation supprimée par
// l'administrateur (RG-ADM-19). Même code que la clôture automatique : les
// applications installées arrêtent alors les positions automatiques et
// affichent ce message ; un 404 les laisserait croire la navigation suivie.
func errSupprimeeAdmin() error {
	return &erreurAPI{http.StatusConflict, "navigation_cloturee",
		"Cette navigation a été supprimée par l'administration de NautiLink : ses positions ne sont plus enregistrées.", 0}
}

func (a *app) supprimeeParAdmin(ctx context.Context, id string) (bool, error) {
	if !estUUID(id) {
		return false, nil
	}
	var oui bool
	err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM navigations_supprimees WHERE id = $1)", id).Scan(&oui)
	return oui, err
}

func (a *app) routesNavigationsAdmin(mux *http.ServeMux, ca string,
	tracer func(*http.Request, *sessionAdmin, string, string, string, any) error,
	vers func(http.ResponseWriter, *http.Request, string, string) error) {

	mux.HandleFunc("GET "+ca+"/navigations", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		l, err := a.navigationsAdmin(r.Context(), "", d.Recherche)
		if err != nil {
			return err
		}
		if err := tracer(r, s, "consultation", "navigations", "", map[string]string{"recherche": d.Recherche}); err != nil {
			return err
		}
		d.Titre, d.D = "Navigations", donneesAdminNavigations{Navigations: l}
		a.rendreAdmin(w, "admin-navigations.html", d)
		return nil
	}))
	mux.HandleFunc("GET "+ca+"/utilisateurs/{id}/navigations", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		id := r.PathValue("id")
		if !estUUID(id) {
			return errIntrouvable()
		}
		p, err := a.profil(r.Context(), id)
		if err != nil {
			return err
		}
		l, err := a.navigationsAdmin(r.Context(), id, "")
		if err != nil {
			return err
		}
		al, err := a.alertesDuNavigateur(r.Context(), id)
		if err != nil {
			return err
		}
		if err := tracer(r, s, "consultation", "navigations", id, nil); err != nil {
			return err
		}
		d.Titre, d.D = "Navigations de "+p.Nom, donneesAdminNavigations{&p, l, alertesEnAdmin(al, "")}
		a.rendreAdmin(w, "admin-navigations.html", d)
		return nil
	}))
	fiche := func(w http.ResponseWriter, r *http.Request, d *donneesAdmin) error {
		n, err := a.navigationAdminDetail(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}
		if n.Page.N.Etat == "terminee" {
			pts, _, err := a.polaireNavigation(r.Context(), n.N.NavigateurID, n.N.ID)
			if err != nil {
				return err
			}
			if calculerPolaire(pts, optionsPolaire{}).maximum() > 0 {
				n.Polaire = donneesPolaireDe(pts, optionsDe(r), "fr", ca+"/navigations/"+n.N.ID+"#polaire", "")
			}
		}
		origineSeulement(w) // dalles de la carte
		d.Titre, d.D = n.N.Nom, n
		a.rendreAdmin(w, "admin-navigation.html", d)
		return nil
	}
	mux.HandleFunc("GET "+ca+"/navigations/{id}", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		if err := tracer(r, s, "consultation", "navigations", r.PathValue("id"), nil); err != nil {
			return err
		}
		return fiche(w, r, d)
	}))
	// Photos et notes vocales du journal, photo du bateau.
	mux.HandleFunc("GET "+ca+"/navigations/{id}/fichiers/{evenement}", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		id, evt := r.PathValue("id"), r.PathValue("evenement")
		if !estUUID(id) || !estUUID(evt) {
			return errIntrouvable()
		}
		var typ string
		var contenu []byte
		if err := a.b.pool.QueryRow(r.Context(), `SELECT f.type_media, f.contenu FROM fichiers f JOIN evenements e ON e.id = f.evenement_id
			WHERE f.evenement_id = $1 AND e.navigation_id = $2`, evt, id).Scan(&typ, &contenu); err != nil {
			return errIntrouvable()
		}
		w.Header().Set("Content-Type", typ)
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Content-Length", strconv.Itoa(len(contenu)))
		_, _ = w.Write(contenu)
		return nil
	}))
	mux.HandleFunc("GET "+ca+"/navigations/{id}/photo-bateau", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		if !estUUID(r.PathValue("id")) {
			return errIntrouvable()
		}
		n, err := a.navigation(r.Context(), a.b.pool, r.PathValue("id"))
		if err != nil {
			return err
		}
		return a.ecrirePhotoBateau(w, r, n.bateau)
	}))
	// Corbeille (RG-NAV-20) : mise à la corbeille d'une navigation terminée,
	// restauration ; suppression définitive avec confirmation, même en cours.
	action := func(nom, ok string, faire func(ctx context.Context, n navLigne) error) {
		mux.HandleFunc("POST "+ca+"/navigations/{id}/"+nom, a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
			id := r.PathValue("id")
			if !estUUID(id) {
				return errIntrouvable()
			}
			n, err := a.navigation(r.Context(), a.b.pool, id)
			if err != nil {
				return err
			}
			if nom == "suppression" && r.FormValue("confirmation") == "" {
				d.Erreur = "Cochez la case de confirmation pour supprimer définitivement la navigation."
				w.WriteHeader(http.StatusUnprocessableEntity)
				return fiche(w, r, d)
			}
			if err := faire(r.Context(), n); err != nil {
				if d.Erreur, err = messageErreur(err); err != nil {
					return err
				}
				w.WriteHeader(http.StatusConflict)
				return fiche(w, r, d)
			}
			if err := tracer(r, s, nom, "navigations", id, nil); err != nil {
				return err
			}
			if nom == "suppression" {
				return vers(w, r, "/utilisateurs/"+n.navigateur+"/navigations", ok)
			}
			return vers(w, r, "/navigations/"+id, ok)
		}))
	}
	action("corbeille", "corbeille", func(ctx context.Context, n navLigne) error {
		if n.enCours() {
			return errNavigationEnCours()
		}
		_, err := a.b.pool.Exec(ctx, `UPDATE navigations SET supprimee_le = $2, version = version + 1, modifiee_le = now()
			WHERE id = $1 AND supprimee_le IS NULL`, n.id, a.maintenant())
		a.pdfs.effacer(n.id)
		return err
	})
	action("restauration", "restauree", func(ctx context.Context, n navLigne) error {
		_, err := a.b.pool.Exec(ctx, `UPDATE navigations SET supprimee_le = NULL, version = version + 1, modifiee_le = now()
			WHERE id = $1 AND supprimee_le IS NOT NULL`, n.id)
		return err
	})
	action("suppression", "supprime", func(ctx context.Context, n navLigne) error {
		return a.supprimerNavigationAdmin(ctx, n.id)
	})
}
