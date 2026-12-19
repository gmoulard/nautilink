package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connexions à la base (TODO-4.88, D-456) : 10 au plus (pool_max_conns de
// NAUTILINK_BASE l'emporte) ; quand toutes sont prises, une requête attend
// une connexion 5 secondes au plus, puis échoue en 503 avec Retry-After au
// lieu d'attendre jusqu'à 60 s.
const (
	connexionsParDefaut = 10
	delaiConnexion      = 5 * time.Second
)

var errBaseChargee = &erreurAPI{http.StatusServiceUnavailable, "serveur_charge",
	"Serveur très chargé, nouvel essai dans quelques instants.", 30 * time.Second}

type bassin struct {
	*pgxpool.Pool
	delai time.Duration
}

func nouveauBassin(p *pgxpool.Pool) *bassin { return &bassin{Pool: p, delai: delaiConnexion} }

// place : attend qu'une connexion soit libre, au plus `delai`.
func (b *bassin) place(ctx context.Context) error {
	if b.Stat().AcquiredConns() < b.Config().MaxConns {
		return nil
	}
	fin := time.Now().Add(b.delai)
	for b.Stat().AcquiredConns() >= b.Config().MaxConns {
		if time.Now().After(fin) {
			return errBaseChargee
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
	return nil
}

func (b *bassin) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if err := b.place(ctx); err != nil {
		return pgconn.CommandTag{}, err
	}
	return b.Pool.Exec(ctx, sql, args...)
}

func (b *bassin) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if err := b.place(ctx); err != nil {
		return nil, err
	}
	return b.Pool.Query(ctx, sql, args...)
}

func (b *bassin) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if err := b.place(ctx); err != nil {
		return ligneEnErreur{err}
	}
	return b.Pool.QueryRow(ctx, sql, args...)
}

func (b *bassin) Begin(ctx context.Context) (pgx.Tx, error) {
	if err := b.place(ctx); err != nil {
		return nil, err
	}
	return b.Pool.Begin(ctx)
}

type ligneEnErreur struct{ err error }

func (l ligneEnErreur) Scan(...any) error { return l.err }

// navigationSupprimee : l'écriture d'une tâche de fond pour une navigation
// supprimée entre-temps (clé étrangère evenements_navigation_id_fkey) n'est
// pas une erreur.
func navigationSupprimee(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23503"
}
