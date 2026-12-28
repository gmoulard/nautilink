package main

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

// Couverture du réseau mobile dans les alertes (RG-NOT-11, D-378, D-379,
// TODO-4.59) : paragraphe « Réseau mobile » de l'e-mail de l'alerte de
// retard, phrase de la notification push, ligne de l'e-mail SOS. Rien dans
// les SMS du serveur. Aucune phrase n'interprète le niveau.

const adresseMonReseauMobile = "https://monreseaumobile.arcep.fr"

// reseauMail : ce que les messages disent de la couverture, calculé une fois
// par alerte ; nul sans cartes (NAUTILINK_COUVERTURE vide) ou sans position.
type reseauMail struct {
	c         couvertureJSON
	sortie    bool   // sortie de Roadlink : mots du voyageur (TODO-4.10 de Roadlink)
	lienCarte string // page « couverture » de la navigation (TODO-6.61) ; vide tant qu'elle n'existe pas
}

// rayonRetardKm : distance parcourue en 1 heure à la vitesse moyenne de la
// navigation, entre 2 et 20 km (RG-NOT-11).
func rayonRetardKm(distanceMetres float64, duree time.Duration) float64 {
	if duree <= 0 {
		return 2
	}
	return math.Min(20, math.Max(2, distanceMetres/1000/duree.Hours()))
}

// reseauPour : couverture au point pour l'opérateur réglé sur l'appareil
// (RG-PRM-10) ; nul sans cartes. rayonKm 0 : pas de taux.
func (a *app) reseauPour(ctx context.Context, appareil string, lat, lon, rayonKm float64) *reseauMail {
	if a.couv.sansCarte() {
		return nil
	}
	var op string
	if appareil != "" {
		_ = a.b.pool.QueryRow(ctx, "SELECT operateur FROM appareils WHERE id::text = $1", appareil).Scan(&op)
	}
	return &reseauMail{c: a.couv.couvertureDe(op, lat, lon, rayonKm)}
}

// rayonDeNavigation : rayon de l'alerte de retard d'après le tracé reçu.
func (a *app) rayonDeNavigation(ctx context.Context, n navLigne, derniere time.Time) float64 {
	lignes, err := a.b.pool.Query(ctx, `SELECT latitude, longitude FROM evenements
		WHERE navigation_id = $1 AND latitude IS NOT NULL AND longitude IS NOT NULL AND supprime_le IS NULL
		ORDER BY heure_acquisition, numero_ordre NULLS LAST`, n.id)
	if err != nil {
		return 2
	}
	defer lignes.Close()
	var total float64
	var prec *positionJSON
	for lignes.Next() {
		var p positionJSON
		if lignes.Scan(&p.Latitude, &p.Longitude) != nil {
			break
		}
		if prec != nil {
			total += distance(*prec, p)
		}
		q := p
		prec = &q
	}
	return rayonRetardKm(total, derniere.Sub(n.debut))
}

func niveauEnClair(l, niveau string) string {
	switch niveau {
	case "tres_bonne":
		return enLangue(l, "très bonne couverture", "very good coverage", "cobertura muy buena", "copertura ottima", "sehr gute Abdeckung")
	case "bonne":
		return enLangue(l, "bonne couverture", "good coverage", "buena cobertura", "buona copertura", "gute Abdeckung")
	case "limitee":
		return enLangue(l, "couverture limitée", "limited coverage", "cobertura limitada", "copertura limitata", "eingeschränkte Abdeckung")
	case "aucune":
		return enLangue(l, "pas de couverture", "no coverage", "sin cobertura", "nessuna copertura", "keine Abdeckung")
	}
	return enLangue(l, "zone inconnue de l'Arcep", "area unknown to Arcep", "zona desconocida para la Arcep", "zona sconosciuta all'Arcep", "der Arcep unbekanntes Gebiet")
}

func nomReseau(r string) string { return nomsReseaux[r] }

func (r *reseauMail) trimestre() string {
	if r.c.Trimestre == "" {
		return ""
	}
	return " (" + r.c.Trimestre + ")"
}

