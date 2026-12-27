package main

import (
	"context"
	"image"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"
)

// GET …/navigations/{id}/route-voile (RG-NAV-89), API et Application web :
// route à la voile de la position au point de destination, réservée au
// navigateur d'une navigation en cours (borne les appels aux services).

const (
	delaiRoute = 60 * time.Second
	zoomEau    = 11 // dalles de vérification quand aucune côte n'est connue
)

type ventRouteJSON struct {
	Noeuds          float64   `json:"noeuds"`
	DirectionDegres int       `json:"directionDegres"` // d'où il vient
	ReleveLe        time.Time `json:"releveLe"`
}

type routeVoileJSON struct {
	// ok, sans_vent, vent_faible, sans_cotes, trop_loin, depart_a_terre,
	// arrivee_a_terre ou inatteignable ; points seulement avec « ok ».
	Statut    string         `json:"statut"`
	Points    [][2]float64   `json:"points,omitempty"`
	Milles    float64        `json:"milles,omitempty"`
	Minutes   int            `json:"dureeMinutes,omitempty"`
	Virements int            `json:"virements"`
	Polaire   string         `json:"polaire,omitempty"` // « bateau » ou « type »
	Vitesses  []*float64     `json:"vitessesNoeuds,omitempty"`
	Vent      *ventRouteJSON `json:"vent,omitempty"`
}

// demanderRoute : rectangle de recherche, côtes, calcul.
func (a *app) demanderRoute(ctx context.Context, depart, arrivee positionJSON, pts []pointPolaire, vent *ventRouteJSON) (routeVoileJSON, error) {
	r := routeVoileJSON{Vent: vent}
	k := math.Cos(depart.Latitude * math.Pi / 180)
	if k < 0.1 {
		r.Statut = "sans_cotes"
		return r, nil
	}
	but := vec{(arrivee.Longitude - depart.Longitude) * 60 * k, (arrivee.Latitude - depart.Latitude) * 60}
	if but.norme() > distanceMaxMilles {
		r.Statut = "trop_loin"
		return r, nil
	}
	if vent == nil {
		r.Statut = "sans_vent"
		return r, nil
	}
	if vent.Noeuds < ventMinimalNoeuds {
		r.Statut = "vent_faible"
		return r, nil
	}
	v, origine := vitessesRoute(pts, vent.Noeuds)
	r.Polaire, r.Vitesses = origine, casesAPI(v)
	marge := math.Max(3, but.norme()/2)
	mini := vec{math.Min(0, but.X) - marge, math.Min(0, but.Y) - marge}
	maxi := vec{math.Max(0, but.X) + marge, math.Max(0, but.Y) + marge}
	sud, ouest := depart.Latitude+mini.Y/60, depart.Longitude+mini.X/60/k
	nord, est := depart.Latitude+maxi.Y/60, depart.Longitude+maxi.X/60/k
	if a.cotes == nil || ouest < -180 || est > 180 {
		r.Statut = "sans_cotes"
		return r, nil
	}
	bruts, err := a.cotes.segments(ctx, sud, ouest, nord, est, a.maintenant())
	if err != nil {
		if ctx.Err() == nil && err != errCotesIndisponibles {
			log.Printf("route à la voile, côtes : %v", err)
		}
		r.Statut = "sans_cotes"
		return r, nil
	}
	local := func(la, lo float32) vec {
		return vec{(float64(lo) - depart.Longitude) * 60 * k, (float64(la) - depart.Latitude) * 60}
	}
	segs := make([][2]vec, len(bruts))
	for i, s := range bruts {
		segs[i] = [2]vec{local(s[0], s[1]), local(s[2], s[3])}
	}
	c := nouvellesCotesLocales(segs, but, mini, maxi)
	if len(c.segs) > 0 {
		if c.aTerre(vec{}) {
			r.Statut = "depart_a_terre"
			return r, nil
		}
		if c.aTerre(but) {
			r.Statut = "arrivee_a_terre"
			return r, nil
		}
	}
	m := nouvelleManoeuvre(v, float64(vent.DirectionDegres))
	chemin := calculerRoute(m, c, but, mini, maxi)
	if chemin == nil {
		r.Statut = "inatteignable"
		return r, nil
	}
	degres := func(p vec) [2]float64 {
		return [2]float64{math.Round((depart.Latitude+p.Y/60)*1e5) / 1e5, math.Round((depart.Longitude+p.X/60/k)*1e5) / 1e5}
	}
	// Aucune côte dans la zone : pleine mer, ou loin à l'intérieur des
	// terres ; la carte elle-même doit montrer de l'eau tout le long.
	if len(c.segs) == 0 {
		var l [][2]float64
		for _, p := range chemin {
			l = append(l, degres(p))
		}
		eau, connu := a.routeSurEau(ctx, l)
		if !connu {
			r.Statut = "sans_cotes"
			return r, nil
		}
		if !eau {
			r.Statut = "depart_a_terre"
			return r, nil
		}
	}
	for _, p := range chemin {
		r.Points = append(r.Points, degres(p))
	}
	milles, heures, virements := bilanRoute(m, float64(vent.DirectionDegres), chemin)
	r.Statut, r.Milles, r.Minutes, r.Virements = "ok", math.Round(milles*10)/10, int(math.Round(heures*60)), virements
	return r, nil
}

