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
	Unite             string             `json:"unite"`  // « noeuds » ou « pourcentage »
	Forces            string             `json:"forces"` // « classiques » ou « navigation »
	Voilure           string             `json:"voilure"`
	Voilures          []string           `json:"voilures"`          // voilures utilisées, pour le choix
	LargeurCaseDegres int                `json:"largeurCaseDegres"` // 5
	Points            int                `json:"points"`
	Courbes           []courbePolaireAPI `json:"courbes"`
}

type courbePolaireAPI struct {
	ForceNoeuds float64    `json:"forceNoeuds"`
	Points      int        `json:"points"`
	Tribord     []*float64 `json:"tribord"` // 36 cases de 5°, de 0 à 180°
	Babord      []*float64 `json:"babord"`
	// Valeurs optimales de la case la plus rapide à la remontée et à la
	// descente, par côté (RG-NAV-74, D-462).
	Optimales optimalesAPI `json:"optimales"`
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
	r := polaireJSON{Unite: "noeuds", Forces: "classiques", Voilure: o.Voilure, Voilures: voiluresUtilisees(pts), LargeurCaseDegres: largeurCase, Points: p.Points, Courbes: []courbePolaireAPI{}}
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
		r.Courbes = append(r.Courbes, courbePolaireAPI{ForceNoeuds: c.Force, Points: c.Points, Tribord: casesAPI(c.Tribord), Babord: casesAPI(c.Babord), Optimales: c.optimales()})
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
		AlluresDirectes: [7]string{
			enLangue(l, "Bout au vent", "Head to wind", "Proa al viento", "Prua al vento", "Im Wind"),
			enLangue(l, "Près", "Close-hauled", "Ceñida", "Bolina", "Am Wind"),
			enLangue(l, "Bon plein", "Close reach", "Descuartelar", "Bolina larga", "Halber Am-Wind"),
			enLangue(l, "Travers", "Beam reach", "Través", "Traverso", "Halber Wind"),
			enLangue(l, "Largue", "Broad reach", "Largo", "Lasco", "Raumschots"),
			enLangue(l, "Grand largue", "Deep broad reach", "Aleta", "Gran lasco", "Raumer Wind"),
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
}

// ligneAllure : une ligne du tableau des allures du texte « Info »
// (RG-NAV-71, D-453).
type ligneAllure struct{ Nom, Angle, Description string }

// tableauAllures : allures du tableau de l'utilisateur, dans sa langue.
func tableauAllures(l string) []ligneAllure {
	t := textesPolaireDe(l)
	angles := [7]string{"0°", "30° – 45°", "45° – 60°", "90°", "110° – 140°", "140° – 160°", "180°"}
	descriptions := [7]string{
		enLangue(l, "Le voilier ne peut pas avancer face au vent", "The sailing boat cannot move forward head to wind", "El velero no puede avanzar proa al viento", "La barca a vela non può avanzare controvento", "Das Segelboot kann nicht gegen den Wind fahren"),
		enLangue(l, "Vent venant de l'avant, voiles bordées", "Wind from ahead, sails sheeted in", "Viento de proa, velas cazadas", "Vento da prua, vele cazzate", "Wind von vorn, Segel dicht geholt"),
		enLangue(l, "Vent légèrement plus ouvert que le près", "Wind slightly freer than close-hauled", "Viento algo más abierto que en ceñida", "Vento un po' più aperto che di bolina", "Wind etwas raumer als am Wind"),
		enLangue(l, "Vent venant perpendiculairement au bateau", "Wind at right angles to the boat", "Viento perpendicular al barco", "Vento perpendicolare alla barca", "Wind quer zum Boot"),
		enLangue(l, "Vent venant de l'arrière sur le côté", "Wind from aft, on the side", "Viento de popa, por el costado", "Vento da poppa, sul fianco", "Wind schräg von achtern"),
		enLangue(l, "Vent venant largement de l'arrière", "Wind well aft", "Viento muy de popa", "Vento molto da poppa", "Wind weit von achtern"),
		enLangue(l, "Vent venant directement de l'arrière", "Wind directly from astern", "Viento directamente de popa", "Vento direttamente da poppa", "Wind genau von achtern"),
	}
	lignes := make([]ligneAllure, 7)
	for i := range lignes {
		lignes[i] = ligneAllure{t.AlluresDirectes[i], angles[i], descriptions[i]}
	}
	return lignes
}
