package main

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"time"
)

// Tracés simplifiés de toutes les sorties terminées du compte (API commune,
// lot 23) : carte générale du book de Roadlink, en une seule requête au lieu
// d'une par sortie. GET /v1/navigations/traces, paginée comme la liste des
// navigations (50 au plus par page, curseur).

// pointsTraceMax : points gardés au plus par tracé simplifié.
const pointsTraceMax = 150

type pointTraceJSON struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type traceSortieJSON struct {
	ID             string           `json:"id"`
	Nom            string           `json:"nom"`
	Numero         int              `json:"numero"`
	BateauID       string           `json:"bateauId"`
	Role           string           `json:"role"`
	Debut          time.Time        `json:"debut"`
	Fin            *time.Time       `json:"fin"`
	DistanceMetres float64          `json:"distanceMetres"`
	Points         []pointTraceJSON `json:"points"`
}

// simplifierTrace : Ramer-Douglas-Peucker, tolérance doublée jusqu'à tenir
// dans [max] points ; le premier et le dernier point sont toujours gardés.
func simplifierTrace(p []pointTraceJSON, max int) []pointTraceJSON {
	if len(p) <= 2 {
		return p
	}
	tol := 0.5 // mètres
	for {
		garde := make([]bool, len(p))
		garde[0], garde[len(p)-1] = true, true
		pile := [][2]int{{0, len(p) - 1}}
		for len(pile) > 0 {
			s := pile[len(pile)-1]
			pile = pile[:len(pile)-1]
			imax, dmax := -1, 0.0
			for i := s[0] + 1; i < s[1]; i++ {
				if d := distancePointSegment(p[i], p[s[0]], p[s[1]]); d > dmax {
					imax, dmax = i, d
				}
			}
			if imax >= 0 && dmax > tol {
				garde[imax] = true
				pile = append(pile, [2]int{s[0], imax}, [2]int{imax, s[1]})
			}
		}
		var r []pointTraceJSON
		for i, g := range garde {
			if g {
				r = append(r, p[i])
			}
		}
		if len(r) <= max {
			return r
		}
		tol *= 2
	}
}

// distancePointSegment : distance en mètres (projection plane locale).
func distancePointSegment(p, a, b pointTraceJSON) float64 {
	k := math.Cos(a.Latitude * math.Pi / 180)
	xy := func(q pointTraceJSON) (float64, float64) { return q.Longitude * k * 111320, q.Latitude * 110540 }
	px, py := xy(p)
	ax, ay := xy(a)
	bx, by := xy(b)
	dx, dy := bx-ax, by-ay
	l := dx*dx + dy*dy
	t := 0.0
	if l > 0 {
		t = math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/l))
	}
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

// tracesSorties : sorties terminées de l'application donnée, avec leur tracé
// simplifié (positions dans la plage affichée, RG-NAV-22).
func (a *app) tracesSorties(ctx context.Context, utilisateur, role, etat, application string, decalage int) ([]traceSortieJSON, int, error) {
	l, suivant, err := a.navigationsDe(ctx, utilisateur, role, etat, "", application, decalage)
	if err != nil {
		return nil, 0, err
	}
	res := []traceSortieJSON{}
	index := map[string]int{}
	ids := []string{}
	for _, n := range l {
		index[n.ID] = len(res)
		ids = append(ids, n.ID)
		res = append(res, traceSortieJSON{ID: n.ID, Nom: n.Nom, Numero: n.Numero, BateauID: n.Bateau.ID, Role: n.Role,
			Debut: n.Debut, Fin: n.Fin, DistanceMetres: n.DistanceMetres, Points: []pointTraceJSON{}})
	}
	if len(ids) == 0 {
		return res, suivant, nil
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT e.navigation_id::text, e.latitude, e.longitude
		FROM evenements e JOIN navigations n ON n.id = e.navigation_id
		WHERE e.navigation_id::text = ANY($1) AND e.latitude IS NOT NULL AND e.supprime_le IS NULL
		AND e.heure_acquisition >= n.debut AND (n.fin IS NULL OR e.heure_acquisition <= n.fin)
		ORDER BY e.navigation_id, e.heure_acquisition, e.numero_ordre NULLS LAST`, ids)
	if err != nil {
		return nil, 0, err
	}
	defer lignes.Close()
	for lignes.Next() {
		var id string
		var p pointTraceJSON
		if err := lignes.Scan(&id, &p.Latitude, &p.Longitude); err != nil {
			return nil, 0, err
		}
		i := index[id]
		res[i].Points = append(res[i].Points, p)
	}
	if err := lignes.Err(); err != nil {
		return nil, 0, err
	}
	for i := range res {
		res[i].Points = simplifierTrace(res[i].Points, pointsTraceMax)
	}
	return res, suivant, nil
}

func (a *app) routesTraces(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/navigations/traces", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		q := r.URL.Query()
		decalage, _ := strconv.Atoi(q.Get("curseur"))
		app, err := normaliserApplication(q.Get("application"))
		if err != nil {
			return err
		}
		// Sorties terminées par défaut ; « toutes » ajoute la navigation en cours
		// (aperçus du log de nav, RG-NAV-78).
		etat := "terminee"
		if q.Get("etat") == "toutes" {
			etat = ""
		}
		l, suivant, err := a.tracesSorties(r.Context(), s.utilisateur, q.Get("role"), etat, enBase(app), max(0, decalage))
		if err != nil {
			return err
		}
		var curseur *string
		if suivant > 0 {
			c := strconv.Itoa(suivant)
			curseur = &c
		}
		ecrireJSON(w, http.StatusOK, map[string]any{"traces": l, "curseurSuivant": curseur})
		return nil
	}))
}
