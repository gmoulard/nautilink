package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Mise à jour automatique du serveur sur le Pi (RG-ADM-13, D-292) : le
// service « mise-a-jour » de compose.yaml (Watchtower) ne vérifie pas seul ;
// toutes les 5 minutes, tant que l'administrateur n'a pas désactivé la mise
// à jour automatique (activée par défaut), le serveur lui demande de
// télécharger la dernière image :latest et, si elle a changé, de recréer le
// service « nautilink ». Sans NAUTILINK_MISE_A_JOUR : rien.

const (
	cleMiseAJour        = "mise_a_jour_auto"
	intervalleMiseAJour = 5 * time.Minute
)

// etatMiseAJour : dernière demande faite au service de mise à jour, gardée
// en mémoire (perdue au redémarrage qui suit une mise à jour).
type etatMiseAJour struct {
	mu      sync.Mutex
	enCours bool
	le      time.Time
	erreur  string
}

// miseAJourActive : réglage de l'écran « Réglages » ; absent : activée.
func (a *app) miseAJourActive(ctx context.Context) (actif bool, le time.Time, par string, err error) {
	var v string
	err = a.b.pool.QueryRow(ctx, "SELECT valeur, modifie_le, modifie_par FROM reglages WHERE cle = $1", cleMiseAJour).Scan(&v, &le, &par)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, time.Time{}, "", nil
	}
	return v != "non", le, par, err
}

// miseAJourAuto : tâche de la minute ; une demande toutes les 5 minutes au
// plus, en arrière-plan (le téléchargement peut être long, et la demande
// s'interrompt quand le service est recréé).
func (a *app) miseAJourAuto(ctx context.Context) error {
	if a.cfg.MiseAJour == "" {
		return nil
	}
	actif, _, _, err := a.miseAJourActive(ctx)
	if err != nil || !actif {
		return err
	}
	e := &a.miseAJour
	e.mu.Lock()
	if e.enCours || (!e.le.IsZero() && time.Since(e.le) < intervalleMiseAJour) {
		e.mu.Unlock()
		return nil
	}
	e.enCours, e.le = true, time.Now()
	e.mu.Unlock()
	go func() {
		err := a.demanderMiseAJour(ctx)
		e.mu.Lock()
		e.enCours, e.erreur = false, ""
		if err != nil {
			e.erreur = err.Error()
		}
		e.mu.Unlock()
		if err != nil {
			log.Printf("mise à jour automatique : %v", err)
		}
	}()
	return nil
}

// demanderMiseAJour : POST /v1/update de Watchtower, avec son jeton.
func (a *app) demanderMiseAJour(ctx context.Context) error {
	ctx, fin := context.WithTimeout(ctx, 10*time.Minute)
	defer fin()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.cfg.MiseAJour, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.cfg.MiseAJourJeton)
	rep, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer rep.Body.Close()
	if rep.StatusCode/100 != 2 {
		return errors.New("service de mise à jour : réponse " + rep.Status)
	}
	return nil
}

type donneesMiseAJour struct {
	Service bool // NAUTILINK_MISE_A_JOUR posée
	Actif   bool
	Le      time.Time // dernier changement du réglage ; zéro : jamais
	Par     string
	Demande time.Time // dernière demande au service ; zéro : aucune
	EnCours bool
	Erreur  string
}

func (a *app) donneesMiseAJour(ctx context.Context) (donneesMiseAJour, error) {
	d := donneesMiseAJour{Service: a.cfg.MiseAJour != ""}
	var err error
	d.Actif, d.Le, d.Par, err = a.miseAJourActive(ctx)
	e := &a.miseAJour
	e.mu.Lock()
	d.Demande, d.EnCours, d.Erreur = e.le, e.enCours, e.erreur
	e.mu.Unlock()
	return d, err
}

func (a *app) routesMiseAJourAdmin(mux *http.ServeMux, ca string,
	tracer func(*http.Request, *sessionAdmin, string, string, string, any) error,
	vers func(http.ResponseWriter, *http.Request, string, string) error) {
	mux.HandleFunc("POST "+ca+"/reglages/mise-a-jour", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		v := "non"
		if r.FormValue("auto") == "oui" {
			v = "oui"
		}
		if _, err := a.b.pool.Exec(r.Context(), `INSERT INTO reglages (cle, valeur, modifie_par) VALUES ($1, $2, $3)
			ON CONFLICT (cle) DO UPDATE SET valeur = excluded.valeur, modifie_le = now(), modifie_par = excluded.modifie_par`,
			cleMiseAJour, v, s.email); err != nil {
			return err
		}
		if err := tracer(r, s, "modification", "reglages", cleMiseAJour, map[string]string{"valeur": v}); err != nil {
			return err
		}
		if v == "oui" {
			return vers(w, r, "/reglages", "mise-a-jour-active")
		}
		return vers(w, r, "/reglages", "mise-a-jour-desactivee")
	}))
}
