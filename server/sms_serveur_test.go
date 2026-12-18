package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// octopushEssai : faux service Octopush ; garde chaque SMS reçu.
type octopushEssai struct {
	mu    sync.Mutex
	recus []map[string]any
	refus bool
}

func (o *octopushEssai) nombre() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.recus)
}

// pour : SMS reçus par ce numéro.
func (o *octopushEssai) pour(numero string) []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	var l []string
	for _, r := range o.recus {
		dests, _ := r["recipients"].([]any)
		for _, d := range dests {
			if m, _ := d.(map[string]any); m["phone_number"] == numero {
				l = append(l, r["text"].(string))
			}
		}
	}
	return l
}

func avecOctopush(t *testing.T, e *essai) *octopushEssai {
	o := &octopushEssai{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sms-campaign/send" || r.Header.Get("api-login") != "nav@octopush.test" || r.Header.Get("api-key") != "cle" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		o.mu.Lock()
		refus := o.refus
		if !refus {
			o.recus = append(o.recus, m)
		}
		o.mu.Unlock()
		if refus {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":104,"message":"Not enough credit"}`))
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"sms_ticket":"sms_essai","number_of_contacts":1,"total_cost":0.05}`))
	}))
	t.Cleanup(srv.Close)
	e.a.cfg.OctopushLogin, e.a.cfg.OctopushCle, e.a.cfg.OctopushExpediteur = "nav@octopush.test", "cle", "NautiLink"
	e.a.cfg.OctopushAdresse, e.a.cfg.OctopushJetonRappel = srv.URL, "jeton-essai"
	return o
}

// TestSmsDuServeur : RG-SMS-11 à RG-SMS-14, D-313 : le serveur envoie par
// Octopush les SMS que le téléphone n'a pas déclarés, après 10 minutes
// (début, fin) ; le SOS sans attendre à tous, déclarés compris, et en copie
// au navigateur (D-411) ; rien pour une ancienne application hors SOS ;
// alerte de retard par SMS ; plafond de 20 par navigation hors SOS ;
// accusé de réception.
func TestSmsDuServeur(t *testing.T) {
	e := nouvelEssai(t)
	o := avecOctopush(t, e)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	e.abonner("nav@exemple.org")
	for _, c := range []map[string]any{
		{"nom": "Léa", "telephone": "+33 6 11 11 11 11", "inviter": false},
		{"nom": "Paul", "telephone": "06 22 22 22 22", "inviter": false},
		{"nom": "Zoé", "email": "zoe@exemple.org", "inviter": false},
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

	// Ancienne application (sans declareSms) : rien, même après 10 minutes.
	ancienne := uuid(t)
	d := demarrage(bateau, tel, t0, 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+ancienne, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	jouer(11 * time.Minute)
	if n := o.nombre(); n != 0 {
		t.Fatalf("ancienne application : %d SMS du serveur", n)
	}
	if code, r := e.appel("PUT", "/navigations/"+ancienne+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(t0.Add(11 * time.Minute))}); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}

	// Nouvelle application : Léa déclarée, Paul non.
	id := uuid(t)
	d = demarrage(bateau, tel, t0, 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	d["declareSms"] = true
	horloge(e, t0)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	if code, _ := e.appelBrut("PUT", "/navigations/"+id+"/sms", nav, []map[string]any{
		{"type": "debut", "telephone": "+33611111111", "statut": "accepte_pour_envoi"}}); code != 204 {
		t.Fatalf("déclaration : %d", code)
	}
	if code, _ := e.appelBrut("PUT", "/navigations/"+id+"/sms", nav, []map[string]any{
		{"type": "milieu", "telephone": "+33611111111", "statut": "accepte_pour_envoi"}}); code != 422 {
		t.Fatalf("type invalide : %d", code)
	}
	jouer(5 * time.Minute)
	if n := o.nombre(); n != 0 {
		t.Fatalf("avant 10 minutes : %d SMS", n)
	}
	jouer(11 * time.Minute)
	if l := o.pour("+33611111111"); len(l) != 0 {
		t.Fatalf("Léa, déclarée : %v", l)
	}
	l := o.pour("+33622222222")
	if len(l) != 1 {
		t.Fatalf("Paul : %d SMS de début", len(l))
	}
	for _, attendu := range []string{"NautiLink Alizé — début de navigation à", "Destination : Glénan.", "https://www.google.com/maps?q=47.00000,-3.00000", e.lienPublicDe(id)} {
		if !strings.Contains(l[0], attendu) {
			t.Errorf("SMS de début : %q absent de %q", attendu, l[0])
		}
	}
	jouer(12 * time.Minute)
	if n := o.nombre(); n != 1 {
		t.Fatalf("second passage : %d SMS (doublon)", n)
	}

	// SOS d'un téléphone qui déclare : Léa déclarée, SMS du serveur tout de
	// suite à Léa, à Paul et en copie au navigateur (D-411).
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE utilisateurs SET telephone = '+33699999999' WHERE email = 'nav@exemple.org'"); err != nil {
		t.Fatal(err)
	}
	sos := uuid(t)
	al := alerteSos(bateau, id, t0.Add(20*time.Minute), true)
	al["appareilId"], al["declareSms"] = tel, true
	horloge(e, t0.Add(20*time.Minute))
	if code, r := e.appel("PUT", "/alertes-sos/"+sos, nav, al); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	if code, _ := e.appelBrut("PUT", "/alertes-sos/"+sos+"/sms", nav, []map[string]any{
		{"telephone": "+33 6 11 11 11 11", "rang": 1, "statut": "accepte_pour_envoi", "essais": 1}}); code != 204 {
		t.Fatalf("statuts SOS : %d", code)
	}
	jouer(20 * time.Minute)
	l = o.pour("+33622222222")
	if len(l) != 2 || len(o.pour("+33611111111")) != 1 || len(o.pour("+33699999999")) != 1 {
		t.Fatalf("SOS : Paul %d, Léa %d, navigateur %d", len(l), len(o.pour("+33611111111")), len(o.pour("+33699999999")))
	}
	jouer(21 * time.Minute)
	if n := len(o.pour("+33622222222")); n != 2 {
		t.Fatalf("SOS renvoyé : %d", n)
	}
	for _, attendu := range []string{"SOS Alizé", "Problème : Voie d'eau.", "Appelez d'abord Navigateur", "(suite). Port d'attache"} {
		if !strings.Contains(l[1], attendu) {
			t.Errorf("SMS SOS : %q absent de %q", attendu, l[1])
		}
	}

	// Alerte de retard : aux deux amis qui ont un numéro.
	n0 := o.nombre()
	horloge(e, t0.Add(65*time.Minute))
	if err := e.a.alertesDeRetard(t.Context()); err != nil {
		t.Fatal(err)
	}
	jouer(65 * time.Minute)
	if n := o.nombre() - n0; n != 2 {
		t.Fatalf("retard : %d SMS, 2 attendus", n)
	}
	if l := o.pour("+33611111111"); len(l) != 2 || !strings.HasPrefix(l[1], "PAN PAN PAN NautiLink Alizé : aucune position de Navigateur depuis") {
		t.Fatalf("SMS de retard : %v", l)
	}
	// Signal revenu : fin d'alerte par SMS aux mêmes (D-343).
	p := position(uuid(t), t0.Add(66*time.Minute), 9, 47.2, -3.2)
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
		t.Fatalf("position : %d %v", code, r)
	}
	e.sql("UPDATE evenements SET recu_le = $2 WHERE id = $1", p["id"], t0.Add(66*time.Minute))
	horloge(e, t0.Add(67*time.Minute))
	if err := e.a.alertesDeRetard(t.Context()); err != nil {
		t.Fatal(err)
	}
	jouer(67 * time.Minute)
	if l := o.pour("+33611111111"); len(l) != 3 || !strings.HasPrefix(l[2], "NautiLink Alizé : FIN D'ALERTE : ") || !strings.Contains(l[2], "q=47.20000,-3.20000") {
		t.Fatalf("SMS de fin d'alerte : %v", l)
	}

	// Plafond : 20 SMS hors SOS déjà envoyés pour la navigation.
	if _, err := e.a.b.pool.Exec(t.Context(), `INSERT INTO sms_serveur (cle, navigateur_id, navigation_id, type, telephone, texte, statut)
		SELECT 'x' || g, navigateur_id, id, 'debut', '+33600000000', 'x', 'envoye' FROM navigations, generate_series(1, 20) g WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	n0 = o.nombre()
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(t0.Add(50 * time.Minute))}); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET fin_recue_le = $2 WHERE id = $1", id, t0.Add(50*time.Minute)); err != nil {
		t.Fatal(err)
	}
	jouer(61 * time.Minute)
	if n := o.nombre() - n0; n != 0 {
		t.Fatalf("plafond : %d SMS", n)
	}
	var plafond int
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT count(*) FROM sms_serveur WHERE navigation_id = $1 AND type = 'fin' AND statut = 'plafond'", id).Scan(&plafond); err != nil || plafond != 2 {
		t.Fatalf("fin au plafond : %d %v", plafond, err)
	}

	// Suivi : liste du navigateur ; un ami ne la voit pas.
	if code, l := e.liste("GET", "/navigations/"+id+"/sms-serveur", nav, nil); code != 200 || len(l) < 5 {
		t.Fatalf("suivi : %d %d", code, len(l))
	}

	// Accusé de réception d'Octopush.
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest("POST", "/nautilink/api/v1/octopush/livraison/jeton-essai",
		strings.NewReader(`{"message_id":"sms_essai","number":"+33622222222","status":"DELIVERED","delivery_date":"2026-12-11 10:00:00"}`)))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("accusé : %d %q", rec.Code, rec.Body.String())
	}
	var livres int
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT count(*) FROM sms_serveur WHERE livraison = 'DELIVERED' AND telephone = '+33622222222'").Scan(&livres); err != nil || livres == 0 {
		t.Fatalf("accusé non enregistré : %d %v", livres, err)
	}
	rec = httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest("POST", "/nautilink/api/v1/octopush/livraison/faux", strings.NewReader(`{}`)))
	if rec.Code != 404 {
		t.Fatalf("mauvais jeton : %d", rec.Code)
	}
}

