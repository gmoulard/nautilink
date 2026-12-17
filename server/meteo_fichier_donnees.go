package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Fichiers météo du bateau (RG-NAV-57, D-377) : rangés en base, lus à la
// demande pour la polaire (RG-NAV-51) et le vent prévu pendant la
// navigation (RG-NAV-58).

// fichierMeteoJSON : schéma `FichierMeteo` de l'API.
type fichierMeteoJSON struct {
	ID        string     `json:"id"`
	Nom       string     `json:"nom"`
	Taille    int        `json:"taille"`
	Reference *time.Time `json:"reference,omitempty"`
	Debut     time.Time  `json:"debut"`
	Fin       time.Time  `json:"fin"`
	LatMin    float64    `json:"latMin"`
	LatMax    float64    `json:"latMax"`
	LonMin    float64    `json:"lonMin"`
	LonMax    float64    `json:"lonMax"`
	ImporteLe time.Time  `json:"importeLe"`
}

// nomFichierMeteo : nom gardé, 120 caractères au plus, sans chemin.
func nomFichierMeteo(nom string) string {
	nom = strings.TrimSpace(nom[strings.LastIndexAny(nom, `/\`)+1:])
	if !utf8.ValidString(nom) {
		nom = strings.ToValidUTF8(nom, "")
	}
	if r := []rune(nom); len(r) > 120 {
		nom = string(r[:120])
	}
	if nom == "" {
		nom = "meteo.grib2"
	}
	return nom
}

// lireFichierMeteo : contenu d'un envoi, 80 Mo au plus.
func lireFichierMeteo(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, tailleMaxFichierMeteo+1))
	var trop *http.MaxBytesError
	if errors.As(err, &trop) || len(b) > tailleMaxFichierMeteo {
		return nil, &erreurAPI{http.StatusRequestEntityTooLarge, "invalide", "Fichier météo trop gros (80 Mo au plus).", 0}
	}
	if err != nil {
		return nil, errInvalide("Fichier illisible.")
	}
	return b, nil
}

// importerFichierMeteo : fichier lu puis rangé avec le bateau du
// navigateur ; un identifiant déjà reçu pour ce bateau rend le fichier
// gardé (envoi repris par le téléphone).
func (a *app) importerFichierMeteo(ctx context.Context, utilisateur, bateau, id, nom string, contenu []byte) (fichierMeteoJSON, error) {
	if _, err := a.bateauDuProprietaire(ctx, utilisateur, bateau); err != nil {
		return fichierMeteoJSON{}, err
	}
	if id == "" {
		if err := a.b.pool.QueryRow(ctx, "SELECT gen_random_uuid()::text").Scan(&id); err != nil {
			return fichierMeteoJSON{}, err
		}
	} else if !estUUID(id) {
		return fichierMeteoJSON{}, errIntrouvable()
	}
	if f, err := a.fichierMeteo(ctx, bateau, id); err == nil {
		return f, nil
	}
	v, err := lireVentFichier(contenu)
	if err != nil {
		return fichierMeteoJSON{}, errInvalide(err.Error())
	}
	var ref *time.Time
	if !v.Reference.IsZero() {
		ref = &v.Reference
	}
	tag, err := a.b.pool.Exec(ctx, `INSERT INTO fichiers_meteo (id, bateau_id, nom, contenu, taille, reference, debut, fin, lat_min, lat_max, lon_min, lon_max)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) ON CONFLICT (id) DO NOTHING`,
		id, bateau, nomFichierMeteo(nom), contenu, len(contenu), ref, v.debut(), v.fin(), v.LatMin, v.LatMax, v.LonMin, v.LonMax)
	if err != nil {
		return fichierMeteoJSON{}, err
	}
	if tag.RowsAffected() == 0 {
		return fichierMeteoJSON{}, errIntrouvable() // identifiant pris par un autre bateau
	}
	return a.fichierMeteo(ctx, bateau, id)
}

const colonnesFichierMeteo = `id::text, nom, taille, reference, debut, fin, lat_min, lat_max, lon_min, lon_max, importe_le`

func scanFichierMeteo(r pgx.Row) (fichierMeteoJSON, error) {
	var f fichierMeteoJSON
	err := r.Scan(&f.ID, &f.Nom, &f.Taille, &f.Reference, &f.Debut, &f.Fin, &f.LatMin, &f.LatMax, &f.LonMin, &f.LonMax, &f.ImporteLe)
	return f, err
}

func (a *app) fichierMeteo(ctx context.Context, bateau, id string) (fichierMeteoJSON, error) {
	f, err := scanFichierMeteo(a.b.pool.QueryRow(ctx, "SELECT "+colonnesFichierMeteo+" FROM fichiers_meteo WHERE id = $1 AND bateau_id = $2", id, bateau))
	if errors.Is(err, pgx.ErrNoRows) {
		return f, errIntrouvable()
	}
	return f, err
}

// fichiersMeteo : fichiers du bateau, la prévision la plus récente
// d'abord (celle qui l'emporte, RG-NAV-57).
func (a *app) fichiersMeteo(ctx context.Context, bateau string) ([]fichierMeteoJSON, error) {
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesFichierMeteo+` FROM fichiers_meteo WHERE bateau_id = $1
		ORDER BY coalesce(reference, importe_le) DESC, importe_le DESC`, bateau)
	if err != nil {
		return nil, err
	}
	defer lignes.Close()
	l := []fichierMeteoJSON{}
	for lignes.Next() {
		f, err := scanFichierMeteo(lignes)
		if err != nil {
			return nil, err
		}
		l = append(l, f)
	}
	return l, lignes.Err()
}

func (a *app) supprimerFichierMeteo(ctx context.Context, utilisateur, bateau, id string) error {
	if _, err := a.bateauDuProprietaire(ctx, utilisateur, bateau); err != nil {
		return err
	}
	if !estUUID(id) {
		return errIntrouvable()
	}
	tag, err := a.b.pool.Exec(ctx, "DELETE FROM fichiers_meteo WHERE id = $1 AND bateau_id = $2", id, bateau)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errIntrouvable()
	}
	oublierVentFichier(id)
	return nil
}

// ventGRIB : vent d'un fichier météo du bateau en un point et à une
// heure ; nil : le bateau n'a pas de fichier.
type ventGRIB func(lat, lon float64, t time.Time) (ventPrevu, bool)

// ventsFichiersBateau : vent des fichiers du bateau, celui de la prévision
// la plus récente qui couvre le point (RG-NAV-57) ; nil sans fichier.
func (a *app) ventsFichiersBateau(ctx context.Context, bateau string) (ventGRIB, error) {
	l, err := a.fichiersMeteo(ctx, bateau)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	return func(lat, lon float64, t time.Time) (ventPrevu, bool) {
		for _, f := range l {
			if t.Before(f.Debut) || t.After(f.Fin) || lat < f.LatMin-1 || lat > f.LatMax+1 || !dansLongitudes(lon, f.LonMin-1, f.LonMax+1) {
				continue
			}
			id := f.ID
			v, err := ventFichierEnCache(id, func() ([]byte, error) {
				var b []byte
				err := a.b.pool.QueryRow(context.Background(), "SELECT contenu FROM fichiers_meteo WHERE id = $1", id).Scan(&b)
				return b, err
			})
			if err != nil {
				continue
			}
			if p, ok := v.ventAu(lat, lon, t); ok {
				return p, true
			}
		}
		return ventPrevu{}, false
	}, nil
}

// dansLongitudes : lon entre min et max, à 360° près.
func dansLongitudes(lon, min, max float64) bool {
	for _, d := range []float64{0, 360, -360} {
		if x := lon + d; x >= min && x <= max {
			return true
		}
	}
	return false
}

// ventPrevuMaintenant : vent du fichier à la dernière position de la
// navigation en cours, à l'heure donnée (RG-NAV-58).
func (a *app) ventPrevuMaintenant(ctx context.Context, bateau string, p *positionJSON, t time.Time) (ventPrevu, bool) {
	if p == nil {
		return ventPrevu{}, false
	}
	v, err := a.ventsFichiersBateau(ctx, bateau)
	if err != nil || v == nil {
		return ventPrevu{}, false
	}
	return v(p.Latitude, p.Longitude, t)
}

func routesFichiersMeteo(a *app, mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/bateaux/{bateauId}/fichiers-meteo", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		b := r.PathValue("bateauId")
		if _, err := a.bateauDuProprietaire(r.Context(), s.utilisateur, b); err != nil {
			return err
		}
		l, err := a.fichiersMeteo(r.Context(), b)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
	mux.HandleFunc("PUT "+v+"/bateaux/{bateauId}/fichiers-meteo/{fichierId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		r.Body = http.MaxBytesReader(w, r.Body, tailleMaxFichierMeteo+1)
		contenu, err := lireFichierMeteo(r.Body)
		if err != nil {
			return err
		}
		f, err := a.importerFichierMeteo(r.Context(), s.utilisateur, r.PathValue("bateauId"), r.PathValue("fichierId"), r.URL.Query().Get("nom"), contenu)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, f)
		return nil
	}))
	mux.HandleFunc("GET "+v+"/bateaux/{bateauId}/fichiers-meteo/{fichierId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		b, id := r.PathValue("bateauId"), r.PathValue("fichierId")
		if _, err := a.bateauDuProprietaire(r.Context(), s.utilisateur, b); err != nil {
			return err
		}
		if !estUUID(id) {
			return errIntrouvable()
		}
		var contenu []byte
		err := a.b.pool.QueryRow(r.Context(), "SELECT contenu FROM fichiers_meteo WHERE id = $1 AND bateau_id = $2", id, b).Scan(&contenu)
		if errors.Is(err, pgx.ErrNoRows) {
			return errIntrouvable()
		}
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		_, _ = w.Write(contenu)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/bateaux/{bateauId}/fichiers-meteo/{fichierId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.supprimerFichierMeteo(r.Context(), s.utilisateur, r.PathValue("bateauId"), r.PathValue("fichierId")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
}

// ventDuFichier : vent du fichier à une position, pour la polaire.
func ventDuFichier(grib ventGRIB, p positionJSON) (ventHeure, bool) {
	if grib == nil {
		return ventHeure{}, false
	}
	v, ok := grib(p.Latitude, p.Longitude, p.HeureAcquisition)
	return ventHeure{v.VitesseNoeuds, v.DirectionDegres}, ok
}
