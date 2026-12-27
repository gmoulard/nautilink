package main

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// questionOuverte : fenêtre ouverte par le serveur, sans JavaScript.
var questionOuverte = regexp.MustCompile(`<dialog id="question-longue"[^>]* open>`)

// jouerLongue : tâches de chaque minute utiles ici, jouées deux fois à cette
// heure : rien ne part en double.
func (e *essai) jouerLongue(t time.Time) {
	e.t.Helper()
	horloge(e, t)
	for range 2 {
		if err := e.a.navigationsLongues(e.t.Context()); err != nil {
			e.t.Fatal(err)
		}
	}
	e.jouerRetard(t)
}

// departLongue : navigation démarrée à t0, suivie par Léa (e-mail) et par
// Anne (iPhone) ; le navigateur a un téléphone Android avec notifications.
func departLongue(t *testing.T) (e *essai, f *fauxServices, nav, id string, t0 time.Time) {
	t.Helper()
	e = nouvelEssai(t)
	f = brancherServices(t, e)
	var bateau, tel string
	nav, bateau, tel = e.marin("nav@exemple.org", "Navigateur", "Alizé")
	e.telephonePush(nav, "android", "fcm-nav")
	anne := e.compte("anne@exemple.org", "Anne")
	e.suivre(nav, anne, "anne@exemple.org", "navigateur", "")
	e.telephonePush(anne, "ios", "apns-anne")
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 = time.Now().Truncate(time.Second)
	horloge(e, t0)
	id, code, r := e.naviguer(nav, bateau, tel, t0, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	return
}

// signe : position reçue à cette heure, pour ne pas être en retard.
func (e *essai) signe(jeton, id string, h time.Time) int {
	e.t.Helper()
	p := position(uuid(e.t), h, int(h.Unix()%100000), 47.2, -3.2)
	code, _ := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), jeton, p)
	e.sql("UPDATE evenements SET recu_le = $2 WHERE id = $1", p["id"], h)
	return code
}

func (e *essai) repondre(jeton, id string, h time.Time) (int, map[string]any) {
	e.t.Helper()
	x := uuid(e.t)
	return e.appel("PUT", "/navigations/"+id+"/evenements/"+x, jeton,
		map[string]any{"id": x, "type": "navigation_longue", "heureAcquisition": heure(h)})
}

func (e *essai) longueDe(jeton, id string) (etat string, l map[string]any, d map[string]any) {
	e.t.Helper()
	_, d = e.appel("GET", "/navigations/"+id, jeton, nil)
	l, _ = d["navigationLongue"].(map[string]any)
	return d["etat"].(string), l, d
}

func (c *courrierEssai) sujets(a, contient string) (n int, texte string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, r := range c.recus {
		if strings.EqualFold(r.A, a) && (strings.Contains(r.Sujet, contient) || strings.Contains(r.Texte, contient)) {
			n, texte = n+1, r.Texte
		}
	}
	return
}

func memeInstant(t *testing.T, quoi string, v any, attendu time.Time) {
	t.Helper()
	s, _ := v.(string)
	h, err := time.Parse(time.RFC3339, s)
	if err != nil || !h.Equal(attendu) {
		t.Errorf("%s : %v, attendu %v", quoi, v, attendu)
	}
}

