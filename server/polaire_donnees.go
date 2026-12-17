package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Données de la polaire des vitesses (RG-NAV-51, RG-NAV-53, D-371, D-372) :
// état « Moteur », « Voilure » et « Vent » inscrit au journal de bord,
// vent relevé chaque heure auprès de Météo-France, points de la polaire
// d'une navigation et d'un bateau.

// ventSaisiJSON : vent réel saisi par le navigateur avec « Vent ».
type ventSaisiJSON struct {
	VitesseNoeuds   float64 `json:"vitesseNoeuds"`
	DirectionDegres float64 `json:"directionDegres"` // d'où vient le vent
}

// etatPolaireJSON : ce que change un événement « parametres » de la
// polaire ; un seul des trois champs.
type etatPolaireJSON struct {
	Moteur  *bool          `json:"moteur,omitempty"`
	Voilure *[]string      `json:"voilure,omitempty"`
	Vent    *ventSaisiJSON `json:"vent,omitempty"`
}

// dureeVentSaisi : un vent saisi vaut 1 heure au plus (RG-NAV-53, choix
// technique de D-372).
const dureeVentSaisi = time.Hour

// etatPolaire : état courant à une heure donnée.
type etatPolaire struct {
	moteur      bool
	voilure     []string
	vent        *ventSaisiJSON
	heureVent   time.Time
	voilureVide bool // aucune voilure inscrite
}

func (e *etatPolaire) appliquer(ev evenementJSON) {
	if ev.Etat == nil {
		return
	}
	switch {
	case ev.Etat.Moteur != nil:
		e.moteur = *ev.Etat.Moteur
	case ev.Etat.Voilure != nil:
		e.voilure = *ev.Etat.Voilure
	case ev.Etat.Vent != nil:
		e.vent, e.heureVent = ev.Etat.Vent, ev.HeureAcquisition
	}
}

func texteVoilure(l string, v []string) string {
	if len(v) == 0 {
		return enLangue(l, "aucune voile", "no sail", "ninguna vela", "nessuna vela", "kein Segel")
	}
	return strings.Join(v, ", ")
}

func texteMoteur(l string, marche bool) string {
	if marche {
		return enLangue(l, "marche", "on", "en marcha", "acceso", "an")
	}
	return enLangue(l, "arrêt", "off", "parado", "spento", "aus")
}

func texteVent(l string, v *ventSaisiJSON) string {
	if v == nil {
		return "Météo-France"
	}
	n := strings.Replace(strconv.FormatFloat(math.Round(v.VitesseNoeuds*10)/10, 'f', -1, 64), ".", ",", 1)
	d := fmt.Sprintf("%03.0f°", v.DirectionDegres)
	return enLangue(l, n+" nœuds du "+d, n+" knots from "+d, n+" nudos del "+d, n+" nodi da "+d, n+" Knoten aus "+d)
}

// etatAvant : état de la polaire de la navigation, d'après son journal.
func (a *app) etatAvant(ctx context.Context, n navLigne) (etatPolaire, error) {
	var e etatPolaire
	evts, _, _, err := a.journalDeBord(ctx, n, 0)
	if err != nil {
		return e, err
	}
	for _, ev := range evts {
		e.appliquer(ev)
	}
	return e, nil
}

