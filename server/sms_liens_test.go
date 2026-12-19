package main

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// partiesSms : nombre de parties d'un SMS : alphabet GSM 7 bits (160
// caractères, 153 par partie), sinon UCS-2 (70, 67 par partie).
func partiesSms(s string) int {
	const gsm = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"
	seul, partie := 160, 153
	for _, r := range s {
		if !strings.ContainsRune(gsm, r) {
			seul, partie = 70, 67
			break
		}
	}
	n := utf8.RuneCountInString(s)
	if n <= seul {
		return 1
	}
	return (n + partie - 1) / partie
}

// TestLiensDesSms : RG-SMS-09, D-411 : SMS SOS (second SMS), « Position du
// SOS », fin, position à la main et note du serveur avec le lien de la
// navigation, dans les cinq langues ; nombre de parties borné.
func TestLiensDesSms(t *testing.T) {
	lien := "https://app.nautilink.org/p/abc"
	suivre := map[string]string{"fr": "Suivre la navigation : ", "en": "Follow the voyage: ", "es": "Seguir la navegación: ",
		"it": "Segui la navigazione: ", "de": "Törn verfolgen: "}
	for l, s := range suivre {
		d := donneesSos{lng: l, navigateur: "Marc", telNav: "+33600000000", lienPublic: lien, navLien: "n1",
			bateau: bateauJSON{Nom: "Alizé", Type: "Voilier", Immatriculation: "AB123"},
			al:     alerteSosJSON{Position: &positionJSON{Latitude: 47.5, Longitude: -3.25, HeureAcquisition: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)}}}
		sos := texteSmsSos(d, "https://app.nautilink.org")
		if i := strings.Index(sos, "SOS Alizé ("); i < 0 || !strings.Contains(sos[i:], s+lien) {
			t.Errorf("%s : lien absent du second SMS SOS : %q", l, sos)
		}
		if n := partiesSms(sos); n > 8 {
			t.Errorf("%s : SMS SOS en %d parties", l, n)
		}
		if p := texteSmsPositionSos(d, "https://app.nautilink.org"); !strings.HasSuffix(p, s+lien) || partiesSms(p) > 3 {
			t.Errorf("%s : « Position du SOS » : %q (%d parties)", l, p, partiesSms(p))
		}
		d.navLien = ""
		if strings.Contains(texteSmsSos(d, "https://app.nautilink.org"), lien) {
			t.Errorf("%s : lien sans navigation", l)
		}
	}
}

// TestLiensDesSmsNavigation : fin, position à la main et note avec le lien
// de la navigation (lien public, domaine de l'adresse publique), dans les
// cinq langues ; SOS hors navigation : lien de la dernière navigation du
// bateau (RG-SMS-09, D-411).
func TestLiensDesSmsNavigation(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.AdressePublique = "https://app.nautilink.org"
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	t0 := time.Now().Add(-time.Hour)
	id, code, _ := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	note := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+note, nav, map[string]any{"id": note, "type": "note",
		"heureAcquisition": heure(t0.Add(time.Minute)), "texte": "Tout va bien"}); code != 201 {
		t.Fatalf("note : %d %v", code, r)
	}
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(t0.Add(30 * time.Minute))}); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	n, err := e.a.navigation(t.Context(), e.a.b.pool, id)
	if err != nil {
		t.Fatal(err)
	}
	base := e.a.lienNavigationSms(n)
	if !strings.HasPrefix(base, "https://app.nautilink.org/") {
		t.Fatalf("lien : %q", base)
	}
	for _, l := range []string{"fr", "en", "es", "it", "de"} {
		e.sql("UPDATE utilisateurs SET langue = $2 WHERE email = $1", "nav@exemple.org", l)
		fin, err := e.a.texteSmsNavigation(t.Context(), n, "fin")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(fin, ligneSuivre(l, base)) || partiesSms(fin) > 4 {
			t.Errorf("%s : SMS de fin : %q (%d parties)", l, fin, partiesSms(fin))
		}
		s, err := e.a.texteSmsEvenement(t.Context(), n, "note", note)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(s, ligneSuivre(l, base+"#evenement-"+note)) || partiesSms(s) > 4 {
			t.Errorf("%s : SMS de note : %q (%d parties)", l, s, partiesSms(s))
		}
	}
	// SOS hors navigation : lien de la dernière navigation du bateau.
	sos := uuid(t)
	if code, r := e.appel("PUT", "/alertes-sos/"+sos, nav, alerteSos(bateau, nil, time.Now(), true)); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	d, _, err := e.a.donneesEtDestinatairesSos(t.Context(), sos)
	if err != nil {
		t.Fatal(err)
	}
	if d.navLien != id || d.lien(e.a.cfg.AdressePublique) != base {
		t.Errorf("SOS hors navigation : %q %q", d.navLien, d.lien(e.a.cfg.AdressePublique))
	}
}
