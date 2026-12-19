package main

import (
	"strings"
	"testing"
	"time"
)

// TestAlerteSortie : API commune avec Roadlink (A4, A5) : délai sans
// position choisi au départ, aucune alerte veille coupée, messages sans
// mot de la mer ; délai refusé hors de 15 minutes à 12 heures.
func TestAlerteSortie(t *testing.T) {
	e := nouvelEssai(t)
	j, _, _ := e.marin("voyageur@exemple.org", "Voyageur", "Alizé")
	if code, r := e.appel("POST", "/contacts", j, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	code, b := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Vélo", "application": "fil_de_route"})
	if code != 201 {
		t.Fatalf("type : %d %v", code, b)
	}
	tel := uuid(t)
	if code, _ := e.appel("PUT", "/appareils/"+tel, j, map[string]any{"plateforme": "ios", "application": "fil_de_route"}); code != 200 {
		t.Fatalf("appareil : %d", code)
	}
	if code, _ := e.appel("PUT", "/bateaux/"+b["id"].(string)+"/telephone", j, map[string]any{"appareilId": tel}); code != 200 {
		t.Fatalf("association : %d", code)
	}
	t0 := time.Now().Truncate(time.Second)
	partir := func(champs map[string]any) (string, int) {
		d := demarrage(b["id"].(string), tel, t0, 45, 6)
		d["debut"].(map[string]any)["id"] = uuid(t)
		for k, v := range champs {
			d[k] = v
		}
		id := uuid(t)
		code, _ := e.appel("PUT", "/navigations/"+id, j, d)
		return id, code
	}
	for _, m := range []int{0, 10, 20, 735} {
		if _, code := partir(map[string]any{"delaiSansPointMinutes": m}); code != 422 {
			t.Errorf("délai %d : %d", m, code)
		}
	}
	id, code := partir(map[string]any{"delaiSansPointMinutes": 30})
	if code != 201 {
		t.Fatalf("sortie : %d", code)
	}
	alertes := func() (n int, texte string) {
		e.courrier.mu.Lock()
		defer e.courrier.mu.Unlock()
		for _, r := range e.courrier.recus {
			if r.A == "lea@exemple.org" && strings.Contains(r.Sujet, "AUCUNE POSITION") {
				n++
				texte = r.Sujet + "\n" + r.Texte
			}
		}
		return
	}
	jouer := func(minutes int) {
		t.Helper()
		horloge(e, t0.Add(time.Duration(minutes)*time.Minute))
		if err := e.a.alertesDeRetard(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	jouer(29)
	if n, _ := alertes(); n != 0 {
		t.Fatalf("alerte avant le délai : %d", n)
	}
	jouer(31)
	n, texte := alertes()
	if n != 1 {
		t.Fatalf("alerte après le délai : %d", n)
	}
	for _, attendu := range []string{"Aucune position de Voyageur depuis", "C'est fréquent dans une zone sans réseau.",
		"Appelez Voyageur", "appelez le 112", "Type de sortie : Vélo"} {
		if !strings.Contains(texte, attendu) {
			t.Errorf("%q absent de %q", attendu, texte)
		}
	}
	for _, marin := range []string{"PAN", "VHF", "CROSS", "Bateau", "bord", "SOS", "retard"} {
		if strings.Contains(texte, marin) {
			t.Errorf("%q dans l'alerte d'une sortie : %q", marin, texte)
		}
	}
	jouer(90)
	if n, _ := alertes(); n != 1 {
		t.Fatalf("une seule alerte : %d", n)
	}
	// Veille coupée : aucune alerte.
	e.sql("UPDATE navigations SET fin_enregistree = now(), fin = now() WHERE id = $1", id)
	id2, code := partir(map[string]any{"veille": false})
	if code != 201 {
		t.Fatalf("sortie sans veille : %d", code)
	}
	var veille bool
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT veille FROM navigations WHERE id = $1", id2).Scan(&veille); err != nil || veille {
		t.Fatalf("veille : %v %v", veille, err)
	}
	avant, _ := alertes()
	jouer(300)
	if n, _ := alertes(); n != avant {
		t.Fatalf("alerte veille coupée : %d puis %d", avant, n)
	}
}

// TestSosSortie : SOS d'une sortie de Roadlink (A5, RG-SOS-03 de Roadlink) :
// nom et téléphone du voyageur, type de sortie, position, conduite à tenir
// à terre ; ni bateau, ni VHF, ni CROSS, ni Mayday.
func TestSosSortie(t *testing.T) {
	p := "Chute"
	d := donneesSos{navigateur: "Voyageur", telNav: "+33600000000", lng: "fr",
		bateau: bateauJSON{Nom: "Vélo", Application: appFilDeRoute},
		al: alerteSosJSON{HeureDeclenchement: time.Now(), ProblemeRencontre: &p,
			Position: &positionJSON{Latitude: 45, Longitude: 6, HeureAcquisition: time.Now()}}}
	_, texte := texteSos(d, "")
	textes := []string{texte, texteSmsSos(d, "")}
	for _, x := range textes {
		for _, attendu := range []string{"Voyageur", "+33600000000", "Vélo", "Chute", "45.00000,6.00000", "appelez le 112"} {
			if !strings.Contains(x, attendu) {
				t.Errorf("%q absent de %q", attendu, x)
			}
		}
		for _, marin := range []string{"VHF", "CROSS", "Mayday", "bateau", "Bateau", "bord"} {
			if strings.Contains(x, marin) {
				t.Errorf("%q dans le SOS d'une sortie : %q", marin, x)
			}
		}
	}
	d.bateau.Application = ""
	if _, texte := texteSos(d, ""); !strings.Contains(texte, "CROSS") {
		t.Errorf("SOS NautiLink changé : %q", texte)
	}
}
