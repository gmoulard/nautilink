package main

// Exports du log de nav d'un bateau et d'une navigation (TODO-4.52,
// RG-NAV-49, RG-WEB-14, RG-WEB-09, RG-NAV-19, D-369, D-370) : CSV, PDF, GPX
// et YAML depuis l'API et l'Application web, GeoJSON (RFC 7946) en plus par
// l'API. Droits du log de nav : les navigations du navigateur hors
// corbeille et celles qu'il suit comme ami (logDuBateau) ; pour une
// navigation, ceux de sa page (navigationVue).

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// logAvecJournal : navigations du log de nav du bateau, avec leur journal
// de bord, dans l'ordre du log.
func (a *app) logAvecJournal(ctx context.Context, utilisateur, bateau string) ([]navigationExport, error) {
	if !estUUID(bateau) {
		return nil, errIntrouvable()
	}
	navs, err := a.logDuBateau(ctx, utilisateur, bateau)
	if err != nil {
		return nil, err
	}
	l := make([]navigationExport, 0, len(navs))
	for _, nj := range navs {
		n, err := a.navigation(ctx, a.b.pool, nj.ID)
		if err != nil {
			return nil, err
		}
		evts, _, _, err := a.journalDeBord(ctx, n, 0)
		if err != nil {
			return nil, err
		}
		l = append(l, navigationExport{nj, evts})
	}
	return l, nil
}

func sansJournal(l []navigationExport) []navigationJSON {
	navs := make([]navigationJSON, len(l))
	for i, n := range l {
		navs[i] = n.navigationJSON
	}
	return navs
}

// formatExport : un format d'export du log de nav.
type formatExport struct {
	extension, typeMedia string
	produire             func(a *app, ctx context.Context, l []navigationExport) []byte
}

var formatsLog = []formatExport{
	{"csv", "text/csv; charset=utf-8", func(_ *app, _ context.Context, l []navigationExport) []byte { return exportLogCSV(sansJournal(l)) }},
	{"pdf", "application/pdf", func(a *app, ctx context.Context, l []navigationExport) []byte {
		return exportLogPDF(l, func(c *carte) []byte { return a.dalles.composer(ctx, c) }, constructionServeur())
	}},
	{"gpx", "application/gpx+xml; charset=utf-8", func(_ *app, _ context.Context, l []navigationExport) []byte { return gpx(l) }},
	{"yaml", "application/yaml; charset=utf-8", func(_ *app, _ context.Context, l []navigationExport) []byte { return exportLogYAML(sansJournal(l)) }},
	{"geojson", "application/geo+json", func(_ *app, _ context.Context, l []navigationExport) []byte { return geojson(l) }},
}

// envoyerLog : fichier exporté du log de nav du bateau.
func envoyerLog(w http.ResponseWriter, l []navigationExport, f formatExport, doc []byte) {
	envoyerFichierCompte(w, "log-de-nav-"+nomDeFichier(l[0].Bateau.Nom)+"."+f.extension, f.typeMedia, doc)
}

// navigationAvecJournal : navigation vue par l'utilisateur (navigateur ou
// ami qui la suit), avec son journal de bord.
func (a *app) navigationAvecJournal(ctx context.Context, nav donneesNavigation) (navigationExport, error) {
	n, err := a.navigation(ctx, a.b.pool, nav.N.ID)
	if err != nil {
		return navigationExport{}, err
	}
	evts, _, _, err := a.journalDeBord(ctx, n, 0)
	return navigationExport{nav.N, evts}, err
}

// produireGPX : trace de la navigation (RG-WEB-09, D-370).
func (a *app) produireGPX(ctx context.Context, nav donneesNavigation) ([]byte, error) {
	n, err := a.navigationAvecJournal(ctx, nav)
	if err != nil {
		return nil, err
	}
	return gpx([]navigationExport{n}), nil
}

// produireGeoJSON : la navigation en GeoJSON (RG-NAV-49).
func (a *app) produireGeoJSON(ctx context.Context, nav donneesNavigation) ([]byte, error) {
	n, err := a.navigationAvecJournal(ctx, nav)
	if err != nil {
		return nil, err
	}
	return geojson([]navigationExport{n}), nil
}

