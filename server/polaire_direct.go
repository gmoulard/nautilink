package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Polaire en direct (RG-NAV-63, D-384) : la polaire de la navigation, en
// cours comprise, à un moment donné, avec la traînée des 10 dernières
// minutes et le point du moment. L'Application web en montre une image
// toutes les 30 secondes et, pour « Rejouer », une suite d'images ;
// l'application mobile lit les points par l'API et dessine elle-même.

const (
	traineePolaire = 10 * time.Minute // choix technique (D-384)
	imagesRejeu    = 40               // images de « Rejouer » sur l'Application web
	centileEchelle = 0.95             // les points les plus rapides fixent l'échelle, sans les erreurs du GPS
)

// valeurPoint : vitesse d'un point, en nœuds ou en % du vent réel.
func valeurPoint(p pointPolaire, pourcentage bool) float64 {
	if pourcentage {
		if p.Vent <= 0 {
			return 0
		}
		return 100 * p.Vitesse / p.Vent
	}
	return p.Vitesse
}

// echellePolaireDirecte : échelle fixe de toute la navigation, pour que le
// dessin ne change pas d'échelle pendant « Rejouer » : la plus grande case
// de la polaire, ou les points les plus rapides (95e centile).
func echellePolaireDirecte(pts []pointPolaire, o optionsPolaire) float64 {
	m := calculerPolaire(pts, o).maximum()
	var v []float64
	for _, p := range pts {
		if p.Vent > 0 {
			v = append(v, valeurPoint(p, o.Pourcentage))
		}
	}
	if len(v) > 0 {
		sort.Float64s(v)
		m = math.Max(m, centile(v, centileEchelle))
	}
	if m <= 0 {
		return 0
	}
	return echelleDessin(m, o.Pourcentage)
}

// svgPolaireDirecte : polaire des points jusqu'à l'heure a, à l'échelle de
// toute la navigation, avec la traînée et le point du moment (le dernier
// point jusqu'à a), et l'heure dans le fuseau zone.
// al : allures du bateau (RG-NAV-71), dessinées même sans point.
func svgPolaireDirecte(pts []pointPolaire, a time.Time, o optionsPolaire, t textesPolaire, zone *time.Location, al *allures) string {
	o.Voilure = ""
	o.AlluresDirectes = true
	o.Echelle = echellePolaireDirecte(pts, o)
	if al != nil {
		o.Echelle = math.Max(o.Echelle, al.maximum(o.Pourcentage))
	}
	var vus, trainee []pointPolaire
	for _, p := range pts {
		if p.Heure.After(a) {
			continue
		}
		vus = append(vus, p)
		if a.Sub(p.Heure) < traineePolaire && p.Vent > 0 {
			trainee = append(trainee, p)
			o.Echelle = math.Max(o.Echelle, valeurPoint(p, o.Pourcentage)) // un point qui dépasse agrandit l'échelle
		}
	}
	p := calculerPolaire(vus, o)
	svg := svgPolaire(p, o, t)
	// Échelle du dessin pour les points gardés par le navigateur Internet
	// (static/polaire-direct.js, TODO-6.94) ; 0 : cercle vide, la page
	// prend alors l'échelle de ses propres points.
	if m := math.Max(p.maximum(), o.Echelle); m > 0 {
		svg = strings.Replace(svg, `<svg class="polaire"`, fmt.Sprintf(`<svg class="polaire" data-echelle="%g" data-cx="%g" data-cy="%g" data-rayon="%g"`, echelleDessin(m, o.Pourcentage), cxPolaire, cyPolaire, rayonPolaire), 1)
		svg = strings.Replace(svg, "</svg>", svgAllures(al, echelleDessin(m, o.Pourcentage), o.Pourcentage)+"</svg>", 1)
	} else {
		svg = strings.Replace(svg, `<svg class="polaire"`, fmt.Sprintf(`<svg class="polaire" data-echelle="0" data-cx="%g" data-cy="%g" data-rayon="%g"`, cxPolaire, cyPolaire, rayonPolaire), 1)
	}
	if len(trainee) == 0 {
		return strings.Replace(svg, "</svg>", horlogePolaire(a, zone)+"</svg>", 1)
	}
	echelle := echelleDessin(math.Max(p.maximum(), o.Echelle), o.Pourcentage)
	var b strings.Builder
	b.WriteString(`<g class="trainee">`)
	for _, q := range trainee[:len(trainee)-1] {
		age := float64(a.Sub(q.Heure)) / float64(traineePolaire)
		x, y := xyPolaire(q.Angle, valeurPoint(q, o.Pourcentage), echelle, q.Tribord)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5" fill="#0E2A47" fill-opacity="%.2f"/>`, x, y, 0.1+0.75*(1-age))
	}
	b.WriteString(`</g>`)
	der := trainee[len(trainee)-1]
	x, y := xyPolaire(der.Angle, valeurPoint(der, o.Pourcentage), echelle, der.Tribord)
	fmt.Fprintf(&b, `<circle class="moment" cx="%.1f" cy="%.1f" r="14" fill="#ec4647" fill-opacity="0.25"/><circle cx="%.1f" cy="%.1f" r="7" fill="#ec4647" stroke="#ffffff" stroke-width="2"><title>%s</title></circle>`,
		x, y, x, y, echapperXML(valeurTexte(valeurPoint(der, o.Pourcentage), o.Pourcentage, t.Unite)+fmt.Sprintf(", %.0f°", der.Angle)))
	b.WriteString(horlogePolaire(a, zone))
	return strings.Replace(svg, "</svg>", b.String()+"</svg>", 1)
}