// changementsPolaire : champs « moteur », « voilure » et « vent » de PATCH
// /v1/navigations/{id}/parametres (RG-NAV-53) : un événement
// « parametres » par changement, avec l'ancienne et la nouvelle valeur.
func (a *app) changementsPolaire(ctx context.Context, n navLigne, c champs, l string) ([]evenementJSON, error) {
	if !c.a("moteur") && !c.a("voilure") && !c.a("vent") {
		return nil, nil
	}
	avant, err := a.etatAvant(ctx, n)
	if err != nil {
		return nil, err
	}
	fleche := " → "
	var evts []evenementJSON
	if c.a("moteur") {
		var m bool
		if err := c.lire("moteur", &m); err != nil {
			return nil, err
		}
		if m != avant.moteur {
			e := evenementParametres(time.Time{}, enLangue(l, "Moteur : ", "Engine: ", "Motor: ", "Motore: ", "Motor: ")+texteMoteur(l, avant.moteur)+fleche+texteMoteur(l, m))
			e.Etat = &etatPolaireJSON{Moteur: &m}
			evts = append(evts, e)
		}
	}
	if c.a("voilure") {
		var v []string
		if err := c.lire("voilure", &v); err != nil {
			return nil, err
		}
		if v, err = normaliserVoiles(v); err != nil {
			return nil, err
		}
		if texteVoilure(l, v) != texteVoilure(l, avant.voilure) {
			e := evenementParametres(time.Time{}, enLangue(l, "Voilure : ", "Sails: ", "Velamen: ", "Velatura: ", "Besegelung: ")+texteVoilure(l, avant.voilure)+fleche+texteVoilure(l, v))
			e.Etat = &etatPolaireJSON{Voilure: &v}
			evts = append(evts, e)
		}
	}
	if c.a("vent") {
		var v ventSaisiJSON
		if err := c.lire("vent", &v); err != nil {
			return nil, err
		}
		if math.IsNaN(v.VitesseNoeuds) || v.VitesseNoeuds < 0 || v.VitesseNoeuds > 100 ||
			math.IsNaN(v.DirectionDegres) || v.DirectionDegres < 0 || v.DirectionDegres >= 360 {
			return nil, errInvalide("Vent invalide : force de 0 à 100 nœuds, direction de 0 à 359 degrés.")
		}
		ancien := avant.vent
		if ancien != nil && a.maintenant().Sub(avant.heureVent) > dureeVentSaisi {
			ancien = nil
		}
		e := evenementParametres(time.Time{}, enLangue(l, "Vent : ", "Wind: ", "Viento: ", "Vento: ", "Wind: ")+texteVent(l, ancien)+fleche+texteVent(l, &v))
		e.Etat = &etatPolaireJSON{Vent: &v}
		evts = append(evts, e)
	}
	return evts, nil
}

// voilureInitiale : au démarrage, la voilure de la navigation précédente
// du bateau (RG-NAV-53) ; aucune pour la première.
func (a *app) voilureInitiale(ctx context.Context, tx pgx.Tx, id, bateau, l string, h time.Time) error {
	var v []string
	err := tx.QueryRow(ctx, `SELECT e.etat->'voilure' FROM evenements e JOIN navigations n ON n.id = e.navigation_id
		WHERE n.bateau_id = $1 AND n.id <> $2 AND e.etat ? 'voilure' AND e.supprime_le IS NULL
		ORDER BY n.debut DESC, e.heure_acquisition DESC LIMIT 1`, bateau, id).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && len(v) == 0) {
		return nil
	}
	if err != nil {
		return err
	}
	e := evenementParametres(h, enLangue(l, "Voilure : ", "Sails: ", "Velamen: ", "Velatura: ", "Besegelung: ")+texteVoilure(l, v))
	e.Etat = &etatPolaireJSON{Voilure: &v}
	return insererEvenement(ctx, tx, id, e)
}

// ------------------------------------------------------------------ points

// ventHeure : vent relevé pour une heure de la navigation.
type ventHeure struct {
	vitesse, direction float64
}