// TestSmsServeurWebEtEchecs : navigation de l'Application web (sans
// téléphone) : SMS de début sans attendre ; refus d'Octopush : nouvel essai
// puis échec ; Octopush non réglé : « non_configure ».
func TestSmsServeurWebEtEchecs(t *testing.T) {
	e := nouvelEssai(t)
	o := avecOctopush(t, e)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	e.abonner("nav@exemple.org")
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "telephone": "+33622222222", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 := time.Now()
	horloge(e, t0)
	// Navigation de l'Application web : sans téléphone (appareil nul, RG-WEB-06).
	id, code, r := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET appareil_id = NULL WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	o.refus = true
	for i := 0; i < essaisSmsServeur; i++ {
		if err := e.a.smsDuServeur(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	var statut, erreur string
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT statut, erreur FROM sms_serveur WHERE navigation_id = $1", id).Scan(&statut, &erreur); err != nil {
		t.Fatal(err)
	}
	if statut != "echec" || !strings.Contains(erreur, "Not enough credit") {
		t.Fatalf("échec : %s %q", statut, erreur)
	}
	e.a.cfg.OctopushCle = ""
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE sms_serveur SET statut = 'a_envoyer' WHERE navigation_id = $1", id); err != nil {
		t.Fatal(err)
	}
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT statut FROM sms_serveur WHERE navigation_id = $1", id).Scan(&statut); err != nil || statut != "non_configure" {
		t.Fatalf("non réglé : %s %v", statut, err)
	}
}

