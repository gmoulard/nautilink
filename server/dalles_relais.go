package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// Relais des dalles de carte (D-446, RG-NAV-69) : l'application mobile et
// l'Application web ne demandent les dalles qu'au serveur NautiLink, jamais
// directement à OpenStreetMap ni à OpenSeaMap. Le serveur les prend par
// fournisseurDalles (dalles.go) : client identifié, cache en base (sur le
// disque du serveur), plafonds et pauses de D-424.
//
//	GET <chemin>/dalles/osm/{z}/{x}/{y}.png     fond OpenStreetMap
//	GET <chemin>/dalles/seamark/{z}/{x}/{y}.png balisage OpenSeaMap

const gardeNavigateurDalles = 7 * 24 * 3600 // secondes, Cache-Control

// racineDalles : début des adresses des dalles dans les pages (cadrer),
// fixé au démarrage d'après NAUTILINK_CHEMIN.
var racineDalles = "/dalles"

func (a *app) routesDalles(mux *http.ServeMux, c string) {
	racineDalles = c + "/dalles"
	mux.HandleFunc("GET "+c+"/dalles/{couche}/{z}/{x}/{y}", a.relaisDalle)
}

func (a *app) relaisDalle(w http.ResponseWriter, r *http.Request) {
	base, zmax := "", 0
	switch r.PathValue("couche") {
	case "osm":
		base, zmax = a.dalles.fond, 19
	case "seamark":
		base, zmax = a.dalles.balise, 18
	default:
		http.NotFound(w, r)
		return
	}
	ys, ok := strings.CutSuffix(r.PathValue("y"), ".png")
	z, e1 := strconv.Atoi(r.PathValue("z"))
	x, e2 := strconv.Atoi(r.PathValue("x"))
	y, e3 := strconv.Atoi(ys)
	if !ok || e1 != nil || e2 != nil || e3 != nil || z < 0 || z > zmax || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
		http.NotFound(w, r)
		return
	}
	b, err := a.dalles.octets(r.Context(), base+"/"+strconv.Itoa(z)+"/"+strconv.Itoa(x)+"/"+strconv.Itoa(y)+".png")
	if err != nil {
		if !errors.Is(err, errDalleRefusee) && r.Context().Err() == nil {
			logDalle(err)
		}
		w.Header().Set("Retry-After", "600")
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "dalle indisponible", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(gardeNavigateurDalles))
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if b == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(b)
}
