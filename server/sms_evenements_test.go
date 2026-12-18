package main

import (
	"strings"
	"testing"
	"time"
)

// TestSmsEvenementsDuServeur : RG-SMS-11, RG-SMS-12, D-411 : note et
// position envoyée à la main par SMS du serveur pour un abonné, selon les
// préférences par type ; page qui n'ouvre pas de SMS (navigation de
// l'Application web sans téléphone) : sans attendre ; page ou téléphone
// qui déclare : 10 minutes, numéros déclarés exclus ; sans abonnement :
// aucun SMS.
func TestSmsEvenementsDuServeur(t *testing.T) {
	e := nouvelEssai(t)
	o := avecOctopush(t, e)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	for _, c := range []map[string]any{
		{"nom": "Léa", "telephone": "+33 6 11 11 11 11", "inviter": false},
		{"nom": "Paul", "telephone": "06 22 22 22 22", "inviter": false},
	} {
		if code, r := e.appel("POST", "/contacts", nav, c); code != 201 {
			t.Fatalf("ami : %d %v", code, r)
		}
	}
	t0 := time.Now()
	jouer := func(apres time.Duration) {
		t.Helper()
		horloge(e, t0.Add(apres))
		if err := e.a.smsDuServeur(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	demarrer := func(declare bool) string {
		id := uuid(t)
		d := demarrage(bateau, tel, t0, 47, -3)
		d["debut"].(map[string]any)["id"] = uuid(t)
		d["declareSms"] = declare
		horloge(e, t0)
		if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
			t.Fatalf("démarrage : %d %v", code, r)
		}
		e.sql(`UPDATE navigations SET parametres = '{"smsActifs": true, "smsParType": {"notes": true}}' WHERE id = $1`, id)
		return id
	}
	evenement := func(nav0, id, typ string, h time.Duration) string {
		ev := map[string]any{"id": uuid(t), "type": typ, "heureAcquisition": heure(t0.Add(h)), "texte": "Tout va bien à bord"}
		if typ == "position_manuelle" {
			ev = position(ev["id"].(string), t0.Add(h), 3, 47.1, -3.1)
			ev["type"] = "position_manuelle"
		}
		if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+ev["id"].(string), nav0, ev); code != 201 {
			t.Fatalf("%s : %d %v", typ, code, r)
		}
		e.sql("UPDATE evenements SET recu_le = $2 WHERE id = $1", ev["id"], t0.Add(h))
		return ev["id"].(string)
	}

	// Sans abonnement : aucun SMS du serveur.
	sans := demarrer(true)
	evenement(nav, sans, "note", time.Minute)
	jouer(12 * time.Minute)
	if n := o.nombre(); n != 0 {
		t.Fatalf("sans abonnement : %d SMS", n)
	}
	e.sql("UPDATE navigations SET fin_enregistree = now(), sms_fin_traite_le = now() WHERE id = $1", sans)
	e.abonner("nav@exemple.org")

	// Application web sans téléphone : la note part sans attendre ; la
	// position à la main, désactivée par défaut (D-304), ne part pas.
	web := demarrer(false)
	note := evenement(nav, web, "note", 20*time.Minute)
	evenement(nav, web, "position_manuelle", 20*time.Minute)
	e.sql("UPDATE navigations SET appareil_id = NULL, sms_debut_traite_le = now() WHERE id = $1", web)
	jouer(20 * time.Minute)
	l := o.pour("+33622222222")
	if len(l) != 1 || len(o.pour("+33611111111")) != 1 {
		t.Fatalf("note de la page : Paul %d, Léa %d", len(l), len(o.pour("+33611111111")))
	}
	for _, attendu := range []string{"NautiLink Alizé — note à ", "Note : Tout va bien à bord"} {
		if !strings.Contains(l[0], attendu) {
			t.Errorf("SMS de note : %q absent de %q", attendu, l[0])
		}
	}
	jouer(21 * time.Minute)
	if n := o.nombre(); n != 2 {
		t.Fatalf("doublon : %d SMS", n)
	}
	e.sql("UPDATE navigations SET fin_enregistree = now(), sms_fin_traite_le = now() WHERE id = $1", web)

	// Page ou téléphone qui déclare : Léa déclarée ; Paul après 10 minutes.
	decl := demarrer(true)
	e.sql("UPDATE navigations SET sms_debut_traite_le = now() WHERE id = $1", decl)
	note = evenement(nav, decl, "note", 30*time.Minute)
	if code, _ := e.appelBrut("PUT", "/navigations/"+decl+"/sms", nav, []map[string]any{
		{"type": "note", "evenementId": note, "telephone": "+33611111111", "statut": "accepte_pour_envoi"}}); code != 204 {
		t.Fatalf("déclaration : %d", code)
	}
	if code, _ := e.appelBrut("PUT", "/navigations/"+decl+"/sms", nav, []map[string]any{
		{"type": "note", "telephone": "+33611111111", "statut": "accepte_pour_envoi"}}); code != 422 {
		t.Fatalf("note sans evenementId : %d", code)
	}
	jouer(35 * time.Minute)
	if n := o.nombre(); n != 2 {
		t.Fatalf("avant 10 minutes : %d SMS", n)
	}
	jouer(41 * time.Minute)
	if len(o.pour("+33622222222")) != 2 || len(o.pour("+33611111111")) != 1 {
		t.Fatalf("après 10 minutes : Paul %d, Léa %d", len(o.pour("+33622222222")), len(o.pour("+33611111111")))
	}
}
