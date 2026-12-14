package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestNomDestination : nom de l'endroit choisi sur une carte pour la
// destination (RG-NAV-04, D-331), par l'API et par l'Application web.
func TestNomDestination(t *testing.T) {
	e := nouvelEssai(t)
	appels := 0
	faux := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appels++
		if r.URL.Query().Get("lat") == "0.000" {
			w.Write([]byte(`{"error":"Unable to geocode"}`)) // en pleine mer
			return
		}
		w.Write([]byte(`{"name":"Port-Tudy","display_name":"Port-Tudy, Groix, Morbihan, France"}`))
	}))
	defer faux.Close()
	nav, _, _ := e.marin("nav@exemple.org", "Navigateur", "Alizé")

	// Sans Nominatim : pas de nom, sans erreur.
	if code, r := e.appel("GET", "/lieu?latitude=47.6385&longitude=-3.4553", nav, nil); code != 200 || r["nom"] != nil {
		t.Fatalf("sans Nominatim : %d %v", code, r)
	}
	e.a.cfg.Nominatim = faux.URL
	if code, r := e.appel("GET", "/lieu?latitude=47.6385&longitude=-3.4553", nav, nil); code != 200 || r["nom"] != "Port-Tudy" {
		t.Fatalf("nom : %d %v", code, r)
	}
	// Cache (D-96) : même point au millième, pas de nouvel appel.
	if code, r := e.appel("GET", "/lieu?latitude=47.63851&longitude=-3.45529", nav, nil); code != 200 || r["nom"] != "Port-Tudy" || appels != 1 {
		t.Fatalf("cache : %d %v, %d appels", code, r, appels)
	}
	if code, r := e.appel("GET", "/lieu?latitude=0&longitude=-30", nav, nil); code != 200 || r["nom"] != nil {
		t.Fatalf("en mer : %d %v", code, r)
	}
	if code, _ := e.appel("GET", "/lieu?latitude=95&longitude=0", nav, nil); code != 422 {
		t.Fatalf("latitude invalide : %d", code)
	}
	if code, _ := e.appel("GET", "/lieu?latitude=47&longitude=-3", "", nil); code != 401 {
		t.Fatalf("sans session : %d", code)
	}

	web := e.webConnecte("nav@exemple.org")
	if rec := web.envoyer("GET", "/nautilink/lieu?latitude=47.6385&longitude=-3.4553", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"nom":"Port-Tudy"`) {
		t.Fatalf("Web : %d %s", rec.Code, rec.Body.String())
	}
	if rec := web.envoyer("GET", "/nautilink/lieu?latitude=x", nil); rec.Code != 422 {
		t.Fatalf("Web invalide : %d", rec.Code)
	}
	// La page de démarrage propose la cible de la destination.
	if rec := web.envoyer("GET", "/nautilink/demarrer", nil); !strings.Contains(rec.Body.String(), `data-cible-destination`) {
		t.Fatalf("démarrage sans cible : %s", rec.Body.String())
	}
}