func horlogePolaire(a time.Time, zone *time.Location) string {
	return fmt.Sprintf(`<text class="horloge" x="%g" y="%g" text-anchor="end" font-size="22" font-weight="700">%s</text>`, largeurPolaire-12, hauteurPolaire-14, a.In(zone).Format("15:04"))
}

// pointPolaireJSON : un point de GET …/polaire/points.
type pointPolaireJSON struct {
	Heure           time.Time `json:"heure"`
	AngleDegres     float64   `json:"angleDegres"`
	Tribord         bool      `json:"tribord"`
	VentNoeuds      float64   `json:"ventNoeuds"`
	DirectionDegres float64   `json:"directionVentDegres"`
	VitesseNoeuds   float64   `json:"vitesseNoeuds"`
	Voilure         string    `json:"voilure"`
}

type pointsPolaireJSON struct {
	Debut   time.Time          `json:"debut"`
	Fin     *time.Time         `json:"fin"`
	EnCours bool               `json:"enCours"`
	Points  []pointPolaireJSON `json:"points"`
	Allures *alluresJSON       `json:"allures"` // RG-NAV-71 ; null sans polaire du bateau
}

func arrondi2(v float64) float64 { return math.Round(v*100) / 100 }

// pointsPolaireDirecte : points d'une navigation vue par l'utilisateur, en
// cours comprise (RG-NAV-63).
func (a *app) pointsPolaireDirecte(r *http.Request, utilisateur, id string) ([]pointPolaire, navLigne, error) {
	pts, n, _, err := a.pointsPolaireDirecteRole(r, utilisateur, id)
	return pts, n, err
}

// pointsPolaireDirecteRole : comme pointsPolaireDirecte, avec le rôle de
// l'utilisateur (« navigateur » pour les boutons de RG-NAV-53).
func (a *app) pointsPolaireDirecteRole(r *http.Request, utilisateur, id string) ([]pointPolaire, navLigne, string, error) {
	n, role, err := a.navigationVue(r.Context(), utilisateur, id)
	if err != nil {
		return nil, n, role, err
	}
	pts, err := a.pointsPolaireNavigation(r.Context(), n)
	return pts, n, role, err
}

// momentPolaire : heure de l'image demandée (a=RFC 3339), sinon
// maintenant, ou la fin d'une navigation terminée.
func (a *app) momentPolaire(r *http.Request, n navLigne) time.Time {
	if t, err := time.Parse(time.RFC3339, r.URL.Query().Get("a")); err == nil {
		return t
	}
	if n.fin != nil {
		return *n.fin
	}
	return a.maintenant()
}