// eauOSM : couleur de l'eau du rendu standard d'OpenStreetMap (#aad3df).
func eauOSM(img image.Image, x, y int) bool {
	o := img.Bounds().Min
	rouge, vert, bleu, _ := img.At(o.X+x, o.Y+y).RGBA()
	proche := func(v uint32, c int) bool { d := int(v>>8) - c; return d >= -6 && d <= 6 }
	return proche(rouge, 170) && proche(vert, 211) && proche(bleu, 223)
}

// routeSurEau : la route ne passe que sur de l'eau d'après les dalles du
// fond (prises par le cache du serveur) ; connu false : dalle indisponible.
func (a *app) routeSurEau(ctx context.Context, l [][2]float64) (eau, connu bool) {
	if a.dalles == nil {
		return false, false
	}
	images := map[[2]int]image.Image{}
	for i := 1; i < len(l); i++ {
		x1, y1 := mercator(l[i-1][0], l[i-1][1], zoomEau)
		x2, y2 := mercator(l[i][0], l[i][1], zoomEau)
		n := int(math.Hypot(x2-x1, y2-y1)) + 1
		for k := 0; k <= n; k++ {
			t := float64(k) / float64(n)
			x, y := int(x1+t*(x2-x1)), int(y1+t*(y2-y1))
			cle := [2]int{x / tailleDalle, y / tailleDalle}
			img, ok := images[cle]
			if !ok {
				var err error
				img, err = a.dalles.dalle(ctx, a.dalles.fond+"/"+strconv.Itoa(zoomEau)+"/"+strconv.Itoa(cle[0])+"/"+strconv.Itoa(cle[1])+".png")
				if err != nil || img == nil || len(images) >= 16 {
					return false, false
				}
				images[cle] = img
			}
			if !eauOSM(img, x%tailleDalle, y%tailleDalle) {
				return false, true
			}
		}
	}
	return true, true
}

// routeNavigation : route de la navigation en cours, vent de Météo-France à
// la position, polaire du bateau.
func (a *app) routeNavigation(r *http.Request, utilisateur, id string) (routeVoileJSON, error) {
	var vide routeVoileJSON
	nombre := func(nom string, maxi float64) (float64, error) {
		v, err := strconv.ParseFloat(r.URL.Query().Get(nom), 64)
		if err != nil || !(math.Abs(v) <= maxi) {
			return 0, &erreurAPI{http.StatusBadRequest, "position_invalide", "Position invalide.", 0}
		}
		return v, nil
	}
	var depart, arrivee positionJSON
	var err error
	for _, x := range []struct {
		nom  string
		maxi float64
		v    *float64
	}{{"latitude", 90, &depart.Latitude}, {"longitude", 180, &depart.Longitude}, {"versLatitude", 90, &arrivee.Latitude}, {"versLongitude", 180, &arrivee.Longitude}} {
		if *x.v, err = nombre(x.nom, x.maxi); err != nil {
			return vide, err
		}
	}
	n, err := a.navigationConduite(r.Context(), utilisateur, id)
	if err != nil {
		return vide, err
	}
	ctx, fin := context.WithTimeout(r.Context(), delaiRoute)
	defer fin()
	// Deux calculs à la fois au plus (mémoire et processeur).
	select {
	case a.placesRoute <- struct{}{}:
		defer func() { <-a.placesRoute }()
	case <-ctx.Done():
		return vide, ctx.Err()
	}
	var vent *ventRouteJSON
	if a.meteo != nil {
		if err := a.chargerCodeMeteo(ctx); err != nil {
			return vide, err
		}
		if a.meteo.actif() {
			now := a.maintenant()
			if v, err := a.meteo.releverVent(ctx, depart.Latitude, depart.Longitude, now, now); err == nil {
				vent = &ventRouteJSON{v.VitesseNoeuds, v.DirectionDegres, now.UTC()}
			} else {
				log.Printf("route à la voile, vent : %v", err)
			}
		}
	}
	pts, err := a.pointsPolaireBateau(ctx, n.navigateur, n.bateau)
	if err != nil {
		return vide, err
	}
	return a.demanderRoute(ctx, depart, arrivee, pts, vent)
}

func (a *app) routesRouteVoile(mux *http.ServeMux, v, c string) {
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/route-voile", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		rep, err := a.routeNavigation(r, s.utilisateur, r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, rep)
		return nil
	}))
	mux.HandleFunc("GET "+c+"/navigations/{id}/route-voile", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		rep, err := a.routeNavigation(r, s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, rep)
		return nil
	}))
}