func (a *app) ventsDe(ctx context.Context, navigation string) (map[int64]ventHeure, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT heure, vitesse_noeuds, direction_degres FROM vents_navigation
		WHERE navigation_id = $1 AND NOT indisponible AND vitesse_noeuds IS NOT NULL AND direction_degres IS NOT NULL`, navigation)
	if err != nil {
		return nil, err
	}
	defer lignes.Close()
	r := map[int64]ventHeure{}
	for lignes.Next() {
		var h time.Time
		var v ventHeure
		if err := lignes.Scan(&h, &v.vitesse, &v.direction); err != nil {
			return nil, err
		}
		r[h.Unix()] = v
	}
	return r, lignes.Err()
}

// cap : route au fond de p vers q, en degrés de 0 à 360.
func cap(p, q positionJSON) float64 {
	rad := math.Pi / 180
	y := math.Sin((q.Longitude-p.Longitude)*rad) * math.Cos(q.Latitude*rad)
	x := math.Cos(p.Latitude*rad)*math.Sin(q.Latitude*rad) - math.Sin(p.Latitude*rad)*math.Cos(q.Latitude*rad)*math.Cos((q.Longitude-p.Longitude)*rad)
	return math.Mod(math.Atan2(y, x)/rad+360, 360)
}

const (
	ecartCalculMin = 10 * time.Second // vitesse fond calculée entre deux positions
	ecartCalculMax = 30 * time.Minute
	noeudParMetreS = 3600.0 / 1852
)

// pointsDeNavigation : points de la polaire d'une navigation (RG-NAV-51,
// RG-NAV-52), dans l'ordre du journal.
// grib : vent des fichiers météo du bateau (RG-NAV-57), nil sans fichier.
func pointsDeNavigation(evts []evenementJSON, vents map[int64]ventHeure, grib ventGRIB) []pointPolaire {
	var pts []pointPolaire
	var e etatPolaire
	var prec *positionJSON
	for _, ev := range evts {
		e.appliquer(ev)
		if ev.Position == nil || ev.Masque || ev.Position.ChoisieSurCarte || (ev.GpsDisponible != nil && !*ev.GpsDisponible) {
			continue
		}
		p := *ev.Position
		avant := prec
		prec = &p
		if ev.Type != "position_automatique" && ev.Type != "position_manuelle" {
			continue
		}
		var vitesse, route float64
		switch {
		case p.VitesseNoeuds != nil && p.RouteDegres != nil:
			vitesse, route = *p.VitesseNoeuds, *p.RouteDegres
		case avant != nil:
			dt := p.HeureAcquisition.Sub(avant.HeureAcquisition)
			if dt < ecartCalculMin || dt > ecartCalculMax {
				continue
			}
			vitesse = distance(*avant, p) / dt.Seconds() * noeudParMetreS
			route = cap(*avant, p)
		default:
			continue
		}
		if e.moteur {
			continue
		}
		var vent ventHeure
		if e.vent != nil && p.HeureAcquisition.Sub(e.heureVent) <= dureeVentSaisi && !p.HeureAcquisition.Before(e.heureVent) {
			vent = ventHeure{e.vent.VitesseNoeuds, e.vent.DirectionDegres}
		} else if g, ok := ventDuFichier(grib, p); ok {
			vent = g // fichier météo, avant Météo-France (RG-NAV-51, D-377)
		} else if v, ok := vents[p.HeureAcquisition.UTC().Round(time.Hour).Unix()]; ok {
			vent = v
		} else {
			continue
		}
		angle, tribord := angleVentReel(vent.direction, route)
		pts = append(pts, pointPolaire{Angle: angle, Tribord: tribord, Vent: vent.vitesse, Vitesse: vitesse, Voilure: strings.Join(e.voilure, ", "),
			Heure: p.HeureAcquisition, Direction: vent.direction})
	}
	return pts
}

// pointsPolaireNavigation : points d'une navigation lue en base.
func (a *app) pointsPolaireNavigation(ctx context.Context, n navLigne) ([]pointPolaire, error) {
	evts, _, _, err := a.journalDeBord(ctx, n, 0)
	if err != nil {
		return nil, err
	}
	vents, err := a.ventsDe(ctx, n.id)
	if err != nil {
		return nil, err
	}
	grib, err := a.ventsFichiersBateau(ctx, n.bateau)
	if err != nil {
		return nil, err
	}
	return pointsDeNavigation(evts, vents, grib), nil
}

// pointsPolaireBateau : points de toutes les navigations terminées du log
// de nav du bateau que voit l'utilisateur (RG-NAV-52).
func (a *app) pointsPolaireBateau(ctx context.Context, utilisateur, bateau string) ([]pointPolaire, error) {
	navs, err := a.logDuBateau(ctx, utilisateur, bateau)
	if err != nil {
		return nil, err
	}
	var pts []pointPolaire
	for _, nj := range navs {
		if nj.FinEnregistree == nil && nj.Fin == nil {
			continue
		}
		n, err := a.navigation(ctx, a.b.pool, nj.ID)
		if err != nil {
			return nil, err
		}
		if n.enCours() {
			continue
		}
		p, err := a.pointsPolaireNavigation(ctx, n)
		if err != nil {
			return nil, err
		}
		pts = append(pts, p...)
	}
	return pts, nil
}

// voiluresUtilisees : voilures des points, dans l'ordre de première
// apparition, pour le choix de la voilure (RG-NAV-52).
func voiluresUtilisees(pts []pointPolaire) []string {
	var r []string
	vu := map[string]bool{}
	for _, p := range pts {
		if p.Voilure != "" && !vu[p.Voilure] {
			vu[p.Voilure] = true
			r = append(r, p.Voilure)
		}
	}
	return r
}

// ------------------------------------------------------------------ vent par heure

// Vent de Météo-France pour chaque heure de la navigation, au point où
// était le bateau (RG-NAV-51, D-371) : tâche de fond. Navigations en cours
// ou terminées depuis moins de 2 jours ; au plus ventsParPassage relevés par
// passage, pour rester sous la limite de 60 appels par minute (2 appels par
// relevé) ; une heure sans réponse est réessayée pendant delaiVentHeure,
// puis notée indisponible.
const (
	ventsParPassage = 10
	delaiVentHeure  = 6 * time.Hour
	reprisePassee   = 48 * time.Hour
)

func (m *meteoFrance) vent(ctx context.Context, lat, lon float64, h time.Time) (ventHeure, string, error) {
	mod := m.modeleVent(lat, lon)
	u, err := m.valeurWCS(ctx, mod, "U_COMPONENT_OF_WIND__SPECIFIC_HEIGHT_LEVEL_ABOVE_GROUND", true, lat, lon, h)
	if err != nil {
		return ventHeure{}, "", err
	}
	v, err := m.valeurWCS(ctx, mod, "V_COMPONENT_OF_WIND__SPECIFIC_HEIGHT_LEVEL_ABOVE_GROUND", true, lat, lon, h)
	if err != nil {
		return ventHeure{}, "", err
	}
	return ventHeure{
		vitesse:   math.Round(math.Hypot(u, v)*noeudsParMs*10) / 10,
		direction: math.Mod(math.Atan2(-u, -v)*180/math.Pi+360, 360),
	}, mod.nom, nil
}

func (a *app) ventsPolaire(ctx context.Context) error {
	m := a.meteo
	if m == nil || !m.actif() {
		return nil
	}
	now := a.maintenant()
	// Heures à relever : chaque heure ronde de la plage affichée, jusqu'à
	// maintenant, sans relevé ; point : la position la plus proche de
	// l'heure, à 45 minutes au plus.
	lignes, err := a.b.pool.Query(ctx, `WITH heures AS (
			SELECT n.id, generate_series(date_trunc('hour', n.debut + interval '30 minutes'),
				least(coalesce(n.fin, $1::timestamptz), $1::timestamptz), interval '1 hour') AS heure
			FROM navigations n
			WHERE n.supprimee_le IS NULL AND (n.fin_enregistree IS NULL OR n.fin > $1::timestamptz - $2::interval))
		SELECT h.id, h.heure, p.latitude, p.longitude FROM heures h
		CROSS JOIN LATERAL (SELECT e.latitude, e.longitude FROM evenements e
			WHERE e.navigation_id = h.id AND e.latitude IS NOT NULL AND e.supprime_le IS NULL AND NOT e.position_choisie
			AND e.heure_acquisition BETWEEN h.heure - interval '45 minutes' AND h.heure + interval '45 minutes'
			ORDER BY abs(extract(epoch FROM e.heure_acquisition - h.heure)) LIMIT 1) p
		WHERE NOT EXISTS (SELECT 1 FROM vents_navigation v WHERE v.navigation_id = h.id AND v.heure = h.heure)
		ORDER BY h.heure DESC LIMIT $3`, now, reprisePassee.String(), ventsParPassage)
	if err != nil {
		return err
	}
	type aRelever struct {
		id       string
		heure    time.Time
		lat, lon float64
	}
	liste, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (aRelever, error) {
		var r aRelever
		return r, l.Scan(&r.id, &r.heure, &r.lat, &r.lon)
	})
	if err != nil {
		return err
	}
	for _, r := range liste {
		v, modele, err := m.vent(ctx, r.lat, r.lon, r.heure)
		if err != nil {
			if now.Sub(r.heure) < delaiVentHeure {
				log.Printf("polaire, vent de %s à %s : %v", r.id, r.heure.Format(time.RFC3339), err)
				continue
			}
			_, err = a.b.pool.Exec(ctx, `INSERT INTO vents_navigation (navigation_id, heure, indisponible) VALUES ($1, $2, true)
				ON CONFLICT DO NOTHING`, r.id, r.heure)
			if err != nil {
				return err
			}
			continue
		}
		if _, err := a.b.pool.Exec(ctx, `INSERT INTO vents_navigation (navigation_id, heure, vitesse_noeuds, direction_degres, modele)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`, r.id, r.heure, v.vitesse, v.direction, modele); err != nil {
			return err
		}
	}
	return nil
}
