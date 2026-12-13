package main

import (
	"bytes"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestLangueNavigateur : langue du navigateur Internet (RG-PRM-03, D-93),
// la préférée entre le français et l'anglais, sinon le français.
func TestLangueNavigateur(t *testing.T) {
	for entete, attendu := range map[string]string{"": "fr", "fr-FR,fr;q=0.9,en;q=0.8": "fr", "en-GB,en;q=0.9": "en",
		"de-DE,de;q=0.9,en;q=0.8": "en", "de": "fr", "fr;q=0.5,en;q=0.7": "en", "EN-us": "en", "es,fr;q=0.3": "fr"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Accept-Language", entete)
		if l := langueNavigateur(r); l != attendu {
			t.Errorf("%q : %q, attendu %q", entete, l, attendu)
		}
	}
}

func mustTemps(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

var reTexteGabarit = regexp.MustCompile(`[{(]t ("(?:[^"\\]|\\.)*")`)

// TestCatalogueAnglais : chaque texte traduit des pages de l'Application
// web (hors espace administrateur, RG-ADM-04) et chaque message affiché
// après un renvoi a sa traduction anglaise (D-231).
func TestCatalogueAnglais(t *testing.T) {
	gabarits, err := fs.Glob(fichiersWeb, "web/*.html")
	if err != nil || len(gabarits) == 0 {
		t.Fatal(gabarits, err)
	}
	n := 0
	for _, g := range gabarits {
		b, _ := fs.ReadFile(fichiersWeb, g)
		for _, m := range reTexteGabarit.FindAllStringSubmatch(string(b), -1) {
			texte, err := strconv.Unquote(m[1])
			if err != nil {
				t.Fatalf("%s : %s", g, m[1])
			}
			n++
			if _, ok := anglais[texte]; !ok {
				t.Errorf("%s : %q sans traduction anglaise", path.Base(g), texte)
			}
		}
	}
	if n < 300 {
		t.Fatalf("%d textes traduits seulement dans les gabarits", n)
	}
	for cle, texte := range messages {
		if enAnglais(texte) == texte {
			t.Errorf("message %q sans traduction anglaise", cle)
		}
	}
	for _, cause := range []string{"refusee", "systeme", "delai", "http", ""} {
		if m := messageSansPosition(cause); enAnglais(m) == m || strings.Contains(enAnglais(m), "Vous") {
			t.Errorf("cause %q : %q", cause, enAnglais(m))
		}
	}
	for _, l := range libellesEvenement {
		if _, ok := anglais[l]; !ok {
			t.Errorf("type d'événement %q sans traduction", l)
		}
	}
}

// TestEnAnglaisModeles : textes composés par le serveur, reconnus et
// traduits avec leurs parties variables ; un nom saisi n'est pas traduit.
func TestEnAnglaisModeles(t *testing.T) {
	for fr, en := range map[string]string{
		"Trop d'essais. Réessayez dans 12 minutes.": "Too many attempts. Try again in 12 minutes.",
		"Champ « nom » invalide.":                   "Invalid field “nom”.",
		"Modification — Groix":                      "Edit — Groix",
		"Continuer avec Google":                     "Continue with Google",
		texteQuotaEpuise(&erreurQuota{&erreurAPI{http.StatusConflict, "quota_epuise", "Votre quota gratuit de 24 heures sur 7 jours est épuisé. Abonnez-vous, ou attendez que des minutes redeviennent disponibles.", 0}, mustTemps("2026-12-04T10:00:00Z")}): "Your free quota of 24 hours over 7 days is used up. Subscribe, or wait for minutes to become available again. Minutes will be available again on 2026-12-04 10:00 UTC.",
		messageSansPosition("delai"):            "Position unavailable. Timed out: your position was not found in time. You can also choose the position on the map.",
		modeleDetresse("Alizé"):                 "Distress on Alizé: ",
		"le Havre":                              "le Havre",
		"Les 3 jours":                           "Les 3 jours",
		"heure locale du téléphone (UTC+01:00)": "phone local time (UTC+01:00)",
	} {
		if got := traduire("en", fr); got != en {
			t.Errorf("%q : %q, attendu %q", fr, got, en)
		}
		if got := traduire("fr", fr); got != fr {
			t.Errorf("français : %q devenu %q", fr, got)
		}
	}
	// Modèle anglais du problème rencontré, laissé tel quel : rien ne part
	// (RG-SOS-02), comme le modèle français.
	if sansModele(ptr("Distress on Alizé:"), modeleDetresse("Alizé")) != nil || sansModele(ptr("Détresse sur Alizé :"), modeleDetresse("Alizé")) != nil {
		t.Fatal("modèle du problème rencontré envoyé")
	}
	if got := traduire("en", "Version gratuite : %s de navigation disponibles", "3 h 05"); got != "Free version: 3 h 05 of trips available" {
		t.Fatal(got)
	}
}

// TestPresentationAnglaise : dates, durées, distances, coordonnées et
// fréquences en anglais.
func TestPresentationAnglaise(t *testing.T) {
	d := mustTemps("2026-12-01T10:00:00Z")
	n := navEssai("Groix", "terminee", "navigateur")
	n.Numero = 3
	for got, attendu := range map[string]string{
		dateDans("en", d, nil): "1 December 2026", dateDans("fr", d, nil): "1er décembre 2026",
		dureeDans("en", 2*1440+65): "2 d 1 h 05", distanceDans("en", 9260): "9.3 km (5.0 NM)",
		coordonneesDans("en", positionJSON{Latitude: 47.5, Longitude: -3.25}): "47.5000 N, 3.2500 W",
		frequenceDans("en", 120): "2 hours", frequenceDans("en", 1): "1 minute", frequenceDans("fr", 1440): "1 jour",
		titreLogDans("en", n): "No. 3 · 20-Nov-26 09:00-11:05 UTC 5 miles",
		millesDans("en", 900): "0.5 mile",
	} {
		if got != attendu {
			t.Errorf("%q, attendu %q", got, attendu)
		}
	}
}

// TestPagesAnglaises : pages rendues en anglais, sans les libellés français.
func TestPagesAnglaises(t *testing.T) {
	d := donneesNavEssai(true, false)
	d.Langue = "en"
	var b bytes.Buffer
	if err := pagesDe("en").ExecuteTemplate(&b, "navigation.html", d); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, attendu := range []string{`<html lang="en">`, "Trip over", "People on board</dt><dd>3", "Logbook", "Home port</dt><dd>Lorient",
		"OpenStreetMap contributors", "Export as PDF", "Voice note being sent from the phone.", ">Edit</a>", "Sign out", "Safety at sea memo"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("%q absent de la page anglaise", attendu)
		}
	}
	for _, francais := range []string{"Journal de bord", "Navigation terminée", "Personnes à bord", "Se déconnecter", "Port d'attache"} {
		if strings.Contains(page, francais) {
			t.Errorf("%q encore en français", francais)
		}
	}
	b.Reset()
	if err := pagesDe("en").ExecuteTemplate(&b, "connexion.html", &donneesPage{Base: "/nautilink", Langue: "en"}); err != nil {
		t.Fatal(err)
	}
	if p := b.String(); !strings.Contains(p, `<img src="/nautilink/static/badge-app-store-en.svg" alt="NautiLink for iPhone on the App Store" height="40">`) {
		t.Errorf("badge App Store anglais absent de la connexion : %s", p)
	}
	b.Reset()
	if err := pagesDe("en").ExecuteTemplate(&b, "parametres.html", &donneesPage{Base: "/nautilink", Connecte: true, Langue: "en",
		D: donneesParametres{Frequences: []choixFrequence{{60, frequenceDans("en", 60), true}}}}); err != nil {
		t.Fatal(err)
	}
	if p := b.String(); !strings.Contains(p, `action="/nautilink/parametres/langue"`) || !strings.Contains(p, `<option value="en" lang="en" selected>English</option>`) ||
		!strings.Contains(p, "Language") || !strings.Contains(p, ">1 hour</option>") {
		t.Fatalf("choix « Langue » de « Paramètres » : %s", p)
	}
}

// TestLangueDesPagesSansCompte : sans connexion, langue du navigateur
// Internet ; ?langue= pour « Comment se désabonner ».
func TestLangueDesPagesSansCompte(t *testing.T) {
	h := nouveauRouteur(config{Chemin: "/nautilink"}, &base{})
	page := func(chemin, langue string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", chemin, nil)
		r.Header.Set("Accept-Language", langue)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}
	if rec := page("/nautilink/connexion", "en-US,en;q=0.9"); rec.Code != http.StatusOK || rec.Header().Get("Content-Language") != "en" ||
		!strings.Contains(rec.Body.String(), `<html lang="en">`) || !strings.Contains(rec.Body.String(), "Forgot your password?") ||
		!strings.Contains(rec.Body.String(), "<title>Sign in · NautiLink</title>") {
		t.Fatalf("connexion en anglais : %d %s", rec.Code, rec.Body.String())
	}
	if rec := page("/nautilink/connexion", "fr-FR"); !strings.Contains(rec.Body.String(), "Mot de passe oublié ?") || !strings.Contains(rec.Body.String(), `<html lang="fr">`) {
		t.Fatal("connexion en français")
	}
	if rec := page("/nautilink/desabonnement", "en"); !strings.Contains(rec.Body.String(), "How to unsubscribe") {
		t.Fatal("désabonnement : langue du navigateur Internet")
	}
	if rec := page("/nautilink/desabonnement?langue=fr", "en"); !strings.Contains(rec.Body.String(), "Comment se désabonner") {
		t.Fatal("désabonnement : ?langue=fr")
	}
}

// TestLangueDuCompteWeb : une fois connecté, la langue du compte, choisie
// dans « Paramètres » ou « Mon compte » (RG-PRM-03, D-231).
func TestLangueDuCompteWeb(t *testing.T) {
	e := nouvelEssai(t)
	e.compte("paul@exemple.org", "Paul")
	n := e.navigateur()
	if rec := n.envoyer("POST", "/nautilink/connexion", map[string]string{"email": "paul@exemple.org", "motdepasse": "motdepasse"}, "Accept-Language", "en"); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	// Compte créé par l'API sans langue ni en-tête : français, même si le
	// navigateur Internet est en anglais.
	if p := n.envoyer("GET", "/nautilink/parametres", nil, "Accept-Language", "en").Body.String(); !strings.Contains(p, "<h1>Paramètres</h1>") {
		t.Fatal("langue du compte (français) non suivie")
	}
	rec := n.envoyer("POST", "/nautilink/parametres/langue", map[string]string{"langue": "en"})
	if rec.Code != http.StatusSeeOther || !strings.HasSuffix(rec.Header().Get("Location"), "/parametres?ok=langue") {
		t.Fatalf("choix de la langue : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	p := n.envoyer("GET", "/nautilink/parametres?ok=langue", nil, "Accept-Language", "fr").Body.String()
	if !strings.Contains(p, "<h1>Settings</h1>") || !strings.Contains(p, "Language saved.") || !strings.Contains(p, `<html lang="en">`) {
		t.Fatalf("« Paramètres » en anglais : %s", p)
	}
	if c := n.envoyer("GET", "/nautilink/compte", nil).Body.String(); !strings.Contains(c, "<h1>My account</h1>") || !strings.Contains(c, `<option value="en" lang="en" selected>English</option>`) {
		t.Fatalf("« Mon compte » en anglais : %s", c)
	}
	if rec := n.envoyer("POST", "/nautilink/parametres/langue", map[string]string{"langue": "de"}); rec.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(rec.Body.String(), "Invalid language: fr or en.") {
		t.Fatalf("langue refusée : %d", rec.Code)
	}
}
