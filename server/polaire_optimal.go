package main

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
)

// Valeurs optimales de la polaire (RG-NAV-74, D-462) sur l'Application web :
// sous « Polaire du bateau » et « Polaire de la navigation », et dans
// « Polaire en direct » ; pourcentage de la polaire du bateau dans
// « Polaire en direct ». Calcul sur les cases de la polaire (largeurCase,
// nombreCases), page faite par le serveur, sans JavaScript.

// textesOptimaux : textes du tableau, dans la langue de l'utilisateur.
type textesOptimaux struct {
	Titre, Force, Angle, Tribord, Babord, Remontee, Descente, Aide string
}

func textesOptimauxDe(l string) textesOptimaux {
	return textesOptimaux{
		Titre:    enLangue(l, "Valeurs optimales", "Optimal values", "Valores óptimos", "Valori ottimali", "Optimale Werte"),
		Force:    enLangue(l, "Vent de %s nœuds", "Wind of %s knots", "Viento de %s nudos", "Vento di %s nodi", "Wind von %s Knoten"),
		Angle:    enLangue(l, "Angle du vent", "Wind angle", "Ángulo del viento", "Angolo del vento", "Windwinkel"),
		Tribord:  enLangue(l, "Tribord amures", "Starboard tack", "Amura de estribor", "Mure a dritta", "Steuerbordbug"),
		Babord:   enLangue(l, "Bâbord amures", "Port tack", "Amura de babor", "Mure a sinistra", "Backbordbug"),
		Remontee: enLangue(l, "Meilleur angle de remontée (VMG)", "Best upwind angle (VMG)", "Mejor ángulo de ceñida (VMG)", "Miglior angolo di bolina (VMG)", "Bester Kreuzwinkel (VMG)"),
		Descente: enLangue(l, "Meilleur angle de descente (VMG)", "Best downwind angle (VMG)", "Mejor ángulo de descenso (VMG)", "Miglior angolo di poppa (VMG)", "Bester Vorwindwinkel (VMG)"),
		Aide: enLangue(l, "Vitesse optimale de chaque case de %d° d'angle du vent réel. Le meilleur angle de remontée maximise la vitesse vers le vent, celui de descente la vitesse vers le vent arrière (VMG, Velocity Made Good) ; une valeur n'est donnée que si les cases voisines ont des points.",
			"Optimal speed of each %d° box of true wind angle. The best upwind angle maximizes the speed towards the wind, the downwind one the speed away from it (VMG, Velocity Made Good); a value is given only when the neighbouring boxes have points.",
			"Velocidad óptima de cada casilla de %d° de ángulo del viento real. El mejor ángulo de ceñida maximiza la velocidad hacia el viento, el de descenso la velocidad hacia la popa (VMG, Velocity Made Good); solo se da un valor si las casillas vecinas tienen puntos.",
			"Velocità ottimale di ogni casella di %d° di angolo del vento reale. Il miglior angolo di bolina massimizza la velocità verso il vento, quello di poppa la velocità verso poppa (VMG, Velocity Made Good); un valore è dato solo se le caselle vicine hanno punti.",
			"Optimale Geschwindigkeit jedes %d°-Feldes des wahren Windwinkels. Der beste Kreuzwinkel maximiert die Geschwindigkeit zum Wind, der Vorwindwinkel die Geschwindigkeit vom Wind weg (VMG, Velocity Made Good); ein Wert wird nur angegeben, wenn die Nachbarfelder Punkte haben."),
	}
}

// ligneOptimale : une case de 5°, tribord et bâbord amures.
type ligneOptimale struct{ Angle, Tribord, Babord string }

// forceOptimale : tableau d'une force de vent.
type forceOptimale struct {
	Titre            string
	Lignes           []ligneOptimale
	Remontee, Descen [2]string // tribord, bâbord : « angle : vitesse », vide si inconnu
}

// tableauOptimal : valeurs optimales d'une polaire (RG-NAV-74).
type tableauOptimal struct {
	T      textesOptimaux
	Aide   string
	Forces []forceOptimale
}

