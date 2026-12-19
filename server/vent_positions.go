package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// Vent de Météo-France à chaque position automatique (RG-NAV-55, D-373,
// TODO-4.54) : force, rafales et direction au point de la position, du
// modèle AROME, sinon ARPEGE, calculés entre les deux prévisions horaires
// qui entourent l'heure de la position ; données prises dans le cache des
// réponses de Météo-France (meteo_cache.go, D-374).

const (
	couvertureU       = "U_COMPONENT_OF_WIND__SPECIFIC_HEIGHT_LEVEL_ABOVE_GROUND"
	couvertureV       = "V_COMPONENT_OF_WIND__SPECIFIC_HEIGHT_LEVEL_ABOVE_GROUND"
	couvertureRafales = "WIND_SPEED_GUST__SPECIFIC_HEIGHT_LEVEL_ABOVE_GROUND"
	// dureeVents : temps de travail d'un passage de la tâche du vent des
	// positions (une par minute), pour laisser passer les autres tâches.
	dureeVents = 40 * time.Second
	// positionsParPassage : positions examinées au plus par passage.
	positionsParPassage = 200
)

// ventJSON : vent gardé avec une position automatique (colonne vent des
// événements) et rendu par l'API (schéma Vent).
type ventJSON struct {
	VitesseNoeuds   float64   `json:"vitesseNoeuds"`
	RafalesNoeuds   *float64  `json:"rafalesNoeuds,omitempty"`
	DirectionDegres int       `json:"directionDegres"` // d'où vient le vent
	HeurePrevision  time.Time `json:"heurePrevision"`  // heure de la position
	Source          string    `json:"source"`
	Modele          string    `json:"modele"`
	ReleveLe        time.Time `json:"releveLe"`
	// État de la mer à l'heure ronde (MFWAM), absent sans donnée (D-449).
	HauteurVaguesMetres *float64 `json:"hauteurVaguesMetres,omitempty"`
	EtatMer             string   `json:"etatMer,omitempty"`
}

// composantesVent : vent d'une heure de prévision ; rafales nil si le
// modèle ne les donne pas.
type composantesVent struct {
	u, v    float64
	rafales *float64
}

func (m *meteoFrance) ventHoraire(ctx context.Context, mod modeleWCS, lat, lon float64, h, maintenant time.Time) (composantesVent, error) {
	var c composantesVent
	var err error
	if c.u, err = m.valeurWCS(ctx, mod, couvertureU, true, lat, lon, h, maintenant); err != nil {
		return c, err
	}
	if c.v, err = m.valeurWCS(ctx, mod, couvertureV, true, lat, lon, h, maintenant); err != nil {
		return c, err
	}
	r, err := m.valeurWCS(ctx, mod, couvertureRafales, true, lat, lon, h, maintenant)
	switch {
	case err == nil:
		c.rafales = &r
	case !errors.Is(err, errMeteoIntrouvable):
		return c, err
	}
	return c, nil
}

// releverVent : vent au point et à l'heure t, calculé entre les prévisions
// de l'heure ronde d'avant et de celle d'après (composantes du vent et
// rafales au prorata du temps) ; errMeteoIntrouvable si Météo-France ne
// donne pas ces heures-là.
func (m *meteoFrance) releverVent(ctx context.Context, lat, lon float64, t, maintenant time.Time) (ventJSON, error) {
	t = t.UTC().Truncate(time.Minute)
	mod := m.modeleVent(lat, lon)
	h0 := t.Truncate(time.Hour)
	a, err := m.ventHoraire(ctx, mod, lat, lon, h0, maintenant)
	if err != nil {
		return ventJSON{}, err
	}
	b, p := a, t.Sub(h0).Hours()
	if p > 0 {
		if b, err = m.ventHoraire(ctx, mod, lat, lon, h0.Add(time.Hour), maintenant); err != nil {
			return ventJSON{}, err
		}
	}
	u, v := a.u+p*(b.u-a.u), a.v+p*(b.v-a.v)
	r := ventJSON{VitesseNoeuds: *arrondiA(math.Hypot(u, v)*noeudsParMs, 1),
		DirectionDegres: int(math.Round(math.Mod(math.Atan2(-u, -v)*180/math.Pi+360, 360))) % 360,
		HeurePrevision:  t, Source: sourceMeteo, Modele: mod.nom, ReleveLe: maintenant.UTC()}
	if a.rafales != nil && b.rafales != nil {
		r.RafalesNoeuds = arrondiA((*a.rafales+p*(*b.rafales-*a.rafales))*noeudsParMs, 1)
	}
	if m.vaguesURL != "" {
		if hv, ok, err := m.hauteurVagues(ctx, lat, lon, h0, maintenant); err == nil && ok {
			r.HauteurVaguesMetres = arrondiA(hv, 1)
			r.EtatMer = etatMerDouglas(hv)
		}
	}
	return r, nil
}

