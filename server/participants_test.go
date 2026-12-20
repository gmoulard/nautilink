package main

import (
	"testing"
	"time"
)

// Aventure à plusieurs (RG-GRP-01 à RG-GRP-03) : un ami ajouté écrit dans la
// navigation, ses lignes portent son nom, chacun ne modifie que les siennes ;
// un inconnu n'est pas ajouté ; les lignes d'un compte supprimé disparaissent.
func TestAventureAPlusieurs(t *testing.T) {
	e := nouvelEssai(t)
	j, bateau, tel := e.marin("groupe-a@exemple.org", "Guillaume", "Balade")
	lea := e.compte("groupe-b@exemple.org", "Léa")
	e.verifier("groupe-b@exemple.org")
	inconnu := e.compte("groupe-c@exemple.org", "Zoé")
	e.sql("INSERT INTO acces (navigateur_id, ami_id, perimetre) VALUES ($1, $2, 'navigateur')", e.id(j), e.id(lea))
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	nav := uuid(t)
	d := demarrage(bateau, tel, t0, 45.9, 6.8)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+nav, j, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	if code, _ := e.appel("PUT", "/navigations/"+nav+"/participants/"+e.id(inconnu), j, nil); code != 403 {
		t.Fatalf("ajout d'un non-ami : %d", code)
	}
	if code, r := e.appel("PUT", "/navigations/"+nav+"/participants/"+e.id(lea), j, nil); code != 201 {
		t.Fatalf("ajout : %d %v", code, r)
	}
	note := func(jeton, texte string) (int, string) {
		id := uuid(t)
		code, _ := e.appel("PUT", "/navigations/"+nav+"/evenements/"+id, jeton, map[string]any{
			"id": id, "type": "note", "heureAcquisition": t0.Add(time.Minute).Format(time.RFC3339), "texte": texte})
		return code, id
	}
	if code, _ := note(inconnu, "intrus"); code != 404 {
		t.Fatalf("note d'un inconnu : %d", code)
	}
	c1, noteLea := note(lea, "Photo de la descente")
	c2, noteJ := note(j, "On repart")
	if c1 != 201 || c2 != 201 {
		t.Fatalf("notes : %d %d", c1, c2)
	}
	_, r := e.appel("GET", "/navigations/"+nav+"/evenements", lea, nil)
	vus := 0
	for _, x := range r["evenements"].([]any) {
		ev := x.(map[string]any)
		switch ev["id"] {
		case noteLea:
			vus++
			if ev["auteur"] != "Léa" {
				t.Fatalf("auteur de la ligne de Léa : %v", ev)
			}
		case noteJ:
			vus++
			if _, ok := ev["auteur"]; ok {
				t.Fatalf("ligne du navigateur sans auteur : %v", ev)
			}
		}
	}
	if vus != 2 {
		t.Fatalf("lignes vues : %d sur 2", vus)
	}
	if code, _ := e.appel("DELETE", "/navigations/"+nav+"/evenements/"+noteJ, lea, nil); code != 403 {
		t.Fatalf("Léa retire la ligne du navigateur : %d", code)
	}
	if code, _ := e.appel("DELETE", "/navigations/"+nav+"/evenements/"+noteLea, j, nil); code != 403 {
		t.Fatalf("le navigateur retire la ligne de Léa : %d", code)
	}
	if code, _ := e.appel("DELETE", "/navigations/"+nav+"/evenements/"+noteLea, lea, nil); code != 204 {
		t.Fatalf("Léa retire sa ligne : %d", code)
	}
	if code, _ := e.appel("DELETE", "/navigations/"+nav+"/participants/"+e.id(lea), inconnu, nil); code != 404 {
		t.Fatalf("retrait par un inconnu : %d", code)
	}
	if code, _ := e.appel("DELETE", "/navigations/"+nav+"/participants/"+e.id(lea), lea, nil); code != 204 {
		t.Fatalf("Léa quitte : %d", code)
	}
	// Léa reste une amie : 403, comme tout ami qui écrit (TestNavigationComplete).
	if code, _ := note(lea, "après"); code != 403 {
		t.Fatalf("note après départ : %d", code)
	}
}
