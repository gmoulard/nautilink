package main

import (
	"context"
	"math"
	"net/http"
)

// Polaire des vitesses par l'API et l'Application web (RG-NAV-52,
// RG-NAV-54, D-371, D-372) : polaire du bateau (log de nav) et polaire
// d'une navigation terminée, en JSON (les applications la dessinent), en
// SVG, et au format texte des logiciels de routage (« Polaire »).

// optionsDe : les trois choix de RG-NAV-52, dans l'adresse :
// unite=pourcentage, forces=navigation, voilure=<voilure>.
func optionsDe(r *http.Request) optionsPolaire {
	q := r.URL.Query()
	return optionsPolaire{Pourcentage: q.Get("unite") == "pourcentage", ForcesNavigation: q.Get("forces") == "navigation", Voilure: q.Get("voilure")}
}

// polaireJSON : réponse de GET …/polaire ; null : case vide.
type polaireJSON struct {
	Unite    string             `json:"unite"`  // « noeuds » ou « pourcentage »
	Forces   string             `json:"forces"` // « classiques » ou « navigation »
	Voilure  string             `json:"voilure"`
	Voilures []string           `json:"voilures"` // voilures utilisées, pour le choix
	Points   int                `json:"points"`
	Courbes  []courbePolaireAPI `json:"courbes"`
}

type courbePolaireAPI struct {
	ForceNoeuds float64    `json:"forceNoeuds"`
	Points      int        `json:"points"`
	Tribord     []*float64 `json:"tribord"` // 18 cases de 10°, de 0 à 180°
	Babord      []*float64 `json:"babord"`
}

func casesAPI(v [nombreCases]float64) []*float64 {
	r := make([]*float64, nombreCases)
	for i, x := range v {
		if !math.IsNaN(x) {
			y := math.Round(x*100) / 100
			r[i] = &y
		}
	}
	return r
}

func reponsePolaire(pts []pointPolaire, o optionsPolaire) polaireJSON {
	p := calculerPolaire(pts, o)
	r := polaireJSON{Unite: "noeuds", Forces: "classiques", Voilure: o.Voilure, Voilures: voiluresUtilisees(pts), Points: p.Points, Courbes: []courbePolaireAPI{}}
	if o.Pourcentage {
		r.Unite = "pourcentage"
	}
	if o.ForcesNavigation {
		r.Forces = "navigation"
	}
	if r.Voilures == nil {
		r.Voilures = []string{}
	}
	for _, c := range p.Courbes {
		r.Courbes = append(r.Courbes, courbePolaireAPI{ForceNoeuds: c.Force, Points: c.Points, Tribord: casesAPI(c.Tribord), Babord: casesAPI(c.Babord)})
	}
	return r
}

// textesPolaireDe : textes du dessin dans la langue l.
func textesPolaireDe(l string) textesPolaire {
	return textesPolaire{
		VentReel:    enLangue(l, "Vent réel", "True wind", "Viento real", "Vento reale", "Wahrer Wind"),
		VentArriere: enLangue(l, "Vent arrière", "Running", "Empopada", "Poppa", "Vor dem Wind"),
		Tribord:     enLangue(l, "Tribord amures", "Starboard tack", "Amura de estribor", "Mure a dritta", "Steuerbordbug"),
		Babord:      enLangue(l, "Bâbord amures", "Port tack", "Amura de babor", "Mure a sinistra", "Backbordbug"),
		Unite:       enLangue(l, "nds", "kn", "nd", "nd", "kn"),
		Vide:        enLangue(l, "Pas encore assez de points pour la polaire.", "Not enough points yet for the polar.", "Aún no hay suficientes puntos para la polar.", "Non ci sono ancora abbastanza punti per la polare.", "Noch nicht genug Punkte für die Polare."),
		Allures: [7]string{
			enLangue(l, "Près serré", "Close-hauled", "Ceñida", "Bolina stretta", "Hoch am Wind"),
			enLangue(l, "Près", "Close-hauled", "Ceñida", "Bolina", "Am Wind"),
			enLangue(l, "Bon plein", "Close reach", "Descuartelar", "Bolina larga", "Halber Am-Wind"),
			enLangue(l, "Petit largue", "Beam reach", "Través abierto", "Lasco", "Raumschots"),
			enLangue(l, "Vent de travers", "Beam", "Través", "Traverso", "Halber Wind"),
			enLangue(l, "Grand largue", "Broad reach", "Largo", "Gran lasco", "Raumer Wind"),
			enLangue(l, "Vent arrière", "Running", "Empopada", "Poppa", "Vor dem Wind"),
		},
	}
}