// RG-NAV-85, RG-NAV-87 : question à 8 heures, rappel à 8 h 30, arrêt à
// 9 heures ; les amis apprennent que l'arrivée n'est pas confirmée.
func TestNavigationLongueSansReponse(t *testing.T) {
	e, f, nav, id, t0 := departLongue(t)
	e.signe(nav, id, t0.Add(7*time.Hour+50*time.Minute))
	e.jouerLongue(t0.Add(8*time.Hour - time.Minute))
	if n, _ := e.courrier.sujets("nav@exemple.org", "Est-ce une navigation longue ?"); n != 0 {
		t.Fatalf("question avant 8 heures : %d", n)
	}
	pose := t0.Add(8 * time.Hour)
	e.jouerLongue(pose)
	if n, txt := e.courrier.sujets("nav@exemple.org", "Est-ce une navigation longue ?"); n != 1 || !strings.Contains(txt, "/navigations/"+id) {
		t.Fatalf("question : %d %q", n, txt)
	}
	const fcm = "POST /v1/projects/nautilink-essai/messages:send"
	if c := f.corps[fcm]; !strings.Contains(c, "Est-ce une navigation longue ?") || !strings.Contains(c, `"high"`) {
		t.Fatalf("notification : %q", c)
	}
	_, l, _ := e.longueDe(nav, id)
	memeInstant(t, "arretLe", l["arretLe"], pose.Add(time.Hour))
	e.jouerLongue(pose.Add(30 * time.Minute))
	if n, _ := e.courrier.sujets("nav@exemple.org", "Rappel : "); n != 1 {
		t.Fatalf("rappel : %d", n)
	}
	e.signe(nav, id, pose.Add(50*time.Minute))
	e.jouerLongue(pose.Add(59 * time.Minute))
	if etat, _, _ := e.longueDe(nav, id); etat != "en_cours" {
		t.Fatalf("arrêtée avant l'heure : %s", etat)
	}
	e.jouerLongue(pose.Add(61 * time.Minute))
	etat, l, d := e.longueDe(nav, id)
	if etat != "terminee" || l != nil || d["arretSansReponse"] != true {
		t.Fatalf("arrêt : %s %v %v", etat, l, d["arretSansReponse"])
	}
	memeInstant(t, "fin", d["fin"], pose.Add(time.Hour))
	for _, a := range []string{"lea@exemple.org", "anne@exemple.org"} {
		if n, txt := e.courrier.sujets(a, "Son arrivée n'est pas confirmée"); n != 1 || strings.Contains(txt, "a terminé la navigation") || !strings.Contains(txt, "47.2") {
			t.Errorf("%s : %d %q", a, n, txt)
		}
	}
	if c := f.corps["POST /3/device/apns-anne"]; !strings.Contains(c, "sans réponse de Navigateur") {
		t.Errorf("notification à l'amie : %q", c)
	}
	if n, _ := e.courrier.sujets("nav@exemple.org", "Navigation arrêtée"); n != 1 {
		t.Errorf("avis d'arrêt : %d", n)
	}
	// Positions d'après l'arrêt refusées ; fin confirmée par le navigateur.
	if c := e.signe(nav, id, pose.Add(2*time.Hour)); c != 409 {
		t.Errorf("position après l'arrêt : %d", c)
	}
	horloge(e, pose.Add(3*time.Hour))
	fin := map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(pose.Add(3 * time.Hour))}
	for range 2 { // rejouée
		if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); code != 200 {
			t.Fatalf("« Je suis arrivé » : %d %v", code, r)
		}
	}
	_, _, d = e.longueDe(nav, id)
	memeInstant(t, "fin confirmée", d["fin"], pose.Add(time.Hour))
	if d["arretSansReponse"] == true {
		t.Error("toujours « sans réponse » après la confirmation")
	}
	if n, _ := e.courrier.sujets("lea@exemple.org", "a terminé la navigation"); n != 1 {
		t.Errorf("fin confirmée aux amis : %d", n)
	}
}