// ventsDesPositions : tâche de fond (RG-NAV-55, RG-NAV-51) : vent de chaque
// position automatique encore sans vent, et du début de la navigation dès
// son lancement, pour le dernier vent reçu (D-403), les plus récemment
// reçues d'abord
// (une position arrivée plus tard reçoit le sien à son arrivée, celles des
// navigations enregistrées avant ensuite). Météo-France ne donne pas ces
// heures-là : position gardée sans vent ; Météo-France ne répond pas :
// nouvel essai au passage suivant pendant 1 heure après la réception de la
// position, comme la météo du départ (RG-NAV-38), puis position gardée sans
// vent. Jamais de blocage : la position est enregistrée avant.
func (a *app) ventsDesPositions(ctx context.Context) error {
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
		WHERE e.type IN ('position_automatique', 'debut') AND e.vent_cherche_le IS NULL AND e.latitude IS NOT NULL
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
		v, err := m.releverVent(ctx, p.lat, p.lon, p.heure, now)
		switch {
		case err == nil:
			b, _ := json.Marshal(v)
			// modification : la page d'une navigation en cours relit le
			// journal avec « depuis » et y trouve le vent.
			_, err = a.b.pool.Exec(ctx, `UPDATE evenements SET vent = $2, vent_cherche_le = $3, modification = nextval('modifications')
				WHERE id = $1`, p.id, b, now)
		case errors.Is(err, errMeteoIntrouvable), now.Sub(p.recu) >= delaiMeteo:
			_, err = a.b.pool.Exec(ctx, "UPDATE evenements SET vent_cherche_le = $2 WHERE id = $1", p.id, now)
		default:
			log.Printf("vent des positions : %v", err)
			m.journaliserAppels(0)
			return nil // Météo-France ne répond pas : nouvel essai au passage suivant
		}
		if err != nil {
			return err
		}
	}
	m.journaliserAppels(0)
	return nil
}

// dernierVent : vent de la dernière position de la navigation qui en a un
// (RG-NAV-56) ; nil sans vent.
func (a *app) dernierVent(ctx context.Context, navID string) (json.RawMessage, error) {
	var b []byte
	err := a.b.pool.QueryRow(ctx, `SELECT vent FROM evenements WHERE navigation_id = $1 AND vent IS NOT NULL AND supprime_le IS NULL
		ORDER BY heure_acquisition DESC LIMIT 1`, navID).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return b, err
}

// ventTexte : vent d'une position dans le journal du PDF, en français :
// « Vent 12 nœuds, rafales 18 nœuds, d'ouest-sud-ouest (250°) — prévision
// Météo-France, modèle AROME » ; vide sans vent.
func ventTexte(v *ventJSON) string {
	if v == nil {
		return ""
	}
	s := "Vent " + strconv.FormatFloat(math.Round(v.VitesseNoeuds), 'f', 0, 64) + " nœuds"
	if v.RafalesNoeuds != nil {
		s += ", rafales " + strconv.FormatFloat(math.Round(*v.RafalesNoeuds), 'f', 0, 64) + " nœuds"
	}
	s += ", " + directionCardinale(v.DirectionDegres) + " (" + strconv.Itoa(v.DirectionDegres) + "°) — prévision " + v.Source
	if v.Modele != "" {
		s += ", modèle " + v.Modele
	}
	return s
}

// nombreVent : valeur d'un vent pour les exports CSV et YAML (une décimale,
// point décimal).
func nombreVent(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