// TestTexteSmsSos : les deux SMS SOS en un message, en anglais aussi.
func TestTexteSmsSos(t *testing.T) {
	lp, lm, p := 30.0, 3.2, 2
	pb := "Voie d'eau"
	d := donneesSos{lng: "fr", navigateur: "Marc", telNav: "+33600000000", chef: "Anne",
		bateau: bateauJSON{Nom: "Alizé", Type: "Voilier", LongueurPieds: &lp, LargeurMetres: &lm, Immatriculation: "AB123"},
		al:     alerteSosJSON{PersonnesABord: &p, ProblemeRencontre: &pb, Position: &positionJSON{Latitude: 47.5, Longitude: -3.25, HeureAcquisition: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)}}}
	s := texteSmsSos(d, "")
	for _, attendu := range []string{"SOS Alizé, Voilier, longueur 30 pieds, largeur 3.2 m, AB123.", "2 personnes à bord.", "Chef de bord : Anne.",
		"Problème : Voie d'eau.", "https://www.google.com/maps?q=47.50000,-3.25000", "Appelez d'abord Marc au +33600000000", "SOS Alizé (suite). Port d'attache : —."} {
		if !strings.Contains(s, attendu) {
			t.Errorf("%q absent de %q", attendu, s)
		}
	}
	d.lng = "en"
	if s := texteSmsSos(d, ""); !strings.Contains(s, "2 people on board.") || !strings.Contains(s, "First call Marc on") {
		t.Errorf("anglais : %q", s)
	}
}

