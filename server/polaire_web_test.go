package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestPolaireWeb : RG-NAV-05, RG-NAV-42, RG-NAV-51 à RG-NAV-54, RG-BAT-01,
// RG-PRM-12, D-372, sur l'Application web : voiles de la fiche, fréquence
// par défaut au démarrage, boutons « Moteur », « Voilure », « Vent »,
// polaire sous le log de nav et sur la page d'une navigation terminée.
func TestPolaireWeb(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, _ := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	web := e.webConnecte("nav@exemple.org")

	// Sans voile, la fiche propose la voilure par défaut (RG-BAT-01, TODO-6.67).
	if corps := web.envoyer("GET", "/nautilink/bateaux/"+bateau, nil).Body.String(); !strings.Contains(corps,
		"Grand-voile\nGénois\nSpinnaker symétrique\nSpinnaker asymétrique\nFoc\n") {
		t.Errorf("fiche sans voilure par défaut")
	}
	if got := voilesOuDefaut("en", nil); strings.Join(got, ",") != "Mainsail,Genoa,Symmetric spinnaker,Asymmetric spinnaker,Jib" {
		t.Errorf("voilure par défaut en anglais : %v", got)
	}

	// Voiles de la fiche, une par ligne (RG-BAT-01).
	if rec := web.envoyer("POST", "/nautilink/bateaux/"+bateau, map[string]string{"nom": "Alizé", "type": "voilier",
		"voiles": "Grand-voile\r\nGénois\r\n\r\nSpi"}); rec.Code != 303 {
		t.Fatalf("fiche : %d %s", rec.Code, rec.Body.String())
	}
	if code, b := e.appel("GET", "/bateaux/"+bateau, nav, nil); code != 200 || len(b["voiles"].([]any)) != 3 {
		t.Fatalf("voiles : %d %v", code, b["voiles"])
	}

	// Fréquence par défaut : 5 minutes pour tous, celle envoyée par un ancien
	// formulaire est ignorée (RG-PRM-12, D-409) ; reprise au démarrage web.
	if rec := web.envoyer("POST", "/nautilink/parametres", map[string]string{"frequenceSecondes": "60"}); rec.Code != 303 {
		t.Fatalf("paramètres : %d %s", rec.Code, rec.Body.String())
	}
	rec := web.envoyer("POST", "/nautilink/demarrer", map[string]string{"bateauId": bateau, "personnesABord": "1",
		"latitude": "47.7", "longitude": "-3.36", "vitesseNoeuds": "5.5", "routeDegres": "270"})
	if rec.Code != 303 {
		t.Fatalf("démarrage : %d %s", rec.Code, rec.Body.String())
	}
	page := strings.SplitN(rec.Header().Get("Location"), "?", 2)[0]
	id := page[strings.LastIndex(page, "/")+1:]
	if code, n := e.appel("GET", "/navigations/"+id, nav, nil); code != 200 || n["frequenceSecondes"] != 300.0 {
		t.Fatalf("fréquence au démarrage : %d %v", code, n["frequenceSecondes"])
	}
	corps := web.envoyer("GET", page, nil).Body.String()
	for _, m := range []string{`data-frequence="300"`, `name="frequenceSecondes"`} {
		if !strings.Contains(corps, m) {
			t.Errorf("écran de navigation sans %q", m)
		}
	}
	// Pendant la navigation : polaire en direct, pas « Polaire de la navigation » (RG-NAV-52, RG-NAV-63).
	if strings.Contains(corps, `id="polaire"`) || strings.Contains(corps, `id="polaire-en-direct"`) {
		t.Error("pendant la navigation : « Polaire de la navigation » montrée, ou polaire en direct sur la page (seulement dans « Instruments »)")
	}
	// Boutons sous « Polaire en direct », plus sur la page (TODO-6.68).
	if strings.Contains(corps, `/moteur"`) {
		t.Error("bouton « Moteur » encore sur la page de la navigation")
	}
	direct := web.envoyer("GET", page+"/polaire-direct", nil).Body.String()
	for _, m := range []string{`action="/nautilink/navigations/` + id + `/moteur"`, `value="Génois"`, "Vent : Météo-France"} {
		if !strings.Contains(direct, m) {
			t.Errorf("polaire en direct sans %q", m)
		}
	}

	// Boutons « Moteur », « Voilure », « Vent » (RG-NAV-53) : au journal.
	for chemin, f := range map[string]map[string]string{
		"/moteur":  {"moteur": "marche"},
		"/voilure": {"voile": "Génois", "autre": "Trinquette"},
		"/vent":    {"vitesse": "14,5", "direction": "250"},
	} {
		if rec := web.envoyer("POST", page+chemin, f); rec.Code != 303 || rec.Header().Get("Location") != page+"/polaire-direct" {
			t.Fatalf("%s : %d %s %s", chemin, rec.Code, rec.Header().Get("Location"), rec.Body.String())
		}
	}
	// Dans l'écran « Instruments » (RG-NAV-73) : sans haut ni pied, liens
	// et boutons qui y restent.
	recInstrument := web.envoyer("GET", page+"/polaire-direct?instrument=1", nil)
	if recInstrument.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Errorf("polaire en direct dans « Instruments » : X-Frame-Options %q", recInstrument.Header().Get("X-Frame-Options"))
	}
	dansInstruments := recInstrument.Body.String()
	for _, m := range []string{` instrument"`, `name="instrument" value="1"`, `/polaire-direct?unite=pourcentage&amp;instrument=1"`} {
		if !strings.Contains(dansInstruments, m) {
			t.Errorf("polaire en direct dans « Instruments » sans %q", m)
		}
	}
	if strings.Contains(dansInstruments, "Retour à la navigation") || strings.Contains(direct, `name="instrument"`) {
		t.Error("lien de retour dans « Instruments », ou champ « instrument » hors de l'écran")
	}
	if rec := web.envoyer("POST", page+"/moteur", map[string]string{"moteur": "marche", "instrument": "1"}); rec.Code != 303 || rec.Header().Get("Location") != page+"/polaire-direct?instrument=1" {
		t.Errorf("moteur dans « Instruments » : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := web.envoyer("POST", page+"/vent", map[string]string{"vitesse": "x", "direction": "250"}); rec.Code != 422 {
		t.Errorf("vent illisible : %d", rec.Code)
	}
	corps = web.envoyer("GET", page, nil).Body.String()
	apercuPage(t, "ecran-navigation.html", corps)
	for _, m := range []string{"Moteur : arrêt → marche", "Voilure : aucune voile → Génois, Trinquette", "Vent : Météo-France → 14,5 nœuds du 250°"} {
		if !strings.Contains(corps, m) {
			t.Errorf("après les boutons, page sans %q", m)
		}
	}
	direct = web.envoyer("GET", page+"/polaire-direct", nil).Body.String()
	apercuPage(t, "polaire-direct-boutons.html", direct)
	for _, m := range []string{"Moteur : marche", "Vent : 14,5 nœuds du 250°"} {
		if !strings.Contains(direct, m) {
			t.Errorf("après les boutons, polaire en direct sans %q", m)
		}
	}
	// La position du démarrage garde la vitesse et la route du GPS (RG-NAV-51).
	var v, r *float64
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT vitesse_noeuds, route_degres FROM evenements WHERE navigation_id = $1 AND type = 'debut'", id).Scan(&v, &r); err != nil ||
		v == nil || *v != 5.5 || r == nil || *r != 270 {
		t.Errorf("vitesse et route au démarrage : %v %v %v", v, r, err)
	}

	// Fin : polaire sur la page, export, cadre sous le log de nav.
	if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(time.Now())}); code != 200 {
		t.Fatalf("fin : %d", code)
	}
	corps = web.envoyer("GET", page+"?unite=pourcentage", nil).Body.String()
	// Sans assez de points, pas de section polaire sur la page (D-452).
	for _, m := range []string{`id="polaire"`, `<svg class="polaire"`, `<option value="pourcentage" selected>`} {
		if strings.Contains(corps, m) {
			t.Errorf("navigation terminée sans point, mais avec %q (D-452)", m)
		}
	}
	if !strings.Contains(corps, page+`/polaire.pol`) {
		t.Errorf("navigation terminée sans %q", page+`/polaire.pol`)
	}
	tableau := web.envoyer("GET", "/nautilink/", nil).Body.String()
	if !strings.Contains(tableau, `src="/nautilink/log/`+bateau+`/polaire"`) {
		t.Error("log de nav sans la polaire du bateau")
	}
	// Bouton « Polaire » sous le dessin, plus dans « Export : » du log de nav (TODO-6.66).
	if i, j := strings.Index(tableau, `/yaml" download>YAML</a></p>`), strings.Index(tableau, `/polaire.pol" download>`); i < 0 || j < strings.Index(tableau, `class="cadre-polaire"`) {
		t.Error("bouton « Polaire » pas sous la polaire du bateau")
	}
	cadre := web.envoyer("GET", "/nautilink/log/"+bateau+"/polaire", nil)
	if cadre.Code != 200 || cadre.Header().Get("X-Frame-Options") != "SAMEORIGIN" || !strings.Contains(cadre.Body.String(), `<svg class="polaire"`) {
		t.Fatalf("cadre de la polaire : %d %q", cadre.Code, cadre.Header().Get("X-Frame-Options"))
	}
	if rec := web.envoyer("GET", "/nautilink/log/"+bateau+"/polaire.pol", nil); rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "TWA\\TWS") {
		t.Errorf("export polaire du log : %d %.40q", rec.Code, rec.Body.String())
	}
	// Un inconnu n'a pas la polaire du bateau.
	e.marin("autre@exemple.org", "Autre", "Mistral")
	if rec := e.webConnecte("autre@exemple.org").envoyer("GET", "/nautilink/log/"+bateau+"/polaire", nil); rec.Code != 404 {
		t.Errorf("polaire d'un autre : %d", rec.Code)
	}
}

