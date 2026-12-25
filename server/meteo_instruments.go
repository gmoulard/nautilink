package main

import (
	"context"
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"
)

// Instrument « Météo » de « Instruments » (RG-NAV-83) : température de l'air
// et pression des 3 dernières heures à la position du bateau, du même modèle
// que la météo des navigations (AROME, sinon ARPEGE) et du même cache
// (D-374). Aucune source ne donne la température de l'eau : elle n'est pas
// rendue.

const delaiMeteoInstant = 20 * time.Second

type pressionHeure struct {
	Heure       time.Time `json:"heure"`
	PressionHpa float64   `json:"pressionHpa"`
}

type meteoInstantJSON struct {
	ReleveeLe             time.Time       `json:"releveeLe"`
	Source                string          `json:"source"`
	TemperatureAirCelsius *float64        `json:"temperatureAirCelsius,omitempty"`
	Pressions             []pressionHeure `json:"pressions"`
}

// meteoInstant : ce que Météo-France donne au point ; ce qui manque est
// absent, jamais remplacé.
func (m *meteoFrance) meteoInstant(ctx context.Context, lat, lon float64, maintenant time.Time) meteoInstantJSON {
	r := meteoInstantJSON{ReleveeLe: maintenant.UTC(), Source: sourceMeteo, Pressions: []pressionHeure{}}
	ctx, fin := context.WithTimeout(ctx, delaiMeteoInstant)
	defer fin()
	mod := m.modeleVent(lat, lon)
	h := maintenant.UTC().Round(time.Hour)
	// panne : Météo-France ne répond pas, inutile de demander la suite.
	panne := func(quoi string, err error) bool {
		if err == nil || errors.Is(err, errMeteoIntrouvable) {
			return false
		}
		log.Printf("météo de l'instrument, %s : %v", quoi, err)
		return true
	}
	k, err := m.valeurWCSA(ctx, mod, couvertureTemperature, 2, lat, lon, h, maintenant)
	if panne("température", err) {
		return r
	}
	if err == nil {
		r.TemperatureAirCelsius = arrondiA(k-273.15, 1)
	}
	for i := 3; i >= 0; i-- {
		heure := h.Add(-time.Duration(i) * time.Hour)
		p, err := m.valeurWCS(ctx, mod, "PRESSURE__MEAN_SEA_LEVEL", false, lat, lon, heure, maintenant)
		if panne("pression", err) {
			break
		}
		if err == nil {
			r.Pressions = append(r.Pressions, pressionHeure{heure, *arrondiA(p/100, 1)})
		}
	}
	return r
}

func (a *app) routesMeteoInstruments(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/meteo-instant", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		lat, err1 := strconv.ParseFloat(r.URL.Query().Get("latitude"), 64)
		lon, err2 := strconv.ParseFloat(r.URL.Query().Get("longitude"), 64)
		if err1 != nil || err2 != nil || !(math.Abs(lat) <= 90) || !(math.Abs(lon) <= 180) {
			return &erreurAPI{http.StatusBadRequest, "position_invalide", "Position invalide.", 0}
		}
		// Réservé au navigateur pendant la navigation : borne les appels.
		if _, err := a.navigationConduite(r.Context(), s.utilisateur, r.PathValue("navigationId")); err != nil {
			return err
		}
		rep := meteoInstantJSON{ReleveeLe: a.maintenant().UTC(), Source: sourceMeteo, Pressions: []pressionHeure{}}
		if a.meteo != nil {
			if err := a.chargerCodeMeteo(r.Context()); err != nil {
				return err
			}
			if a.meteo.actif() {
				rep = a.meteo.meteoInstant(r.Context(), lat, lon, a.maintenant())
			}
		}
		ecrireJSON(w, http.StatusOK, rep)
		return nil
	}))
}
