package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Exports CSV et YAML d'une navigation (TODO-6.15, D-180, RG-WEB-09) : à
// côté de « Exporter en PDF », avec les mêmes droits (navigateur et amis,
// RG-NAV-19, RG-PAR-08). CSV : une ligne par événement du journal de bord,
// séparateur point-virgule et marque UTF-8 pour les tableurs ; YAML : fiche de
// la navigation (informations, bateau, amis par leur nom (D-176),
// comme le PDF), alertes SOS et journal. Le CSV ne fait que signaler les
// fichiers (photos, notes vocales) ; le YAML les contient, avec la photo du
// bateau (D-335).

// typeFichier : nature du fichier joint à un événement, en clair.
func typeFichier(j ligneJournal) string {
	switch {
	case j.Photo:
		return "photo"
	case j.Vocal:
		return "note vocale"
	}
	return ""
}

func texteDe(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func coordonnee(v float64) string { return strconv.FormatFloat(v, 'f', 6, 64) }

// exportCSV : une ligne par événement du journal, dans l'ordre du journal.
func exportCSV(d donneesNavigation) []byte {
	var b bytes.Buffer
	b.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&b)
	w.Comma = ';'
	_ = w.Write([]string{"Heure", "Heure UTC", "Type", "Latitude", "Longitude", "Lieu", "Texte", "Fichier", "En dehors des heures affichées",
		"Vent (nœuds)", "Rafales (nœuds)", "Direction du vent (°)"})
	for _, j := range d.Journal {
		lat, lon := "", ""
		if p := j.E.Position; p != nil {
			lat, lon = coordonnee(p.Latitude), coordonnee(p.Longitude)
		}
		masque := ""
		if j.Masque {
			masque = "oui"
		}
		// vent de Météo-France de la position (RG-NAV-55)
		vent, rafales, direction := "", "", ""
		if v := j.E.Vent; v != nil {
			vent, direction = nombreVent(v.VitesseNoeuds), strconv.Itoa(v.DirectionDegres)
			if v.RafalesNoeuds != nil {
				rafales = nombreVent(*v.RafalesNoeuds)
			}
		}
		_ = w.Write([]string{j.Heure, j.E.HeureAcquisition.UTC().Format(time.RFC3339), j.Libelle, lat, lon, j.Lieu, texteDe(j.E.Texte), typeFichier(j), masque,
			vent, rafales, direction})
	}
	w.Flush()
	return b.Bytes()
}

// yaml : document YAML écrit à la main (pas de bibliothèque) ; les textes
// sont entre guillemets, échappés comme en JSON, ce que YAML accepte.
type yaml struct {
	b bytes.Buffer
}

func chaineYAML(s string) string {
	o, _ := json.Marshal(s)
	return string(o)
}

func (y *yaml) champ(retrait int, cle, valeur string) {
	if valeur != "" {
		y.b.WriteString(strings.Repeat("  ", retrait) + cle + ": " + valeur + "\n")
	}
}

func (y *yaml) texte(retrait int, cle, valeur string) {
	if valeur != "" {
		y.champ(retrait, cle, chaineYAML(valeur))
	}
}

func (y *yaml) bloc(retrait int, cle string) {
	y.b.WriteString(strings.Repeat("  ", retrait) + cle + ":\n")
}

func heureYAML(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func (y *yaml) lieu(retrait int, cle string, l *lieuJSON) {
	if l == nil || (l.Nom == nil && l.Position == nil) {
		return
	}
	y.bloc(retrait, cle)
	y.texte(retrait+1, "nom", texteDe(l.Nom))
	if l.Position != nil {
		y.champ(retrait+1, "latitude", coordonnee(l.Position.Latitude))
		y.champ(retrait+1, "longitude", coordonnee(l.Position.Longitude))
	}
}

func (y *yaml) noms(retrait int, cle string, l []amiJSON) {
	if len(l) == 0 {
		y.champ(retrait, cle, "[]")
		return
	}
	y.bloc(retrait, cle)
	for _, p := range l {
		y.b.WriteString(strings.Repeat("  ", retrait+1) + "- " + chaineYAML(p.Nom) + "\n")
	}
}

// fichierExporte : fichier mis dans l'export YAML (D-335).
type fichierExporte struct {
	typeMedia string
	contenu   []byte
}

// fichiersExport : photos et notes vocales du journal par identifiant
// d'événement, photo du bateau (nil sans photo).
type fichiersExport struct {
	journal map[string]fichierExporte
	bateau  []byte
}

// fichiersDeLaNavigation : fichiers du journal de la navigation [navID] et
// photo de son bateau [bateauID], droit de les voir déjà vérifié.
func (a *app) fichiersDeLaNavigation(ctx context.Context, navID, bateauID string) (fichiersExport, error) {
	f := fichiersExport{journal: map[string]fichierExporte{}}
	lignes, err := a.b.pool.Query(ctx, `SELECT f.evenement_id::text, f.type_media, f.contenu FROM fichiers f JOIN evenements e ON e.id = f.evenement_id
		WHERE e.navigation_id = $1 AND e.supprime_le IS NULL`, navID)
	if err != nil {
		return f, err
	}
	defer lignes.Close()
	for lignes.Next() {
		var id string
		var fe fichierExporte
		if err := lignes.Scan(&id, &fe.typeMedia, &fe.contenu); err != nil {
			return f, err
		}
		f.journal[id] = fe
	}
	if err := lignes.Err(); err != nil {
		return f, err
	}
	if err := a.b.pool.QueryRow(ctx, "SELECT photo FROM bateaux WHERE id = $1", bateauID).Scan(&f.bateau); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return f, err
	}
	return f, nil
}

