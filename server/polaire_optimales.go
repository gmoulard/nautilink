package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Valeurs optimales de la polaire (RG-NAV-74, D-462) : par force de vent et
// par côté, meilleur angle de remontée au vent (maximum de V × cos de
// l'angle, VMG) et de descente sous le vent (maximum de V × cos de
// 180° − angle), avec la vitesse et le VMG. Une valeur n'est donnée que si
// une case voisine a des points : une case isolée ne fait pas un optimum.

// optimumAPI : un meilleur angle ; les valeurs sont dans l'unité de la
// polaire (nœuds ou % du vent).
type optimumAPI struct {
	AngleDegres float64 `json:"angleDegres"` // milieu de la case
	Vitesse     float64 `json:"vitesse"`
	VMG         float64 `json:"vmg"`
}

type optimauxCoteAPI struct {
	Remontee *optimumAPI `json:"remontee"` // null : pas de valeur
	Descente *optimumAPI `json:"descente"`
}

type optimalesAPI struct {
	Tribord optimauxCoteAPI `json:"tribord"`
	Babord  optimauxCoteAPI `json:"babord"`
}

func valeurPresente(v [nombreCases]float64, i int) bool {
	return i >= 0 && i < nombreCases && !math.IsNaN(v[i])
}

// optimauxDuCote : meilleurs angles d'un côté.
func optimauxDuCote(v [nombreCases]float64) optimauxCoteAPI {
	var r optimauxCoteAPI
	hauteur, bas := 0.0, 0.0
	for i := range v {
		if !valeurPresente(v, i) || !(valeurPresente(v, i-1) || valeurPresente(v, i+1)) {
			continue
		}
		a := float64(i*largeurCase) + largeurCase/2.0
		vmg := v[i] * math.Cos(a*math.Pi/180)
		o := optimumAPI{AngleDegres: a, Vitesse: math.Round(v[i]*100) / 100, VMG: math.Round(math.Abs(vmg)*100) / 100}
		if a < 90 && vmg > hauteur {
			hauteur = vmg
			r.Remontee = &o
		}
		if a > 90 && -vmg > bas {
			bas = -vmg
			r.Descente = &o
		}
	}
	return r
}

func (c courbePolaire) optimales() optimalesAPI {
	return optimalesAPI{Tribord: optimauxDuCote(c.Tribord), Babord: optimauxDuCote(c.Babord)}
}

// texteOptimales : lignes de commentaire ajoutées sous le tableau de
// l'export « Polaire » (RG-NAV-54, RG-NAV-74), en nœuds, deux côtés
// réunis (rangés du côté tribord) : par force, vitesse optimale de la case, meilleurs angles.
func texteOptimales(p polaire) string {
	var b strings.Builder
	f := func(x float64) string { return strconv.FormatFloat(math.Round(x*10)/10, 'f', 1, 64) }
	for _, c := range p.Courbes {
		o := c.optimales()
		if o.Tribord.Remontee != nil {
			fmt.Fprintf(&b, "# %g nds remontee %g deg %s nds vmg %s\r\n", c.Force, o.Tribord.Remontee.AngleDegres, f(o.Tribord.Remontee.Vitesse), f(o.Tribord.Remontee.VMG))
		}
		if o.Tribord.Descente != nil {
			fmt.Fprintf(&b, "# %g nds descente %g deg %s nds vmg %s\r\n", c.Force, o.Tribord.Descente.AngleDegres, f(o.Tribord.Descente.Vitesse), f(o.Tribord.Descente.VMG))
		}
	}
	return b.String()
}
