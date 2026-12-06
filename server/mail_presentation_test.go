package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestTitresMails : titres des e-mails (RG-NOT-10, D-224, D-227,
// TS-NOT-09) : navigation, SOS depuis l'accueil, incident, retard, copie,
// sans bateau ; date « 2 décembre 2026 - 14:20 » dans le fuseau du
// navigateur, en anglais « 2 December 2026 - 14:20 » ; « COPY » en anglais.
func TestTitresMails(t *testing.T) {
	debut := time.Date(2026, 12, 2, 13, 20, 0, 0, time.UTC)
	soixante := 60
	for _, c := range []struct{ obtenu, attendu string }{
		{titreNavigation("fr", false, "Alizé", &debut, &soixante, ""), "Nautilink - Alizé - 2 décembre 2026 - 14:20"},
		{titreNavigation("fr", false, "Alizé", &debut, &soixante, "SOS SOS SOS"), "Nautilink - Alizé - 2 décembre 2026 - 14:20 - SOS SOS SOS"},
		{titreNavigation("fr", false, "Alizé", nil, nil, "SOS SOS SOS"), "Nautilink - Alizé - SOS SOS SOS"},
		{titreNavigation("fr", false, "Alizé", &debut, &soixante, "PAN PAN PAN"), "Nautilink - Alizé - 2 décembre 2026 - 14:20 - PAN PAN PAN"},
		{titreNavigation("fr", true, "Alizé", &debut, &soixante, ""), "Nautilink COPIE - Alizé - 2 décembre 2026 - 14:20"},
		{titreNavigation("en", true, "Alizé", &debut, nil, "PAN PAN PAN"), "Nautilink COPY - Alizé - 2 December 2026 - 13:20 - PAN PAN PAN"},
		{titreMail("fr", false, "Invitation de Marc"), "Nautilink - Invitation de Marc"},
		{titreMail("en", false, "Invitation from Marc"), "Nautilink - Invitation from Marc"},
		{dateTitre("fr", time.Date(2026, 8, 31, 22, 5, 0, 0, time.UTC), &soixante), "31 août 2026 - 23:05"},
	} {
		if c.obtenu != c.attendu {
			t.Errorf("titre : %q, attendu %q", c.obtenu, c.attendu)
		}
	}
	// Titres réels des e-mails SOS et de retard.
	d := donneesSos{navigateur: "Paul", lng: "fr", bateau: bateauJSON{Nom: "Alizé"}, debut: &debut, decalage: &soixante}
	if s, _ := texteSos(d, ""); s != "Nautilink - Alizé - 2 décembre 2026 - 14:20 - SOS SOS SOS" {
		t.Errorf("SOS : %q", s)
	}
	if s, _ := copieSos(d, nil, ""); s != "Nautilink COPIE - Alizé - 2 décembre 2026 - 14:20 - SOS SOS SOS" {
		t.Errorf("copie du SOS : %q", s)
	}
	n := navLigne{id: "n1", debut: debut, frequence: 15, personnes: 2}
	if s, _ := texteRetard(d, n, debut.Add(time.Hour), nil, ""); s != "Nautilink - Alizé - 2 décembre 2026 - 14:20 - PAN PAN PAN" {
		t.Errorf("retard : %q", s)
	}
}

// TestPresentationMail : HTML des e-mails (RG-NOT-10) : fond
// rouge ou bleu, texte du message en gras, tableau du bateau sans bordures
// avec le lien Google Maps, lien vers la navigation, lien « Comment se
// désabonner », pied de page ; texte brut avec les mêmes informations (TS-NOT-10).
func TestPresentationMail(t *testing.T) {
	longueur, largeur, deux := 31.0, 3.2, 2
	b := bateauJSON{Nom: "Alizé", Type: "voilier", LongueurPieds: &longueur, LargeurMetres: &largeur, Immatriculation: "LO 123", PortAttache: "Lorient"}
	pos := &positionMail{lat: 47.5, lon: -3.25, heure: time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC)}
	m := messageNL{langue: "fr", rouge: true, gras: []string{"ALERTE SOS envoyée par Paul.", "Appelez d'abord Paul."},
		champs: champsBateau("fr", b, &deux, "Léa", pos, "", nil), lien: "https://exemple.org/nautilink/navigations/n1",
		desabonnement: lienDesabonnement("https://exemple.org/nautilink", "fr")}
	h := m.html()
	for _, attendu := range []string{"background:" + fondRougeMail, "<strong>ALERTE SOS envoyée par Paul.</strong>", "<strong>Appelez d&#39;abord Paul.</strong>",
		`border="0" style="border:none;border-collapse:collapse`, ">Longueur</td>", ">31 pieds</td>", ">Largeur</td>", ">3.2 m</td>", ">Personnes à bord</td>", ">Chef de bord</td>",
		">Port d&#39;attache</td>", `href="https://www.google.com/maps?q=47.50000,-3.25000"`, `href="https://exemple.org/nautilink/navigations/n1"`,
		"Voir la navigation dans NautiLink", `href="https://exemple.org/nautilink/desabonnement"`, "Comment se désabonner",
		`src="cid:logo@nautilink.org"`, "Mémo sécurité en mer", "Version bêta"} {
		if !strings.Contains(h, attendu) {
			t.Errorf("HTML sans %q", attendu)
		}
	}
	if strings.Contains(h, `bgcolor="`+fondBleuMail) {
		t.Error("fond bleu sur un SOS")
	}
	x := m.texte()
	for _, attendu := range []string{"ALERTE SOS envoyée par Paul.\n\nAppelez d'abord Paul.\n\nBateau : Alizé\n", "Personnes à bord : 2\n",
		"https://www.google.com/maps?q=47.50000,-3.25000\n", "Navigation dans NautiLink : https://exemple.org/nautilink/navigations/n1\n",
		"Comment se désabonner : https://exemple.org/nautilink/desabonnement\n", "NautiLink — Version bêta\n"} {
		if !strings.Contains(x, attendu) {
			t.Errorf("texte sans %q : %q", attendu, x)
		}
	}
	bleu := messageNL{langue: "en", gras: []string{"Hello"}, desabonnement: lienDesabonnement("https://exemple.org/nautilink", "en")}.html()
	if !strings.Contains(bleu, `bgcolor="`+fondBleuMail+`"`) || !strings.Contains(bleu, "/desabonnement?langue=en") || !strings.Contains(bleu, "How to unsubscribe") ||
		strings.Contains(bleu, fondRougeMail) {
		t.Errorf("message en bleu, en anglais : %s", bleu)
	}
}