// paragrapheRetard : lignes « Réseau mobile » de l'e-mail de l'alerte de
// retard, après le tableau (RG-NOT-11).
func (r *reseauMail) paragrapheRetard(l string) []string {
	if r == nil {
		return nil
	}
	lignes := []string{enLangue(l, "Réseau mobile au dernier point connu", "Mobile network at the last known position", "Red móvil en la última posición conocida", "Rete mobile all'ultima posizione nota", "Mobilfunknetz an der letzten bekannten Position")}
	if len(r.c.Reseaux) == 1 {
		e := r.c.Reseaux[0]
		lignes = append(lignes, nomReseau(e.Operateur)+enLangue(l, ", d'après la carte théorique de l'Arcep", ", from the theoretical Arcep map", ", según el mapa teórico de la Arcep", ", secondo la mappa teorica dell'Arcep", ", laut theoretischer Arcep-Karte")+r.trimestre()+" :",
			"- "+r.internetPoints(l)+niveauEnClair(l, e.Internet),
			"- "+enLangue(l, "Appels et SMS : ", "Calls and text messages: ", "Llamadas y SMS: ", "Chiamate e SMS: ", "Anrufe und SMS: ")+niveauEnClair(l, e.AppelsSms))
	} else {
		lignes = append(lignes, enLangue(l, "Opérateur inconnu, d'après la carte théorique de l'Arcep", "Operator unknown, from the theoretical Arcep map", "Operador desconocido, según el mapa teórico de la Arcep", "Operatore sconosciuto, secondo la mappa teorica dell'Arcep", "Betreiber unbekannt, laut theoretischer Arcep-Karte")+r.trimestre()+" :")
		for _, e := range r.c.Reseaux {
			lignes = append(lignes, "- "+nomReseau(e.Operateur)+enLangue(l, " : Internet ", ": Internet ", ": Internet ", ": Internet ", ": Internet ")+niveauEnClair(l, e.Internet)+enLangue(l, " ; appels et SMS ", "; calls and text messages ", "; llamadas y SMS ", "; chiamate e SMS ", "; Anrufe und SMS ")+niveauEnClair(l, e.AppelsSms))
		}
	}
	for _, e := range r.c.Reseaux {
		if e.PartInterne == nil {
			continue
		}
		pc := int(math.Round(*e.PartInterne * 100))
		nom := ""
		if len(r.c.Reseaux) > 1 {
			nom = nomReseau(e.Operateur) + " : "
		}
		lignes = append(lignes, "- "+nom+enLangue(l, fmt.Sprintf("Dans un rayon de %.0f km : %d %% de la zone couverte en Internet", r.c.RayonKm, pc),
			fmt.Sprintf("Within %.0f km: %d%% of the area covered for Internet", r.c.RayonKm, pc),
			fmt.Sprintf("En un radio de %.0f km: %d %% de la zona con cobertura de Internet", r.c.RayonKm, pc),
			fmt.Sprintf("In un raggio di %.0f km: %d %% della zona coperta per Internet", r.c.RayonKm, pc),
			fmt.Sprintf("In einem Umkreis von %.0f km: %d %% der Fläche mit Internet abgedeckt", r.c.RayonKm, pc)))
	}
	if r.lienCarte != "" {
		lignes = append(lignes, enLangue(l, "Carte de couverture : ", "Coverage map: ", "Mapa de cobertura: ", "Mappa di copertura: ", "Abdeckungskarte: ")+r.lienCarte)
	}
	lignes = append(lignes, enLangue(l, "Vérifier sur le site de l'Arcep : ", "Check on the Arcep site: ", "Comprobar en el sitio de la Arcep: ", "Verificare sul sito dell'Arcep: ", "Auf der Arcep-Website prüfen: ")+adresseMonReseauMobile,
		r.finParagraphe(l, enLangue(l, "Carte théorique de l'Arcep, qui ne garantit rien : suivez la procédure ci-dessus.", "Theoretical Arcep map, which guarantees nothing: follow the procedure above.", "Mapa teórico de la Arcep, que no garantiza nada: siga el procedimiento anterior.", "Mappa teorica dell'Arcep, che non garantisce nulla: seguite la procedura indicata sopra.", "Theoretische Arcep-Karte, die nichts garantiert: befolgen Sie das obige Verfahren.")))
	return lignes
}

