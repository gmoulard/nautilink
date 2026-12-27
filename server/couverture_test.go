package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Faux jeu de grilles : 3 cases de 0,001° au sud-ouest de Toulon (étude § 8.2).
func fausseGrille(niveaux ...byte) *grilleCouverture {
	return &grilleCouverture{lat0: 43.1, lon0: 5.9, pasLat: 0.001, pasLon: 0.001, lignes: 1, colonnes: len(niveaux), cases: niveaux}
}

func fauxDossierCouverture(t *testing.T) string {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "trimestre.txt"), []byte("2026 T2\n"), 0o644)
	for nom, g := range map[string]*grilleCouverture{
		"orange_internet.grille": fausseGrille(niveauLimite, niveauBon, niveauAucun),
		"orange_sms.grille":      fausseGrille(niveauBon, niveauBon, niveauTresBon),
	} {
		var b bytes.Buffer
		if err := g.ecrire(&b); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(d, nom), b.Bytes(), 0o644)
	}
	return d
}

func TestReseauDe(t *testing.T) {
	for in, want := range map[string]string{"20801": "orange", " Orange ": "orange", "20810": "sfr", "20815": "free", "20820": "bouygues", "": "", "99999": ""} {
		if got := reseauDe(in); got != want {
			t.Errorf("reseauDe(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestCouvertureAuPoint(t *testing.T) {
	c, err := chargerCouvertures(fauxDossierCouverture(t))
	if err != nil || c == nil {
		t.Fatal(err)
	}
	if c.trimestre != "2026 T2" {
		t.Errorf("trimestre %q", c.trimestre)
	}
	lat := 43.0995
	for lon, want := range map[float64]int{5.9005: niveauLimite, 5.9015: niveauBon, 5.9025: niveauAucun, 6.5: niveauPasDeCarte} {
		if got := c.niveauAu("orange", usageInternet, lat, lon); got != want {
			t.Errorf("internet lon %v : %d, attendu %d", lon, got, want)
		}
	}
	if got := c.niveauAu("orange", usageSms, lat, 5.9025); got != niveauTresBon {
		t.Errorf("sms : %d", got)
	}
	if got := c.niveauAu("sfr", usageInternet, lat, 5.9005); got != niveauPasDeCarte {
		t.Errorf("réseau sans grille : %d", got)
	}
	var nul *couvertures
	if got := nul.niveauAu("orange", usageSms, lat, 5.9); got != niveauPasDeCarte {
		t.Errorf("sans dossier : %d", got)
	}
}

func TestPartCouverte(t *testing.T) {
	c, _ := chargerCouvertures(fauxDossierCouverture(t))
	// Grille d'une ligne et de trois colonnes : 2 cases couvertes sur 3
	// dans un cercle qui ne sort pas de la grille (rayon 0,1 km au centre).
	p, ok := c.partCouverte("orange", usageInternet, 43.0995, 5.9015, 0.001)
	if !ok || p <= 0 {
		t.Errorf("part %v %v", p, ok)
	}
	if _, ok := c.partCouverte("orange", usageInternet, 10, 10, 1); ok {
		t.Error("hors carte : ok attendu faux")
	}
	if _, ok := c.partCouverte("sfr", usageInternet, 43.0995, 5.9015, 1); ok {
		t.Error("sans grille : ok attendu faux")
	}
}

func TestCouvertureDeInconnu(t *testing.T) {
	c, _ := chargerCouvertures(fauxDossierCouverture(t))
	j := c.couvertureDe("", 43.0995, 5.9015, 0)
	if len(j.Reseaux) != 4 || j.Trimestre != "2026 T2" {
		t.Fatalf("%+v", j)
	}
	if j.Reseaux[0].Operateur != "orange" || j.Reseaux[0].Internet != "bonne" || j.Reseaux[0].AppelsSms != "bonne" || j.Reseaux[1].Internet != "pas_de_carte" {
		t.Errorf("%+v", j.Reseaux)
	}
	if j := c.couvertureDe("20801", 43.0995, 5.9015, 0); len(j.Reseaux) != 1 {
		t.Errorf("un seul réseau attendu : %+v", j)
	}
}

func TestGrilleIllisible(t *testing.T) {
	if _, err := lireGrilleCouverture(bytes.NewReader([]byte("pas une grille"))); err == nil {
		t.Error("erreur attendue")
	}
}

// TestCarteCouvrir : couverture et trous ajoutés à la carte (RG-NAV-58, RG-NAV-60).
func TestCarteCouvrir(t *testing.T) {
	c := cadrer([]pointCarte{{Latitude: 47.7, Longitude: -3.4}}, nil, 800, 500, true)
	c.couvrir("/nautilink", operateurCarte("sfr"), true)
	d := c.Dalles[0]
	if d.Trous != "/nautilink/couverture/trous"+d.Chemin || c.Couv == nil || c.Couv.Operateur != "sfr" || c.Couv.Couleur != "#E2001A" || c.Couv.Base != "/nautilink" {
		t.Fatalf("%+v %+v", d, c.Couv)
	}
	if x, y := mercator(47.7, -3.4, c.Zoom); x < c.X0 || x > c.X0+c.Largeur || y < c.Y0 || y > c.Y0+c.Hauteur {
		t.Fatalf("le point est hors de la carte : %v,%v pour %v,%v", x, y, c.X0, c.Y0)
	}
	c2 := cadrer([]pointCarte{{Latitude: 47.7, Longitude: -3.4}}, nil, 800, 500, true)
	c2.couvrir("", operateurCarte("orange"), false)
	if c2.Dalles[0].Trous != "" {
		t.Fatalf("trous posés sans demande : %+v", c2.Dalles[0])
	}
	(*carte)(nil).couvrir("", operateurCarte("orange"), true)
}

// TestReseauParDefaut : Orange quand l'opérateur est inconnu (RG-NAV-58, D-391).
func TestReseauParDefaut(t *testing.T) {
	if reseauParDefaut("") != "orange" || reseauParDefaut("sfr") != "sfr" {
		t.Error("Orange par défaut seulement")
	}
}

// Tous les réseaux publiés par l'Arcep (D-395, étude § 2.2) : outre-mer et ZEOP
// compris ; un opérateur virtuel reste inconnu.
func TestReseauDeOutreMer(t *testing.T) {
	for in, want := range map[string]string{
		"34001": "orca", "34002": "omt", "34004": "frca", "34008": "dauph", "34012": "uts", "34020": "digic",
		"64710": "srr", "64703": "telc", "64702": "telc", "64701": "maor", "64704": "zeop", "64700": "orange",
		"ZEOP": "zeop", "Orca": "orca", "20899": "", "34099": "",
	} {
		if got := reseauDe(in); got != want {
			t.Errorf("reseauDe(%q) = %q, attendu %q", in, got, want)
		}
	}
	for _, r := range reseauxCouverture {
		if nomsReseaux[r] == "" {
			t.Errorf("réseau %q sans nom", r)
		}
	}
	if len(reseauxMetropole) != 4 {
		t.Error("l'opérateur inconnu garde les quatre réseaux de métropole")
	}
}

func TestZoneInconnueDeLArcep(t *testing.T) {
	for _, l := range []string{"fr", "en", "es", "it", "de"} {
		if niveauEnClair(l, "pas_de_carte") == niveauEnClair(l, "aucune") {
			t.Errorf("%s : « zone inconnue » ne doit pas se dire comme « pas de couverture »", l)
		}
	}
	if got := niveauEnClair("fr", "pas_de_carte"); got != "zone inconnue de l'Arcep" {
		t.Errorf("texte %q", got)
	}
}

// Une grille décompressée est lue depuis le disque et donne les mêmes niveaux
// que la même grille compressée ; tronquée, elle est refusée.
func TestGrilleDecompresseeSurDisque(t *testing.T) {
	d := fauxDossierCouverture(t)
	avant, err := chargerCouvertures(d)
	if err != nil {
		t.Fatal(err)
	}
	fichiers, _ := filepath.Glob(filepath.Join(d, "*.grille"))
	var clair []byte
	for _, f := range fichiers {
		b, _ := os.ReadFile(f)
		z, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		if clair, err = io.ReadAll(z); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(f, clair, 0o644)
	}
	apres, err := chargerCouvertures(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{usageInternet, usageSms} {
		for _, lon := range []float64{5.9005, 5.9015, 5.9025, 6.5} {
			a, b := avant.niveauAu("orange", u, 43.0995, lon), apres.niveauAu("orange", u, 43.0995, lon)
			if a != b {
				t.Errorf("%s lon %v : %d sur disque, %d en mémoire", u, lon, b, a)
			}
		}
	}
	court := filepath.Join(t.TempDir(), "court.grille")
	os.WriteFile(court, clair[:len(clair)-1], 0o644)
	if _, err := ouvrirGrilleCouverture(court); err == nil {
		t.Error("grille tronquée acceptée")
	}
}
