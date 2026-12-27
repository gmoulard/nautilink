package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// Aventure à plusieurs (Roadlink, RG-GRP-01 à RG-GRP-03) : des comptes
// différents écrivent dans une même navigation, sans changer ce que voit un
// client existant. Le navigateur (créateur) ajoute parmi ses amis, termine
// pour tous et peut retirer un participant ; chacun peut quitter. Chaque
// ligne écrite par un participant porte son auteur ; chacun ne modifie ou
// ne retire que ses lignes.

type participantJSON struct {
	ID       string    `json:"id"`
	Nom      string    `json:"nom"`
	Createur bool      `json:"createur"`
	AjouteLe time.Time `json:"ajouteLe"`
}

func (a *app) estParticipant(ctx context.Context, utilisateur, navID string) (bool, error) {
	var ok bool
	err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM navigation_participants WHERE navigation_id = $1 AND utilisateur_id = $2)",
		navID, utilisateur).Scan(&ok)
	return ok, err
}

// navigationEcriture : le navigateur ou un participant ; rend vrai pour un
// participant (ses lignes portent alors son identifiant).
func (a *app) navigationEcriture(ctx context.Context, utilisateur, navID string) (navLigne, bool, error) {
	n, err := a.navigation(ctx, a.b.pool, navID)
	if errors.Is(err, pgx.ErrNoRows) {
		if oui, e := a.supprimeeParAdmin(ctx, navID); e != nil {
			err = e
		} else if oui {
			err = errSupprimeeAdmin()
		}
	}
	if err != nil {
		return n, false, err
	}
	if n.navigateur == utilisateur {
		return n, false, nil
	}
	ok, err := a.estParticipant(ctx, utilisateur, navID)
	if err != nil {
		return n, false, err
	}
	if !ok {
		// Ni navigateur ni participant : 403 pour qui voit la navigation
		// (un ami), 404 pour les autres, comme avant les participants.
		_, err := a.navigationDuNavigateur(ctx, utilisateur, navID)
		if err == nil {
			err = errIntrouvable()
		}
		return n, false, err
	}
	return n, true, nil
}

func (a *app) participants(ctx context.Context, navID string) ([]participantJSON, error) {
	n, err := a.navigation(ctx, a.b.pool, navID)
	if err != nil {
		return nil, err
	}
	l, err := a.b.pool.Query(ctx, `SELECT u.id::text, u.nom, p.ajoute_le FROM navigation_participants p
		JOIN utilisateurs u ON u.id = p.utilisateur_id WHERE p.navigation_id = $1 ORDER BY p.ajoute_le`, navID)
	if err != nil {
		return nil, err
	}
	defer l.Close()
	var nom string
	if err := a.b.pool.QueryRow(ctx, "SELECT nom FROM utilisateurs WHERE id = $1", n.navigateur).Scan(&nom); err != nil {
		return nil, err
	}
	r := []participantJSON{{ID: n.navigateur, Nom: nom, Createur: true, AjouteLe: n.debutEnr}}
	for l.Next() {
		var p participantJSON
		if err := l.Scan(&p.ID, &p.Nom, &p.AjouteLe); err != nil {
			return nil, err
		}
		r = append(r, p)
	}
	return r, l.Err()
}

// ajouterParticipant : PUT /v1/navigations/{id}/participants/{utilisateurId} ;
// le navigateur ajoute un de ses amis, tant que la navigation est en cours.
func (a *app) ajouterParticipant(ctx context.Context, utilisateur, navID, ami string) (int, error) {
	n, err := a.navigationModifiable(ctx, utilisateur, navID)
	if err != nil {
		return 0, err
	}
	if !estUUID(ami) || ami == utilisateur {
		return 0, errInvalide("Participant invalide.")
	}
	if !n.enCours() {
		return 0, &erreurAPI{http.StatusConflict, "navigation_terminee", "Cette navigation est terminée.", 0}
	}
	var ami_ bool
	if err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM acces WHERE navigateur_id = $1 AND ami_id = $2)",
		utilisateur, ami).Scan(&ami_); err != nil {
		return 0, err
	}
	if !ami_ {
		return 0, errInterdit("pas_un_ami", "Seul un de vos amis peut rejoindre l'aventure.")
	}
	tag, err := a.b.pool.Exec(ctx, "INSERT INTO navigation_participants (navigation_id, utilisateur_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", navID, ami)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() == 1 {
		return http.StatusCreated, nil
	}
	return http.StatusOK, nil
}

// retirerParticipant : le navigateur retire un participant, un participant
// se retire lui-même ; ses lignes restent (seule la suppression du compte les
// retire, RG-GRP-03).
func (a *app) retirerParticipant(ctx context.Context, utilisateur, navID, cible string) error {
	n, err := a.navigation(ctx, a.b.pool, navID)
	if err != nil {
		return err
	}
	if !estUUID(cible) {
		return errIntrouvable()
	}
	if utilisateur != n.navigateur && utilisateur != cible {
		if ok, err := a.estParticipant(ctx, utilisateur, navID); err != nil {
			return err
		} else if !ok {
			return errIntrouvable()
		}
		return errInterdit("interdit", "Seul le créateur retire un autre participant.")
	}
	_, err = a.b.pool.Exec(ctx, "DELETE FROM navigation_participants WHERE navigation_id = $1 AND utilisateur_id = $2", navID, cible)
	return err
}

// ligneModifiable : chacun ne modifie ou ne retire que ses lignes (RG-GRP-02).
func (a *app) ligneModifiable(ctx context.Context, utilisateur, navID, id string) error {
	var auteur *string
	if err := a.b.pool.QueryRow(ctx, "SELECT auteur_id::text FROM evenements WHERE id = $1 AND navigation_id = $2", id, navID).Scan(&auteur); err != nil {
		return errIntrouvable()
	}
	n, err := a.navigation(ctx, a.b.pool, navID)
	if err != nil {
		return err
	}
	propre := (auteur == nil && utilisateur == n.navigateur) || (auteur != nil && *auteur == utilisateur)
	if !propre {
		return errInterdit("ligne_d_un_autre", "Vous ne modifiez que ce que vous avez écrit.")
	}
	return nil
}

func (a *app) routesParticipants(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/participants", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		id := r.PathValue("navigationId")
		if _, _, err := a.navigationVue(r.Context(), s.utilisateur, id); err != nil {
			return err
		}
		l, err := a.participants(r.Context(), id)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, map[string]any{"participants": l})
		return nil
	}))
	mux.HandleFunc("PUT "+v+"/navigations/{navigationId}/participants/{utilisateurId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		code, err := a.ajouterParticipant(r.Context(), s.utilisateur, r.PathValue("navigationId"), r.PathValue("utilisateurId"))
		if err != nil {
			return err
		}
		l, err := a.participants(r.Context(), r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		ecrireJSON(w, code, map[string]any{"participants": l})
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/navigations/{navigationId}/participants/{utilisateurId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.retirerParticipant(r.Context(), s.utilisateur, r.PathValue("navigationId"), r.PathValue("utilisateurId")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
}
