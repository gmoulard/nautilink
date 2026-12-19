package main

import (
	"strings"
	"testing"
	"time"
)

// TestAlerteSansReponse : RG-VEI-03, RG-VEI-05, RG-VEI-06 de Roadlink : le
// téléphone d'une sortie envoie « ne_repond_pas » ; tous les amis reçoivent
// « ne répond pas depuis <heure> » ; « tout_va_bien » envoie la fin d'alerte ;
// refusé dans une navigation de NautiLink.
func TestAlerteSansReponse(t *testing.T) {
	e := nouvelEssai(t)
	j, bateauNL, telNL := e.marin("snr@exemple.org", "Voyageur", "Alizé")
	e.appel("POST", "/contacts", j, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	_, b := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Vélo", "application": "fil_de_route"})
	bateauFR := b["id"].(string)
	telFR := uuid(t)
	e.appel("PUT", "/appareils/"+telFR, j, map[string]any{"plateforme": "android", "application": "fil_de_route"})
	e.appel("PUT", "/bateaux/"+bateauFR+"/telephone", j, map[string]any{"appareilId": telFR})
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	navNL, sortie := uuid(t), uuid(t)
	d1, d2 := demarrage(bateauNL, telNL, t0, 47, -3), demarrage(bateauFR, telFR, t0, 45, 6)
	d1["debut"].(map[string]any)["id"], d2["debut"].(map[string]any)["id"] = uuid(t), uuid(t)
	e.appel("PUT", "/navigations/"+navNL, j, d1)
	if code, r := e.appel("PUT", "/navigations/"+sortie, j, d2); code != 201 {
		t.Fatalf("sortie : %d %v", code, r)
	}
	envoyer := func(nav, typ string, minutes int) int {
		p := position(uuid(t), t0.Add(time.Duration(minutes)*time.Minute), minutes+10, 45.1, 6.1)
		p["type"] = typ
		code, _ := e.appel("PUT", "/navigations/"+nav+"/evenements/"+p["id"].(string), j, p)
		return code
	}
	if code := envoyer(navNL, "ne_repond_pas", 30); code != 422 {
		t.Fatalf("ne_repond_pas dans une navigation : %d", code)
	}
	if code := envoyer(sortie, "ne_repond_pas", 30); code != 201 {
		t.Fatalf("ne_repond_pas : %d", code)
	}
	texte := e.courrier.dernier(t, "lea@exemple.org")
	if !strings.Contains(texte, "ne répond pas depuis") {
		t.Fatalf("alerte : %q", texte)
	}
	if code := envoyer(sortie, "tout_va_bien", 35); code != 201 {
		t.Fatalf("tout_va_bien : %d", code)
	}
	horloge(e, time.Now().Add(time.Minute))
	if err := e.a.alertesDeRetard(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n, fin := e.courrier.finsAlerte(); n == 0 || !strings.Contains(fin, "a répondu") {
		t.Fatalf("fin d'alerte : %d %q", n, fin)
	}
}
