package main

// Exports du compte (RG-DON-02, D-46, TODO-4.47) : données du compte en
// JSON et traces en GPX, depuis l'API et depuis « Mon compte » de
// l'Application web ; trace GPX et PDF d'une navigation depuis l'API.

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// exportCompteJSON : contenu de GET /v1/compte/export.json.
type exportCompteJSON struct {
	ExporteLe   time.Time          `json:"exporteLe"`
	Compte      profilJSON         `json:"compte"`
	Parametres  parametresJSON     `json:"parametres"`
	Bateaux     []bateauJSON       `json:"bateaux"`
	Amis        []contactJSON      `json:"amis"`
	AccesDonnes []accesJSON        `json:"accesDonnes"`
	AccesRecus  []accesJSON        `json:"accesRecus"`
	Navigations []navigationExport `json:"navigations"`
	// AlertesSos : alertes SOS déclenchées par le navigateur, en navigation
	// ou depuis l'accueil, avec le statut de leurs SMS (D-360).
	AlertesSos []alerteSosJSON `json:"alertesSos"`
}

// alertesDuNavigateur : alertes SOS déclenchées par le compte, les plus
// récentes d'abord (export du compte, D-360).
func (a *app) alertesDuNavigateur(ctx context.Context, utilisateur string) ([]alerteSosJSON, error) {
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesAlerte+` FROM alertes_sos al
		WHERE al.navigateur_id = $1 ORDER BY al.heure_declenchement DESC, al.id`, utilisateur)
	if err != nil {
		return nil, err
	}
	l, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (alerteSosJSON, error) { return lireAlerte(l) })
	if err != nil {
		return nil, err
	}
	for i := range l {
		if l[i].Sms, err = a.statutsSmsDe(ctx, l[i].ID); err != nil {
			return nil, err
		}
	}
	if l == nil {
		l = []alerteSosJSON{}
	}
	return l, nil
}

// navigationExport : une navigation du compte et son journal de bord.
type navigationExport struct {
	navigationJSON
	Evenements []evenementJSON `json:"evenements"`
}

// navigationsDuCompte : toutes les navigations dont le compte est le
// navigateur, hors corbeille, avec leur journal de bord.
func (a *app) navigationsDuCompte(ctx context.Context, utilisateur string) ([]navigationExport, error) {
	l := []navigationExport{}
	for decalage := 0; ; {
		page, suivant, err := a.navigations(ctx, utilisateur, "navigateur", "", "", decalage)
		if err != nil {
			return nil, err
		}
		for _, nj := range page {
			n, err := a.navigationDuNavigateur(ctx, utilisateur, nj.ID)
			if err != nil {
				return nil, err
			}
			evts, _, _, err := a.journalDeBord(ctx, n, 0)
			if err != nil {
				return nil, err
			}
			if evts == nil {
				evts = []evenementJSON{}
			}
			l = append(l, navigationExport{nj, evts})
		}
		if suivant <= 0 {
			return l, nil
		}
		decalage = suivant
	}
}

// exportDuCompte : toutes les données du compte (RG-DON-02).
func (a *app) exportDuCompte(ctx context.Context, utilisateur string) (exportCompteJSON, error) {
	e := exportCompteJSON{ExporteLe: a.maintenant().UTC().Truncate(time.Second)}
	var err error
	if e.Compte, err = a.profil(ctx, utilisateur); err != nil {
		return e, err
	}
	if e.Parametres, err = a.parametres(ctx, utilisateur); err != nil {
		return e, err
	}
	if e.Bateaux, err = a.bateaux(ctx, utilisateur); err != nil {
		return e, err
	}
	if e.Amis, _, _, err = a.contacts(ctx, utilisateur, 0); err != nil {
		return e, err
	}
	if e.AccesDonnes, err = a.listeAcces(ctx, utilisateur, "navigateur"); err != nil {
		return e, err
	}
	if e.AccesRecus, err = a.listeAcces(ctx, utilisateur, "ami"); err != nil {
		return e, err
	}
	if e.Navigations, err = a.navigationsDuCompte(ctx, utilisateur); err != nil {
		return e, err
	}
	e.AlertesSos, err = a.alertesDuNavigateur(ctx, utilisateur)
	return e, err
}

