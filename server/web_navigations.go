package main

import (
	"context"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Log de nav de l'Application web (anciennement « Tableau de bord » ; D-156,
// TODO-6.1, cahier des charges 6.1, D-23) : une liste par bateau, « Log de
// nav de <bateau> », sous le filtre « Afficher » ; une ligne par navigation
// (« 26-nov-26 14:00-18:00 7 milles vers Toulon ») ; au survol, une fenêtre
// avec le détail et l'aperçu ; un clic ouvre la page de la navigation.
// Avant D-156 : page ouverte dès la connexion (demande du 2026-11-26) ; en haut les
// navigations en cours, les miennes et celles que je suis ; en dessous
// l'historique, de la plus récente à la plus ancienne, filtrable « comme
// navigateur » / « comme ami » ; pour chacune nom, bateau, date et heure
// de départ, lieux de départ et d'arrivée, durée, distance (RG-NAV-16) ;
// aperçu au survol sur ordinateur, au toucher sur mobile (CSS seul).

// formatHeure : présentation d'une heure selon son fuseau connu ([decalage]
// en minutes, nul s'il est inconnu).
type formatHeure func(t time.Time, decalage *int) string

// heureWeb : heure affichée sur l'Application web : heure locale du
// téléphone du navigateur seule, date en tête, sans mention du fuseau
// (« 2026-11-26 14:32 ») ; sans fuseau connu, en UTC avec la mention
// (« 2026-11-26 13:32 UTC ») (RG-PRM-07, D-201).
func heureWeb(t time.Time, decalage *int) string {
	if decalage == nil {
		return t.UTC().Format("2006-01-02 15:04") + " UTC"
	}
	return t.In(time.FixedZone("", *decalage*60)).Format("2006-01-02 15:04")
}

// heurePDF : heure affichée dans l'export PDF : heure locale, puis UTC
// (« 2026-11-26 14:32 (13:32 UTC) », RG-PRM-07, D-151).
func heurePDF(t time.Time, decalage *int) string {
	return heureEnvoyee(t, decalage, true)
}

// dureeTexte : « 45 min », « 3 h 05 », « 2 j 4 h 05 ».
func dureeTexte(minutes int) string {
	j, h, m := minutes/1440, minutes%1440/60, minutes%60
	switch {
	case j > 0:
		return strconv.Itoa(j) + " j " + strconv.Itoa(h) + " h " + deuxChiffres(m)
	case h > 0:
		return strconv.Itoa(h) + " h " + deuxChiffres(m)
	}
	return strconv.Itoa(m) + " min"
}

func deuxChiffres(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// decimal : 12.34 → « 12,3 ».
func decimal(v float64, chiffres int) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', chiffres, 64), ".", ",", 1)
}

// distanceTexte : distance en kilomètres et en milles marins.
func distanceTexte(metres float64) string {
	return decimal(metres/1000, 1) + " km (" + decimal(metres/1852, 1) + " milles)"
}

// coordonnees : « 47,3456 N, 3,1234 O ».
func coordonnees(p positionJSON) string {
	ns, eo := "N", "E"
	if p.Latitude < 0 {
		ns = "S"
	}
	if p.Longitude < 0 {
		eo = "O"
	}
	return decimal(math.Abs(p.Latitude), 4) + " " + ns + ", " + decimal(math.Abs(p.Longitude), 4) + " " + eo
}

// lieuTexte : nom du lieu le plus proche, sinon ses coordonnées (RG-NAV-16,
// RG-JRN-10).
func lieuTexte(l *lieuJSON) string {
	switch {
	case l == nil:
		return ""
	case l.Nom != nil && *l.Nom != "":
		return *l.Nom
	case l.Position != nil:
		return coordonnees(*l.Position)
	}
	return ""
}

// moisCourts : mois du titre d'une ligne du log de nav (D-156).
var moisCourts = [...]string{"jan", "fév", "mar", "avr", "mai", "jun", "jul", "aoû", "sep", "oct", "nov", "déc"}

// millesTexte : « 7 milles », « 1 mille », « 0,4 mille » (D-156).
func millesTexte(metres float64) string {
	m := metres / 1852
	if m < 1 {
		return decimal(m, 1) + " mille"
	}
	n := int(math.Round(m))
	if n == 1 {
		return "1 mille"
	}
	return strconv.Itoa(n) + " milles"
}

// titreLog : une ligne du log de nav (D-156) : « 26-nov-26 14:00-18:00
// 7 milles vers Toulon » ; heures locales du téléphone du navigateur
// (RG-PRM-07), en UTC si son fuseau est inconnu ; « en cours » sans fin ;
// « vers » la destination, sinon le lieu d'arrivée ; en tête, le numéro de
// la navigation pour son bateau (« n° 3 · », RG-NAV-40).
func titreLog(n navigationJSON) string { return titreLogDans("fr", n) }

// titreLogDans : comme titreLog, dans la langue [l] (« 26-Nov-26
// 14:00-18:00 7 miles to Toulon », langue.go).
func titreLogDans(l string, n navigationJSON) string {
	zone, utc := time.UTC, " UTC"
	if n.decalage != nil {
		zone, utc = time.FixedZone("", *n.decalage*60), ""
	}
	d := n.Debut.In(zone)
	s := ""
	if n.Numero > 0 {
		s = enLangue(l, "n° ", "No. ") + strconv.Itoa(n.Numero) + " · "
	}
	mois := moisCourts[d.Month()-1]
	if l != "fr" && langueConnue(l) {
		mois = moisCourtsAnglais[d.Month()-1]
	}
	s += deuxChiffres(d.Day()) + "-" + mois + "-" + d.Format("06") + " " + d.Format("15:04") + "-"
	if n.Fin != nil {
		s += n.Fin.In(zone).Format("15:04") + utc
	} else {
		s += enLangue(l, "en cours", "in progress") + utc
	}
	s += " " + millesDans(l, n.DistanceMetres)
	vers := strings.TrimSpace(n.destinationTexte)
	if vers == "" && n.Fin != nil {
		vers = lieuDans(l, n.LieuArrivee)
	}
	if vers != "" {
		s += enLangue(l, " vers ", " to ") + vers
	}
	return s
}

// enteteLogDans : en-tête de la carte d'une navigation du log de nav
// (RG-NAV-78) : « n° 16 · 16-déc-26 18:10 0,0 mille », sans heure de fin ni
// destination ; heures et langue comme [titreLogDans].
func enteteLogDans(l string, n navigationJSON) string {
	zone, utc := time.UTC, " UTC"
	if n.decalage != nil {
		zone, utc = time.FixedZone("", *n.decalage*60), ""
	}
	d := n.Debut.In(zone)
	s := ""
	if n.Numero > 0 {
		s = enLangue(l, "n° ", "No. ") + strconv.Itoa(n.Numero) + " · "
	}
	mois := moisCourts[d.Month()-1]
	if l != "fr" && langueConnue(l) {
		mois = moisCourtsAnglais[d.Month()-1]
	}
	return s + deuxChiffres(d.Day()) + "-" + mois + "-" + d.Format("06") + " " + d.Format("15:04") + utc + " " + millesDans(l, n.DistanceMetres)
}

// ligneNav : une navigation du log de nav.
type ligneNav struct {
	Titre            string
	Entete           string // en-tête de la carte (RG-NAV-78) ; Titre si vide
	N                navigationJSON
	Depart, Fin      string
	LieuDepart       string
	LieuArrivee      string
	Duree, Distance  string
	Derniere, HeureD string
	MeteoDepart      string // RG-NAV-28 ; vide sans relevé
	MeteoArrivee     string
	Apercu           *carte
}

// groupeBateau : « Log de nav de <navigateur> sur <bateau> » (D-156,
// D-250) : navigations en cours, puis terminées, de la plus récente à la
// plus ancienne.
type groupeBateau struct {
	ID         string // exports du log de nav du bateau (RG-WEB-14)
	Nom        string
	Navigateur string // vide : titre « Log de nav de <bateau> »
	Ouvert     bool   // seul le log du premier bateau du navigateur est ouvert (D-250)
	Lignes     []ligneNav
}

// parBateau : lignes rangées par bateau, dans l'ordre de leur première
// apparition (en cours d'abord) ; les bateaux de l'utilisateur (navigations
// qu'il mène) d'abord, puis ceux des amis qu'il suit (D-257) ; son premier
// bateau est ouvert, les autres fermés.
func parBateau(listes ...[]ligneNav) []groupeBateau {
	g := grouperParBateau(listes...)
	sort.SliceStable(g, func(i, j int) bool {
		return g[i].Lignes[0].N.Role != "ami" && g[j].Lignes[0].N.Role == "ami"
	})
	if len(g) > 0 && g[0].Lignes[0].N.Role != "ami" {
		g[0].Ouvert = true
	}
	return g
}

func grouperParBateau(listes ...[]ligneNav) []groupeBateau {
	var g []groupeBateau
	index := map[string]int{}
	for _, l := range listes {
		for _, x := range l {
			cle := x.N.Bateau.ID + "\x00" + x.N.Bateau.Nom
			i, ok := index[cle]
			if !ok {
				i = len(g)
				index[cle] = i
				g = append(g, groupeBateau{ID: x.N.Bateau.ID, Nom: x.N.Bateau.Nom, Navigateur: x.N.NomNavigateur})
			}
			g[i].Lignes = append(g[i].Lignes, x)
		}
	}
	return g
}

type donneesTableau struct {
	EnCours, Historique []ligneNav
	Bateaux             []groupeBateau
	Suivant             int        // décalage de la page suivante de l'historique, 0 sans suite
	Quota               *quotaJSON // résumé du quota (RG-ECO-09)
	// Reprendre : navigation en cours du compte rouverte par « Reprendre la
	// dernière navigation » (RG-NAV-12, D-414) ; vide sans navigation en
	// cours : la plus récemment démarrée.
	Reprendre string
}

// traceDe : positions non masquées d'une navigation, dans l'ordre
// d'acquisition (RG-JRN-03, RG-NAV-22).
func (a *app) traceDe(ctx context.Context, n navigationJSON) ([]pointCarte, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT heure_acquisition, latitude, longitude FROM evenements
		WHERE navigation_id = $1 AND latitude IS NOT NULL AND supprime_le IS NULL
		ORDER BY heure_acquisition, numero_ordre NULLS LAST`, n.ID)
	if err != nil {
		return nil, err
	}
	defer lignes.Close()
	plage := navLigne{debut: n.Debut, fin: n.Fin}
	var l []pointCarte
	for lignes.Next() {
		var h time.Time
		var p pointCarte
		if err := lignes.Scan(&h, &p.Latitude, &p.Longitude); err != nil {
			return nil, err
		}
		if !plage.masque(h) {
			p.Sorte = "position"
			l = append(l, p)
		}
	}
	return l, lignes.Err()
}

// ligneDe : présentation d'une navigation, avec l'aperçu sur le fond
// OpenStreetMap et OpenSeaMap (D-180), heures de l'Application web.
func (a *app) ligneDe(ctx context.Context, n navigationJSON, l string) (ligneNav, error) {
	return a.ligneDeAvec(ctx, n, heureWeb, l)
}

// ligneDeAvec : comme ligneDe, heures présentées par [h] (heurePDF pour le
// PDF), textes dans la langue [lng] (langue.go).
func (a *app) ligneDeAvec(ctx context.Context, n navigationJSON, h formatHeure, lng string) (ligneNav, error) {
	l := ligneNav{Titre: titreLogDans(lng, n), Entete: enteteLogDans(lng, n), N: n, Depart: h(n.Debut, n.decalage), LieuDepart: lieuDans(lng, n.LieuDepart),
		LieuArrivee: lieuDans(lng, n.LieuArrivee), Duree: dureeDans(lng, n.DureeMinutes), Distance: distanceDans(lng, n.DistanceMetres)}
	if n.Fin != nil {
		l.Fin = h(*n.Fin, n.decalage)
	}
	l.MeteoDepart, l.MeteoArrivee = meteoTexteDans(lng, n.MeteoDepart, n.decalage, h), meteoTexteDans(lng, n.MeteoArrivee, n.decalage, h)
	if d := n.DernierePosition; d != nil && d.Position != nil {
		l.Derniere, l.HeureD = lieuDans(lng, d), h(d.Position.HeureAcquisition, n.decalage)
	}
	trace, err := a.traceDe(ctx, n)
	if err != nil {
		return l, err
	}
	var marques []pointCarte
	if len(trace) > 0 {
		marques = append(marques, pointCarte{Latitude: trace[0].Latitude, Longitude: trace[0].Longitude, Sorte: "depart", Titre: traduire(lng, "Départ")})
		der := trace[len(trace)-1]
		sorte, titre := "arrivee", traduire(lng, "Arrivée")
		if n.Etat == "en_cours" {
			sorte, titre = "derniere", traduire(lng, "Dernière position")
		}
		marques = append(marques, pointCarte{Latitude: der.Latitude, Longitude: der.Longitude, Sorte: sorte, Titre: titre})
	}
	l.Apercu = cadrer(trace, marques, 320, 200, true) // fond OpenStreetMap et OpenSeaMap (D-180)
	return l, nil
}

func (a *app) lignesDe(ctx context.Context, navs []navigationJSON, lng string) ([]ligneNav, error) {
	l := []ligneNav{}
	for _, n := range navs {
		x, err := a.ligneDe(ctx, n, lng)
		if err != nil {
			return nil, err
		}
		l = append(l, x)
	}
	return l, nil
}

// tableauDeBord : données de la page d'accueil d'un utilisateur connecté,
// dans la langue [l].
// Toutes ses navigations et celles qu'il suit comme ami, sans filtre (D-249).
func (a *app) tableauDeBord(ctx context.Context, utilisateur string, decalage int, l string) (donneesTableau, error) {
	var d donneesTableau
	if decalage == 0 {
		enCours, _, err := a.navigations(ctx, utilisateur, "", "en_cours", "", 0)
		if err != nil {
			return d, err
		}
		if d.EnCours, err = a.lignesDe(ctx, enCours, l); err != nil {
			return d, err
		}
		var debut time.Time
		for _, n := range enCours {
			if n.Role == "navigateur" && (d.Reprendre == "" || n.Debut.After(debut)) {
				d.Reprendre, debut = n.ID, n.Debut
			}
		}
	}
	hist, suivant, err := a.navigations(ctx, utilisateur, "", "terminee", "", decalage)
	if err != nil {
		return d, err
	}
	d.Suivant = suivant
	if d.Historique, err = a.lignesDe(ctx, hist, l); err != nil {
		return d, err
	}
	d.Bateaux = parBateau(d.EnCours, d.Historique)
	return d, nil
}

func (a *app) pageTableau(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
	var err error
	if d.Annonces, err = a.annonces(r.Context(), s.utilisateur); err != nil {
		return err
	}
	decalage, _ := strconv.Atoi(r.URL.Query().Get("curseur"))
	t, err := a.tableauDeBord(r.Context(), s.utilisateur, max(0, decalage), d.langue())
	if err != nil {
		return err
	}
	q, err := a.quota(r.Context(), s.utilisateur)
	if err != nil {
		return err
	}
	t.Quota = &q
	d.Titre, d.D = "Log de nav", t
	origineSeulement(w) // dalles des aperçus (D-180)
	a.rendre(w, "tableau.html", d)
	return nil
}
