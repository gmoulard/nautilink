package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Cache des réponses de Météo-France (RG-NAV-38, D-374, TODO-4.55) : une
// même donnée (modèle, donnée, calcul, heure de prévision, morceau de
// grille) n'est demandée qu'une fois, pour toutes les météos : départ,
// arrivée, vent de chaque position (RG-NAV-55). Gardé en base (table
// cache_meteo) pour survivre aux redémarrages ; sans base (essais sans
// PostgreSQL), en mémoire.

const (
	// attenteCalcul : un calcul pas encore publié n'est pas redemandé avant
	// 10 minutes (D-374).
	attenteCalcul = 10 * time.Minute
	// dureeCache : entrées de plus de 7 jours effacées (D-374).
	dureeCache = 7 * 24 * time.Hour
	// dureeCacheVagues : les cartes de vagues (jusqu'à 4 Mo par heure pour la
	// grille du monde) ne servent plus une heure après leur échéance
	// (D-27dec26-21:31-254).
	dureeCacheVagues = 24 * time.Hour
	modeleVagues     = "MFWAM"
	// pointsMorceau : côté d'un morceau de grille WCS, en pas de grille :
	// carré aligné de 10 pas (11 × 11 points), qui sert à tous les points
	// qu'il couvre (D-374).
	pointsMorceau = 10
)

// cleMeteo : clé d'une entrée du cache. Une entrée sans contenu marque un
// calcul pas encore publié pour cette donnée à cette heure (morceau vide :
// valable pour tous les morceaux ; par donnée, pour qu'une couverture
// absente d'un modèle, comme les rafales, ne cache pas les autres).
type cleMeteo struct {
	modele, donnee string
	calcul, heure  time.Time
	morceau        string
}

func (c cleMeteo) String() string {
	return fmt.Sprintf("%s %s %s %s %s", c.modele, c.donnee, c.calcul.UTC().Format(time.RFC3339), c.heure.UTC().Format(time.RFC3339), c.morceau)
}

// marque : clé de la marque « calcul pas encore publié » de cette clé.
func (c cleMeteo) marque() cleMeteo {
	return cleMeteo{modele: c.modele, donnee: c.donnee, calcul: c.calcul, heure: c.heure}
}

// entreeMeteo : contenu gardé (nil : calcul pas encore publié) et heure de
// la demande à Météo-France.
type entreeMeteo struct {
	contenu   []byte
	demandeLe time.Time
}

type cacheMeteo interface {
	lire(ctx context.Context, c cleMeteo) (entreeMeteo, bool, error)
	ecrire(ctx context.Context, c cleMeteo, e entreeMeteo) error
	// purger : entrées demandées avant « avant » effacées, avant « avantVagues »
	// pour les cartes de vagues.
	purger(ctx context.Context, avant, avantVagues time.Time) (int64, error)
}

// cacheMeteoMemoire : cache sans base (essais sans PostgreSQL).
type cacheMeteoMemoire struct {
	mu sync.Mutex
	m  map[cleMeteo]entreeMeteo
}

func (c *cacheMeteoMemoire) lire(_ context.Context, k cleMeteo) (entreeMeteo, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[normaliserCle(k)]
	return e, ok, nil
}

func (c *cacheMeteoMemoire) ecrire(_ context.Context, k cleMeteo, e entreeMeteo) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[cleMeteo]entreeMeteo{}
	}
	c.m[normaliserCle(k)] = e
	return nil
}

func (c *cacheMeteoMemoire) purger(_ context.Context, avant, avantVagues time.Time) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var n int64
	for k, e := range c.m {
		if e.demandeLe.Before(avant) || k.modele == modeleVagues && e.demandeLe.Before(avantVagues) {
			delete(c.m, k)
			n++
		}
	}
	return n, nil
}

func normaliserCle(k cleMeteo) cleMeteo {
	k.calcul, k.heure = k.calcul.UTC(), k.heure.UTC()
	return k
}

// cacheMeteoBase : cache en base (table cache_meteo, migration 47).
type cacheMeteoBase struct{ b *base }

func (c cacheMeteoBase) lire(ctx context.Context, k cleMeteo) (entreeMeteo, bool, error) {
	var e entreeMeteo
	err := c.b.pool.QueryRow(ctx, `SELECT contenu, demande_le FROM cache_meteo
		WHERE modele = $1 AND donnee = $2 AND calcul = $3 AND heure = $4 AND morceau = $5`,
		k.modele, k.donnee, k.calcul, k.heure, k.morceau).Scan(&e.contenu, &e.demandeLe)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, false, nil
	}
	return e, err == nil, err
}