// geojson : FeatureCollection (RFC 7946) : par navigation, une Feature
// LineString de ses positions (géométrie nulle avec moins de deux
// positions), puis un Point par événement situé avec son type et son heure
// UTC ; événements masqués exclus. Coordonnées [longitude, latitude].
func geojson(navs []navigationExport) []byte {
	type geometrie struct {
		Type        string `json:"type"`
		Coordinates any    `json:"coordinates"`
	}
	type feature struct {
		Type       string         `json:"type"`
		Geometry   *geometrie     `json:"geometry"`
		Properties map[string]any `json:"properties"`
	}
	coord := func(p *positionJSON) []float64 {
		r := func(v float64) float64 { return math.Round(v*1e6) / 1e6 }
		return []float64{r(p.Longitude), r(p.Latitude)}
	}
	features := []feature{}
	for _, n := range navs {
		var ligne [][]float64
		var points []feature
		for _, e := range n.Evenements {
			if e.Position == nil || e.Masque {
				continue
			}
			ligne = append(ligne, coord(e.Position))
			points = append(points, feature{"Feature", &geometrie{"Point", coord(e.Position)},
				map[string]any{"navigationId": n.ID, "type": e.Type, "heure": e.HeureAcquisition.UTC().Format(time.RFC3339)}})
		}
		proprietes := map[string]any{"navigationId": n.ID, "nom": n.Nom, "etat": n.Etat, "debut": heureUTC(&n.Debut)}
		if n.Numero > 0 {
			proprietes["numero"] = n.Numero
		}
		if n.Fin != nil {
			proprietes["fin"] = heureUTC(n.Fin)
		}
		f := feature{Type: "Feature", Properties: proprietes}
		if len(ligne) >= 2 {
			f.Geometry = &geometrie{"LineString", ligne}
		}
		features = append(features, f)
		features = append(features, points...)
	}
	b, _ := json.MarshalIndent(map[string]any{"type": "FeatureCollection", "features": features}, "", "  ")
	return append(b, '\n')
}

// exportLogPDF : tableau des navigations du log de nav, avec les
// informations du CSV, et carte de toutes leurs traces (RG-WEB-14, D-369).
func exportLogPDF(navs []navigationExport, fond func(*carte) []byte, v construction) []byte {
	doc := nouveauPDF(piedPDF(v))
	enTetePDF(doc, v)
	titre := "Log de nav sur " + navs[0].Bateau.Nom
	if nom := strings.TrimSpace(navs[0].NomNavigateur); nom != "" {
		titre = "Log de nav de " + nom + " sur " + navs[0].Bateau.Nom
	}
	doc.paragraphe(titre, 18, true, 0)
	nombre := strconv.Itoa(len(navs)) + " navigations"
	if len(navs) == 1 {
		nombre = "1 navigation"
	}
	doc.paragraphe(nombre+" · log de nav NautiLink", 9, false, 0)
	doc.espace(12)

	// Tableau : une ligne par navigation, dans l'ordre du log.
	const taille, interligne = 7, 8.5
	colonnes := []struct {
		titre   string
		largeur float64
	}{{"N°", 20}, {"Nom", 72}, {"État", 38}, {"Début", 66}, {"Fin", 66}, {"Départ", 62}, {"Arrivée", 62},
		{"Destination", 52}, {"Durée (min)", 32}, {"Distance", 49.28}}
	var entete []string
	for _, c := range colonnes {
		entete = append(entete, c.titre)
	}
	var cellules func(cases []string, gras bool)
	cellules = func(cases []string, gras bool) {
		var lignes [][]string
		hauteur := 1
		for i, c := range cases {
			l := couper(c, colonnes[i].largeur-4, taille, gras)
			lignes = append(lignes, l)
			hauteur = max(hauteur, len(l))
		}
		h := float64(hauteur)*interligne + 4
		if doc.y+h > hauteurA4-margePDF {
			doc.nouvellePage()
			if !gras { // titres des colonnes repris en haut de la nouvelle page
				cellules(entete, true)
			}
		}
		x := margePDF
		for i, l := range lignes {
			for j, s := range l {
				doc.texte(x+2, doc.y+interligne*float64(j+1), taille, gras, s)
			}
			x += colonnes[i].largeur
		}
		doc.y += h
		doc.polyligne([][2]float64{{margePDF, doc.y - 1}, {largeurA4 - margePDF, doc.y - 1}}, 0.3, [3]int{150, 170, 190})
	}
	cellules(entete, true)
	for _, n := range navs {
		numero, fin := "", ""
		if n.Numero > 0 {
			numero = strconv.Itoa(n.Numero)
		}
		if n.Fin != nil {
			fin = heureWeb(*n.Fin, n.decalage) + "\n" + heureUTC(n.Fin)
		}
		cellules([]string{numero, n.Nom, libelleEtat(n.Etat), heureWeb(n.Debut, n.decalage) + "\n" + heureUTC(&n.Debut), fin,
			lieuTexte(n.LieuDepart), lieuTexte(n.LieuArrivee), strings.TrimSpace(n.destinationTexte), strconv.Itoa(n.DureeMinutes),
			decimal(n.DistanceMetres/1852, 1) + " milles\n" + strconv.FormatFloat(n.DistanceMetres, 'f', 0, 64) + " m"}, false)
	}

	// Carte de toutes les traces, sur le fond de RG-NAV-29.
	const largeurCarte, hauteurCarte = largeurA4 - 2*margePDF, 380.0
	doc.besoin(hauteurCarte + 80)
	doc.espace(10)
	doc.paragraphe("Carte", 13, true, 0)
	var trace, marques []pointCarte
	var longueurs []int
	for _, n := range navs {
		var t []pointCarte
		for _, e := range n.Evenements {
			if e.Position == nil || e.Masque {
				continue
			}
			t = append(t, pointCarte{Latitude: e.Position.Latitude, Longitude: e.Position.Longitude})
		}
		if len(t) > 0 {
			dep, der := t[0], t[len(t)-1]
			dep.Sorte, der.Sorte = "depart", "arrivee"
			if n.Etat == "en_cours" {
				der.Sorte = "derniere"
			}
			marques = append(marques, dep, der)
		}
		trace = append(trace, t...)
		longueurs = append(longueurs, len(t))
	}
	c := cadrer(trace, marques, largeurCarte, hauteurCarte, true)
	if c == nil {
		doc.paragraphe("Aucune position reçue.", 10, false, 0)
		polairePDF(doc, navs)
		return doc.octets()
	}
	x0, y0 := margePDF, doc.y+6
	doc.rectangle(x0, y0, largeurCarte, hauteurCarte, [3]int{170, 211, 223})
	var image []byte
	if fond != nil {
		image = fond(c)
	}
	if image != nil {
		_, _ = doc.image(image, x0, y0, largeurCarte, hauteurCarte)
	}
	debut := 0
	for _, l := range longueurs { // une trace par navigation
		var t [][2]float64
		for _, p := range c.traceXY[debut : debut+l] {
			t = append(t, [2]float64{x0 + p[0], y0 + p[1]})
		}
		doc.polyligne(t, 2, couleurAction)
		debut += l
	}
	for _, p := range c.Points {
		doc.cercle(x0+p.X, y0+p.Y, 4.5, couleursPoint[p.Sorte])
	}
	doc.y = y0 + hauteurCarte
	doc.paragraphe("Une trace par navigation · bleu clair : départ · bleu foncé : arrivée ou dernière position.", 8, false, 0)
	doc.besoin(12)
	doc.y += 11
	if image != nil {
		doc.ligneLiee(margePDF, doc.y, 8, []morceau{{texte: "Fond de carte © "}, {"les contributeurs d'OpenStreetMap", adresseOSMCopyright},
			{texte: " · balisage © "}, {"OpenSeaMap", adresseOpenSeaMap}})
	} else {
		doc.texte(margePDF, doc.y, 8, false, "Fond de carte indisponible pour l'instant : la carte complète est sur l'Application web.")
	}
	polairePDF(doc, navs)
	return doc.octets()
}

