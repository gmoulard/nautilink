package main

import (
	"strings"
	"testing"
	"time"
)

// retards : e-mails d'alerte de retard reçus (copies comprises).
func (c *courrierEssai) retards() (n int, dernier string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, r := range c.recus {
		if strings.Contains(r.Sujet, "PAN PAN PAN") {
			n++
			dernier = r.Texte
		}
	}
	return n, dernier
}

// TestAlerteDeRetard : RG-NOT-09, D-210, D-217, D-301 (TS-NOT-07) : horloge
// simulée ; rien avant l'échéance plus 10 minutes ; après, une seule alerte
// (ami, même décoché « E-mail », et copie au navigateur) jusqu'à la position suivante ; une position
// reçue repousse l'échéance ; la fin arrête l'alerte.
func TestAlerteDeRetard(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 := time.Now()
	id, code, _ := e.naviguer(nav, bateau, tel, t0, nil) // fréquence 30 minutes
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	jouer := func(apres time.Duration) int {
		t.Helper()
		horloge(e, t0.Add(apres))
		if err := e.a.alertesDeRetard(t.Context()); err != nil {
			t.Fatal(err)
		}
		n, _ := e.courrier.retards()
		return n
	}
	if n := jouer(39 * time.Minute); n != 0 {
		t.Fatalf("alerte avant l'échéance plus 10 minutes : %d", n)
	}
	// Léa décochée « E-mail » : elle reçoit quand même l'alerte (D-301).
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET personnes_alertees = '{}' WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if n := jouer(41 * time.Minute); n != 2 {
		t.Fatalf("alerte : %d e-mails, 2 attendus (ami et copie)", n)
	}
	texte := e.courrier.dernier(t, "lea@exemple.org")
	for _, attendu := range []string{"Appelez d'abord Navigateur", "canal 16 de la VHF ou 196 (CROSS).\n\nBateau : Alizé",
		"Bateau : Alizé", "Personnes à bord : 2", "Dernière position connue", "https://www.google.com/maps?q=47.00000,-3.00000",
		e.lienPublicDe(id)} {
		if !strings.Contains(texte, attendu) {
			t.Errorf("e-mail : %q absent de %q", attendu, texte)
		}
	}
	if !strings.HasPrefix(e.courrier.dernier(t, "nav@exemple.org"), "Copie de l'alerte de retard, envoyée par e-mail à : lea@exemple.org") {
		t.Error("copie au navigateur")
	}
	if n := jouer(80 * time.Minute); n != 2 {
		t.Fatalf("nouvelle alerte sans position : %d", n)
	}
	// Position « GPS non disponible » : ne compte pas.
	sansGps := map[string]any{"id": uuid(t), "type": "position_automatique", "heureAcquisition": heure(t0.Add(85 * time.Minute)),
		"numeroOrdre": 2, "origine": "android"}
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+sansGps["id"].(string), nav, sansGps); code != 201 {
		t.Fatalf("position sans GPS : %d %v", code, r)
	}
	if n := jouer(86 * time.Minute); n != 2 {
		t.Fatalf("alerte après une position sans GPS : %d", n)
	}
	// Position reçue (heure de réception simulée) : nouvelle échéance.
	p := position(uuid(t), t0.Add(90*time.Minute), 3, 47.1, -3.1)
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
		t.Fatalf("position : %d %v", code, r)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE evenements SET recu_le = $2 WHERE id = $1", p["id"], t0.Add(90*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if n := jouer(129 * time.Minute); n != 2 {
		t.Fatalf("alerte avant la nouvelle échéance : %d", n)
	}
	if n := jouer(131 * time.Minute); n != 4 {
		t.Fatalf("alerte après la position suivante : %d", n)
	}
	if _, texte := e.courrier.retards(); !strings.Contains(texte, "47.10000,-3.10000") {
		t.Errorf("dernière position : %q", texte)
	}
	// Fin : plus d'alerte.
	if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(t0.Add(132 * time.Minute))}); code != 200 {
		t.Fatalf("fin : %d", code)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET retard_push_le = NULL WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if n := jouer(300 * time.Minute); n != 4 {
		t.Fatalf("alerte après la fin : %d", n)
	}
}