func (c cacheMeteoBase) ecrire(ctx context.Context, k cleMeteo, e entreeMeteo) error {
	_, err := c.b.pool.Exec(ctx, `INSERT INTO cache_meteo (modele, donnee, calcul, heure, morceau, contenu, demande_le)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (modele, donnee, calcul, heure, morceau) DO UPDATE SET contenu = EXCLUDED.contenu, demande_le = EXCLUDED.demande_le`,
		k.modele, k.donnee, k.calcul, k.heure, k.morceau, e.contenu, e.demandeLe)
	return err
}

func (c cacheMeteoBase) purger(ctx context.Context, avant, avantVagues time.Time) (int64, error) {
	ct, err := c.b.pool.Exec(ctx, "DELETE FROM cache_meteo WHERE demande_le < $1 OR (modele = $3 AND demande_le < $2)", avant, avantVagues, modeleVagues)
	return ct.RowsAffected(), err
}

// leCache : cache en service ; en mémoire si aucun n'est posé.
func (m *meteoFrance) leCache() cacheMeteo {
	m.muCache.Lock()
	defer m.muCache.Unlock()
	if m.cache == nil {
		m.cache = &cacheMeteoMemoire{}
	}
	return m.cache
}

// obtenirEnCache : contenu de la clé, pris dans le cache, sinon demandé à
// Météo-France à l'adresse et gardé ; filtre (facultatif) réduit la
// réponse à ce qui est gardé. errMeteoIntrouvable si le calcul n'est pas
// publié (demande gardée 10 minutes : pas de nouvel appel avant).
func (m *meteoFrance) obtenirEnCache(ctx context.Context, k cleMeteo, adresse string, limite int64, maintenant time.Time, filtre func([]byte) ([]byte, error)) ([]byte, error) {
	c := m.leCache()
	if e, ok, err := c.lire(ctx, k); err != nil {
		return nil, err
	} else if ok && e.contenu != nil {
		m.lus.Add(1)
		return e.contenu, nil
	}
	if e, ok, err := c.lire(ctx, k.marque()); err != nil {
		return nil, err
	} else if ok && maintenant.Sub(e.demandeLe) < attenteCalcul {
		return nil, errMeteoIntrouvable
	}
	b, err := m.obtenir(ctx, adresse, limite)
	if errors.Is(err, errMeteoIntrouvable) {
		if err := c.ecrire(ctx, k.marque(), entreeMeteo{demandeLe: maintenant}); err != nil {
			return nil, err
		}
		return nil, errMeteoIntrouvable
	}
	if err != nil {
		return nil, err
	}
	if filtre != nil {
		if b, err = filtre(b); err != nil {
			return nil, err
		}
	}
	if err := c.ecrire(ctx, k, entreeMeteo{contenu: b, demandeLe: maintenant}); err != nil {
		return nil, err
	}
	return b, nil
}

// purgerCache : entrées de plus de 7 jours (24 heures pour les vagues) effacées, et nombre d'appels à
// Météo-France écrit dans le journal du serveur depuis le passage précédent.
func (m *meteoFrance) purgerCache(ctx context.Context, maintenant time.Time) error {
	n, err := m.leCache().purger(ctx, maintenant.Add(-dureeCache), maintenant.Add(-dureeCacheVagues))
	if err != nil {
		return err
	}
	m.journaliserAppels(n)
	return nil
}

// journaliserAppels : nombre d'appels à Météo-France et de données lues
// dans le cache depuis la ligne précédente du journal.
func (m *meteoFrance) journaliserAppels(effacees int64) {
	appels, lus := m.appels.Swap(0), m.lus.Swap(0)
	if appels == 0 && lus == 0 && effacees == 0 {
		return
	}
	log.Printf("Météo-France : %d appels, %d données lues dans le cache, %d entrées périmées effacées", appels, lus, effacees)
}

// morceauWCS : morceau de grille demandé pour un point : carré aligné de
// pointsMorceau pas de côté, élargi d'un demi-pas pour en avoir les points
// du bord, borné au domaine du modèle (D-374).
func (mod modeleWCS) morceauWCS(lat, lon float64) (latMin, latMax, lonMin, lonMax float64) {
	cote := pointsMorceau * mod.pas
	i, j := math.Floor(lat/cote+1e-9), math.Floor(lon/cote+1e-9)
	latMin, latMax = i*cote-mod.pas/2, (i+1)*cote+mod.pas/2
	lonMin, lonMax = j*cote-mod.pas/2, (j+1)*cote+mod.pas/2
	latMin, latMax = math.Max(latMin, mod.latMin), math.Min(latMax, mod.latMax)
	lonMin, lonMax = math.Max(lonMin, mod.lonMin), math.Min(lonMax, mod.lonMax)
	return
}