func (a *app) routesPolaireDirecte(mux *http.ServeMux, v, c string) {
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/polaire/points", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		pts, n, err := a.pointsPolaireDirecte(r, s.utilisateur, r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		rep := pointsPolaireJSON{Debut: n.debut, Fin: n.fin, EnCours: n.enCours(), Points: []pointPolaireJSON{}, Allures: a.alluresNavigation(r.Context(), n, pts).json()}
		for _, p := range pts {
			rep.Points = append(rep.Points, pointPolaireJSON{Heure: p.Heure.UTC(), AngleDegres: arrondi2(p.Angle), Tribord: p.Tribord, VentNoeuds: arrondi2(p.Vent),
				DirectionDegres: arrondi2(p.Direction), VitesseNoeuds: arrondi2(p.Vitesse), Voilure: p.Voilure})
		}
		ecrireJSON(w, http.StatusOK, rep)
		return nil
	}))
	// Page « Polaire en direct » de l'Application web, et son image.
	mux.HandleFunc("GET "+c+"/navigations/{id}/polaire-direct", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		pts, n, role, err := a.pointsPolaireDirecteRole(r, s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		o := optionsDe(r)
		fin := a.momentPolaire(r, n)
		dp := &donneesPolaireDirecte{ID: n.id, Nom: n.nom, EnCours: n.enCours(), Pourcentage: o.Pourcentage, Points: len(pts), Images: imagesRejeu,
			Debut: n.debut.UTC().Format(time.RFC3339), Fin: fin.UTC().Format(time.RFC3339), Allures: tableauAllures(d.langue()),
			SVG: template.HTML(svgPolaireDirecte(pts, fin, o, textesPolaireDe(d.langue()), zoneDe(n.decalage), a.alluresNavigation(r.Context(), n, pts)))}
		if len(pts) > 0 {
			dp.Debut = pts[0].Heure.UTC().Format(time.RFC3339)
		}
		// Vent du moment pour les points du navigateur Internet (TODO-6.94) :
		// celui du dernier point du serveur.
		for i := len(pts) - 1; i >= 0; i-- {
			if pts[i].Vent > 0 {
				dp.VentForce, dp.VentDirection = pts[i].Vent, pts[i].Direction
				break
			}
		}
		// « Moteur », « Voilure », « Vent » sous la polaire, pour le
		// navigateur pendant la navigation (RG-NAV-53, D-387, TODO-6.68).
		if role == "navigateur" && dp.EnCours {
			evts, _, _, err := a.journalDeBord(r.Context(), n, 0)
			if err != nil {
				return err
			}
			if dp.Bord, err = a.bordDe(r.Context(), n, evts, d.langue()); err != nil {
				return err
			}
			dp.Locaux = true
		}
		// Dans l'écran « Instruments » (RG-NAV-73) : sans haut ni pied, dans
		// le cadre de la page de la navigation, du même site seulement.
		d.Instrument = r.URL.Query().Get("instrument") == "1"
		if d.Instrument {
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'self'; form-action 'self'; base-uri 'none'")
		}
		d.Titre, d.D = n.nom, dp
		a.rendre(w, "polaire-direct.html", d)
		return nil
	}))
	mux.HandleFunc("GET "+c+"/navigations/{id}/polaire-direct.svg", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		pts, n, err := a.pointsPolaireDirecte(r, s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "private, max-age=60")
		_, err = w.Write([]byte(svgPolaireDirecte(pts, a.momentPolaire(r, n), optionsDe(r), textesPolaireDe(d.langue()), zoneDe(n.decalage), a.alluresNavigation(r.Context(), n, pts))))
		return err
	}))
}

// donneesPolaireDirecte : page polaire-direct.html.
type donneesPolaireDirecte struct {
	ID, Nom     string
	EnCours     bool
	Pourcentage bool
	Points      int
	Images      int    // images de « Rejouer »
	Debut, Fin  string // RFC 3339 : premier point et moment montré
	SVG         template.HTML
	Allures     []ligneAllure // tableau du texte « Info » (RG-NAV-71, D-453)
	Bord        *bordWeb      // « Moteur », « Voilure », « Vent » (RG-NAV-53)
	// Points de la géolocalisation gardés par le navigateur Internet, jamais
	// envoyés (RG-NAV-63, TODO-6.94) : navigateur, navigation en cours.
	Locaux                   bool
	VentForce, VentDirection float64 // vent du moment (nœuds, degrés d'où il vient)
}

// polaireAnimee : polaire de la page d'une navigation (RG-NAV-63) :
// pendant la navigation, la polaire en direct, relue toutes les 30 secondes ;
// navigation terminée, « Rejouer la polaire » sur la page même, avec les
// images de polaire-direct.svg (static/polaire-direct.js).
type polaireAnimee struct {
	Adresse     string // image SVG de la polaire en direct
	EnCours     bool
	Pourcentage bool
	Points      int
	Images      int    // images de « Rejouer »
	Debut, Fin  string // RFC 3339 : premier point et moment montré
	SVG         template.HTML
}

func polaireAnimeeDe(base string, n navLigne, pts []pointPolaire, fin time.Time, o optionsPolaire) *polaireAnimee {
	p := &polaireAnimee{Adresse: base + "/navigations/" + n.id + "/polaire-direct.svg", EnCours: n.enCours(), Pourcentage: o.Pourcentage,
		Points: len(pts), Images: imagesRejeu, Debut: n.debut.UTC().Format(time.RFC3339), Fin: fin.UTC().Format(time.RFC3339)}
	if len(pts) > 0 {
		p.Debut = pts[0].Heure.UTC().Format(time.RFC3339)
	}
	return p
}