// apercuPage : avec POLAIRE_APERCU=<dossier>, la page est écrite dans le
// dossier, feuilles de style et scripts pris dans web/static, pour la
// regarder dans un navigateur.
func apercuPage(t *testing.T, nom, corps string) {
	t.Helper()
	dossier := os.Getenv("POLAIRE_APERCU")
	if dossier == "" {
		return
	}
	statique, _ := filepath.Abs("web/static")
	corps = strings.ReplaceAll(corps, `"/nautilink/static/`, `"file://`+statique+`/`)
	if err := os.WriteFile(filepath.Join(dossier, nom), []byte(corps), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestApercuPolaireWeb : cadre de la polaire du bateau, avec les points
// simulés de polaire_test.go, pour l'œil (POLAIRE_APERCU=<dossier>).
func TestApercuPolaireWeb(t *testing.T) {
	if os.Getenv("POLAIRE_APERCU") == "" {
		t.Skip("POLAIRE_APERCU non défini")
	}
	for nom, o := range map[string]optionsPolaire{"cadre-noeuds.html": {}, "cadre-pourcentage.html": {Pourcentage: true}} {
		d := &donneesPage{Base: "/nautilink", Langue: "fr", D: donneesPolaireDe(pointsSimules(1), o, "fr", "/nautilink/log/x/polaire", "/nautilink/log/x/polaire.pol")}
		var b strings.Builder
		if err := pagesDe("fr").ExecuteTemplate(&b, "polaire.html", d); err != nil {
			t.Fatal(err)
		}
		apercuPage(t, nom, b.String())
	}
}