// polairePDF : polaire des vitesses du bateau, sous la carte (RG-WEB-14,
// RG-NAV-52).
func polairePDF(doc *docPDF, navs []navigationExport) {
	doc.espace(16)
	doc.besoin(60)
	doc.paragraphe("Polaire des vitesses", 13, true, 0)
	dessinerPolairePDF(doc, calculerPolaire(navs[0].Bateau.ID, navs), 0.9)
}

// routesExportsLog : exports du log de nav d'un bateau par l'API
// (`log.<format>`) et par l'Application web (`log/{bateau}/<format>`, PDF
// et GPX ; CSV et YAML : routesWebExportsLog ; GeoJSON : API seule), et
// d'une navigation par l'API.
func (a *app) routesExportsLog(mux *http.ServeMux, v, c string) {
	for _, f := range formatsLog {
		mux.HandleFunc("GET "+v+"/bateaux/{bateauId}/log."+f.extension, a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
			l, err := a.logAvecJournal(r.Context(), s.utilisateur, r.PathValue("bateauId"))
			if err != nil {
				return err
			}
			envoyerLog(w, l, f, f.produire(a, r.Context(), l))
			return nil
		}))
		if f.extension != "pdf" && f.extension != "gpx" {
			continue
		}
		mux.HandleFunc("GET "+c+"/log/{bateau}/"+f.extension, a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
			l, err := a.logAvecJournal(r.Context(), s.utilisateur, r.PathValue("bateau"))
			if err != nil {
				return err
			}
			envoyerLog(w, l, f, f.produire(a, r.Context(), l))
			return nil
		}))
	}
	// Une navigation : mêmes fichiers que sa page de l'Application web
	// (le PDF : exports_compte.go).
	navigation := func(nom, extension, typeMedia string, produire func(context.Context, donneesNavigation) ([]byte, error)) {
		mux.HandleFunc("GET "+v+"/navigations/{navigationId}/"+nom, a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
			nav, err := a.donneesDeLaNavigation(r.Context(), s.utilisateur, r.PathValue("navigationId"), "fr")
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
	navigation("export.csv", "csv", "text/csv; charset=utf-8", a.produireCSV)
	navigation("export.yaml", "yaml", "application/yaml; charset=utf-8", a.produireYAML)
	navigation("trace.gpx", "gpx", "application/gpx+xml; charset=utf-8", a.produireGPX)
	navigation("trace.geojson", "geojson", "application/geo+json", a.produireGeoJSON)
}
