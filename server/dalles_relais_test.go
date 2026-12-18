package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRelaisDalles : D-446 : dalles servies par le serveur, gardées (un seul
// téléchargement pour deux demandes), client identifié, en-têtes de cache ;
// adresses invalides refusées.
func TestRelaisDalles(t *testing.T) {
	f, appels, agent := fauxServeurDalles(t)
	a := &app{dalles: f}
	mux := http.NewServeMux()
	a.routesDalles(mux, "/nautilink")
	t.Cleanup(func() { racineDalles = "/dalles" })
	demander := func(chemin string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, chemin, nil))
		return rec
	}
	for i := 0; i < 2; i++ {
		rec := demander("/nautilink/dalles/osm/14/8000/5600.png")
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || rec.Body.Len() == 0 {
			t.Fatalf("dalle du fond : %d %q", rec.Code, rec.Header().Get("Content-Type"))
		}
		if !strings.Contains(rec.Header().Get("Cache-Control"), "max-age=604800") {
			t.Fatalf("Cache-Control : %q", rec.Header().Get("Cache-Control"))
		}
	}
	if appels.Load() != 1 {
		t.Fatalf("téléchargements : %d, attendu 1 (cache)", appels.Load())
	}
	if a, _ := agent.Load().(string); !strings.HasPrefix(a, "NautiLink/") {
		t.Fatalf("User-Agent : %q", a)
	}
	for _, c := range []string{"/nautilink/dalles/autre/1/0/0.png", "/nautilink/dalles/osm/20/0/0.png",
		"/nautilink/dalles/osm/2/4/0.png", "/nautilink/dalles/osm/2/0/0.jpg", "/nautilink/dalles/seamark/19/0/0.png"} {
		if rec := demander(c); rec.Code != http.StatusNotFound {
			t.Fatalf("%s : %d, attendu 404", c, rec.Code)
		}
	}
	if racineDalles != "/nautilink/dalles" {
		t.Fatalf("racine : %q", racineDalles)
	}
}
