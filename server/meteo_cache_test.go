package main

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"
	"time"
)

// TestCacheMeteoBase : RG-NAV-38, D-374, TODO-4.55 : réponses de
// Météo-France gardées en base ; deux relevés au même point et à la même
// heure : un seul appel par donnée ; cache gardé après un redémarrage ;
// calcul pas encore publié redemandé après 10 minutes seulement ; donnée
// redemandée pour un calcul plus récent ; entrées de plus de 7 jours
// effacées ; nombre d'appels écrit dans le journal du serveur.
func TestCacheMeteoBase(t *testing.T) {
	e := nouvelEssai(t)
	ctx := t.Context()
	h := time.Date(2026, 11, 26, 23, 10, 0, 0, time.UTC)
	f := &fauxMeteoFrance{runPublie: "2026-11-26T18.00.00Z"}
	m := meteoEssai(t, f)
	m.cache = cacheMeteoBase{e.a.b}

	if _, complet := m.relever(ctx, 47.55, -3.55, h, h); !complet {
		t.Fatalf("premier relevé incomplet : %v", f.appels)
	}
	for _, d := range []string{"U_COMPONENT", "V_COMPONENT", "PRESSURE", "productMFWAM"} {
		if n := f.nombre(d); n == 0 {
			t.Errorf("%s non demandé", d)
		}
	}
	if n := e.compter("SELECT count(*) FROM cache_meteo WHERE contenu IS NOT NULL"); n != 4 {
		t.Errorf("%d entrées gardées, 4 attendues (U, V, pression, vagues)", n)
	}
	// le fichier MFWAM n'est pas gardé entier : seul le message de la
	// hauteur des vagues
	var taille int
	e.a.b.pool.QueryRow(ctx, "SELECT length(contenu) FROM cache_meteo WHERE modele = 'MFWAM' AND contenu IS NOT NULL").Scan(&taille)
	if taille == 0 {
		t.Error("hauteur des vagues absente du cache")
	}

	// même point, même heure : aucun nouvel appel
	n := len(f.appels)
	if _, complet := m.relever(ctx, 47.55, -3.55, h, h.Add(time.Minute)); !complet || len(f.appels) != n {
		t.Errorf("second relevé : %d appels, aucun attendu : %v", len(f.appels)-n, f.appels[n:])
	}
	for _, d := range []string{"U_COMPONENT", "V_COMPONENT", "PRESSURE"} {
		if c := f.nombre(d, "___2026-11-26T18.00.00Z"); c != 1 {
			t.Errorf("%s du calcul de 18 h demandé %d fois, 1 attendue", d, c)
		}
	}

	// redémarrage : nouveau client, même base, cache gardé
	m2 := meteoEssai(t, f)
	m2.cache = cacheMeteoBase{e.a.b}
	if r, complet := m2.relever(ctx, 47.56, -3.54, h, h.Add(2*time.Minute)); !complet || len(f.appels) != n || r.HauteurVaguesMetres == nil {
		t.Errorf("après redémarrage : %d appels, aucun attendu : %v %+v", len(f.appels)-n, f.appels[n:], r)
	}

	// calcul de 21 h pas encore publié : demandé une fois par donnée (U, V,
	// pression), pas redemandé avant 10 minutes, même pour un autre morceau
	if c := f.nombre("___2026-11-26T21.00.00Z"); c != 3 {
		t.Errorf("calcul de 21 h demandé %d fois, 3 attendues", c)
	}
	if _, complet := m2.relever(ctx, 47.66, -3.44, h, h.Add(5*time.Minute)); !complet {
		t.Fatal("autre morceau incomplet")
	}
	if c := f.nombre("___2026-11-26T21.00.00Z"); c != 3 {
		t.Errorf("calcul de 21 h redemandé avant 10 minutes : %d appels", c-3)
	}
	m2.relever(ctx, 47.76, -3.34, h, h.Add(11*time.Minute))
	if c := f.nombre("___2026-11-26T21.00.00Z"); c != 6 {
		t.Errorf("calcul de 21 h demandé %d fois après 10 minutes, 6 attendues", c)
	}

	// calcul de 21 h publié : redemandé (au plus tôt 10 minutes après) et pris
	f.mu.Lock()
	f.runPublie = "2026-11-26T21.00.00Z"
	f.mu.Unlock()
	n = len(f.appels)
	m2.relever(ctx, 47.55, -3.55, h, h.Add(15*time.Minute))
	if len(f.appels) != n {
		t.Errorf("calcul de 21 h redemandé avant 10 minutes : %v", f.appels[n:])
	}
	avant := map[string]int{}
	for _, d := range []string{"U_COMPONENT", "V_COMPONENT", "PRESSURE"} {
		avant[d] = f.nombre(d, "lat%2847.495", "___2026-11-26T21.00.00Z")
	}
	m2.relever(ctx, 47.55, -3.55, h, h.Add(22*time.Minute))
	for _, d := range []string{"U_COMPONENT", "V_COMPONENT", "PRESSURE"} {
		if c := f.nombre(d, "lat%2847.495", "___2026-11-26T21.00.00Z") - avant[d]; c != 1 {
			t.Errorf("%s du calcul de 21 h demandé %d fois, 1 attendue", d, c)
		}
	}
	m2.relever(ctx, 47.55, -3.55, h, h.Add(40*time.Minute))
	if c := f.nombre("lat%2847.495", "___2026-11-26T21.00.00Z") - avant["U_COMPONENT"] - avant["V_COMPONENT"] - avant["PRESSURE"]; c != 3 {
		t.Errorf("calcul de 21 h gardé redemandé : %d appels", c-3)
	}

	// purge : entrées de plus de 7 jours effacées ; appels écrits dans le
	// journal du serveur
	var journal bytes.Buffer
	log.SetOutput(&journal)
	defer log.SetOutput(os.Stderr)
	if _, err := e.a.b.pool.Exec(ctx, "UPDATE cache_meteo SET demande_le = $1 WHERE modele = 'MFWAM'", h.Add(-8*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := m2.purgerCache(context.Background(), h.Add(30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if c := e.compter("SELECT count(*) FROM cache_meteo WHERE modele = 'MFWAM'"); c != 0 {
		t.Errorf("%d entrées de plus de 7 jours gardées", c)
	}
	if c := e.compter("SELECT count(*) FROM cache_meteo"); c == 0 {
		t.Error("entrées récentes effacées")
	}
	if !strings.Contains(journal.String(), "Météo-France : ") || !strings.Contains(journal.String(), " appels, ") {
		t.Errorf("journal : %q", journal.String())
	}
}

// Les cartes de vagues sont effacées après 24 heures, le reste après 7 jours,
// en base comme en mémoire.
func TestPurgeVagues(t *testing.T) {
	h := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	essayer := func(t *testing.T, c cacheMeteo) {
		ctx := t.Context()
		cles := map[string]cleMeteo{}
		for _, x := range []struct {
			nom, modele string
			age         time.Duration
		}{{"vagues 23 h", modeleVagues, 23 * time.Hour}, {"vagues 25 h", modeleVagues, 25 * time.Hour},
			{"vent 25 h", "AROME", 25 * time.Hour}, {"vent 8 jours", "AROME", 8 * 24 * time.Hour}} {
			k := cleMeteo{modele: x.modele, donnee: x.nom, calcul: h, heure: h}
			cles[x.nom] = k
			if err := c.ecrire(ctx, k, entreeMeteo{contenu: []byte{1}, demandeLe: h.Add(-x.age)}); err != nil {
				t.Fatal(err)
			}
		}
		if err := (&meteoFrance{cache: c}).purgerCache(ctx, h); err != nil {
			t.Fatal(err)
		}
		for nom, garde := range map[string]bool{"vagues 23 h": true, "vagues 25 h": false, "vent 25 h": true, "vent 8 jours": false} {
			if _, ok, err := c.lire(ctx, cles[nom]); err != nil || ok != garde {
				t.Errorf("%s : gardé %v, attendu %v (%v)", nom, ok, garde, err)
			}
		}
	}
	t.Run("memoire", func(t *testing.T) { essayer(t, &cacheMeteoMemoire{}) })
	t.Run("base", func(t *testing.T) { essayer(t, cacheMeteoBase{nouvelEssai(t).a.b}) })
}

// TestMorceauWCS : D-374 : morceau aligné de 10 pas de grille, le même pour
// les points voisins, borné au domaine du modèle.
func TestMorceauWCS(t *testing.T) {
	m := nouvelleMeteoFrance(config{})
	a := m.modeleVent(47.55, -3.55)
	l1, l2, o1, o2 := a.morceauWCS(47.55, -3.55)
	if k1, k2, p1, p2 := a.morceauWCS(47.59, -3.51); k1 != l1 || k2 != l2 || p1 != o1 || p2 != o2 {
		t.Errorf("points voisins dans deux morceaux : %v %v %v %v / %v %v %v %v", l1, l2, o1, o2, k1, k2, p1, p2)
	}
	if l1 > 47.55 || l2 < 47.55 || o1 > -3.55 || o2 < -3.55 {
		t.Errorf("point hors de son morceau : %v %v %v %v", l1, l2, o1, o2)
	}
	if _, l2, _, _ := a.morceauWCS(55.38, 0); l2 > 55.4 {
		t.Errorf("morceau hors du domaine d'AROME : %v", l2)
	}
}
