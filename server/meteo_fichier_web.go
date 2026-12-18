package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Fichiers météo sur l'Application web (RG-NAV-61, RG-NAV-62, D-383) :
// cadre « Fichiers météo » sous le log de nav de son bateau, avec
// « Importer un fichier météo » et « Supprimer ».

type ligneFichierMeteo struct {
	ID, Nom, Zone, Heures, Importe string
}

type donneesFichiersMeteo struct {
	Action   string
	Fichiers []ligneFichierMeteo
	Erreur   string
	Importe  bool
}

func coordonneeMeteo(v float64, plus, moins string) string {
	s := plus
	if v < 0 {
		s, v = moins, -v
	}
	return fmt.Sprintf("%.1f° %s", v, s)
}

// lignesFichiersMeteo : nom, zone, premières et dernières heures, date
// d'import de chaque fichier (cadre « Fichiers météo » et page de la
// navigation en cours, RG-NAV-61).
func lignesFichiersMeteo(l []fichierMeteoJSON) []ligneFichierMeteo {
	var lignes []ligneFichierMeteo
	z := zoneParis()
	for _, x := range l {
		lignes = append(lignes, ligneFichierMeteo{
			ID:      x.ID,
			Nom:     x.Nom,
			Zone:    coordonneeMeteo(x.LatMin, "N", "S") + " – " + coordonneeMeteo(x.LatMax, "N", "S") + ", " + coordonneeMeteo(x.LonMin, "E", "W") + " – " + coordonneeMeteo(x.LonMax, "E", "W"),
			Heures:  x.Debut.In(z).Format("02/01 15:04") + " → " + x.Fin.In(z).Format("02/01 15:04"),
			Importe: x.ImporteLe.In(z).Format("02/01/2006"),
		})
	}
	return lignes
}

func (a *app) routesWebFichiersMeteo(mux *http.ServeMux, c string) {
	page := func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage, erreur string) error {
		bateau := r.PathValue("bateau")
		if _, err := a.bateauDuProprietaire(r.Context(), s.utilisateur, bateau); err != nil {
			return err
		}
		l, err := a.fichiersMeteo(r.Context(), bateau)
		if err != nil {
			return err
		}
		f := donneesFichiersMeteo{Action: d.Base + "/log/" + bateau + "/fichiers-meteo", Erreur: erreur, Importe: r.URL.Query().Get("ok") == "importe"}
		f.Fichiers = lignesFichiersMeteo(l)
		d.D = f
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'self'; form-action 'self'; base-uri 'none'")
		if erreur != "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
		}
		a.rendre(w, "fichiers-meteo.html", d)
		return nil
	}
	mux.HandleFunc("GET "+c+"/log/{bateau}/fichiers-meteo", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		return page(w, r, s, d, "")
	}))
	mux.HandleFunc("POST "+c+"/log/{bateau}/fichiers-meteo", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		bateau := r.PathValue("bateau")
		f, h, err := r.FormFile("fichier")
		if err != nil {
			var trop *http.MaxBytesError
			msg := "Choisissez un fichier GRIB2 (80 Mo au plus)."
			if errors.As(err, &trop) {
				msg = "Fichier météo trop gros (80 Mo au plus)."
			}
			return page(w, r, s, d, traduire(d.Langue, msg))
		}
		defer f.Close()
		contenu, err := lireFichierMeteo(f)
		if err == nil {
			_, err = a.importerFichierMeteo(r.Context(), s.utilisateur, bateau, "", h.Filename, contenu)
		}
		var e *erreurAPI
		if errors.As(err, &e) && e.statut != http.StatusNotFound {
			return page(w, r, s, d, traduire(d.Langue, e.message))
		}
		if err != nil {
			return err
		}
		http.Redirect(w, r, c+"/log/"+bateau+"/fichiers-meteo?ok=importe", http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/log/{bateau}/fichiers-meteo/{id}/supprimer", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		bateau := r.PathValue("bateau")
		if err := a.supprimerFichierMeteo(r.Context(), s.utilisateur, bateau, r.PathValue("id")); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/log/"+bateau+"/fichiers-meteo", http.StatusSeeOther)
		return nil
	}))
}

// requeteFichierMeteo : envoi d'un fichier météo par le formulaire, qui
// a droit à 80 Mo (RG-NAV-61).
func requeteFichierMeteo(chemin string) bool {
	return strings.HasSuffix(chemin, "/fichiers-meteo")
}