// fichier : bloc d'un fichier joint, contenu en base64 sous l'étiquette
// standard !!binary, en lignes de 76 caractères.
func (y *yaml) fichier(retrait int, cle, typeMedia string, contenu []byte) {
	if len(contenu) == 0 {
		return
	}
	y.bloc(retrait, cle)
	y.texte(retrait+1, "typeMedia", typeMedia)
	y.champ(retrait+1, "octets", strconv.Itoa(len(contenu)))
	y.b.WriteString(strings.Repeat("  ", retrait+1) + "contenu: !!binary |\n")
	b64 := base64.StdEncoding.EncodeToString(contenu)
	marge := strings.Repeat("  ", retrait+2)
	for len(b64) > 76 {
		y.b.WriteString(marge + b64[:76] + "\n")
		b64 = b64[76:]
	}
	y.b.WriteString(marge + b64 + "\n")
}

// exportYAML : fiche de la navigation, alertes SOS et journal de bord, avec
// les photos et notes vocales du journal et la photo du bateau (D-335).
func exportYAML(d donneesNavigation, f fichiersExport) []byte {
	n := d.N
	y := &yaml{}
	y.b.WriteString("# Navigation NautiLink : fiche et journal de bord. Heures en UTC (ISO 8601).\n")
	y.bloc(0, "navigation")
	y.texte(1, "nom", n.Nom)
	y.texte(1, "etat", n.Etat)
	if n.Navigateur != nil {
		y.texte(1, "navigateur", n.Navigateur.Nom)
	}
	y.texte(1, "chefDeBord", n.ChefDeBord)
	y.champ(1, "debut", heureYAML(&n.Debut))
	y.champ(1, "fin", heureYAML(n.Fin))
	y.lieu(1, "lieuDepart", n.LieuDepart)
	y.lieu(1, "lieuArrivee", n.LieuArrivee)
	y.texte(1, "destination", d.Destination)
	y.champ(1, "dureeMinutes", strconv.Itoa(n.DureeMinutes))
	y.champ(1, "distanceMetres", strconv.FormatFloat(n.DistanceMetres, 'f', 0, 64))
	if n.PersonnesABord > 0 {
		y.champ(1, "personnesABord", strconv.Itoa(n.PersonnesABord))
	}
	if n.FrequenceMinutes > 0 {
		y.champ(1, "frequenceMinutes", strconv.Itoa(n.FrequenceMinutes))
	}
	y.texte(1, "meteoDepart", d.L.MeteoDepart)
	y.texte(1, "meteoArrivee", d.L.MeteoArrivee)
	if n.ClotureAutomatiqueLe != nil {
		y.champ(1, "clotureAutomatique", heureYAML(n.ClotureAutomatiqueLe))
	}
	y.bloc(1, "bateau")
	y.texte(2, "nom", n.Bateau.Nom)
	if b := n.Fiche; b != nil {
		y.texte(2, "type", b.Type)
		if b.LongueurPieds != nil {
			y.champ(2, "longueurPieds", decimal(*b.LongueurPieds, 2))
		}
		if b.LargeurMetres != nil {
			y.champ(2, "largeurMetres", decimal(*b.LargeurMetres, 2))
		}
		y.texte(2, "immatriculation", b.Immatriculation)
		y.texte(2, "portAttache", b.PortAttache)
	}
	y.fichier(2, "photo", "image/jpeg", f.bateau)
	y.noms(1, "amis", n.Amis) // D-176, D-186

	if len(d.Alertes) == 0 {
		y.champ(0, "alertesSos", "[]")
	} else {
		y.bloc(0, "alertesSos")
		for _, al := range d.Alertes {
			y.b.WriteString("  - heure: " + al.A.HeureDeclenchement.UTC().Format(time.RFC3339) + "\n")
			if p := al.A.Position; p != nil {
				y.champ(2, "latitude", coordonnee(p.Latitude))
				y.champ(2, "longitude", coordonnee(p.Longitude))
				if p.ChoisieSurCarte { // RG-WEB-05, D-212
					y.champ(2, "positionChoisieSurCarte", "true")
				}
			}

			y.texte(2, "probleme", texteDe(al.A.ProblemeRencontre))
			if al.A.PersonnesABord != nil {
				y.champ(2, "personnesABord", strconv.Itoa(*al.A.PersonnesABord))
			}
			if al.HorsNavigation {
				y.champ(2, "horsNavigation", "true")
			}
		}
	}

	if len(d.Journal) == 0 {
		y.champ(0, "journal", "[]")
	} else {
		y.bloc(0, "journal")
		for _, j := range d.Journal {
			y.b.WriteString("  - heure: " + j.E.HeureAcquisition.UTC().Format(time.RFC3339) + "\n")
			y.champ(2, "type", j.E.Type)
			y.texte(2, "libelle", j.Libelle)
			if p := j.E.Position; p != nil {
				y.champ(2, "latitude", coordonnee(p.Latitude))
				y.champ(2, "longitude", coordonnee(p.Longitude))
				if p.ChoisieSurCarte { // RG-WEB-05, D-212
					y.champ(2, "positionChoisieSurCarte", "true")
				}
			}
			if v := j.E.Vent; v != nil { // RG-NAV-55
				y.bloc(2, "vent")
				y.champ(3, "vitesseNoeuds", nombreVent(v.VitesseNoeuds))
				if v.RafalesNoeuds != nil {
					y.champ(3, "rafalesNoeuds", nombreVent(*v.RafalesNoeuds))
				}
				y.champ(3, "directionDegres", strconv.Itoa(v.DirectionDegres))
				y.champ(3, "heurePrevision", v.HeurePrevision.UTC().Format(time.RFC3339))
				y.texte(3, "source", v.Source)
				y.texte(3, "modele", v.Modele)
			}
			y.texte(2, "lieu", texteDe(j.E.Lieu))
			y.texte(2, "texte", texteDe(j.E.Texte))
			y.texte(2, "fichier", typeFichier(j))
			if fe, ok := f.journal[j.E.ID]; ok && (j.Photo || j.Vocal) {
				y.fichier(2, "fichierJoint", fe.typeMedia, fe.contenu)
			}
			if j.Masque {
				y.champ(2, "horsHeuresAffichees", "true")
			}
		}
	}
	return y.b.Bytes()
}