// TestSmsParServeur : RG-SMS-12, D-350 (TS-SMS-19) : le serveur dit au
// téléphone du navigateur s'il envoie par SMS le début et la fin : Octopush
// réglé et compte validé.
func TestSmsParServeur(t *testing.T) {
	e := nouvelEssai(t)
	avecOctopush(t, e)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	e.abonner("nav@exemple.org")
	id, code, _ := e.naviguer(nav, bateau, tel, time.Now(), nil)
	if code != 201 {
		t.Fatalf("démarrage : %d", code)
	}
	lire := func(quoi string, attendu any) {
		t.Helper()
		if _, r := e.appel("GET", "/navigations/"+id, nav, nil); r["smsParServeur"] != attendu {
			t.Errorf("%s : smsParServeur %v, attendu %v", quoi, r["smsParServeur"], attendu)
		}
	}
	lire("compte validé", true)
	e.sql("UPDATE utilisateurs SET email_verifie_le = NULL WHERE email = 'nav@exemple.org'")
	lire("compte non validé", nil)
	e.sql("UPDATE utilisateurs SET email_verifie_le = now() WHERE email = 'nav@exemple.org'")
	e.sql("UPDATE abonnements SET fin = now()")
	lire("sans abonnement", nil)
	e.sql("UPDATE abonnements SET fin = now() + interval '1 year'")
	e.a.cfg.OctopushLogin = ""
	lire("sans Octopush", nil)
}

// TestSmsCompteNonValide : RG-SMS-15, D-315 : un navigateur dont le compte
// n'est pas validé (adresse non confirmée, compte par défaut) ne reçoit du
// serveur que les SMS SOS.
func TestSmsCompteNonValide(t *testing.T) {
	e := nouvelEssai(t)
	o := avecOctopush(t, e)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	e.abonner("nav@exemple.org")
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "telephone": "+33622222222", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 := time.Now()
	horloge(e, t0)
	id, code, r := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	// Navigation de l'Application web, compte redevenu non validé.
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET appareil_id = NULL WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE utilisateurs SET email_verifie_le = NULL WHERE email = 'nav@exemple.org'"); err != nil {
		t.Fatal(err)
	}
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	horloge(e, t0.Add(65*time.Minute))
	if err := e.a.alertesDeRetard(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := o.nombre(); n != 0 {
		t.Fatalf("début ou retard d'un compte non validé : %d SMS", n)
	}
	al := alerteSos(bateau, id, t0.Add(46*time.Minute), true)
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, al); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	horloge(e, t0.Add(47*time.Minute))
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	if l := o.pour("+33622222222"); len(l) != 1 || !strings.HasPrefix(l[0], "SOS Alizé") {
		t.Fatalf("SOS d'un compte non validé : %v", l)
	}
}

