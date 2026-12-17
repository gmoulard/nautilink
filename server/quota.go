package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// Offre gratuite et abonnement (RG-ECO-13, D-367) : la navigation est
// gratuite, sans limite de temps. Seul l'état de l'abonnement compte encore :
// SMS du serveur (sms_serveur.go) et conservation des photos et des notes
// vocales (effacement_medias.go).

// minutesGratuites : temps disponible annoncé aux applications mobiles
// d'avant la 0.6.22, qui affichent encore un quota de 24 heures.
const minutesGratuites = 24 * 60

type abonnementJSON struct {
	Actif bool       `json:"actif"`
	Canal *string    `json:"canal"`
	Debut *time.Time `json:"debut"`
	Fin   *time.Time `json:"fin"`
}

// abonnement : un seul état par compte, quel que soit le canal (RG-ECO-07) ;
// actif de son début à sa fin, 10 ans après (RG-ECO-06). Souscription par
// Google Play et l'App Store : achats.go ; par Stripe sur le Web : stripe.go.
func (a *app) abonnement(ctx context.Context, utilisateur string, t time.Time) (abonnementJSON, error) {
	var ab abonnementJSON
	err := a.b.pool.QueryRow(ctx, "SELECT canal, debut, fin FROM abonnements WHERE utilisateur_id = $1", utilisateur).
		Scan(&ab.Canal, &ab.Debut, &ab.Fin)
	if errors.Is(err, pgx.ErrNoRows) {
		return abonnementJSON{}, nil
	}
	ab.Actif = err == nil && !ab.Debut.After(t) && ab.Fin.After(t)
	return ab, err
}

// quotaJSON : forme gardée pour les applications installées ; jamais épuisé
// depuis la navigation gratuite sans limite (RG-ECO-13).
type quotaJSON struct {
	ConsommeMinutes      int            `json:"consommeMinutes"`
	DisponibleMinutes    int            `json:"disponibleMinutes"`
	ProchainesMinutes    []struct{}     `json:"prochainesMinutes"`
	Epuise               bool           `json:"epuise"`
	ClotureAutomatiqueLe *time.Time     `json:"clotureAutomatiqueLe"`
	Abonnement           abonnementJSON `json:"abonnement"`
}

// quota : GET /v1/quota (RG-ECO-09) : état de l'abonnement.
func (a *app) quota(ctx context.Context, utilisateur string) (quotaJSON, error) {
	ab, err := a.abonnement(ctx, utilisateur, a.maintenant())
	return quotaJSON{DisponibleMinutes: minutesGratuites, ProchainesMinutes: []struct{}{}, Abonnement: ab}, err
}

// abonne : vrai avec un abonnement actif.
func (a *app) abonne(ctx context.Context, utilisateur string) (bool, error) {
	ab, err := a.abonnement(ctx, utilisateur, a.maintenant())
	return ab.Actif, err
}

func (a *app) routesQuota(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/quota", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		q, err := a.quota(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, q)
		return nil
	}))
}
