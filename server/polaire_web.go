package main

import (
	"html/template"
	"net/http"
)

// Polaire des vitesses sur l'Application web (RG-NAV-52, D-372) : dessinée
// par le serveur en SVG, sans bibliothèque. Sous chaque log de nav, dans
// un cadre chargé à l'ouverture de « Polaire du bateau » ; sur la page
// d'une navigation terminée, dans la page. Les trois choix sont un petit
// formulaire GET, sans JavaScript.

type donneesPolaire struct {
	Action           string // adresse du formulaire des choix
	Cadre            bool   // page du cadre du log de nav : liens hors du cadre
	SVG              template.HTML
	Pourcentage      bool
	ForcesNavigation bool
	Voilure          string
	Voilures         []string
	Points           int
	Export           string          // export « Polaire » (RG-NAV-54)
	Valeurs          *tableauOptimal // valeurs optimales (RG-NAV-74)
}

func donneesPolaireDe(pts []pointPolaire, o optionsPolaire, l, action, export string) *donneesPolaire {
	voilures := voiluresUtilisees(pts)
	p := calculerPolaire(pts, o)
	return &donneesPolaire{Action: action, SVG: template.HTML(svgPolaire(p, o, textesPolaireDe(l))), Pourcentage: o.Pourcentage,
		ForcesNavigation: o.ForcesNavigation, Voilure: o.Voilure, Voilures: voilures, Points: p.Points, Export: export, Valeurs: valeursOptimales(p, l)}
}

func (a *app) routesWebPolaire(mux *http.ServeMux, c string) {
	// Cadre de la polaire du bateau, sous le log de nav (tableau.html) :
	// seule page qui se laisse afficher dans un cadre, de ce site seulement.
	mux.HandleFunc("GET "+c+"/log/{bateau}/polaire", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		bateau := r.PathValue("bateau")
		pts, _, err := a.polaireBateau(r.Context(), s.utilisateur, bateau)
		if err != nil {
			return err
		}
		p := donneesPolaireDe(pts, optionsDe(r), d.langue(), d.Base+"/log/"+bateau+"/polaire", d.Base+"/log/"+bateau+"/polaire.pol")
		p.Cadre = true
		d.D = p
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'self'; form-action 'self'; base-uri 'none'")
		a.rendre(w, "polaire.html", d)
		return nil
	}))
	mux.HandleFunc("GET "+c+"/log/{bateau}/polaire.pol", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		pts, nom, err := a.polaireBateau(r.Context(), s.utilisateur, r.PathValue("bateau"))
		if err != nil {
			return err
		}
		envoyerFichierCompte(w, fichierPolaire(nom), typePolaire, []byte(textePolaireRoutage(pts)))
		return nil
	}))
	mux.HandleFunc("GET "+c+"/navigations/{id}/polaire.pol", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		pts, n, err := a.polaireNavigation(r.Context(), s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		envoyerFichierCompte(w, fichierPolaire(n.nom), typePolaire, []byte(textePolaireRoutage(pts)))
		return nil
	}))
}
