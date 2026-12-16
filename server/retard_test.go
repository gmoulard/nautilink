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

// finsAlerte : e-mails de fin d'alerte reçus (copies comprises).
func (c *courrierEssai) finsAlerte() (n int, dernier string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, r := range c.recus {
		if strings.Contains(r.Sujet, "FIN D'ALERTE") {
			n++
			dernier = r.Texte
		}
	}
	return n, dernier
}

// TestAlerteDeRetard : RG-NOT-09, D-301, D-343 (TS-NOT-07, TS-NOT-13) :
// horloge simulée ; alerte après une heure sans position, une seule (ami,
// même décoché « E-mail », et copie au navigateur) ; au retour du signal,
// un message de fin d'alerte aux mêmes, une seule fois ; nouvelle alerte
// possible ensuite ; la fin de la navigation lève l'alerte.
func TestAlerteDeRetard(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 := time.Now()
	id, code, _ := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	// Léa décochée « E-mail » : elle reçoit quand même l'alerte (D-301).
	e.sql("UPDATE navigations SET personnes_alertees = '{}' WHERE id = $1", id)
	jouer := func(minutes, alertes, fins int) {
		t.Helper()
		horloge(e, t0.Add(time.Duration(minutes)*time.Minute))
		if err := e.a.alertesDeRetard(t.Context()); err != nil {
			t.Fatal(err)
		}
		a, _ := e.courrier.retards()
		f, _ := e.courrier.finsAlerte()
		if a != alertes || f != fins {
			t.Fatalf("à %d minutes : %d alertes et %d fins d'alerte, attendu %d et %d", minutes, a, f, alertes, fins)
		}
	}
	// Position reçue à la minute m (heure de réception simulée).
	recevoir := func(m, ordre int, gps bool) {
		t.Helper()
		p := position(uuid(t), t0.Add(time.Duration(m)*time.Minute), ordre, 47.1, -3.1)
		if !gps {
			delete(p, "position")
		}
		if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
			t.Fatalf("position : %d %v", code, r)
		}
		e.sql("UPDATE evenements SET recu_le = $2 WHERE id = $1", p["id"], t0.Add(time.Duration(m)*time.Minute))
	}
	jouer(59, 0, 0)
	jouer(61, 2, 0)
	texte := e.courrier.dernier(t, "lea@exemple.org")
	for _, attendu := range []string{"Appelez d'abord Navigateur", "canal 16 de la VHF ou 196 (CROSS).\n\nBateau : Alizé",
		"Personnes à bord : 2", "Dernière position connue", "https://www.google.com/maps?q=47.00000,-3.00000", e.lienPublicDe(id)} {
		if !strings.Contains(texte, attendu) {
			t.Errorf("e-mail : %q absent de %q", attendu, texte)
		}
	}
	if !strings.HasPrefix(e.courrier.dernier(t, "nav@exemple.org"), "Copie de l'alerte de retard, envoyée par e-mail à : lea@exemple.org") {
		t.Error("copie au navigateur")
	}
	jouer(125, 2, 0) // une seule alerte
	recevoir(130, 2, false)
	jouer(131, 2, 0) // « GPS non disponible » : ne compte pas
	recevoir(135, 3, true)
	jouer(136, 2, 2) // signal revenu : Léa et la copie
	texte = e.courrier.dernier(t, "lea@exemple.org")
	for _, attendu := range []string{"FIN D'ALERTE : l'alerte de retard est levée, le signal est revenu et Navigateur a renvoyé sa position (position de ",
		"47.10000,-3.10000", "Bateau : Alizé", e.lienPublicDe(id)} {
		if !strings.Contains(texte, attendu) {
			t.Errorf("fin d'alerte : %q absent de %q", attendu, texte)
		}
	}
	if strings.Contains(texte, "CROSS") {
		t.Error("fin d'alerte : procédure d'urgence encore présente")
	}
	recevoir(140, 4, true)
	jouer(141, 2, 2) // une seule fin d'alerte
	jouer(199, 2, 2)
	jouer(201, 4, 2) // de nouveau une heure sans position
	// Fin sans position : l'alerte est levée aussi, puis plus rien.
	if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(t0.Add(205 * time.Minute))}); code != 200 {
		t.Fatalf("fin : %d", code)
	}
	jouer(206, 4, 4)
	if _, texte := e.courrier.finsAlerte(); !strings.Contains(texte, "Navigateur a terminé la navigation.") {
		t.Errorf("fin de navigation : %q", texte)
	}
	e.sql("UPDATE navigations SET retard_push_le = NULL WHERE id = $1", id)
	jouer(400, 4, 4)
}

func (e *essai) sql(requete string, args ...any) {
	e.t.Helper()
	if _, err := e.a.b.pool.Exec(e.t.Context(), requete, args...); err != nil {
		e.t.Fatal(err)
	}
}
