package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// Mot de passe d'un utilisateur depuis l'espace administrateur (RG-ADM-20,
// D-22dec26-07:20-318) : envoi du lien « Mot de passe oublié ? » ou mot de
// passe mis par l'administrateur, aussi pour un compte créé par Google ou
// Apple. Le mot de passe n'est écrit ni au journal de l'administration ni
// dans les journaux du serveur.

func init() {
	messagesAdmin["lien-mot-de-passe"] = "E-mail envoyé : le lien « Mot de passe oublié ? » est valable 1 heure et ne sert qu'une fois."
	messagesAdmin["mot-de-passe-mis"] = "Mot de passe mis : les sessions ouvertes du compte sont fermées."
}

var errSansAdresse = errInvalide("Ce compte n'a pas d'adresse e-mail : il passe par « Protéger mon compte ».")

// lienMotDePasseParAdmin : envoie au compte le lien « Mot de passe oublié ? »
// comme s'il l'avait demandé lui-même, sans les limites d'envoi.
func (a *app) lienMotDePasseParAdmin(ctx context.Context, r *http.Request, id string) error {
	var nom, l, email string
	err := a.b.pool.QueryRow(ctx, "SELECT nom, langue, coalesce(email, '') FROM utilisateurs WHERE id = $1", id).Scan(&nom, &l, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return errIntrouvable()
	}
	if err != nil {
		return err
	}
	if email == "" {
		return errSansAdresse
	}
	return a.envoyerLienMotDePasse(ctx, r, id, nom, l, email)
}

// motDePasseParAdmin : met un mot de passe au compte (mêmes règles de
// validité que RG-CPT-10), ferme ses sessions et invalide ses liens en cours.
func (a *app) motDePasseParAdmin(ctx context.Context, id, mdp string) error {
	if err := validerMotDePasse(mdp); err != nil {
		return err
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var email string
	err = tx.QueryRow(ctx, "UPDATE utilisateurs SET mot_de_passe = $2 WHERE id = $1 AND coalesce(email, '') <> '' RETURNING email",
		id, hacherMotDePasse(mdp)).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		var existe bool
		if e := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM utilisateurs WHERE id = $1)", id).Scan(&existe); e != nil {
			return e
		}
		if existe {
			return errSansAdresse
		}
		return errIntrouvable()
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE jetons_email SET utilise_le = now()
		WHERE utilisateur_id = $1 AND objet = 'mot_de_passe' AND utilise_le IS NULL`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE utilisateur_id = $1", id); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	a.limConnexionEmail.oublier("email:" + email)
	return nil
}

func (a *app) routesMotDePasseAdmin(mux *http.ServeMux, ca string,
	tracer func(*http.Request, *sessionAdmin, string, string, string, any) error,
	vers func(http.ResponseWriter, *http.Request, string, string) error,
	fiche func(http.ResponseWriter, *http.Request, *sessionAdmin, *donneesAdmin) error) {
	mux.HandleFunc("POST "+ca+"/utilisateurs/{id}/mot-de-passe", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		id := r.PathValue("id")
		if !estUUID(id) {
			return errIntrouvable()
		}
		action, ok := r.FormValue("action"), ""
		var err error
		switch action {
		case "lien":
			ok, err = "lien-mot-de-passe", a.lienMotDePasseParAdmin(r.Context(), r, id)
		case "definir":
			ok, err = "mot-de-passe-mis", a.motDePasseParAdmin(r.Context(), id, r.FormValue("motdepasse"))
		default:
			err = errInvalide("Action inconnue.")
		}
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			w.WriteHeader(http.StatusUnprocessableEntity)
			return fiche(w, r, s, d)
		}
		// Jamais le mot de passe : seulement l'action.
		if err := tracer(r, s, "modification", "mot_de_passe", id, map[string]string{"action": action}); err != nil {
			return err
		}
		return vers(w, r, "/utilisateurs/"+id, ok)
	}))
}