func (a *app) routesWebExports(mux *http.ServeMux, c string) {
	export := func(extension, typeMedia string, produire func(context.Context, donneesNavigation) ([]byte, error)) {
		mux.HandleFunc("GET "+c+"/navigations/{id}/"+extension, a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
			nav, err := a.donneesDeLaNavigation(r.Context(), s.utilisateur, r.PathValue("id"), "fr")
			if err != nil {
				return err
			}
			doc, err := produire(r.Context(), nav)
			if err != nil {
				return err
			}
			envoyerExport(w, nav, extension, typeMedia, doc)
			return nil
		}))
	}
	export("csv", "text/csv; charset=utf-8", a.produireCSV)
	export("yaml", "application/yaml; charset=utf-8", a.produireYAML)
	export("gpx", "application/gpx+xml; charset=utf-8", a.produireGPX) // D-370
}

func (a *app) produireCSV(_ context.Context, nav donneesNavigation) ([]byte, error) {
	return exportCSV(nav), nil
}

// produireYAML : export YAML avec les fichiers, droit de voir la navigation
// déjà vérifié.
func (a *app) produireYAML(ctx context.Context, nav donneesNavigation) ([]byte, error) {
	f, err := a.fichiersDeLaNavigation(ctx, nav.N.ID, nav.N.Bateau.ID)
	if err != nil {
		return nil, err
	}
	return exportYAML(nav, f), nil
}

// envoyerExport : fichier exporté d'une navigation, à enregistrer.
func envoyerExport(w http.ResponseWriter, nav donneesNavigation, extension, typeMedia string, doc []byte) {
	w.Header().Set("Content-Type", typeMedia)
	w.Header().Set("Content-Disposition", `attachment; filename="navigation-`+nav.N.Debut.In(zoneDe(nav.N.decalage)).Format("2006-01-02")+`.`+extension+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(doc)))
	_, _ = w.Write(doc)
}
