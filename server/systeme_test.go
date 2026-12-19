package main

import (
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func fichierEssai(t *testing.T, nom, contenu string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), nom)
	if err := os.WriteFile(p, []byte(contenu), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestLectureSysteme : /proc/stat et /proc/meminfo lus comme sous Linux.
func TestLectureSysteme(t *testing.T) {
	c, err := lireProcesseur(fichierEssai(t, "stat", "cpu  100 0 100 700 100 0 0 0 0 0\ncpu0 1 2 3 4\n"))
	if err != nil || c.total != 1000 || c.occupe != 200 {
		t.Fatalf("processeur : %+v %v", c, err)
	}
	m, err := lireMemoire(fichierEssai(t, "meminfo", "MemTotal:        4000 kB\nMemFree:          500 kB\nMemAvailable:    1000 kB\n"))
	if err != nil || m != 75 {
		t.Fatalf("mémoire : %v %v", m, err)
	}
	if _, err := lireMemoire(fichierEssai(t, "vide", "")); err == nil {
		t.Fatal("meminfo vide accepté")
	}
}

// TestMesuresSysteme : avec PostgreSQL : relevé toutes les 5 minutes,
// processeur calculé entre deux relevés, mesures de plus de 30 jours
// effacées ; graphiques et tableau par jour du tableau de bord de l'espace
// administrateur (RG-ADM-10, D-202).
func TestMesuresSysteme(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	stat := filepath.Join(t.TempDir(), "stat")
	ecrireStat := func(occupe, inactif int) {
		t.Helper()
		if err := os.WriteFile(stat, []byte("cpu  "+strconv.Itoa(occupe)+" 0 0 "+strconv.Itoa(inactif)+" 0 0 0 0\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m := e.a.systeme
	m.procStat = stat
	m.procMeminfo = fichierEssai(t, "meminfo", "MemTotal: 1000 kB\nMemAvailable: 600 kB\n")
	m.disque = func(string) (float64, error) { return 42, nil }
	t0 := time.Now().Truncate(time.Hour).Add(-2 * time.Hour)
	// Mesure de 31 jours : effacée au prochain relevé.
	if _, err := e.a.b.pool.Exec(t.Context(), "INSERT INTO mesures_systeme (le, memoire) VALUES ($1, 10)", t0.Add(-31*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	horloge(e, t0)
	ecrireStat(100, 900)
	if err := e.a.mesurerSysteme(t.Context()); err != nil {
		t.Fatal(err)
	}
	horloge(e, t0.Add(time.Minute)) // trop tôt : pas de relevé
	if err := e.a.mesurerSysteme(t.Context()); err != nil {
		t.Fatal(err)
	}
	horloge(e, t0.Add(5*time.Minute))
	ecrireStat(400, 1600) // +300 occupé sur +1000 : 30 %
	if err := e.a.mesurerSysteme(t.Context()); err != nil {
		t.Fatal(err)
	}
	type mesure struct {
		processeur      *float64
		memoire, disque float64
	}
	var l []mesure
	lignes, err := e.a.b.pool.Query(t.Context(), "SELECT processeur, memoire, disque FROM mesures_systeme ORDER BY le")
	if err != nil {
		t.Fatal(err)
	}
	for lignes.Next() {
		var x mesure
		var p *float32
		var mem, d float32
		if err := lignes.Scan(&p, &mem, &d); err != nil {
			t.Fatal(err)
		}
		if p != nil {
			v := float64(*p)
			x.processeur = &v
		}
		x.memoire, x.disque = float64(mem), float64(d)
		l = append(l, x)
	}
	if len(l) != 2 || l[0].processeur != nil || l[1].processeur == nil || math.Abs(*l[1].processeur-30) > 0.01 ||
		l[1].memoire != 40 || l[1].disque != 42 {
		t.Fatalf("mesures : %+v", l)
	}

	h, err := e.a.historique(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if h.Vide || len(h.Graphiques) != 3 || h.Graphiques[0].Actuel != "30 %" || h.Graphiques[1].Actuel != "40 %" ||
		len(h.Graphiques[2].Zones) != 1 || !strings.HasSuffix(h.Graphiques[2].Zones[0].Bulle, " : 42 %") || len(h.Jours) != 1 {
		t.Fatalf("historique : %+v", h)
	}

	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")
	n := e.navigateur()
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	page := n.envoyer("GET", "/nautilink-admin/", nil).Body.String()
	for _, attendu := range []string{"Consommation du système sur 30 jours", `aria-label="Processeur sur 30 jours, de 0 à 100 %"`,
		`<polyline class="courbe" points="`, "dernière mesure : <b>42 %</b>", "Tableau par jour", `<td data-label="Disque (maximum)">42 %</td>`} {
		if !strings.Contains(page, attendu) {
			t.Errorf("%q absent du tableau de bord", attendu)
		}
	}
}
