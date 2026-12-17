package main

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Liste blanche des administrateurs (RG-ADM-07, RG-ADM-18, D-376) : les
// adresses de la variable NAUTILINK_ADMINS, plus celles ajoutées sur l'écran
// « Réglages » de l'espace administrateur, gardées en base (table reglages,
// clé « admins », une adresse par ligne). Relue à chaque requête : une
// adresse retirée perd l'accès aussitôt.

const cleAdmins = "admins"

// adminsEcran : adresses ajoutées sur l'écran « Réglages », avec la date et
// l'auteur du dernier changement.
func (a *app) adminsEcran(ctx context.Context) (adresses []string, le time.Time, par string, err error) {
	var v string
	err = a.b.pool.QueryRow(ctx, "SELECT valeur, modifie_le, modifie_par FROM reglages WHERE cle = $1", cleAdmins).Scan(&v, &le, &par)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, le, "", nil
	}
	for _, l := range strings.Split(v, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			adresses = append(adresses, l)
		}
	}
	return adresses, le, par, err
}

// estAdmin : adresse dans NAUTILINK_ADMINS ou ajoutée sur l'écran « Réglages ».
func (a *app) estAdmin(ctx context.Context, email string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return false, nil
	}
	if slices.Contains(a.cfg.Admins, email) {
		return true, nil
	}
	ecran, _, _, err := a.adminsEcran(ctx)
	return slices.Contains(ecran, email), err
}

// adresseAdmin : une ligne de la carte « Administrateurs ».
type adresseAdmin struct {
	Email    string
	Variable bool // posée par NAUTILINK_ADMINS : ne se retire pas sur l'écran
}

type donneesAdmins struct {
	Adresses []adresseAdmin
	Le       time.Time
	Par      string
}

func (a *app) donneesReglageAdmins(ctx context.Context) (donneesAdmins, error) {
	ecran, le, par, err := a.adminsEcran(ctx)
	d := donneesAdmins{Le: le, Par: par}
	for _, e := range a.cfg.Admins {
		d.Adresses = append(d.Adresses, adresseAdmin{Email: e, Variable: true})
	}
	for _, e := range ecran {
		if !slices.Contains(a.cfg.Admins, e) {
			d.Adresses = append(d.Adresses, adresseAdmin{Email: e})
		}
	}
	return d, err
}

// enregistrerAdmins : liste de l'écran, entière, à la place de l'ancienne.
func (a *app) enregistrerAdmins(ctx context.Context, adresses []string, par string) error {
	if len(adresses) == 0 {
		_, err := a.b.pool.Exec(ctx, "DELETE FROM reglages WHERE cle = $1", cleAdmins)
		return err
	}
	_, err := a.b.pool.Exec(ctx, `INSERT INTO reglages (cle, valeur, modifie_par) VALUES ($1, $2, $3)
		ON CONFLICT (cle) DO UPDATE SET valeur = excluded.valeur, modifie_le = now(), modifie_par = excluded.modifie_par`,
		cleAdmins, strings.Join(adresses, "\n"), par)
	return err
}

func (a *app) routesReglagesAdmins(mux *http.ServeMux, ca string,
	tracer func(*http.Request, *sessionAdmin, string, string, string, any) error,
	vers func(http.ResponseWriter, *http.Request, string, string) error,
	refus func(http.ResponseWriter, *http.Request, *donneesAdmin, error) error) {
	mux.HandleFunc("POST "+ca+"/reglages/admins", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		email, err := normaliserEmail(r.FormValue("email"))
		if err != nil {
			return refus(w, r, d, errInvalide("Cette adresse e-mail n'est pas valide."))
		}
		ecran, _, _, err := a.adminsEcran(r.Context())
		if err != nil {
			return err
		}
		if slices.Contains(ecran, email) || slices.Contains(a.cfg.Admins, email) {
			return refus(w, r, d, errInvalide("Cette adresse est déjà dans la liste des administrateurs."))
		}
		if err := a.enregistrerAdmins(r.Context(), append(ecran, email), s.email); err != nil {
			return err
		}
		if err := tracer(r, s, "ajout", "reglages", cleAdmins, map[string]string{"email": email}); err != nil {
			return err
		}
		return vers(w, r, "/reglages", "admin-ajoute")
	}))
	mux.HandleFunc("POST "+ca+"/reglages/admins/suppression", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
		if email == strings.ToLower(s.email) {
			return refus(w, r, d, errInvalide("Vous ne pouvez pas retirer votre propre adresse."))
		}
		ecran, _, _, err := a.adminsEcran(r.Context())
		if err != nil {
			return err
		}
		i := slices.Index(ecran, email)
		if i < 0 {
			return refus(w, r, d, errInvalide("Cette adresse n'a pas été ajoutée sur cet écran : celles de la variable NAUTILINK_ADMINS se retirent sur le serveur."))
		}
		if err := a.enregistrerAdmins(r.Context(), slices.Delete(ecran, i, i+1), s.email); err != nil {
			return err
		}
		if err := tracer(r, s, "suppression", "reglages", cleAdmins, map[string]string{"email": email}); err != nil {
			return err
		}
		return vers(w, r, "/reglages", "admin-retire")
	}))
}
