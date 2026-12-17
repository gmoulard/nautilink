package main

import (
	"context"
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

// fins : e-mails de fin d'alerte reçus à cette adresse.
func (c *courrierEssai) fins(a string) (textes []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, r := range c.recus {
		if strings.Contains(r.Sujet, "FIN D'ALERTE") && strings.EqualFold(r.A, a) {
			textes = append(textes, r.Texte)
		}
	}
	return textes
}

// jouerRetard : tâches de chaque minute utiles ici, jouées deux fois à cette
// heure : rien ne part en double.
func (e *essai) jouerRetard(t time.Time) {
	e.t.Helper()
	horloge(e, t)
	for range 2 {
		for _, f := range []func(context.Context) error{e.a.alertesDeRetard, e.a.smsDuServeur} {
			if err := f(e.t.Context()); err != nil {
				e.t.Fatal(err)
			}
		}
	}
}

// navigationEnRetard : navigation de l'Application web, alerte de retard
// partie à 61 minutes à Léa (e-mail et SMS) et à l'iPhone d'Anne, qui suit.
func navigationEnRetard(t *testing.T) (e *essai, o *octopushEssai, f *fauxServices, nav, id, anne string, t0 time.Time) {
	t.Helper()
	e = nouvelEssai(t)
	f = brancherServices(t, e)
	o = avecOctopush(t, e)
	var bateau, tel string
	nav, bateau, tel = e.marin("nav@exemple.org", "Navigateur", "Alizé")
	e.abonner("nav@exemple.org") // SMS du serveur (RG-ECO-15)
	anne = e.compte("anne@exemple.org", "Anne")
	e.suivre(nav, anne, "anne@exemple.org", "navigateur", "")
	e.appel("PUT", "/appareils/"+uuid(t), anne, map[string]any{"plateforme": "ios", "jetonPush": "apns-anne"})
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "telephone": "+33611111111", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 = time.Now()
	id, code, r := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	// Téléphone d'une ancienne application : ni début ni fin par SMS du serveur.
	e.jouerRetard(t0.Add(61 * time.Minute))
	if n, _ := e.courrier.retards(); n != 3 || len(o.pour("+33611111111")) != 1 || !strings.Contains(f.corps["POST /3/device/apns-anne"], "Retard — Alizé") {
		t.Fatalf("alerte : %d e-mails, SMS %v, push %q", n, o.pour("+33611111111"), f.corps["POST /3/device/apns-anne"])
	}
	return
}

// TestFinAlerteMemesDestinataires : RG-NOT-09, RG-SMS-11 (TS-NOT-14) : la fin
// d'alerte part à ceux qui ont reçu l'alerte, retirés des amis depuis, et pas
// aux amis ajoutés ensuite.
func TestFinAlerteMemesDestinataires(t *testing.T) {
	e, o, f, nav, id, _, t0 := navigationEnRetard(t)
	// Léa et Anne retirées, Paul et Zoé (Android) ajoutés pendant l'alerte.
	e.sql("UPDATE contacts SET supprime_le = now() WHERE navigateur_id = $1", e.id(nav))
	e.sql("DELETE FROM acces WHERE navigateur_id = $1", e.id(nav))
	e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "email": "paul@exemple.org", "telephone": "+33622222222", "inviter": false})
	zoe := e.compte("zoe@exemple.org", "Zoé")
	e.suivre(nav, zoe, "zoe@exemple.org", "navigateur", "")
	e.appel("PUT", "/appareils/"+uuid(t), zoe, map[string]any{"plateforme": "android", "jetonPush": "fcm-zoe"})
	avant := f.nombre("POST /3/device/apns-anne")
	p := position(uuid(t), t0.Add(62*time.Minute), 2, 47.1, -3.1)
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
		t.Fatalf("position : %d %v", code, r)
	}
	e.sql("UPDATE evenements SET recu_le = $2 WHERE id = $1", p["id"], t0.Add(62*time.Minute))
	e.jouerRetard(t0.Add(63 * time.Minute))
	for a, n := range map[string]int{"lea@exemple.org": 1, "anne@exemple.org": 1, "nav@exemple.org": 1, "paul@exemple.org": 0, "zoe@exemple.org": 0} {
		if l := e.courrier.fins(a); len(l) != n {
			t.Errorf("fin d'alerte à %s : %d e-mails, attendu %d", a, len(l), n)
		}
	}
	if l := o.pour("+33611111111"); len(l) != 2 || !strings.Contains(l[1], "FIN D'ALERTE") {
		t.Errorf("SMS de Léa : %v", l)
	}
	if l := o.pour("+33622222222"); len(l) != 0 {
		t.Errorf("SMS de Paul, ajouté après l'alerte : %v", l)
	}
	if n := f.nombre("POST /3/device/apns-anne") - avant; n != 1 || !strings.Contains(f.corps["POST /3/device/apns-anne"], "Fin d'alerte — Alizé") {
		t.Errorf("fin d'alerte sur l'iPhone d'Anne : %d", n)
	}
	if n := f.nombre("POST /v1/projects/"); n != 0 {
		t.Errorf("téléphone de Zoé, ajoutée après l'alerte : %d notifications", n)
	}
	if e.compter("SELECT count(*) FROM navigations WHERE retard_destinataires IS NOT NULL") != 0 {
		t.Error("destinataires gardés après la fin de l'alerte")
	}
}