// TestPageDesabonnement : page « Comment se désabonner » sans connexion,
// en français et en anglais, avec les e-mails qui ne se coupent pas
// (RG-NOT-10, TS-NOT-11).
func TestPageDesabonnement(t *testing.T) {
	a := nouvelleApp(config{Chemin: "/nautilink"}, &base{})
	h := a.routeur()
	for _, c := range []struct {
		adresse  string
		attendus []string
	}{
		{"/nautilink/desabonnement", []string{"Comment se désabonner", "« E-mail au début d'une navigation »", "les alertes SOS", "les alertes de retard",
			"les incidents et avaries", "la confirmation d'adresse e-mail", "le mot de passe oublié"}},
		{"/nautilink/desabonnement?langue=en", []string{"How to unsubscribe", "“E-mail at the start of a trip”", "SOS alerts", "overdue alerts", "forgotten password"}},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.adresse, nil))
		page := rec.Body.String()
		if rec.Code != 200 {
			t.Fatalf("%s : %d", c.adresse, rec.Code)
		}
		for _, attendu := range c.attendus {
			if !strings.Contains(strings.ReplaceAll(page, "&#39;", "'"), attendu) {
				t.Errorf("%s : %q absent", c.adresse, attendu)
			}
		}
	}
}

// TestEmailIncident : avec PostgreSQL : incident ou avarie (RG-JRN-11,
// RG-NOT-10, D-224, D-227, TS-JRN-11, TS-NOT-12) : e-mail rouge
// « PAN PAN PAN » à l'ami dans la langue de son compte, texte, tableau du
// bateau, lien vers la navigation, sans procédure ni pièce jointe ; copie
// « COPIE » au navigateur avec la liste des adresses, à la place de
// l'e-mail de trace.
func TestEmailIncident(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	lea := e.compte("lea@exemple.org", "Léa")
	e.appel("PATCH", "/compte", lea, map[string]any{"langue": "en"})
	e.suivre(nav, lea, "lea@exemple.org", "navigateur", "")
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	id, _, _ := e.naviguer(nav, bateau, tel, t0, nil)
	n0 := e.courrier.nombre()
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+uuid(t), nav, map[string]any{"type": "incident", "texte": "Avarie sur Alizé : safran cassé",
		"heureAcquisition": heure(t0.Add(10 * time.Minute)), "origine": "android",
		"position": map[string]any{"latitude": 47.6, "longitude": -3.4, "heureAcquisition": heure(t0.Add(10 * time.Minute))},
		"fichier":  map[string]any{"typeMedia": "image/jpeg", "tailleOctets": len(jpegEssai)}}); code != 201 {
		t.Fatalf("incident : %d %v", code, r)
	}
	e.courrier.mu.Lock()
	recus := append([]struct{ A, Sujet, Texte, HTML string }{}, e.courrier.recus[n0:]...)
	e.courrier.mu.Unlock()
	if len(recus) != 2 {
		t.Fatalf("e-mails de l'incident : %d, 2 attendus (ami et copie) : %+v", len(recus), recus)
	}
	for _, m := range recus {
		switch m.A {
		case "lea@exemple.org":
			if !strings.HasPrefix(m.Sujet, "Nautilink - Alizé - ") || !strings.HasSuffix(m.Sujet, " - PAN PAN PAN") || !strings.Contains(m.Sujet, time.Now().Format("2006")) {
				t.Errorf("titre : %q", m.Sujet)
			}
			for _, attendu := range []string{"INCIDENT OR DAMAGE reported by Navigateur on the boat Alizé", "safran cassé", "Boat : Alizé",
				"https://www.google.com/maps?q=47.60000,-3.40000", "Photo attached to the incident: see the trip page.", e.lienPublicDe(id),
				"How to unsubscribe: https://exemple.org/nautilink/desabonnement?langue=en"} {
				if !strings.Contains(m.Texte, attendu) {
					t.Errorf("e-mail de l'ami sans %q : %q", attendu, m.Texte)
				}
			}
			if strings.Contains(m.Texte, "First call") || strings.Contains(m.Texte, "CROSS") {
				t.Errorf("procédure dans l'e-mail d'incident : %q", m.Texte)
			}
			if !strings.Contains(m.HTML, `bgcolor="`+fondRougeMail+`"`) || !strings.Contains(m.HTML, "<strong>INCIDENT OR DAMAGE") {
				t.Errorf("HTML de l'incident : %s", m.HTML)
			}
		case "nav@exemple.org":
			if !strings.HasPrefix(m.Sujet, "Nautilink COPIE - Alizé - ") || !strings.HasSuffix(m.Sujet, " - PAN PAN PAN") ||
				!strings.HasPrefix(m.Texte, "Copie de votre incident - avarie, envoyé par e-mail à : lea@exemple.org\n\nINCIDENT - AVARIE signalé par Navigateur") ||
				strings.Contains(m.Texte, "Trace de votre navigation") {
				t.Errorf("copie : %q %q", m.Sujet, m.Texte)
			}
		default:
			t.Errorf("destinataire inattendu : %s", m.A)
		}
	}
}
