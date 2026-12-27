package main

import (
	"testing"
	"time"
)

// TestSosAvantLeDemarrage : avec PostgreSQL : une navigation démarrée sans
// réseau, puis un SOS : l'alerte, envoyée avant le démarrage, est enregistrée
// et ses e-mails partent ; elle est rattachée à la navigation à son démarrage
// (RG-SOS-25).
func TestSosAvantLeDemarrage(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Paul", "Alizé")
	id, alerte := uuid(t), uuid(t)
	h := time.Now().Add(-time.Hour).Truncate(time.Second)
	sos := map[string]any{"bateauId": bateau, "navigationId": id, "appareilId": tel,
		"heureDeclenchement": h.Add(10 * time.Minute).Format(time.RFC3339), "naturePosition": "actuelle",
		"position": map[string]any{"latitude": 47.5, "longitude": -3.1, "heureAcquisition": h.Format(time.RFC3339)}}
	// Sans bateau indiqué, ou avec celui d'un autre compte : refusée.
	autre := e.compte("autre@exemple.org", "Autre")
	e.verifier("autre@exemple.org")
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), autre, sos); code != 403 {
		t.Fatalf("bateau d'un autre compte : %d %v", code, r)
	}
	for i, attendu := range []int{201, 200} {
		if code, r := e.appel("PUT", "/alertes-sos/"+alerte, nav, sos); code != attendu {
			t.Fatalf("alerte, envoi %d : %d %v", i+1, code, r)
		}
	}
	d := demarrage(bateau, tel, h, 47.5, -3.1)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	_, l := e.liste("GET", "/alertes-sos?navigationId="+id, nav, nil)
	if len(l) != 1 || l[0]["id"] != alerte {
		t.Fatalf("alerte non rattachée : %v", l)
	}
	if e.compter("SELECT count(*) FROM evenements WHERE navigation_id = $1 AND type = 'sos'", id) != 1 {
		t.Fatal("SOS absent du journal de bord")
	}
}
