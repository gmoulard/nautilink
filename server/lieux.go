package main

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

// Nom de l'endroit choisi sur une carte pour la destination (RG-NAV-04,
// D-331) : l'application mobile et l'Application web envoient le point
// touché, le serveur rend son nom par le géocodage inverse de Nominatim
// (cache de D-96) ; seul ce nom devient la destination, jamais les
// coordonnées. Sans nom (en mer, Nominatim absent ou injoignable) : nom
// vide.

type lieuNomme struct {
	Nom *string `json:"nom"`
}

func (a *app) nomDestination(ctx context.Context, r *http.Request) (lieuNomme, error) {
	lat, e1 := strconv.ParseFloat(r.URL.Query().Get("latitude"), 64)
	lon, e2 := strconv.ParseFloat(r.URL.Query().Get("longitude"), 64)
	if e1 != nil || e2 != nil || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return lieuNomme{}, errInvalide("Latitude et longitude attendues, en degrés décimaux.")
	}
	if a.cfg.Nominatim == "" {
		return lieuNomme{}, nil
	}
	ctx, fin := context.WithTimeout(ctx, 15*time.Second)
	defer fin()
	nom, err := a.nomDuLieu(ctx, &http.Client{Timeout: 10 * time.Second}, lat, lon)
	if err != nil {
		return lieuNomme{}, nil // Nominatim injoignable : pas de nom
	}
	return lieuNomme{Nom: nom}, nil
}

func (a *app) routesLieux(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/lieu", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		l, err := a.nomDestination(r.Context(), r)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
}

// routesWebLieux : même nom pour la carte de la destination de l'Application
// web (static/destination.js).
func (a *app) routesWebLieux(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/lieu", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		l, err := a.nomDestination(r.Context(), r)
		if err != nil {
			ecrireJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": err.Error()})
			return nil
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
}
