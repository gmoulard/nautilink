package main

import (
	"context"
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Instrument « Météo » de « Instruments » (RG-NAV-83) : température de l'air,
// pression des 3 dernières heures, vent (AROME, sinon ARPEGE) et vagues
// (MFWAM) à la position du bateau, mêmes modèles que la météo des
// navigations et même cache (D-374). La température de l'eau vient d'autres
// sources (temperature_eau.go).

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
	// Vent interpolé à l'heure du relevé (D-403) ; rafales absentes quand le
	// modèle ne les donne pas.
	VentVitesseNoeuds   *float64 `json:"ventVitesseNoeuds,omitempty"`
	VentRafalesNoeuds   *float64 `json:"ventRafalesNoeuds,omitempty"`
	VentDirectionDegres *int     `json:"ventDirectionDegres,omitempty"` // d'où il vient
	ModeleVent          string   `json:"modeleVent,omitempty"`
	HauteurVaguesMetres *float64 `json:"hauteurVaguesMetres,omitempty"`
	EtatMer             string   `json:"etatMer,omitempty"`
	ModeleVagues        string   `json:"modeleVagues,omitempty"`
	// Heure de la prévision du vent, à défaut de celle des vagues.
	HeurePrevision *time.Time `json:"heurePrevision,omitempty"`
	// Température de l'eau, sa source et l'heure de la mesure ou du modèle.
	TemperatureEauCelsius *float64   `json:"temperatureEauCelsius,omitempty"`
	SourceEau             string     `json:"sourceEau,omitempty"`
	HeureEau              *time.Time `json:"heureEau,omitempty"`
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
	m.prechargerInstant(ctx, mod, lat, lon, maintenant)
	k, err := m.valeurWCSA(ctx, mod, couvertureTemperature, 2, lat, lon, h, maintenant)
	if panne("température", err) {
		return r
	}
	if err == nil {
		r.TemperatureAirCelsius = arrondiA(k-273.15, 1)
	}
	// Vent et vagues : une panne de l'un ne prive pas de l'autre.
	v, err := m.releverVent(ctx, lat, lon, maintenant, maintenant)
	if err == nil {
		r.VentVitesseNoeuds, r.VentRafalesNoeuds = &v.VitesseNoeuds, v.RafalesNoeuds
		r.VentDirectionDegres, r.ModeleVent = &v.DirectionDegres, v.Modele
		r.HeurePrevision = &v.HeurePrevision
		r.HauteurVaguesMetres, r.EtatMer = v.HauteurVaguesMetres, v.EtatMer
	} else {
		panne("vent", err)
	}
	// releverVent ne lit les vagues qu'avec le vent.
	if r.HauteurVaguesMetres == nil && err != nil && m.vaguesURL != "" {
		h0 := maintenant.UTC().Truncate(time.Hour)
		hv, ok, err := m.hauteurVagues(ctx, lat, lon, h0, maintenant)
		panne("vagues", err)
		if err == nil && ok {
			r.HauteurVaguesMetres, r.EtatMer = arrondiA(hv, 1), etatMerDouglas(hv)
			r.HeurePrevision = &h0
		}
	}
	if r.HauteurVaguesMetres != nil {
		r.ModeleVagues = modeleVagues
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

// appelsEnParallele : demandes simultanées à Météo-France pour l'instrument
// (60 appels par minute au plus).
const appelsEnParallele = 4

// prechargerInstant : met dans le cache, en parallèle, ce que meteoInstant
// relit ensuite une valeur après l'autre ; les erreurs sont traitées à la
// relecture.
func (m *meteoFrance) prechargerInstant(ctx context.Context, mod modeleWCS, lat, lon float64, maintenant time.Time) {
	h := maintenant.UTC().Round(time.Hour)
	h0 := maintenant.UTC().Truncate(time.Hour)
	var demandes []func()
	wcs := func(couverture string, hauteur int, heure time.Time) {
		demandes = append(demandes, func() {
			_, _ = m.valeurWCSA(ctx, mod, couverture, hauteur, lat, lon, heure, maintenant)
		})
	}
	wcs(couvertureTemperature, 2, h)
	for _, heure := range []time.Time{h0, h0.Add(time.Hour)} {
		for _, couverture := range []string{couvertureU, couvertureV, couvertureRafales} {
			wcs(couverture, 10, heure)
		}
	}
	if m.vaguesURL != "" {
		demandes = append(demandes, func() { _, _, _ = m.hauteurVagues(ctx, lat, lon, h0, maintenant) })
	}
	for i := 3; i >= 0; i-- {
		wcs("PRESSURE__MEAN_SEA_LEVEL", 0, h.Add(-time.Duration(i)*time.Hour))
	}
	places := make(chan struct{}, appelsEnParallele)
	var attente sync.WaitGroup
	for _, demande := range demandes {
		places <- struct{}{}
		attente.Add(1)
		go func() {
			defer func() { <-places; attente.Done() }()
			demande()
		}()
	}
	attente.Wait()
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
		// L'eau, demandée pendant que Météo-France répond.
		eau := make(chan *temperatureEau, 1)
		go func(maintenant time.Time) { eau <- a.eau.temperature(r.Context(), lat, lon, maintenant) }(a.maintenant())
		rep := meteoInstantJSON{ReleveeLe: a.maintenant().UTC(), Source: sourceMeteo, Pressions: []pressionHeure{}}
		if a.meteo != nil {
			if err := a.chargerCodeMeteo(r.Context()); err != nil {
				return err
			}
			if a.meteo.actif() {
				rep = a.meteo.meteoInstant(r.Context(), lat, lon, a.maintenant())
			}
		}
		if e := <-eau; e != nil {
			rep.TemperatureEauCelsius, rep.SourceEau, rep.HeureEau = arrondiA(e.celsius, 1), e.source, &e.heure
		}
		ecrireJSON(w, http.StatusOK, rep)
		return nil
	}))
}