// internetPoints : « Internet (positions) », « Internet (points) » pour une
// sortie de Roadlink (RG-VEI-05 de Roadlink, TODO-4.10).
func (r *reseauMail) internetPoints(l string) string {
	if r.sortie {
		return enLangue(l, "Internet (points) : ", "Internet (points): ", "Internet (puntos): ", "Internet (punti): ", "Internet (Punkte): ")
	}
	return enLangue(l, "Internet (positions) : ", "Internet (positions): ", "Internet (posiciones): ", "Internet (posizioni): ", "Internet (Positionen): ")
}

// finParagraphe : dernière ligne du paragraphe ; une sortie de Roadlink
// renvoie à la « conduite à tenir » et non à la « procédure ».
func (r *reseauMail) finParagraphe(l, general string) string {
	if !r.sortie {
		return general
	}
	return enLangue(l, "Carte théorique de l'Arcep, qui ne garantit rien : suivez la conduite à tenir ci-dessus.", "Theoretical Arcep map, which guarantees nothing: follow the instructions above.", "Mapa teórico de la Arcep, que no garantiza nada: siga la conducta indicada arriba.", "Mappa teorica dell'Arcep, che non garantisce nulla: seguite le indicazioni qui sopra.", "Theoretische Arcep-Karte, die nichts garantiert: befolgen Sie die obigen Hinweise.")
}

// phrasePush : « Réseau <opérateur> au dernier point : <niveau pour
// Internet>. » ; opérateur inconnu : les quatre, en une phrase (RG-NOT-11).
func (r *reseauMail) phrasePush(l string) string {
	if r == nil || len(r.c.Reseaux) == 0 {
		return ""
	}
	var parts []string
	for _, e := range r.c.Reseaux {
		parts = append(parts, nomReseau(e.Operateur)+" : "+niveauEnClair(l, e.Internet))
	}
	if len(parts) == 1 {
		e := r.c.Reseaux[0]
		return enLangue(l, "Réseau "+nomReseau(e.Operateur)+" au dernier point : "+niveauEnClair(l, e.Internet)+".",
			nomReseau(e.Operateur)+" network at the last position: "+niveauEnClair(l, e.Internet)+".",
			"Red "+nomReseau(e.Operateur)+" en la última posición: "+niveauEnClair(l, e.Internet)+".",
			"Rete "+nomReseau(e.Operateur)+" all'ultima posizione: "+niveauEnClair(l, e.Internet)+".",
			"Netz "+nomReseau(e.Operateur)+" an der letzten Position: "+niveauEnClair(l, e.Internet)+".")
	}
	return enLangue(l, "Réseau au dernier point : ", "Network at the last position: ", "Red en la última posición: ", "Rete all'ultima posizione: ", "Netz an der letzten Position: ") + strings.Join(parts, " ; ") + "."
}

// ligneSos : une ligne de l'e-mail SOS (RG-NOT-11).
func (r *reseauMail) ligneSos(l string) string {
	if r == nil || len(r.c.Reseaux) == 0 {
		return ""
	}
	var parts []string
	for _, e := range r.c.Reseaux {
		nom := nomReseau(e.Operateur)
		parts = append(parts, nom+enLangue(l, " au point du SOS", " at the SOS position", " en el punto del SOS", " nel punto dell'SOS", " am SOS-Punkt")+" ("+
			enLangue(l, "carte théorique de l'Arcep", "theoretical Arcep map", "mapa teórico de la Arcep", "mappa teorica dell'Arcep", "theoretische Arcep-Karte")+r.trimestre()+") : Internet "+
			niveauEnClair(l, e.Internet)+enLangue(l, ", appels et SMS ", ", calls and text messages ", ", llamadas y SMS ", ", chiamate e SMS ", ", Anrufe und SMS ")+niveauEnClair(l, e.AppelsSms)+".")
	}
	return enLangue(l, "Réseau ", "Network ", "Red ", "Rete ", "Netz ") + strings.Join(parts, "\n")
}

// nilSiVide : une ligne en liste, ou rien pour une ligne vide.
func nilSiVide(ligne string) []string {
	if ligne == "" {
		return nil
	}
	return strings.Split(ligne, "\n")
}
