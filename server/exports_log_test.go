package main

import (
	"encoding/json"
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
		!strings.Contains(page, `/csv" download>CSV</a> <a class="bouton" href="/nautilink/log/`+bateau+`/pdf" download>PDF</a> <a class="bouton" href="/nautilink/log/`+bateau+`/gpx" download>GPX</a> <a class="bouton" href="/nautilink/log/`+bateau+`/yaml" download>YAML</a>`) {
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
	// PDF et GPX (D-369) : les mêmes fichiers que l'API.
	for _, ext := range []string{"pdf", "gpx"} {
		rec := web.envoyer("GET", "/nautilink/log/"+bateau+"/"+ext, nil)
		_, api := e.appelBrut("GET", "/bateaux/"+bateau+"/log."+ext, nav, nil)
		if rec.Code != 200 || rec.Header().Get("Content-Disposition") != `attachment; filename="log-de-nav-petit-pingouin.`+ext+`"` ||
			(ext == "gpx" && rec.Body.String() != string(api)) {
			t.Errorf("%s : %d %q", ext, rec.Code, rec.Header().Get("Content-Disposition"))
		}
	}
	if rec := web.envoyer("GET", "/nautilink/log/"+bateau+"/geojson", nil); rec.Code != http.StatusNotFound {
		t.Errorf("GeoJSON sur le Web : %d", rec.Code)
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

// TestExportsAPI : avec PostgreSQL : RG-NAV-49, D-369 : log de nav d'un
// bateau et navigation seule par l'API, en CSV, PDF, GPX, YAML et GeoJSON,
// avec les droits du log de nav : l'ami n'a que ce qu'il suit, un autre
// compte rien.
func TestExportsAPI(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Paul", "Petit Pingouin")
	t0 := time.Now().Add(-30 * time.Hour).Truncate(time.Second)
	fin1 := t0.Add(2 * time.Hour)
	n1, _, _ := e.naviguer(nav, bateau, tel, t0.Add(-time.Hour), nil)
	p := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+n1+"/evenements/"+p, nav, position(p, t0, 2, 47.5, -3.5)); code != 201 {
		t.Fatalf("position : %d %v", code, r)
	}
	if c, x := e.appel("PUT", "/navigations/"+n1+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(fin1)}); c != 200 {
		t.Fatalf("fin : %d %v", c, x)
	}
	n2, _, _ := e.naviguer(nav, bateau, tel, t0.Add(5*time.Hour), nil)
	for _, ext := range []string{"csv", "pdf", "gpx", "yaml", "geojson"} {
		code, corps := e.appelBrut("GET", "/bateaux/"+bateau+"/log."+ext, nav, nil)
		if code != 200 || len(corps) == 0 {
			t.Fatalf("log.%s : %d %s", ext, code, corps)
		}
	}
	_, g := e.appelBrut("GET", "/bateaux/"+bateau+"/log.geojson", nav, nil)
	var fc struct {
		Type     string
		Features []struct {
			Geometry   *struct{ Type string }
			Properties map[string]any
		}
	}
	if err := json.Unmarshal(g, &fc); err != nil || fc.Type != "FeatureCollection" {
		t.Fatalf("GeoJSON : %v %s", err, g)
	}
	lignes, points := 0, 0
	for _, f := range fc.Features {
		switch {
		case f.Geometry != nil && f.Geometry.Type == "LineString":
			lignes++
		case f.Geometry != nil && f.Geometry.Type == "Point":
			points++
			if f.Properties["type"] == nil || !strings.HasSuffix(f.Properties["heure"].(string), "Z") {
				t.Errorf("point sans type ni heure UTC : %v", f.Properties)
			}
		}
	}
	if lignes != 1 || points != 3 {
		t.Errorf("GeoJSON : %d lignes, %d points : %s", lignes, points, g)
	}
	_, x := e.appelBrut("GET", "/bateaux/"+bateau+"/log.gpx", nav, nil)
	if strings.Count(string(x), "<trk>") != 2 {
		t.Errorf("GPX du log : %s", x)
	}
	_, x = e.appelBrut("GET", "/bateaux/"+bateau+"/log.pdf", nav, nil)
	if !strings.HasPrefix(string(x), "%PDF") {
		t.Errorf("PDF du log : %.40q", x)
	}
	for _, nom := range []string{"export.csv", "export.yaml", "trace.gpx", "trace.geojson", "pdf"} {
		if code, corps := e.appelBrut("GET", "/navigations/"+n1+"/"+nom, nav, nil); code != 200 || len(corps) == 0 {
			t.Errorf("navigation %s : %d", nom, code)
		}
	}
	// Ami qui ne suit que n1 : son log de nav n'a qu'elle ; n2 lui est
	// introuvable ; le GPX de n1 lui est ouvert (D-369).
	ami := e.compte("ami@exemple.org", "Léa")
	e.confirmerEmail("ami@exemple.org")
	e.suivre(nav, ami, "ami@exemple.org", "navigation", n1)
	if _, x := e.appelBrut("GET", "/bateaux/"+bateau+"/log.gpx", ami, nil); strings.Count(string(x), "<trk>") != 1 {
		t.Errorf("GPX du log de l'ami : %s", x)
	}
	if code, _ := e.appelBrut("GET", "/navigations/"+n1+"/trace.gpx", ami, nil); code != 200 {
		t.Errorf("GPX de n1 pour l'ami : %d", code)
	}
	if code, _ := e.appelBrut("GET", "/navigations/"+n2+"/trace.geojson", ami, nil); code != http.StatusNotFound {
		t.Errorf("GeoJSON de n2 pour l'ami : %d", code)
	}
	autre, _, _ := e.marin("autre@exemple.org", "Autre", "Mistral")
	if code, _ := e.appelBrut("GET", "/bateaux/"+bateau+"/log.csv", autre, nil); code != http.StatusNotFound {
		t.Errorf("log d'un autre : %d", code)
	}
}
