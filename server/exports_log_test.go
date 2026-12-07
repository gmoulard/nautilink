package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestExportsLogDeNav : avec PostgreSQL : « Exporter en CSV » et « Exporter
// en YAML » du log de nav de chaque bateau (RG-WEB-14, D-202) : une ligne
// par navigation visible, dans l'ordre du log ; un ami n'a que celles qu'il
// suit ; bateau inconnu ou sans navigation visible : introuvable.
func TestExportsLogDeNav(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Paul", "Petit Pingouin")
	t0 := time.Now().Add(-30 * time.Hour).Truncate(time.Second)
	fin1 := t0.Add(2 * time.Hour)
	n1, _, _ := e.naviguer(nav, bateau, tel, t0, &fin1)
	n2, code, r := e.naviguer(nav, bateau, tel, t0.Add(5*time.Hour), nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	web := e.webConnecte("nav@exemple.org")
	page := web.envoyer("GET", "/nautilink/", nil).Body.String()
	if !strings.Contains(page, `href="/nautilink/log/`+bateau+`/csv" download>CSV</a>`) ||
		!strings.Contains(page, `href="/nautilink/log/`+bateau+`/yaml" download>YAML</a>`) {
		t.Fatalf("log de nav sans les exports : %s", page)
	}
	rec := web.envoyer("GET", "/nautilink/log/"+bateau+"/csv", nil)
	if rec.Code != 200 || rec.Header().Get("Content-Disposition") != `attachment; filename="log-de-nav-petit-pingouin.csv"` {
		t.Fatalf("CSV : %d %q", rec.Code, rec.Header().Get("Content-Disposition"))
	}
	lignes := strings.Split(strings.TrimSpace(strings.TrimPrefix(rec.Body.String(), "\xEF\xBB\xBF")), "\n")
	if len(lignes) != 3 || !strings.HasPrefix(lignes[0], "Numéro;Nom;État;Début;Début UTC;Fin;Fin UTC;") ||
		!strings.HasPrefix(lignes[1], "2;") || !strings.Contains(lignes[1], ";en cours;") ||
		!strings.HasPrefix(lignes[2], "1;") || !strings.Contains(lignes[2], ";terminée;") || !strings.Contains(lignes[2], ";120;") {
		t.Fatalf("CSV : %q", lignes)
	}
	rec = web.envoyer("GET", "/nautilink/log/"+bateau+"/yaml", nil)
	y := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(y, "bateau:\n  nom: \"Petit Pingouin\"\nnavigations:\n") ||
		strings.Count(y, "  - nom: ") != 2 || !strings.Contains(y, "    numero: 1\n    etat: terminee\n    debut: "+t0.UTC().Format(time.RFC3339)) {
		t.Fatalf("YAML : %s", y)
	}
	// Ami qui ne suit que n1.
	ami := e.compte("ami@exemple.org", "Léa")
	e.confirmerEmail("ami@exemple.org")
	e.suivre(nav, ami, "ami@exemple.org", "navigation", n1)
	webAmi := e.webConnecte("ami@exemple.org")
	if rec := webAmi.envoyer("GET", "/nautilink/log/"+bateau+"/csv", nil); rec.Code != 200 || strings.Count(rec.Body.String(), "\n") != 2 || strings.Contains(rec.Body.String(), "en cours") {
		t.Fatalf("CSV de l'ami : %d %s", rec.Code, rec.Body.String())
	}
	_ = n2
	// Bateau d'un autre ou inconnu.
	_, autre, _ := e.marin("autre@exemple.org", "Autre", "Mistral")
	for _, b := range []string{autre, "pas-un-uuid"} {
		if rec := web.envoyer("GET", "/nautilink/log/"+b+"/csv", nil); rec.Code != http.StatusNotFound {
			t.Errorf("bateau %s : %d", b, rec.Code)
		}
	}
}
