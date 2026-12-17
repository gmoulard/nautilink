package main

import (
	"testing"
	"time"
)

// API commune avec Fil de Route (A1) : champ « application » sur le bateau,
// la navigation et l'appareil ; sans filtre, une application NautiLink déjà
// installée ne voit rien de Fil de Route (RG-APP-05, RG-APP-08).
func TestApplicationFilDeRoute(t *testing.T) {
	e := nouvelEssai(t)
	j, bateauNL, telNL := e.marin("voyageur@exemple.org", "Voyageur", "Alizé")
	_, bNL := e.appel("GET", "/bateaux/"+bateauNL, j, nil)
	if _, ok := bNL["application"]; ok {
		t.Fatalf("champ application dans une réponse NautiLink : %v", bNL)
	}
	if code, _ := e.appel("POST", "/bateaux", j, map[string]any{"nom": "X", "type": "voilier", "application": "autre"}); code != 422 {
		t.Fatalf("application inconnue : %d", code)
	}
	code, b := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Balade", "type": "moteur", "application": "fil_de_route"})
	if code != 201 || b["application"] != "fil_de_route" {
		t.Fatalf("bateau Fil de Route : %d %v", code, b)
	}
	bateauFR := b["id"].(string)
	telFR := uuid(t)
	if code, ap := e.appel("PUT", "/appareils/"+telFR, j, map[string]any{"plateforme": "ios", "application": "fil_de_route"}); code != 200 ||
		ap["application"] != "fil_de_route" {
		t.Fatalf("appareil Fil de Route : %d %v", code, ap)
	}
	if code, _ := e.appel("PUT", "/bateaux/"+bateauFR+"/telephone", j, map[string]any{"appareilId": telFR}); code != 200 {
		t.Fatalf("association : %d", code)
	}
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	navNL, sortie := uuid(t), uuid(t)
	d1, d2 := demarrage(bateauNL, telNL, t0, 47, -3), demarrage(bateauFR, telFR, t0, 45, 6)
	d1["debut"].(map[string]any)["id"], d2["debut"].(map[string]any)["id"] = uuid(t), uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+navNL, j, d1); code != 201 {
		t.Fatalf("navigation : %d %v", code, r)
	}
	if code, _ := e.appel("PUT", "/navigations/"+sortie, j, d2); code != 201 {
		t.Fatalf("sortie : %d", code)
	}

	// Sans filtre : seulement NautiLink, comme avant.
	if _, l := e.liste("GET", "/bateaux", j, nil); len(l) != 1 || l[0]["id"] != bateauNL {
		t.Fatalf("bateaux sans filtre : %v", l)
	}
	_, r := e.appel("GET", "/navigations", j, nil)
	if l := r["navigations"].([]any); len(l) != 1 || l[0].(map[string]any)["id"] != navNL {
		t.Fatalf("navigations sans filtre : %v", l)
	}
	// Avec le filtre : seulement Fil de Route.
	if _, l := e.liste("GET", "/bateaux?application=fil_de_route", j, nil); len(l) != 1 || l[0]["id"] != bateauFR {
		t.Fatalf("bateaux Fil de Route : %v", l)
	}
	_, r = e.appel("GET", "/navigations?application=fil_de_route", j, nil)
	if l := r["navigations"].([]any); len(l) != 1 || l[0].(map[string]any)["id"] != sortie {
		t.Fatalf("navigations Fil de Route : %v", l)
	}
	if code, _ := e.appel("GET", "/navigations?application=autre", j, nil); code != 422 {
		t.Fatalf("filtre inconnu : %d", code)
	}
}

// Types de sortie de Fil de Route (A2, RG-TYP-02, RG-TYP-03, RG-TYP-06).
func TestTypesDeSortie(t *testing.T) {
	e := nouvelEssai(t)
	j, _, _ := e.marin("voyageuse@exemple.org", "Voyageuse", "Alizé")
	fr := func(nom string) map[string]any {
		code, b := e.appel("POST", "/bateaux", j, map[string]any{"nom": nom, "application": "fil_de_route"})
		if code != 201 {
			t.Fatalf("type %q : %d %v", nom, code, b)
		}
		return b
	}
	velo := fr("Vélo")
	moto := fr("Moto")
	if b := fr("  moto "); b["id"] != moto["id"] {
		t.Fatalf("« Moto » et « moto » font deux types : %v", b)
	}
	if b := fr("velo"); b["id"] != velo["id"] {
		t.Fatal("accents non ignorés")
	}
	if code, _ := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Un nom beaucoup trop long", "application": "fil_de_route"}); code != 422 {
		t.Fatalf("nom trop long : %d", code)
	}
	// Le dernier ajouté d'abord, puis le dernier utilisé.
	_, l := e.liste("GET", "/bateaux?application=fil_de_route", j, nil)
	if len(l) != 2 || l[0]["id"] != moto["id"] {
		t.Fatalf("ordre après ajout : %v", l)
	}
	tel := uuid(t)
	e.appel("PUT", "/appareils/"+tel, j, map[string]any{"plateforme": "android", "application": "fil_de_route"})
	e.appel("PUT", "/bateaux/"+velo["id"].(string)+"/telephone", j, map[string]any{"appareilId": tel})
	d := demarrage(velo["id"].(string), tel, time.Now().Add(time.Second).Truncate(time.Second), 45, 6)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+uuid(t), j, d); code != 201 {
		t.Fatalf("sortie : %d %v", code, r)
	}
	if _, l = e.liste("GET", "/bateaux?application=fil_de_route", j, nil); l[0]["id"] != velo["id"] {
		t.Fatalf("ordre après une sortie : %v", l)
	}
	// Retrait : masqué, jamais supprimé quand il a des sorties.
	if code, r := e.appel("DELETE", "/bateaux/"+velo["id"].(string)+"?avecNavigations=true", j, nil); code != 409 {
		t.Fatalf("suppression d'un type utilisé : %d %v", code, r)
	}
	if code, b := e.appel("PATCH", "/bateaux/"+velo["id"].(string), j, map[string]any{"masque": true}); code != 200 || b["masque"] != true {
		t.Fatalf("retrait : %d %v", code, b)
	}
	_, r := e.appel("GET", "/navigations?application=fil_de_route", j, nil)
	if len(r["navigations"].([]any)) != 1 {
		t.Fatal("sortie perdue au retrait du type")
	}
	if b := fr("VÉLO"); b["id"] != velo["id"] || b["masque"] != nil {
		t.Fatalf("type retiré puis ajouté de nouveau : %v", b)
	}
}