// RG-NAV-86 : confirmée, la navigation dure une semaine ; la question
// revient, et une nouvelle réponse donne une nouvelle semaine.
func TestNavigationLongueConfirmee(t *testing.T) {
	e, _, nav, id, t0 := departLongue(t)
	pose := t0.Add(8 * time.Hour)
	e.sql("UPDATE navigations SET veille = false WHERE id = $1", id) // sans alerte de retard ici
	e.jouerLongue(pose)
	rep := pose.Add(20 * time.Minute)
	horloge(e, rep)
	if code, r := e.repondre(nav, id, rep); code != 201 {
		t.Fatalf("réponse : %d %v", code, r)
	}
	etat, l, _ := e.longueDe(nav, id)
	if etat != "en_cours" || l["questionLe"] != nil || l["dejaConfirmee"] != true {
		t.Fatalf("après la réponse : %s %v", etat, l)
	}
	semaine := rep.Add(7 * 24 * time.Hour)
	memeInstant(t, "prochaine question", l["prochaineQuestionLe"], semaine)
	e.jouerLongue(semaine.Add(-time.Minute))
	if n, _ := e.courrier.sujets("nav@exemple.org", "Faut-il continuer la navigation ?"); n != 0 {
		t.Fatalf("question avant une semaine : %d", n)
	}
	e.jouerLongue(semaine)
	if n, _ := e.courrier.sujets("nav@exemple.org", "Faut-il continuer la navigation ?"); n != 1 {
		t.Fatalf("question après une semaine : %d", n)
	}
	horloge(e, semaine.Add(time.Minute))
	if code, _ := e.repondre(nav, id, semaine.Add(time.Minute)); code != 201 {
		t.Fatalf("seconde réponse : %d", code)
	}
	e.jouerLongue(semaine.Add(2 * time.Hour))
	if etat, _, _ := e.longueDe(nav, id); etat != "en_cours" {
		t.Fatalf("arrêtée malgré la réponse : %s", etat)
	}
	fin := semaine.Add(time.Minute + 7*24*time.Hour)
	e.jouerLongue(fin)
	e.jouerLongue(fin.Add(time.Hour))
	if etat, _, _ := e.longueDe(nav, id); etat != "terminee" {
		t.Fatalf("sans réponse la seconde semaine : %s", etat)
	}
}

// RG-NAV-87 : alerte de retard en cours : l'arrêt ne la lève pas ; « Je suis
// arrivé » la lève.
func TestArretSansReponseAlerteMaintenue(t *testing.T) {
	e, f, nav, id, t0 := departLongue(t)
	pose := t0.Add(8 * time.Hour)
	e.signe(nav, id, t0.Add(7*time.Hour))
	e.jouerLongue(pose.Add(5 * time.Minute)) // alerte de retard, puis question
	if n, _ := e.courrier.retards(); n == 0 {
		t.Fatal("pas d'alerte de retard")
	}
	e.jouerLongue(pose.Add(66 * time.Minute))
	e.jouerLongue(pose.Add(70 * time.Minute))
	if etat, _, _ := e.longueDe(nav, id); etat != "terminee" {
		t.Fatalf("pas arrêtée : %s", etat)
	}
	if n, txt := e.courrier.finsAlerte(); n != 0 {
		t.Fatalf("fausse fin d'alerte : %q", txt)
	}
	if n, txt := e.courrier.sujets("lea@exemple.org", "ALERTE MAINTENUE"); n != 1 || !strings.Contains(txt, "n'a pas donné de nouvelles") {
		t.Fatalf("alerte maintenue : %d %q", n, txt)
	}
	if n, _ := e.courrier.sujets("lea@exemple.org", "Arrêt sans réponse"); n != 0 {
		t.Errorf("second e-mail d'arrêt : %d", n)
	}
	if c := f.corps["POST /3/device/apns-anne"]; !strings.Contains(c, "ALERTE MAINTENUE") {
		t.Errorf("notification : %q", c)
	}
	arrive := pose.Add(2 * time.Hour)
	horloge(e, arrive)
	w := e.webConnecte("nav@exemple.org")
	if c := w.envoyer("GET", "/nautilink/navigations/"+id, nil).Body.String(); !strings.Contains(c, "Je suis arrivé") {
		t.Error("page sans « Je suis arrivé »")
	}
	if r := w.envoyer("POST", "/nautilink/navigations/"+id+"/arrivee", map[string]string{}); r.Code != 303 {
		t.Fatalf("« Je suis arrivé » : %d", r.Code)
	}
	e.jouerLongue(arrive.Add(time.Minute))
	if n := len(e.courrier.fins("lea@exemple.org")); n != 1 {
		t.Fatalf("fin d'alerte après l'arrivée : %d", n)
	}
}

