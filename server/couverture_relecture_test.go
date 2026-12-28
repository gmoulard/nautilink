package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// poserGrilles : version <nom> du dossier, mise en service par le lien
// « courant », comme outils/couverture-mensuel.sh ; grille nil : fichier abîmé.
func poserGrilles(t *testing.T, dossier, nom, trimestre string, niveau byte, abimee bool) {
	t.Helper()
	d := filepath.Join(dossier, nom)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(d, "orange_internet_essai.grille"))
	if err != nil {
		t.Fatal(err)
	}
	g := grandeGrille()
	for i := range g.cases {
		g.cases[i] = niveau
	}
	// Grille décompressée, comme en service (lue par mmap).
	b := []byte(signatureGrille)
	for _, v := range []float64{g.lat0, g.lon0, g.pasLat, g.pasLon} {
		b = binary.BigEndian.AppendUint64(b, math.Float64bits(v))
	}
	b = binary.BigEndian.AppendUint32(b, uint32(g.lignes))
	b = binary.BigEndian.AppendUint32(b, uint32(g.colonnes))
	b = append(b, g.cases...)
	if abimee {
		b = b[:len(b)-1]
	}
	f.Write(b)
	f.Close()
	os.WriteFile(filepath.Join(d, "trimestre.txt"), []byte(trimestre+"\n"), 0o644)
	lien := filepath.Join(dossier, sousDossierCourant)
	os.Remove(lien)
	if err := os.Symlink(nom, lien); err != nil {
		t.Skip("liens symboliques indisponibles :", err)
	}
}

// TODO-22dec26-06:25-86 : nouveau trimestre servi sans redémarrage, cache des
// dalles et ETag renouvelés, grilles abîmées refusées.
func TestCouvertureRelueAChaud(t *testing.T) {
	dossier := t.TempDir()
	poserGrilles(t, dossier, "v1", "2026 T3", niveauBon, false)
	c, err := chargerCouvertures(dossier)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{couv: c}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /couverture/{operateur}/{usage}/{z}/{x}/{y}", a.routeDallesCouverture)
	x, y := tuileDe(43.1, 5.9, 10)
	url := fmt.Sprintf("/couverture/orange/internet/10/%d/%d.png", x, y)
	demander := func(etag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", url, nil)
		r.Header.Set("If-None-Match", etag)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	avant := demander("")

	poserGrilles(t, dossier, "v2", "2026 T4", niveauLimite, true)
	c.relire()
	if c.trimestreServi() != "2026 T3" || c.niveauAu("orange", usageInternet, 43.1, 5.9) != niveauBon {
		t.Fatalf("grille abîmée : %s servi, les anciennes grilles doivent rester", c.trimestreServi())
	}

	// Lectures pendant la relecture.
	fin := make(chan struct{})
	go func() {
		defer close(fin)
		for i := 0; i < 50; i++ {
			c.niveauAu("orange", usageInternet, 43.1, 5.9)
			c.dalleCouverture("orange", usageInternet, 22, i, 0)
			demander("")
		}
	}()
	poserGrilles(t, dossier, "v3", "2026 T4", niveauLimite, false)
	c.relire()
	<-fin
	if c.trimestreServi() != "2026 T4" || c.niveauAu("orange", usageInternet, 43.1, 5.9) != niveauLimite {
		t.Fatalf("nouveau trimestre non servi : %s", c.trimestreServi())
	}
	apres := demander(avant.Header().Get("ETag"))
	if apres.Code != http.StatusOK || apres.Header().Get("ETag") == avant.Header().Get("ETag") ||
		bytes.Equal(apres.Body.Bytes(), avant.Body.Bytes()) {
		t.Errorf("dalle non renouvelée : %d, ETag %s", apres.Code, apres.Header().Get("ETag"))
	}
}

// Démarrage sur des grilles abîmées : pas de carte, puis relecture.
func TestCouvertureRelueApresEchecAuDemarrage(t *testing.T) {
	dossier := t.TempDir()
	poserGrilles(t, dossier, "v1", "2026 T3", niveauBon, true)
	c, err := chargerCouvertures(dossier)
	if err == nil || c == nil || !c.sansCarte() {
		t.Fatal("grille abîmée acceptée au démarrage")
	}
	a := &app{couv: c}
	if a.reseauPour(context.Background(), "", 43.1, 5.9, 0) != nil {
		t.Error("sans carte, les alertes ne doivent pas parler de couverture")
	}
	poserGrilles(t, dossier, "v2", "2026 T3", niveauBon, false)
	c.relire()
	if c.sansCarte() {
		t.Error("grilles réparées non relues")
	}
}
