package main

import (
	"context"
	"errors"
	"fmt"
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

// voilesOuDefaut : voiles de la fiche du bateau, ou, s'il n'en a aucune,
// la voilure par défaut dans la langue [l] (RG-BAT-01, TODO-6.67).
func voilesOuDefaut(l string, v []string) []string {
	if len(v) > 0 {
		return v
	}
	return []string{
		enLangue(l, "Grand-voile", "Mainsail", "Vela mayor", "Randa", "Großsegel"),
		enLangue(l, "Génois", "Genoa", "Génova", "Genoa", "Genua"),
		enLangue(l, "Spinnaker symétrique", "Symmetric spinnaker", "Spinnaker simétrico", "Spinnaker simmetrico", "Symmetrischer Spinnaker"),
		enLangue(l, "Spinnaker asymétrique", "Asymmetric spinnaker", "Spinnaker asimétrico", "Spinnaker asimmetrico", "Asymmetrischer Spinnaker"),
		enLangue(l, "Foc", "Jib", "Foque", "Fiocco", "Fock"),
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

// ventHeure : vent d'un point de la polaire (saisi, fichier météo ou
// Météo-France).
type ventHeure struct {
	vitesse, direction float64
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
// grib : vent des fichiers météo du bateau (RG-NAV-61), nil sans fichier.
func pointsDeNavigation(evts []evenementJSON, grib ventGRIB) []pointPolaire {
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
			vent = g // fichier météo, avant Météo-France (RG-NAV-51, D-383)
		} else if v := ev.Vent; v != nil {
			// Météo-France, relevé avec la position automatique (RG-NAV-55).
			vent = ventHeure{v.VitesseNoeuds, float64(v.DirectionDegres)}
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
	grib, err := a.ventsFichiersBateau(ctx, n.bateau)
	if err != nil {
		return nil, err
	}
	return pointsDeNavigation(evts, grib), nil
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