// Altitude des positions (A9, TODO-4.7 de Fil de Route) : gardée et rendue
// au journal ; impossible, elle est ignorée et la position gardée ; absente
// des positions qui n'en ont pas (NautiLink inchangé).
func TestAltitudePositions(t *testing.T) {
	e := nouvelEssai(t)
	j, bateau, tel := e.marin("alti@exemple.org", "Voyageur", "Balade")
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	id := uuid(t)
	d := demarrage(bateau, tel, t0, 45.9, 6.8)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, j, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	altitudes := map[string]any{}
	for i, a := range []any{1234.5, 20000.0, nil} {
		p := position(uuid(t), t0.Add(time.Duration(i+1)*time.Minute), i+2, 45.9, 6.8)
		if a != nil {
			p["position"].(map[string]any)["altitudeMetres"] = a
		}
		if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), j, p); code != 201 {
			t.Fatalf("position %d : %d %v", i, code, r)
		}
		altitudes[p["id"].(string)] = a
	}
	_, r := e.appel("GET", "/navigations/"+id+"/evenements", j, nil)
	vus := 0
	for _, x := range r["evenements"].([]any) {
		ev := x.(map[string]any)
		attendu, ok := altitudes[ev["id"].(string)]
		if !ok {
			continue
		}
		vus++
		alt, present := ev["position"].(map[string]any)["altitudeMetres"]
		switch {
		case attendu == 1234.5 && alt != 1234.5:
			t.Fatalf("altitude gardée : %v", ev)
		case attendu != 1234.5 && present:
			t.Fatalf("altitude impossible ou absente rendue : %v", ev)
		}
	}
	if vus != 3 {
		t.Fatalf("positions au journal : %d sur 3 (%v)", vus, r)
	}
}

// « Tout va bien » (A3, RG-SOR-05 de Fil de Route) : accepté dans une sortie,
// refusé dans une navigation de NautiLink ; notification désactivable par
// l'ami (profil push.toutVaBien, vrai par défaut).
func TestToutVaBien(t *testing.T) {
	e := nouvelEssai(t)
	j, bateauNL, telNL := e.marin("tvb@exemple.org", "Voyageur", "Alizé")
	_, b := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Vélo", "application": "fil_de_route"})
	bateauFR := b["id"].(string)
	telFR := uuid(t)
	e.appel("PUT", "/appareils/"+telFR, j, map[string]any{"plateforme": "android", "application": "fil_de_route"})
	if code, _ := e.appel("PUT", "/bateaux/"+bateauFR+"/telephone", j, map[string]any{"appareilId": telFR}); code != 200 {
		t.Fatalf("association : %d", code)
	}
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	navNL, sortie := uuid(t), uuid(t)
	d1, d2 := demarrage(bateauNL, telNL, t0, 47, -3), demarrage(bateauFR, telFR, t0, 45, 6)
	d1["debut"].(map[string]any)["id"], d2["debut"].(map[string]any)["id"] = uuid(t), uuid(t)
	e.appel("PUT", "/navigations/"+navNL, j, d1)
	if code, r := e.appel("PUT", "/navigations/"+sortie, j, d2); code != 201 {
		t.Fatalf("sortie : %d %v", code, r)
	}
	tvb := position(uuid(t), t0.Add(10*time.Minute), 2, 45.1, 6.1)
	tvb["type"] = "tout_va_bien"
	if code, r := e.appel("PUT", "/navigations/"+sortie+"/evenements/"+tvb["id"].(string), j, tvb); code != 201 || r["type"] != "tout_va_bien" {
		t.Fatalf("tout va bien : %d %v", code, r)
	}
	if code, _ := e.appel("PUT", "/navigations/"+sortie+"/evenements/"+tvb["id"].(string), j, tvb); code != 200 {
		t.Fatalf("tout va bien renvoyé : %d", code)
	}
	tvb["id"] = uuid(t)
	if code, _ := e.appel("PUT", "/navigations/"+navNL+"/evenements/"+tvb["id"].(string), j, tvb); code != 422 {
		t.Fatalf("tout va bien dans une navigation : %d", code)
	}
	_, p := e.appel("GET", "/compte", j, nil)
	if p["push"].(map[string]any)["toutVaBien"] != true {
		t.Fatalf("push.toutVaBien par défaut : %v", p["push"])
	}
	_, p = e.appel("PATCH", "/compte", j, map[string]any{"push": map[string]any{"toutVaBien": false}})
	if p["push"].(map[string]any)["toutVaBien"] != false || p["push"].(map[string]any)["photo"] != true {
		t.Fatalf("push.toutVaBien coupé : %v", p["push"])
	}
}