// fichierPolaire : nom du fichier de l'export « Polaire ».
func fichierPolaire(nom string) string { return "polaire-" + nomDeFichier(nom) + ".pol" }

const typePolaire = "text/plain; charset=utf-8"

// polaireBateau : points, nom du bateau.
func (a *app) polaireBateau(ctx context.Context, utilisateur, bateau string) ([]pointPolaire, string, error) {
	navs, err := a.logDuBateau(ctx, utilisateur, bateau)
	if err != nil {
		return nil, "", err
	}
	pts, err := a.pointsPolaireBateau(ctx, utilisateur, bateau)
	return pts, navs[0].Bateau.Nom, err
}

// polaireNavigation : points d'une navigation terminée vue par
// l'utilisateur (pas de polaire pendant la navigation, RG-NAV-52).
func (a *app) polaireNavigation(ctx context.Context, utilisateur, id string) ([]pointPolaire, navLigne, error) {
	n, _, err := a.navigationVue(ctx, utilisateur, id)
	if err != nil {
		return nil, n, err
	}
	if n.enCours() {
		return []pointPolaire{}, n, nil
	}
	pts, err := a.pointsPolaireNavigation(ctx, n)
	return pts, n, err
}

func (a *app) routesPolaire(mux *http.ServeMux, v, c string) {
	mux.HandleFunc("GET "+v+"/bateaux/{bateauId}/polaire", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		pts, _, err := a.polaireBateau(r.Context(), s.utilisateur, r.PathValue("bateauId"))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, reponsePolaire(pts, optionsDe(r)))
		return nil
	}))
	mux.HandleFunc("GET "+v+"/bateaux/{bateauId}/polaire.pol", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		pts, nom, err := a.polaireBateau(r.Context(), s.utilisateur, r.PathValue("bateauId"))
		if err != nil {
			return err
		}
		envoyerFichierCompte(w, fichierPolaire(nom), typePolaire, []byte(textePolaireRoutage(pts)))
		return nil
	}))
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/polaire", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		pts, _, err := a.polaireNavigation(r.Context(), s.utilisateur, r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, reponsePolaire(pts, optionsDe(r)))
		return nil
	}))
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/polaire.pol", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		pts, n, err := a.polaireNavigation(r.Context(), s.utilisateur, r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		envoyerFichierCompte(w, fichierPolaire(n.nom), typePolaire, []byte(textePolaireRoutage(pts)))
		return nil
	}))
	// Application web : export « Polaire » du log de nav et d'une navigation.
	mux.HandleFunc("GET "+c+"/log/{bateau}/polaire", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		pts, nom, err := a.polaireBateau(r.Context(), s.utilisateur, r.PathValue("bateau"))
		if err != nil {
			return err
		}
		envoyerFichierCompte(w, fichierPolaire(nom), typePolaire, []byte(textePolaireRoutage(pts)))
		return nil
	}))
	mux.HandleFunc("GET "+c+"/navigations/{id}/polaire", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		pts, n, err := a.polaireNavigation(r.Context(), s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		envoyerFichierCompte(w, fichierPolaire(n.nom), typePolaire, []byte(textePolaireRoutage(pts)))
		return nil
	}))
}