// RG-NAV-87 : réponse donnée sans réseau, reçue après l'arrêt : la navigation
// est rouverte et ses positions gardées ; refusée si le bateau est reparti.
func TestReponseRecueApresArret(t *testing.T) {
	e, _, nav, id, t0 := departLongue(t)
	pose := t0.Add(8 * time.Hour)
	e.signe(nav, id, pose)
	e.jouerLongue(pose)
	e.jouerLongue(pose.Add(time.Hour))
	tard := pose.Add(5 * time.Hour)
	horloge(e, tard)
	if code, r := e.repondre(nav, id, pose.Add(10*time.Minute)); code != 201 {
		t.Fatalf("réponse tardive : %d %v", code, r)
	}
	if c := e.signe(nav, id, pose.Add(4*time.Hour)); c != 201 {
		t.Fatalf("position d'après l'arrêt : %d", c)
	}
	etat, l, d := e.longueDe(nav, id)
	if etat != "en_cours" || d["fin"] != nil {
		t.Fatalf("pas rouverte : %s %v", etat, d["fin"])
	}
	memeInstant(t, "prochaine question", l["prochaineQuestionLe"], pose.Add(10*time.Minute+7*24*time.Hour))
	if n, _ := e.courrier.sujets("lea@exemple.org", "la navigation continue"); n != 1 {
		t.Errorf("reprise aux amis : %d", n)
	}

	// Nouvel arrêt, puis autre navigation du même bateau.
	s := pose.Add(10*time.Minute + 7*24*time.Hour)
	e.jouerLongue(s)
	e.jouerLongue(s.Add(time.Hour))
	b := d["bateau"].(map[string]any)["id"].(string)
	horloge(e, s.Add(2*time.Hour))
	if _, code, r := e.naviguer(nav, b, d["appareilId"].(string), s.Add(2*time.Hour), nil); code != 201 {
		t.Fatalf("nouvelle navigation : %d %v", code, r)
	}
	if code, r := e.repondre(nav, id, s.Add(3*time.Hour)); code != 409 || r["code"] != "navigation_cloturee" {
		t.Fatalf("réouverture avec une autre navigation : %d %v", code, r)
	}
}

// RG-NAV-85 : navigation reçue tard (démarrée sans réseau) : 1 heure pour
// répondre à partir de la question, jamais d'arrêt immédiat ; la question est
// posée aussi pendant une sortie de Roadlink, sans mot de la mer.
func TestNavigationLongueRecueTardEtSortie(t *testing.T) {
	e, _, nav, id, t0 := departLongue(t)
	tard := t0.Add(20 * time.Hour)
	e.signe(nav, id, tard)
	e.jouerLongue(tard)
	e.jouerLongue(tard.Add(59 * time.Minute))
	if etat, _, _ := e.longueDe(nav, id); etat != "en_cours" {
		t.Fatalf("arrêtée sans délai : %s", etat)
	}
	e.jouerLongue(tard.Add(time.Hour))
	if etat, _, _ := e.longueDe(nav, id); etat != "terminee" {
		t.Fatalf("pas arrêtée : %s", etat)
	}
	_, b := e.appel("POST", "/bateaux", nav, map[string]any{"nom": "Vélo", "application": "fil_de_route"})
	tel := uuid(t)
	e.appel("PUT", "/appareils/"+tel, nav, map[string]any{"plateforme": "android", "application": "fil_de_route"})
	t1 := tard.Add(2 * time.Hour)
	horloge(e, t1)
	sortie, code, r := e.naviguer(nav, b["id"].(string), tel, t1, nil)
	if code != 201 {
		t.Fatalf("sortie : %d %v", code, r)
	}
	e.sql("UPDATE navigations SET veille = false WHERE id = $1", sortie)
	e.jouerLongue(t1.Add(8 * time.Hour))
	if n, txt := e.courrier.sujets("nav@exemple.org", "Est-ce une sortie longue ?"); n != 1 || strings.Contains(strings.ReplaceAll(txt, "/navigations/", ""), "avigation") {
		t.Errorf("question d'une sortie : %d %q", n, txt)
	}
	e.jouerLongue(t1.Add(9 * time.Hour))
	if n, txt := e.courrier.sujets("lea@exemple.org", "La sortie de Navigateur a été arrêtée"); n != 1 || strings.Contains(txt, "avigation ") {
		t.Errorf("arrêt d'une sortie : %d %q", n, txt)
	}
}