// TestReglagesSmsAdmin : RG-ADM-17, D-314 : identifiants Octopush posés dans
// l'espace administrateur, vérifiés en simulation, prioritaires sur les
// variables ; clé jamais réaffichée.
func TestReglagesSmsAdmin(t *testing.T) {
	e := nouvelEssai(t)
	avecOctopush(t, e)
	e.a.cfg.OctopushLogin, e.a.cfg.OctopushCle = "", ""
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.h = e.a.routeur()
	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")
	n := e.navigateur()
	if rec := n.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	if page := n.envoyer("GET", "/nautilink-admin/reglages", nil).Body.String(); !strings.Contains(page, "Aucun : aucun SMS ne part du serveur.") {
		t.Fatalf("page sans réglage : %s", page)
	}
	f := map[string]string{"login": "nav@octopush.test", "cle": "mauvaise", "expediteur": "NautiLink", "simulation": "non"}
	if rec := n.envoyer("POST", "/nautilink-admin/reglages/sms", f); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Octopush refuse ces identifiants") {
		t.Fatalf("refusés : %d", rec.Code)
	}
	if e.a.octopushConfigure() {
		t.Fatal("identifiants refusés en service")
	}
	f["cle"] = "cle"
	if rec := n.envoyer("POST", "/nautilink-admin/reglages/sms", f); rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "ok=sms-accepte") {
		t.Fatalf("acceptés : %d %q", rec.Code, rec.Header().Get("Location"))
	}
	o := e.a.reglageOctopushEnService()
	if !o.configure() || o.Cle != "cle" || o.Jeton == "" {
		t.Fatalf("en service : %+v", o)
	}
	page := n.envoyer("GET", "/nautilink-admin/reglages", nil).Body.String()
	if strings.Contains(page, `value="cle"`) || !strings.Contains(page, "/api/v1/octopush/livraison/"+o.Jeton) {
		t.Fatal("clé réaffichée ou adresse des accusés absente")
	}
	// Clé vide : celle enregistrée est gardée.
	f["cle"], f["simulation"] = "", "oui"
	if rec := n.envoyer("POST", "/nautilink-admin/reglages/sms", f); rec.Code != http.StatusSeeOther {
		t.Fatalf("clé gardée : %d", rec.Code)
	}
	if o2 := e.a.reglageOctopushEnService(); o2.Cle != "cle" || !o2.Simulation || o2.Jeton != o.Jeton {
		t.Fatalf("après changement : %+v", o2)
	}
	if rec := n.envoyer("POST", "/nautilink-admin/reglages/sms/essai", map[string]string{"telephone": "06 11 11 11 11"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("SMS d'essai : %d", rec.Code)
	}
	if rec := n.envoyer("POST", "/nautilink-admin/reglages/sms/suppression", nil); rec.Code != http.StatusSeeOther || e.a.octopushConfigure() {
		t.Fatalf("retrait : %d", rec.Code)
	}
}

// TestSmsRefuses : RG-SMS-01, RG-SMS-11, D-347 (TS-SMS-18) : un ami qui a
// décoché « Recevoir les SMS » ne reçoit ni le début ni la fin, mais toujours
// le SOS, l'alerte de retard et sa fin.
func TestSmsRefuses(t *testing.T) {
	e := nouvelEssai(t)
	o := avecOctopush(t, e)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	e.abonner("nav@exemple.org")
	ami := e.compte("paul@exemple.org", "Paul")
	e.suivre(nav, ami, "paul@exemple.org", "navigateur", "")
	e.appel("PATCH", "/compte", ami, map[string]any{"telephone": "+33622222222"})
	if code, p := e.appel("PATCH", "/compte", ami, map[string]any{"recevoirSms": false}); code != 200 || p["recevoirSms"] != false {
		t.Fatalf("refus des SMS : %d %v", code, p)
	}
	e.sql("UPDATE contacts SET telephone = '+33622222222' WHERE utilisateur_id = $1", e.id(ami))
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "telephone": "+33611111111", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 := time.Now()
	horloge(e, t0)
	id, code, r := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	e.sql("UPDATE navigations SET appareil_id = NULL WHERE id = $1", id) // Application web : SMS sans attendre
	jouer := func(minutes, paul, lea int) {
		t.Helper()
		horloge(e, t0.Add(time.Duration(minutes)*time.Minute))
		if err := e.a.alertesDeRetard(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := e.a.smsDuServeur(t.Context()); err != nil {
			t.Fatal(err)
		}
		if p, l := len(o.pour("+33622222222")), len(o.pour("+33611111111")); p != paul || l != lea {
			t.Fatalf("à %d minutes : %d SMS à Paul et %d à Léa, attendu %d et %d", minutes, p, l, paul, lea)
		}
	}
	jouer(1, 0, 1)  // début : Léa seule
	jouer(61, 1, 2) // alerte de retard : les deux
	al := alerteSos(bateau, id, t0.Add(62*time.Minute), false)
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, al); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	jouer(63, 2, 3) // SOS : les deux
	if l := o.pour("+33622222222"); !strings.HasPrefix(l[0], "PAN PAN PAN") || !strings.HasPrefix(l[1], "SOS Alizé") {
		t.Fatalf("SMS de Paul : %v", l)
	}
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(t0.Add(64 * time.Minute))}); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	jouer(65, 3, 5) // fin d'alerte aux deux, fin de navigation à Léa seule
	if l := o.pour("+33622222222"); !strings.Contains(l[2], "FIN D'ALERTE") {
		t.Fatalf("fin d'alerte de Paul : %q", l[2])
	}
}