// TestFinAlerteSmsNonParti : un numéro qui n'a pas eu le SMS de l'alerte
// (échec d'Octopush) n'a pas celui de la fin.
func TestFinAlerteSmsNonParti(t *testing.T) {
	e, o, _, nav, id, _, t0 := navigationEnRetard(t)
	e.sql("UPDATE sms_serveur SET statut = 'echec' WHERE navigation_id = $1", id)
	if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(t0.Add(62 * time.Minute))}); code != 200 {
		t.Fatalf("fin : %d", code)
	}
	e.jouerRetard(t0.Add(63 * time.Minute))
	if l := o.pour("+33611111111"); len(l) != 1 {
		t.Fatalf("SMS de Léa : %v", l)
	}
	if len(e.courrier.fins("lea@exemple.org")) != 1 {
		t.Fatal("e-mail de fin d'alerte absent")
	}
}

// TestFinAlerteClotureAutomatique : RG-NOT-09, RG-ECO-05, D-348 (TS-NOT-15) :
// une navigation clôturée par épuisement du quota pendant une alerte donne la
// fin d'alerte, une seule fois, sans dire que le navigateur l'a terminée ni
// qu'une position est revenue.
func TestFinAlerteClotureAutomatique(t *testing.T) {
	e, o, f, nav, id, _, t0 := navigationEnRetard(t)
	e.jouerRetard(t0.Add(25 * time.Hour))
	if len(e.courrier.fins("lea@exemple.org")) != 0 {
		t.Fatal("fin d'alerte avant la clôture")
	}
	cloture := t0.Add(26 * time.Hour) // faite par un serveur d'avant D-367
	e.sql("UPDATE navigations SET fin_enregistree = $2, fin = $2, cloture_automatique_le = $2 WHERE id = $1", id, cloture)
	e.jouerRetard(cloture.Add(time.Minute))
	if e.compter("SELECT count(*) FROM navigations WHERE cloture_automatique_le IS NOT NULL") != 1 {
		t.Fatal("navigation non clôturée")
	}
	e.jouerRetard(cloture.Add(2 * time.Minute))
	l, sms := e.courrier.fins("lea@exemple.org"), o.pour("+33611111111")
	if len(l) != 1 || len(e.courrier.fins("anne@exemple.org")) != 1 || len(e.courrier.fins("nav@exemple.org")) != 1 || len(sms) != 2 {
		t.Fatalf("fins d'alerte : Léa %d, SMS %v", len(l), sms)
	}
	for _, x := range []string{l[0], sms[1], f.corps["POST /3/device/apns-anne"]} {
		if !strings.Contains(x, "FIN D'ALERTE : l'alerte de retard est levée, la navigation est terminée.") ||
			strings.Contains(x, "a terminé") || strings.Contains(x, "signal") {
			t.Errorf("texte après une clôture automatique : %q", x)
		}
	}
	// Fin acquise avant la clôture, reçue après : pas de seconde fin d'alerte.
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(cloture.Add(-time.Hour))}); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	e.jouerRetard(cloture.Add(3 * time.Minute))
	if n := len(e.courrier.fins("lea@exemple.org")); n != 1 {
		t.Fatalf("%d fins d'alerte", n)
	}
}

// TestAlerteEnCoursAuDeploiement : migration 45 : une alerte partie avant,
// sans destinataires gardés, donne sa fin aux amis et aux numéros qui ont eu
// le SMS ; une navigation déjà clôturée automatiquement n'en donne pas.
func TestAlerteEnCoursAuDeploiement(t *testing.T) {
	for _, cloturee := range []bool{false, true} {
		e, o, f, nav, id, _, t0 := navigationEnRetard(t)
		if cloturee {
			e.sql("UPDATE navigations SET fin_enregistree = $2, fin = $2, cloture_automatique_le = $2 WHERE id = $1", id, t0.Add(62*time.Minute))
		}
		e.sql("ALTER TABLE navigations DROP COLUMN retard_destinataires")
		if _, err := e.a.b.pool.Exec(t.Context(), migrations[44]); err != nil {
			t.Fatal(err)
		}
		e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "telephone": "+33622222222", "inviter": false})
		avant := f.nombre("POST /3/device/apns-anne")
		attendu := 0
		if !cloturee {
			attendu = 1
			if code, _ := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(t0.Add(62 * time.Minute))}); code != 200 {
				t.Fatalf("fin : %d", code)
			}
			avant++ // notification de fin de navigation
		}
		e.jouerRetard(t0.Add(63 * time.Minute))
		if n, s, p := len(e.courrier.fins("lea@exemple.org")), len(o.pour("+33611111111")), f.nombre("POST /3/device/apns-anne")-avant; n != attendu || s != 1+attendu || p != attendu {
			t.Errorf("clôturée %v : %d e-mails, %d SMS, %d notifications", cloturee, n, s, p)
		}
		if l := o.pour("+33622222222"); len(l) != 0 {
			t.Errorf("SMS de Paul : %v", l)
		}
	}
}
