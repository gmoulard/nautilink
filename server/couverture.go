package main

import (
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// Couverture du réseau mobile (RG-NOT-11, RG-NAV-58, RG-PRM-10, D-378 à
// D-381, étude docs/etudes/couverture-reseau.md) : cartes théoriques de
// l'Arcep préparées par le service « couverture » (TODO-4.57) en une grille
// par opérateur et par usage, lue ici sans PostGIS : un point = une case.
// Sans dossier de grilles (NAUTILINK_COUVERTURE vide), le serveur répond
// « pas de carte » partout.

// Niveaux d'une case ; niveauPasDeCarte : point hors de toute grille.
const (
	niveauAucun = iota // pas de couverture
	niveauLimite
	niveauBon
	niveauTresBon
	niveauPasDeCarte = -1
)

// Usages : Internet mobile (4G, positions) et appels et SMS (2G, 2G3G).
const (
	usageInternet = "internet"
	usageSms      = "sms"
)

// reseauxMetropole : les quatre réseaux de métropole, dans l'ordre des alertes
// quand l'opérateur est inconnu (RG-NOT-11).
var reseauxMetropole = []string{"orange", "sfr", "bouygues", "free"}

// reseauxCouverture : tous les réseaux publiés par l'Arcep (D-395) : la
// métropole, puis l'outre-mer (clé = code Arcep en minuscules, § 2.2 de l'étude).
var reseauxCouverture = []string{"orange", "sfr", "bouygues", "free",
	"orca", "omt", "frca", "dauph", "uts", "digic", "srr", "telc", "maor", "zeop"}

var nomsReseaux = map[string]string{"orange": "Orange", "sfr": "SFR", "bouygues": "Bouygues Telecom", "free": "Free",
	"orca": "Orange Caraïbe", "omt": "Outremer Telecom", "frca": "Free Caraïbe", "dauph": "Dauphin Telecom",
	"uts": "UTS Caraïbe", "digic": "Digicel", "srr": "SFR Réunion-Mayotte", "telc": "Telco OI",
	"maor": "Maore Mobile", "zeop": "Zeop mobile"}

// reseauxParMccMnc : réseau d'une carte SIM d'après son MCC+MNC (§ 2.2 de
// l'étude). Un opérateur virtuel n'y est pas : « Je ne sais pas » (D-395).
var reseauxParMccMnc = map[string]string{
	"20801": "orange", "20802": "orange", "64700": "orange",
	"20810": "sfr", "20811": "sfr", "20813": "sfr",
	"20815": "free", "20816": "free",
	"20820": "bouygues", "20821": "bouygues",
	"34001": "orca", "34002": "omt", "34004": "frca", "34008": "dauph", "34012": "uts", "34020": "digic",
	"64710": "srr", "64703": "telc", "64702": "telc", "64701": "maor", "64704": "zeop",
}

// reseauParDefaut : réseau montré sur les cartes ; Orange quand l'opérateur
// est inconnu (RG-NAV-58, D-391).
func reseauParDefaut(reseau string) string {
	if reseau == "" {
		return "orange"
	}
	return reseau
}

// reseauDe : réseau (« orange »…) d'un opérateur donné par son nom ou par
// son MCC+MNC ; vide : inconnu (« Je ne sais pas », RG-PRM-10).
func reseauDe(operateur string) string {
	o := strings.ToLower(strings.TrimSpace(operateur))
	if _, ok := nomsReseaux[o]; ok {
		return o
	}
	return reseauxParMccMnc[o]
}

// grilleCouverture : cases carrées d'environ 100 m, de l'ouest vers l'est et du nord
// vers le sud à partir du coin nord-ouest (lat0, lon0).
type grilleCouverture struct {
	lat0, lon0 float64 // coin nord-ouest
	pasLat     float64 // degrés par case, vers le sud
	pasLon     float64 // degrés par case, vers l'est
	lignes     int
	colonnes   int
	cases      []byte
	projetee   []byte // fichier projeté par ouvrirGrilleCouverture, à libérer
}

const signatureGrille = "NLCV1"

// tailleEnteteGrille : signature, coin et pas (4 × 8 octets), taille (2 × 4).
const tailleEnteteGrille = len(signatureGrille) + 4*8 + 2*4

// ecrire : grille compressée (gzip) : signature, coin, pas, taille, cases.
func (g *grilleCouverture) ecrire(w io.Writer) error {
	z := gzip.NewWriter(w)
	z.Write([]byte(signatureGrille))
	for _, f := range []float64{g.lat0, g.lon0, g.pasLat, g.pasLon} {
		binary.Write(z, binary.BigEndian, f)
	}
	binary.Write(z, binary.BigEndian, uint32(g.lignes))
	binary.Write(z, binary.BigEndian, uint32(g.colonnes))
	z.Write(g.cases)
	return z.Close()
}

func lireGrilleCouverture(r io.Reader) (*grilleCouverture, error) {
	z, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	g, err := lireEnteteGrille(z)
	if err != nil {
		return nil, err
	}
	g.cases = make([]byte, g.lignes*g.colonnes)
	if _, err := io.ReadFull(z, g.cases); err != nil {
		return nil, fmt.Errorf("grille de couverture tronquée")
	}
	return g, nil
}

// ouvrirGrilleCouverture : grille d'un fichier. Décompressé, il est lu depuis
// le disque sans occuper la mémoire du serveur ; compressé (gzip), il est
// déplié en mémoire (130 Mo par réseau et par usage en métropole).
func ouvrirGrilleCouverture(chemin string) (*grilleCouverture, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sig := make([]byte, len(signatureGrille))
	if _, err := f.ReadAt(sig, 0); err != nil || string(sig) != signatureGrille {
		return lireGrilleCouverture(f)
	}
	g, err := lireEnteteGrille(f)
	if err != nil {
		return nil, err
	}
	taille := tailleEnteteGrille + g.lignes*g.colonnes
	if i, err := f.Stat(); err != nil {
		return nil, err
	} else if i.Size() != int64(taille) {
		return nil, fmt.Errorf("grille de couverture tronquée")
	}
	b, err := projeterFichier(f, taille)
	if err != nil {
		return nil, err
	}
	g.projetee, g.cases = b, b[tailleEnteteGrille:]
	return g, nil
}

func lireEnteteGrille(z io.Reader) (*grilleCouverture, error) {
	sig := make([]byte, len(signatureGrille))
	if _, err := io.ReadFull(z, sig); err != nil || string(sig) != signatureGrille {
		return nil, fmt.Errorf("grille de couverture illisible")
	}
	g := &grilleCouverture{}
	var l, c uint32
	for _, p := range []*float64{&g.lat0, &g.lon0, &g.pasLat, &g.pasLon} {
		if err := binary.Read(z, binary.BigEndian, p); err != nil {
			return nil, err
		}
	}
	if binary.Read(z, binary.BigEndian, &l) != nil || binary.Read(z, binary.BigEndian, &c) != nil {
		return nil, fmt.Errorf("grille de couverture tronquée")
	}
	if g.pasLat <= 0 || g.pasLon <= 0 || uint64(l)*uint64(c) > 1<<31 {
		return nil, fmt.Errorf("grille de couverture invalide")
	}
	g.lignes, g.colonnes = int(l), int(c)
	return g, nil
}

// niveau : niveau de la case du point, niveauPasDeCarte hors de la grille.
func (g *grilleCouverture) niveau(lat, lon float64) int {
	i := int(math.Floor((g.lat0 - lat) / g.pasLat))
	j := int(math.Floor((lon - g.lon0) / g.pasLon))
	if i < 0 || j < 0 || i >= g.lignes || j >= g.colonnes {
		return niveauPasDeCarte
	}
	return int(g.cases[i*g.colonnes+j])
}

// couvertures : grilles lues dans le dossier du service, par réseau et par
// usage. Elles sont relues à chaud quand le dossier change (relire) : mu
// protège trimestre, grilles et cache, et les anciennes grilles ne sont
// libérées qu'une fois leurs lectures finies.
type couvertures struct {
	mu        sync.RWMutex
	trimestre string // « 2026 T2 »
	grilles   map[string][]*grilleCouverture
	cache     cacheDallesCouv // dalles dessinées (couverture_dalles.go)

	dossier     string // NAUTILINK_COUVERTURE
	etat, refus string // état du dossier en service, et dernier état refusé
}

func cleCouverture(reseau, usage string) string { return reseau + "/" + usage }

// sousDossierCourant : lien vers la version en service des grilles, remplacé
// d'un bloc par outils/couverture-mensuel.sh ; sans lui, les grilles sont lues
// directement dans le dossier.
const sousDossierCourant = "courant"

// versionGrilles : dossier à lire et son nom (« . » : le dossier lui-même).
func versionGrilles(dossier string) (chemin, version string) {
	cible, err := filepath.EvalSymlinks(filepath.Join(dossier, sousDossierCourant))
	if err != nil {
		return dossier, "."
	}
	return cible, filepath.Base(cible)
}

func lireTrimestre(chemin string) string {
	b, _ := os.ReadFile(filepath.Join(chemin, "trimestre.txt"))
	return strings.TrimSpace(string(b))
}

// chargerCouvertures : lit <dossier>[/courant]/trimestre.txt et les fichiers
// <réseau>_<usage>*.grille ; dossier vide : nil (pas de carte). En cas
// d'erreur, rend aussi des couvertures sans carte, pour une relecture
// ultérieure.
func chargerCouvertures(dossier string) (*couvertures, error) {
	if dossier == "" {
		return nil, nil
	}
	c := &couvertures{dossier: dossier}
	chemin, version := versionGrilles(dossier)
	c.trimestre = lireTrimestre(chemin)
	c.etat = version + " " + c.trimestre
	g, err := lireGrilles(chemin)
	if err != nil {
		c.trimestre = ""
		return c, err
	}
	c.grilles = g
	return c, nil
}

func lireGrilles(chemin string) (map[string][]*grilleCouverture, error) {
	grilles := map[string][]*grilleCouverture{}
	for _, r := range reseauxCouverture {
		for _, u := range []string{usageInternet, usageSms} {
			fichiers, _ := filepath.Glob(filepath.Join(chemin, r+"_"+u+"*.grille"))
			for _, f := range fichiers {
				g, err := ouvrirGrilleCouverture(f)
				if err != nil {
					libererGrilles(grilles)
					return nil, fmt.Errorf("%s : %w", f, err)
				}
				grilles[cleCouverture(r, u)] = append(grilles[cleCouverture(r, u)], g)
			}
		}
	}
	return grilles, nil
}

func libererGrilles(grilles map[string][]*grilleCouverture) {
	for _, l := range grilles {
		for _, g := range l {
			if g.projetee != nil {
				libererFichier(g.projetee)
				g.projetee, g.cases = nil, nil
			}
		}
	}
}

// relire : quand la version ou le trimestre du dossier a changé, remplace les
// grilles sans redémarrage et vide le cache des dalles. Des grilles abîmées ou
// absentes laissent les anciennes en service. Appelée chaque minute par les
// tâches de fond seulement (aucune route). Les messages sont attendus par
// outils/couverture-mensuel.sh.
func (c *couvertures) relire() {
	if c == nil {
		return
	}
	chemin, version := versionGrilles(c.dossier)
	trimestre := lireTrimestre(chemin)
	etat := version + " " + trimestre
	if etat == c.etat || etat == c.refus {
		return
	}
	grilles, err := lireGrilles(chemin)
	if err == nil && (trimestre == "" || len(grilles) == 0) {
		libererGrilles(grilles)
		err = fmt.Errorf("trimestre.txt ou grilles absents")
	}
	if err != nil {
		c.refus = etat
		log.Printf("couverture du réseau mobile : relecture refusée (%s) : %v", version, err)
		return
	}
	c.mu.Lock()
	anciennes := c.grilles
	c.grilles, c.trimestre = grilles, trimestre
	c.cache.vider()
	libererGrilles(anciennes)
	c.mu.Unlock()
	c.etat, c.refus = etat, ""
	log.Print(c.enService())
}

// enService : ligne de journal des grilles servies.
func (c *couvertures) enService() string {
	version, trimestre, _ := strings.Cut(c.etat, " ")
	return fmt.Sprintf("couverture du réseau mobile en service : %s (%s)", trimestre, version)
}

// trimestreServi : trimestre des grilles en service.
func (c *couvertures) trimestreServi() string {
	if c == nil {
		return ""
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.trimestre
}

// sansCarte : aucune grille lue.
func (c *couvertures) sansCarte() bool {
	if c == nil {
		return true
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.grilles) == 0
}

// niveauAu : niveau de couverture du réseau et de l'usage au point ;
// niveauPasDeCarte sans carte pour ce point (hors de France, pas de grille).
func (c *couvertures) niveauAu(reseau, usage string, lat, lon float64) int {
	if c == nil {
		return niveauPasDeCarte
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, g := range c.grilles[cleCouverture(reseau, usage)] {
		if n := g.niveau(lat, lon); n != niveauPasDeCarte {
			return n
		}
	}
	return niveauPasDeCarte
}

// partCouverte : part (0 à 1) des cases couvertes (au moins « limitée »)
// dans le cercle de rayonKm autour du point, échantillonné tous les 100 m ;
// ok faux sans carte sur tout le cercle.
func (c *couvertures) partCouverte(reseau, usage string, lat, lon, rayonKm float64) (part float64, ok bool) {
	if c == nil || rayonKm <= 0 {
		return 0, false
	}
	const pasKm = 0.1
	dLat := pasKm / 111.32
	cosLat := math.Cos(lat * math.Pi / 180)
	if cosLat < 0.01 {
		cosLat = 0.01
	}
	dLon := dLat / cosLat
	n := int(rayonKm / pasKm)
	var total, couvert int
	for i := -n; i <= n; i++ {
		for j := -n; j <= n; j++ {
			if math.Hypot(float64(i), float64(j))*pasKm > rayonKm {
				continue
			}
			niv := c.niveauAu(reseau, usage, lat+float64(i)*dLat, lon+float64(j)*dLon)
			if niv == niveauPasDeCarte {
				continue
			}
			total++
			if niv > niveauAucun {
				couvert++
			}
		}
	}
	if total == 0 {
		return 0, false
	}
	return float64(couvert) / float64(total), true
}

// niveauCouvertureJSON : niveau en clair de l'API.
func libelleNiveauAPI(n int) string {
	switch n {
	case niveauAucun:
		return "aucune"
	case niveauLimite:
		return "limitee"
	case niveauBon:
		return "bonne"
	case niveauTresBon:
		return "tres_bonne"
	}
	return "pas_de_carte"
}

type couvertureReseauJSON struct {
	Operateur   string   `json:"operateur"`
	Internet    string   `json:"internet"`
	AppelsSms   string   `json:"appelsSms"`
	PartInterne *float64 `json:"partInternet,omitempty"` // part couverte dans le rayon, 0 à 1
}

type couvertureJSON struct {
	Trimestre string                 `json:"trimestre,omitempty"`
	RayonKm   float64                `json:"rayonKm,omitempty"`
	Reseaux   []couvertureReseauJSON `json:"reseaux"`
}

// couvertureDe : couverture au point pour un réseau, ou pour les quatre
// quand l'opérateur est inconnu (RG-NOT-11).
func (c *couvertures) couvertureDe(operateur string, lat, lon, rayonKm float64) couvertureJSON {
	rs := reseauxMetropole
	if r := reseauDe(operateur); r != "" {
		rs = []string{r}
	}
	out := couvertureJSON{RayonKm: rayonKm, Reseaux: []couvertureReseauJSON{}}
	out.Trimestre = c.trimestreServi()
	for _, r := range rs {
		e := couvertureReseauJSON{Operateur: r,
			Internet:  libelleNiveauAPI(c.niveauAu(r, usageInternet, lat, lon)),
			AppelsSms: libelleNiveauAPI(c.niveauAu(r, usageSms, lat, lon))}
		if p, ok := c.partCouverte(r, usageInternet, lat, lon, rayonKm); ok {
			e.PartInterne = &p
		}
		out.Reseaux = append(out.Reseaux, e)
	}
	return out
}

func (a *app) routesCouverture(mux *http.ServeMux, v, racine string) {
	// Couverture au point (application, avant le départ).
	mux.HandleFunc("GET "+v+"/couverture", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		q := r.URL.Query()
		lat, e1 := strconv.ParseFloat(q.Get("latitude"), 64)
		lon, e2 := strconv.ParseFloat(q.Get("longitude"), 64)
		if e1 != nil || e2 != nil || math.Abs(lat) > 90 || math.Abs(lon) > 180 {
			return errInvalide("Position invalide.")
		}
		rayon := 0.0
		if q.Get("rayonKm") != "" {
			var err error
			if rayon, err = strconv.ParseFloat(q.Get("rayonKm"), 64); err != nil || rayon < 0 || rayon > 50 {
				return errInvalide("Rayon invalide : de 0 à 50 km.")
			}
		}
		ecrireJSON(w, http.StatusOK, a.couv.couvertureDe(q.Get("operateur"), lat, lon, rayon))
		return nil
	}))
	// Couverture de chaque réseau disponible au point (carte publique, clic).
	pointCouverture := func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		lat, e1 := strconv.ParseFloat(q.Get("latitude"), 64)
		lon, e2 := strconv.ParseFloat(q.Get("longitude"), 64)
		if e1 != nil || e2 != nil || math.Abs(lat) > 90 || math.Abs(lon) > 180 {
			http.Error(w, "Position invalide.", http.StatusBadRequest)
			return
		}
		type reseau struct {
			Operateur string `json:"operateur"`
			Nom       string `json:"nom"`
			Internet  string `json:"internet"`
			AppelsSms string `json:"appelsSms"`
		}
		out := struct {
			Trimestre string   `json:"trimestre,omitempty"`
			Reseaux   []reseau `json:"reseaux"`
		}{Reseaux: []reseau{}}
		out.Trimestre = a.couv.trimestreServi()
		for _, rs := range reseauxCouverture {
			i := a.couv.niveauAu(rs, usageInternet, lat, lon)
			m := a.couv.niveauAu(rs, usageSms, lat, lon)
			if i == niveauPasDeCarte && m == niveauPasDeCarte {
				continue
			}
			out.Reseaux = append(out.Reseaux, reseau{rs, nomsReseaux[rs], libelleNiveauAPI(i), libelleNiveauAPI(m)})
		}
		w.Header().Set("Cache-Control", "no-store")
		ecrireJSON(w, http.StatusOK, out)
	}
	mux.HandleFunc("GET "+racine+"/couverture/point", pointCouverture)
	mux.HandleFunc("GET "+v+"/couverture/point", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		pointCouverture(w, r)
		return nil
	}))
	// Dalles PNG préparées (lecture publique : cartes, e-mails), cache long.
	// Dessinées à la demande d'après les grilles (couverture_dalles.go).
	mux.HandleFunc("GET "+racine+"/couverture/{operateur}/{usage}/{z}/{x}/{y}", a.routeDallesCouverture)
}
