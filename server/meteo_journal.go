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

// Météo dans le journal de bord (RG-NAV-57, D-377, TODO-4.56) : pendant une
// navigation en cours, le serveur relève toutes les 5 minutes le vent de
// Météo-France à la dernière position connue (mêmes modèles et même cache
// que le vent des positions, RG-NAV-55, D-374) et n'écrit un élément
// « meteo » dans le journal que si le vent affiché a changé depuis le
// dernier élément météo de la navigation (le premier relevé est toujours
// écrit). L'élément n'a pas de position : il ne compte ni pour le tracé, ni
// pour la dernière position, ni pour l'alerte de retard.

// intervalleMeteoJournal : rythme des relevés, à heure fixe, quelle que
// soit la fréquence des positions automatiques.
const intervalleMeteoJournal = 5 * time.Minute

// ventAffiche : valeurs comparées d'un vent : force et rafales arrondies au
// nœud, direction arrondie à 10° (-1 : rafales absentes).
func ventAffiche(v *ventJSON) [3]int {
	r := -1
	if v.RafalesNoeuds != nil {
		r = int(math.Round(*v.RafalesNoeuds))
	}
	d := (int(math.Round(float64(v.DirectionDegres)/10)) * 10) % 360
	return [3]int{int(math.Round(v.VitesseNoeuds)), r, d}
}

// meteoChange : vrai si le vent [nouveau] s'affiche autrement que [ancien]
// (ancien nil : premier relevé de la navigation).
func meteoChange(ancien, nouveau *ventJSON) bool {
	return ancien == nil || ventAffiche(ancien) != ventAffiche(nouveau)
}

// meteoDuJournal : tâche de fond (une par minute) : relevé des navigations
// en cours dont le dernier relevé a 5 minutes ou plus. Météo-France ne
// donne pas l'heure : relevé compté comme fait, rien d'écrit ; Météo-France
// ne répond pas : nouvel essai au passage suivant.
func (a *app) meteoDuJournal(ctx context.Context) error {
	m := a.meteo
	if m == nil || !m.actif() {
		return nil
	}
	now := a.maintenant()
	type nav struct {
		id       string
		lat, lon float64
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT n.id::text, p.latitude, p.longitude FROM navigations n
		CROSS JOIN LATERAL (SELECT latitude, longitude FROM evenements e WHERE e.navigation_id = n.id
			AND e.latitude IS NOT NULL AND e.supprime_le IS NULL ORDER BY coalesce(e.heure_position, e.heure_acquisition) DESC LIMIT 1) p
		WHERE n.fin_enregistree IS NULL AND n.supprimee_le IS NULL AND n.cloture_automatique_le IS NULL
		AND (n.meteo_journal_le IS NULL OR n.meteo_journal_le + make_interval(secs => $2) <= $1)
		LIMIT $3`, now, intervalleMeteoJournal.Seconds(), positionsParPassage)
	if err != nil {
		return err
	}
	navs, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (nav, error) {
		var n nav
		return n, l.Scan(&n.id, &n.lat, &n.lon)
	})
	if err != nil {
		return err
	}
	debut := time.Now()
	for _, n := range navs {
		if time.Since(debut) > dureeVents || ctx.Err() != nil {
			break
		}
		v, err := m.releverVent(ctx, n.lat, n.lon, now, now)
		switch {
		case err == nil:
			if err = a.ecrireMeteo(ctx, n.id, v, now); err != nil {
				return err
			}
		case errors.Is(err, errMeteoIntrouvable):
		default:
			log.Printf("météo du journal : %v", err)
			m.journaliserAppels(0)
			return nil
		}
		if _, err := a.b.pool.Exec(ctx, "UPDATE navigations SET meteo_journal_le = $2 WHERE id = $1", n.id, now); err != nil {
			return err
		}
	}
	m.journaliserAppels(0)
	return nil
}

// ecrireMeteo : élément « meteo » du journal si le vent a changé depuis le
// dernier élément météo de la navigation (RG-NAV-57).
func (a *app) ecrireMeteo(ctx context.Context, navID string, v ventJSON, now time.Time) error {
	var b []byte
	err := a.b.pool.QueryRow(ctx, `SELECT vent FROM evenements WHERE navigation_id = $1 AND type = 'meteo' AND vent IS NOT NULL
		AND supprime_le IS NULL ORDER BY heure_acquisition DESC LIMIT 1`, navID).Scan(&b)
	var ancien *ventJSON
	switch {
	case err == nil:
		var x ventJSON
		if json.Unmarshal(b, &x) == nil {
			ancien = &x
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return err
	}
	if !meteoChange(ancien, &v) {
		return nil
	}
	nb, _ := json.Marshal(v)
	_, err = a.b.pool.Exec(ctx, `INSERT INTO evenements (id, navigation_id, type, heure_acquisition, origine, empreinte, vent, vent_cherche_le)
		VALUES (gen_random_uuid(), $1, 'meteo', $2, 'serveur', '\x'::bytea, $3, $2)`, navID, now, nb)
	if estNavigationSupprimee(err) {
		return nil // navigation purgée entre-temps : rien à écrire (TODO-4.88)
	}
	return err
}