// gpx : traces des navigations [navs], une trace par navigation, un point
// par événement du journal qui porte une position, masqués exclus.
func gpx(navs []navigationExport) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<gpx version="1.1" creator="NautiLink" xmlns="http://www.topografix.com/GPX/1/1">` + "\n")
	for _, n := range navs {
		b.WriteString("<trk><name>")
		_ = xml.EscapeText(&b, []byte(n.Nom))
		b.WriteString("</name><trkseg>\n")
		for _, e := range n.Evenements {
			if e.Position == nil || e.Masque {
				continue
			}
			b.WriteString(`<trkpt lat="` + coordonnee(e.Position.Latitude) + `" lon="` + coordonnee(e.Position.Longitude) + `"><time>` +
				e.Position.HeureAcquisition.UTC().Format(time.RFC3339) + "</time></trkpt>\n")
		}
		b.WriteString("</trkseg></trk>\n")
	}
	b.WriteString("</gpx>\n")
	return b.Bytes()
}

// envoyerFichierCompte : fichier exporté du compte, à enregistrer.
func envoyerFichierCompte(w http.ResponseWriter, nom, typeMedia string, doc []byte) {
	w.Header().Set("Content-Type", typeMedia)
	w.Header().Set("Content-Disposition", `attachment; filename="`+nom+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(doc)))
	_, _ = w.Write(doc)
}

// exportJSON : export du compte, indenté.
func (a *app) exportJSON(ctx context.Context, utilisateur string) ([]byte, error) {
	e, err := a.exportDuCompte(ctx, utilisateur)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(e, "", "  ")
}

// tracesGPX : traces de toutes les navigations du compte.
func (a *app) tracesGPX(ctx context.Context, utilisateur string) ([]byte, error) {
	navs, err := a.navigationsDuCompte(ctx, utilisateur)
	if err != nil {
		return nil, err
	}
	return gpx(navs), nil
}

// routesExportsCompte : API (v) et Application web (c).
func (a *app) routesExportsCompte(mux *http.ServeMux, v, c string) {
	fichier := func(nom, typeMedia string, produire func(context.Context, string) ([]byte, error)) {
		mux.HandleFunc("GET "+v+"/compte/"+nom, a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
			doc, err := produire(r.Context(), s.utilisateur)
			if err != nil {
				return err
			}
			envoyerFichierCompte(w, "nautilink-"+nom, typeMedia, doc)
			return nil
		}))
		mux.HandleFunc("GET "+c+"/compte/"+nom, a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
			doc, err := produire(r.Context(), s.utilisateur)
			if err != nil {
				return err
			}
			envoyerFichierCompte(w, "nautilink-"+nom, typeMedia, doc)
			return nil
		}))
	}
	fichier("export.json", "application/json; charset=utf-8", a.exportJSON)
	fichier("traces.gpx", "application/gpx+xml; charset=utf-8", a.tracesGPX)

	// Trace GPX d'une navigation, pour son navigateur.
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/trace.gpx", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		n, err := a.navigationDuNavigateur(r.Context(), s.utilisateur, r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		nav, err := a.donneesVues(r.Context(), n, "navigateur", s.utilisateur, heureWeb, "fr")
		if err != nil {
			return err
		}
		evts, _, _, err := a.journalDeBord(r.Context(), n, 0)
		if err != nil {
			return err
		}
		envoyerExport(w, nav, "gpx", "application/gpx+xml; charset=utf-8", gpx([]navigationExport{{nav.N, evts}}))
		return nil
	}))
	// PDF d'une navigation, pour son navigateur et ses amis : le même que
	// celui de la page de l'Application web (RG-NAV-19, RG-PAR-08).
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/pdf", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		nav, err := a.donneesDeLaNavigationAvec(r.Context(), s.utilisateur, r.PathValue("navigationId"), heurePDF, "fr")
		if err != nil {
			return err
		}
		n, err := a.navigation(r.Context(), a.b.pool, nav.N.ID)
		if err != nil {
			return err
		}
		doc, err := a.pdfDe(r.Context(), n, nav)
		if err != nil {
			return err
		}
		envoyerExport(w, nav, "pdf", "application/pdf", doc)
		return nil
	}))
}
