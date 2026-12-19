package main

import (
	"strings"
	"testing"
	"time"
)

// sortieTerminee : sortie de Roadlink terminée, pour les essais du lot 23.
func (e *essai) sortieTerminee(t *testing.T, j string, fin time.Time) string {
	t.Helper()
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
	t0 := fin.Add(-time.Hour)
	d := demarrage(b["id"].(string), tel, t0, 45, 6)
	d["debut"].(map[string]any)["id"] = uuid(t)
	id := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, j, d); code != 201 {
		t.Fatalf("sortie : %d %v", code, r)
	}
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", j, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(fin)}); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	return id
}

// TestCorrectionArretOublie : lien public réglé par PATCH et ligne
// « Corrigée : arrêt oublié jusqu'à <heure> » (lot 23, ajouts compatibles).
func TestCorrectionArretOublie(t *testing.T) {
	e := nouvelEssai(t)
	j, _, _ := e.marin("voyageur@exemple.org", "Voyageur", "Alizé")
	fin := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	id := e.sortieTerminee(t, j, fin)
	if code, r := e.appel("PATCH", "/navigations/"+id, j, map[string]any{"lienPublic": "oui"}); code != 422 {
		t.Fatalf("lienPublic invalide : %d %v", code, r)
	}
	if code, r := e.appel("PATCH", "/navigations/"+id, j, map[string]any{"lienPublic": false}); code != 200 || r["lienPublic"] != nil {
		t.Fatalf("lien désactivé : %d %v", code, r)
	}
	nouvelle := fin.Add(-30 * time.Minute)
	code, r := e.appel("PATCH", "/navigations/"+id, j, map[string]any{"fin": heure(nouvelle)})
	if code != 200 {
		t.Fatalf("fin corrigée : %d %v", code, r)
	}
	_, l := e.appel("GET", "/navigations/"+id+"/evenements", j, nil)
	trouve := false
	for _, ev := range l["evenements"].([]any) {
		if x, _ := ev.(map[string]any)["texte"].(string); strings.HasPrefix(x, "Corrigée : arrêt oublié jusqu'à ") {
			trouve = true
		}
	}
	if !trouve {
		t.Fatalf("ligne de correction absente : %v", l)
	}
}
