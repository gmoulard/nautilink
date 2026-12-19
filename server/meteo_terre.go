package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

// Météo de terre des sorties de Roadlink (API commune, lot 23) : température
// à 2 m et pluie de l'heure au point de chaque position, du même modèle que
// le vent (AROME, sinon ARPEGE), mêmes délais et même cache. Réservée aux
// sorties de l'application fil_de_route : rien de changé pour NautiLink
// (RG-APP-05).

const (
	couvertureTemperature = "TEMPERATURE__SPECIFIC_HEIGHT_LEVEL_ABOVE_GROUND"
	// couverturePluie : cumul des précipitations depuis le début du calcul ;
	// la pluie de l'heure est la différence entre deux heures rondes.
	couverturePluie = "TOTAL_WATER_PRECIPITATION__GROUND_OR_WATER_SURFACE"
)

// meteoTerreJSON : météo de terre gardée avec une position (colonne
// meteo_terre des événements) et rendue par l'API (schéma MeteoTerre).
type meteoTerreJSON struct {
	TemperatureCelsius *float64  `json:"temperatureCelsius,omitempty"`
	PluieMmHeure       *float64  `json:"pluieMmHeure,omitempty"`
	HeurePrevision     time.Time `json:"heurePrevision"`
	Source             string    `json:"source"`
	Modele             string    `json:"modele"`
	ReleveLe           time.Time `json:"releveLe"`
}

// releverMeteoTerre : température (interpolée entre les heures rondes) et
// pluie de l'heure ronde qui précède t ; errMeteoIntrouvable si ni l'une ni
// l'autre n'est donnée.
func (m *meteoFrance) releverMeteoTerre(ctx context.Context, lat, lon float64, t, maintenant time.Time) (meteoTerreJSON, error) {
	t = t.UTC().Truncate(time.Minute)
	mod := m.modeleVent(lat, lon)
	h0 := t.Truncate(time.Hour)
	r := meteoTerreJSON{HeurePrevision: t, Source: sourceMeteo, Modele: mod.nom, ReleveLe: maintenant.UTC()}
	a, err := m.valeurWCSA(ctx, mod, couvertureTemperature, 2, lat, lon, h0, maintenant)
	switch {
	case err == nil:
		k, p := a, t.Sub(h0).Hours()
		if p > 0 {
			if b, err := m.valeurWCSA(ctx, mod, couvertureTemperature, 2, lat, lon, h0.Add(time.Hour), maintenant); err == nil {
				k = a + p*(b-a)
			} else if !errors.Is(err, errMeteoIntrouvable) {
				return r, err
			}
		}
		r.TemperatureCelsius = arrondiA(k-273.15, 1)
	case !errors.Is(err, errMeteoIntrouvable):
		return r, err
	}
	c0, err := m.valeurWCSA(ctx, mod, couverturePluie, 0, lat, lon, h0, maintenant)
	switch {
	case err == nil:
		c1, err := m.valeurWCSA(ctx, mod, couverturePluie, 0, lat, lon, h0.Add(time.Hour), maintenant)
		switch {
		case err == nil:
			r.PluieMmHeure = arrondiA(math.Max(0, c1-c0), 1)
		case !errors.Is(err, errMeteoIntrouvable):
			return r, err
		}
	case !errors.Is(err, errMeteoIntrouvable):
		return r, err
	}
	if r.TemperatureCelsius == nil && r.PluieMmHeure == nil {
		return r, errMeteoIntrouvable
	}
	return r, nil
}

// meteoTerreDesPositions : tâche de fond, sur le modèle de ventsDesPositions :
// météo de terre de chaque position (et du début) d'une sortie de Roadlink
// encore sans relevé ; introuvable ou plus d'une heure après la réception :
// position gardée sans météo ; Météo-France ne répond pas : nouvel essai au
// passage suivant.
func (a *app) meteoTerreDesPositions(ctx context.Context) error {
	m := a.meteo
	if m == nil || !m.actif() {
		return nil
	}
	debut := time.Now()
	now := a.maintenant()
	type position struct {
		id       string
		lat, lon float64
		heure    time.Time
		recu     time.Time
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT e.id, e.latitude, e.longitude, coalesce(e.heure_position, e.heure_acquisition), e.recu_le
		FROM evenements e JOIN navigations n ON n.id = e.navigation_id
		WHERE n.application = 'fil_de_route' AND e.type IN ('position_automatique', 'position_manuelle', 'debut')
		AND e.meteo_terre_cherche_le IS NULL AND e.latitude IS NOT NULL
		AND e.supprime_le IS NULL AND n.supprimee_le IS NULL
		ORDER BY e.recu_le DESC LIMIT $1`, positionsParPassage)
	if err != nil {
		return err
	}
	aChercher, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (position, error) {
		var p position
		return p, l.Scan(&p.id, &p.lat, &p.lon, &p.heure, &p.recu)
	})
	if err != nil {
		return err
	}
	for _, p := range aChercher {
		if time.Since(debut) > dureeVents || ctx.Err() != nil {
			break
		}
		v, err := m.releverMeteoTerre(ctx, p.lat, p.lon, p.heure, now)
		switch {
		case err == nil:
			b, _ := json.Marshal(v)
			_, err = a.b.pool.Exec(ctx, `UPDATE evenements SET meteo_terre = $2, meteo_terre_cherche_le = $3, modification = nextval('modifications')
				WHERE id = $1`, p.id, b, now)
		case errors.Is(err, errMeteoIntrouvable), now.Sub(p.recu) >= delaiMeteo:
			_, err = a.b.pool.Exec(ctx, "UPDATE evenements SET meteo_terre_cherche_le = $2 WHERE id = $1", p.id, now)
		default:
			log.Printf("météo de terre des positions : %v", err)
			m.journaliserAppels(0)
			return nil
		}
		if err != nil {
			return err
		}
	}
	m.journaliserAppels(0)
	return nil
}

// derniereMeteoTerre : météo de terre de la dernière position qui en a une ;
// nil sans relevé.
func (a *app) derniereMeteoTerre(ctx context.Context, navID string) (json.RawMessage, error) {
	var b []byte
	err := a.b.pool.QueryRow(ctx, `SELECT meteo_terre FROM evenements WHERE navigation_id = $1 AND meteo_terre IS NOT NULL AND supprime_le IS NULL
		ORDER BY heure_acquisition DESC LIMIT 1`, navID).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return b, err
}