// RG-NAV-86 : question et réponse sur l'Application web.
func TestNavigationLongueWeb(t *testing.T) {
	e, _, _, id, t0 := departLongue(t)
	pose := t0.Add(8 * time.Hour)
	w := e.webConnecte("nav@exemple.org")
	page := func() string { return w.envoyer("GET", "/nautilink/navigations/"+id, nil).Body.String() }
	if c := page(); !strings.Contains(c, `id="question-longue"`) || questionOuverte.MatchString(c) {
		t.Error("question absente, ou ouverte avant l'heure")
	}
	e.jouerLongue(pose)
	if c := page(); !questionOuverte.MatchString(c) || !strings.Contains(c, "Est-ce une navigation longue ?") {
		t.Error("question non ouverte")
	}
	if r := w.envoyer("POST", "/nautilink/navigations/"+id+"/longue", map[string]string{}); r.Code != 303 {
		t.Fatalf("réponse : %d", r.Code)
	}
	if c := page(); questionOuverte.MatchString(c) || !strings.Contains(c, "Navigation longue confirmée") {
		t.Error("réponse non prise en compte")
	}
}

// RG-NAV-87 : SOS envoyé pendant la navigation, sans alerte de retard : tous
// ceux qui l'ont reçu apprennent que l'alerte reste en cours.
func TestArretSansReponseApresSos(t *testing.T) {
	e, _, nav, id, t0 := departLongue(t)
	o := avecOctopush(t, e)
	e.abonner("nav@exemple.org")
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "telephone": "+33622222222", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	x := uuid(t)
	horloge(e, t0.Add(7*time.Hour))
	if code, r := e.appel("PUT", "/alertes-sos/"+x, nav, map[string]any{"id": x, "navigationId": id, "heureDeclenchement": heure(t0.Add(7 * time.Hour)), "naturePosition": "aucune"}); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.sql("UPDATE navigations SET veille = false WHERE id = $1", id) // sans alerte de retard ici
	e.jouerLongue(t0.Add(8 * time.Hour))
	e.jouerLongue(t0.Add(9 * time.Hour))
	if n, txt := e.courrier.sujets("lea@exemple.org", "ALERTE MAINTENUE"); n != 1 || !strings.Contains(txt, "l'alerte reste en cours") {
		t.Fatalf("alerte SOS maintenue : %d %q", n, txt)
	}
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	if l := o.pour("+33622222222"); len(l) != 2 || !strings.Contains(l[1], "sans réponse de Navigateur") {
		t.Fatalf("SMS : %v", l)
	}
}

// RG-NAV-87, RG-SMS-11 : SMS de l'arrêt, puis SMS de fin après « Je suis arrivé ».
func TestArretSansReponseSms(t *testing.T) {
	e, _, nav, id, t0 := departLongue(t)
	o := avecOctopush(t, e)
	e.abonner("nav@exemple.org")
	e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "telephone": "+33622222222", "inviter": false})
	e.sql("UPDATE navigations SET declare_sms = true, sms_debut_traite_le = now(), veille = false WHERE id = $1", id)
	sms := func(h time.Time) []string {
		e.jouerLongue(h)
		if err := e.a.smsDuServeur(t.Context()); err != nil {
			t.Fatal(err)
		}
		return o.pour("+33622222222")
	}
	sms(t0.Add(8 * time.Hour))
	if l := sms(t0.Add(9 * time.Hour)); len(l) != 1 || !strings.Contains(l[0], "Son arrivée n'est pas confirmée") {
		t.Fatalf("SMS de l'arrêt : %v", l)
	}
	fin := t0.Add(10 * time.Hour)
	horloge(e, fin)
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(fin)}); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	if l := sms(fin.Add(time.Hour)); len(l) != 2 || strings.Contains(l[1], "sans réponse") {
		t.Fatalf("SMS de la fin confirmée : %v", l)
	}
}