// TestSmsSansAbonnement : RG-ECO-15, D-367 : sans abonnement, ni début ni SOS
// par SMS du serveur ; la ligne dit pourquoi ; l'e-mail du SOS part.
func TestSmsSansAbonnement(t *testing.T) {
	e := nouvelEssai(t)
	o := avecOctopush(t, e)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "telephone": "+33622222222", "email": "paul@exemple.org", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 := time.Now()
	horloge(e, t0)
	id, code, r := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	e.sql("UPDATE navigations SET appareil_id = NULL WHERE id = $1", id)
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, alerteSos(bateau, id, t0.Add(time.Minute), true)); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	horloge(e, t0.Add(5*time.Minute))
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := o.nombre(); n != 0 {
		t.Fatalf("%d SMS sans abonnement", n)
	}
	if n := e.compter("SELECT count(*) FROM sms_serveur WHERE statut = 'sans_abonnement' AND type IN ('sos', 'debut')"); n != 2 {
		t.Fatalf("%d SMS marqués « sans abonnement »", n)
	}
	e.courrier.mu.Lock()
	defer e.courrier.mu.Unlock()
	for _, m := range e.courrier.recus {
		if strings.Contains(m.Sujet, "SOS") {
			return
		}
	}
	t.Fatal("e-mail SOS absent")
}

// TestTexteSmsFinSansPosition : RG-SMS-04, TODO-4.44 : une fin reçue sans
// position donne « GPS NON DISPONIBLE », jamais la position du début ; une fin
// avec position donne la sienne.
func TestTexteSmsFinSansPosition(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	texteFin := func(fin map[string]any) string {
		t.Helper()
		id, code, r := e.naviguer(nav, bateau, tel, time.Now().Add(-5*time.Hour), nil)
		if code != 201 {
			t.Fatalf("démarrage : %d %v", code, r)
		}
		fin["id"] = uuid(t)
		if c, x := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); c != 200 {
			t.Fatalf("fin : %d %v", c, x)
		}
		n, err := e.a.navigation(t.Context(), e.a.b.pool, id)
		if err != nil {
			t.Fatal(err)
		}
		txt, err := e.a.texteSmsNavigation(t.Context(), n, "fin")
		if err != nil {
			t.Fatal(err)
		}
		return txt
	}
	sans := texteFin(map[string]any{"type": "fin", "heureAcquisition": heure(time.Now())})
	if !strings.Contains(sans, "GPS NON DISPONIBLE") || strings.Contains(sans, "Position ") {
		t.Errorf("fin sans position : %q", sans)
	}
	avec := texteFin(map[string]any{"type": "fin", "heureAcquisition": heure(time.Now()),
		"position": map[string]any{"latitude": 48.5, "longitude": -4.5, "heureAcquisition": heure(time.Now())}})
	if strings.Contains(avec, "GPS NON DISPONIBLE") || !strings.Contains(avec, "48,5") {
		t.Errorf("fin avec position : %q", avec)
	}
}
