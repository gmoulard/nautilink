package main

import (
	"strings"
	"testing"
	"time"
)

// TestTexteMeteoDebut : RG-SMS-10, RG-NOT-07 : ligne de la météo du départ,
// heure du relevé selon RG-PRM-07 ; donnée absente omise ; rien sans météo.
func TestTexteMeteoDebut(t *testing.T) {
	v, d, p, hv := 12.4, 225, 1015.4, 0.84
	dec := 60
	m := meteoJSON{ReleveeLe: time.Date(2026, 11, 26, 13, 32, 0, 0, time.UTC), Source: sourceMeteo,
		VentVitesseNoeuds: &v, VentDirectionDegres: &d, PressionHpa: &p, HauteurVaguesMetres: &hv, EtatMer: etatMerDouglas(hv), Modele: "AROME"}
	if got, want := texteMeteoDebut("fr", "Alizé", m, &dec, false),
		"NautiLink Alizé — météo au départ à 14:32 (13:32 UTC) : vent du sud-ouest 12 nœuds, mer peu agitée, pression 1015 hPa (Météo-France, modèle AROME)."; got != want {
		t.Errorf("français :\n%q\n%q", got, want)
	}
	if got, want := texteMeteoDebut("en", "Alizé", m, &dec, true),
		"NautiLink Alizé — weather at departure at 2026-11-26 14:32 (13:32 UTC): wind from the south-west 12 knots, sea slight, pressure 1015 hPa (Météo-France, AROME model)."; got != want {
		t.Errorf("anglais :\n%q\n%q", got, want)
	}
	// Vagues non obtenues, relevé d'avant le modèle, sans décalage : omis, UTC seule.
	m.HauteurVaguesMetres, m.EtatMer, m.Modele = nil, "", ""
	if got, want := texteMeteoDebut("fr", "Alizé", m, nil, false),
		"NautiLink Alizé — météo au départ à 13:32 UTC : vent du sud-ouest 12 nœuds, pression 1015 hPa (Météo-France)."; got != want {
		t.Errorf("partiel :\n%q\n%q", got, want)
	}
	if texteMeteoDebut("fr", "Alizé", meteoJSON{Indisponible: true}, nil, false) != "" || texteMeteoDebut("fr", "Alizé", meteoJSON{}, nil, false) != "" {
		t.Error("texte sans météo")
	}
}

// TestEmailMeteoDebut : RG-NOT-07 : navigation démarrée sur un iPhone :
// e-mail de la météo du départ aux amis de l'e-mail de début et copie au
// navigateur, une seule fois ; démarrée sur Android : e-mail aussi (D-411).
func TestEmailMeteoDebut(t *testing.T) {
	e := nouvelEssai(t)
	f := &fauxMeteoFrance{}
	e.a.meteo = meteoEssai(t, f)
	t0 := time.Now().UTC().Truncate(time.Hour).Add(-20 * time.Minute)
	f.runPublie = t0.Truncate(3 * time.Hour).Add(-3 * time.Hour).Format("2006-01-02T15.04.05Z")
	horloge(e, t0.Add(time.Minute))

	demarrer := func(email, bateauNom, plateforme string) string {
		nav, bateau, tel := e.marin(email, "Yann", bateauNom)
		e.appel("PUT", "/appareils/"+tel, nav, map[string]any{"plateforme": plateforme})
		ami := "ami-" + email
		e.suivre(nav, e.compte(ami, "Léa"), ami, "navigateur", "")
		id, code, _ := e.naviguer(nav, bateau, tel, t0, nil)
		if code != 201 {
			t.Fatalf("démarrage : %d", code)
		}
		if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE evenements SET latitude = 47.62, longitude = -3.5 WHERE navigation_id = $1", id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	idIOS := demarrer("ios@exemple.org", "Alizé", "ios")
	idAndroid := demarrer("android@exemple.org", "Mistral", "android")
	avant := e.courrier.nombre()
	if err := e.a.relevesMeteo(t.Context()); err != nil {
		t.Fatal(err)
	}
	meteo := func(a string) []string {
		e.courrier.mu.Lock()
		defer e.courrier.mu.Unlock()
		var l []string
		for _, m := range e.courrier.recus[avant:] {
			if m.A == a && strings.Contains(m.Texte, "Météo au départ de la navigation") {
				l = append(l, m.Texte)
			}
		}
		return l
	}
	l := meteo("ami-ios@exemple.org")
	if len(l) != 1 || !strings.Contains(l[0], "NautiLink Alizé — météo au départ à ") || !strings.Contains(l[0], "(Météo-France, modèle AROME).") ||
		!strings.Contains(l[0], e.lienPublicDe(idIOS)) || !strings.Contains(l[0], "Pour ne plus recevoir ces e-mails") {
		t.Errorf("e-mail météo de l'ami (iPhone) : %q", l)
	}
	if c := meteo("ios@exemple.org"); len(c) != 1 || !strings.Contains(c[0], "ami-ios@exemple.org") {
		t.Errorf("copie au navigateur : %q", c)
	}
	if l := meteo("ami-android@exemple.org"); len(l) != 1 || !strings.Contains(l[0], "NautiLink Mistral — météo au départ à ") ||
		!strings.Contains(l[0], e.lienPublicDe(idAndroid)) {
		t.Errorf("navigation Android : e-mail météo : %q", l)
	}
	if c := meteo("android@exemple.org"); len(c) != 1 {
		t.Errorf("navigation Android : copie au navigateur : %q", c)
	}
	// Second passage : la météo est déjà gardée, pas de nouvel e-mail.
	e.a.meteo.dernierPassage = time.Time{}
	e.a.relevesMeteo(t.Context())
	if l := meteo("ami-ios@exemple.org"); len(l) != 1 {
		t.Errorf("e-mail météo renvoyé : %d", len(l))
	}
}