func angleTexte(a float64, l string) string {
	s := strconv.FormatFloat(a, 'f', -1, 64)
	if l == "fr" || l == "es" || l == "it" || l == "de" {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s + "°"
}

func vitesseOptimale(v float64, pourcentage bool, l string) string {
	t := valeurTexte(v, pourcentage, enLangue(l, "nœuds", "knots", "nudos", "nodi", "Knoten"))
	if l != "fr" && l != "es" && l != "it" && l != "de" {
		t = strings.Replace(t, ",", ".", 1)
	}
	return t
}

// meilleursAngles : angles du meilleur VMG au près et au portant d'un côté
// (centre de la case) ; -1 si inconnu. Une case ne compte que si ses deux
// voisines ont aussi une valeur (RG-NAV-74).
func meilleursAngles(v [nombreCases]float64) (remontee, descente int) {
	remontee, descente = -1, -1
	haut, bas := 0.0, 0.0
	for i := 1; i < nombreCases-1; i++ {
		if math.IsNaN(v[i]) || math.IsNaN(v[i-1]) || math.IsNaN(v[i+1]) {
			continue
		}
		vmg := v[i] * math.Cos((float64(i*largeurCase)+largeurCase/2.0)*math.Pi/180)
		if vmg > haut {
			haut, remontee = vmg, i
		}
		if -vmg > bas {
			bas, descente = -vmg, i
		}
	}
	return
}

// valeursOptimales : tableau de la polaire [p], nil sans aucune case.
func valeursOptimales(p polaire, l string) *tableauOptimal {
	t := textesOptimauxDe(l)
	r := &tableauOptimal{T: t, Aide: fmt.Sprintf(t.Aide, largeurCase)}
	for _, c := range p.Courbes {
		f := forceOptimale{Titre: fmt.Sprintf(t.Force, strconv.FormatFloat(c.Force, 'f', -1, 64))}
		vide := true
		for i := 0; i < nombreCases; i++ {
			ln := ligneOptimale{Angle: angleTexte(float64(i*largeurCase), l) + " – " + angleTexte(float64((i+1)*largeurCase), l)}
			if !math.IsNaN(c.Tribord[i]) {
				ln.Tribord, vide = vitesseOptimale(c.Tribord[i], p.Pourcentage, l), false
			}
			if !math.IsNaN(c.Babord[i]) {
				ln.Babord, vide = vitesseOptimale(c.Babord[i], p.Pourcentage, l), false
			}
			f.Lignes = append(f.Lignes, ln)
		}
		if vide {
			continue
		}
		for k, v := range [2][nombreCases]float64{c.Tribord, c.Babord} {
			haut, bas := meilleursAngles(v)
			texte := func(i int) string {
				if i < 0 {
					return ""
				}
				return angleTexte(float64(i*largeurCase)+largeurCase/2.0, l) + " : " + vitesseOptimale(v[i], p.Pourcentage, l)
			}
			f.Remontee[k], f.Descen[k] = texte(haut), texte(bas)
		}
		r.Forces = append(r.Forces, f)
	}
	if len(r.Forces) == 0 {
		return nil
	}
	return r
}

// performanceBateau : vitesse du point [pt] en % de la valeur de la polaire
// du bateau [bateau] à son angle, son côté et sa force de vent (RG-NAV-74) ;
// faux sans valeur de comparaison. Pas de polaire théorique (D-462).
func performanceBateau(bateau []pointPolaire, pt pointPolaire) (float64, bool) {
	if pt.Vent <= 0 || pt.Vitesse < 0 {
		return 0, false
	}
	f := forcePolaire(pt.Vent, false)
	c := min(int(pt.Angle/largeurCase), nombreCases-1)
	for _, k := range calculerPolaire(bateau, optionsPolaire{}).Courbes {
		if k.Force != f {
			continue
		}
		v := k.Babord[c]
		if pt.Tribord {
			v = k.Tribord[c]
		}
		if math.IsNaN(v) || v <= 0 {
			return 0, false
		}
		return 100 * pt.Vitesse / v, true
	}
	return 0, false
}

// valeursDirectes : fragment de « Polaire en direct » (performance et
// tableau), refait toutes les 30 secondes par static/polaire-direct.js.
type valeursDirectes struct {
	Performance string // « 87 % de la polaire du bateau », vide sans valeur
	Tableau     *tableauOptimal
}

func performanceTexte(l string, pct float64) string {
	return fmt.Sprintf(enLangue(l, "Performance : %d %% de la polaire du bateau", "Performance: %d%% of the boat's polar", "Rendimiento: %d %% de la polar del barco", "Prestazione: %d%% della polare della barca", "Leistung: %d %% der Polare des Bootes"), int(math.Round(pct)))
}

func (a *app) valeursDirectesNavigation(r *http.Request, n navLigne, pts []pointPolaire, o optionsPolaire, l string) *valeursDirectes {
	o.Voilure, o.ForcesNavigation = "", false
	v := &valeursDirectes{Tableau: valeursOptimales(calculerPolaire(pts, o), l)}
	if bateau, err := a.pointsPolaireBateau(r.Context(), n.navigateur, n.bateau); err == nil {
		for i := len(pts) - 1; i >= 0; i-- {
			if pts[i].Vent > 0 {
				if pct, ok := performanceBateau(bateau, pts[i]); ok {
					v.Performance = performanceTexte(l, pct)
				}
				break
			}
		}
	}
	return v
}
