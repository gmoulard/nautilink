package main

import (
	"strings"
	"testing"
	"time"
)

const routeFCM = "POST /v1/projects/nautilink-essai/messages:send"

// quotaEnMer : compte dont le quota s'épuise à l'heure rendue, pendant une
// navigation en cours (10 heures le lundi, puis départ le mercredi à 7 h UTC).
func (e *essai) quotaEnMer(email, nom, bateau string) (jeton, navigation string, epuise time.Time) {
	e.t.Helper()
	lundi := time.Date(2026, 11, 16, 8, 0, 0, 0, time.UTC)
	mercredi := time.Date(2026, 11, 18, 8, 0, 0, 0, time.FixedZone("", 3600)) // téléphone à UTC+1
	jeton, b, tel := e.marin(email, nom, bateau)
	horloge(e, lundi)
	fin := lundi.Add(10 * time.Hour)
	e.naviguer(jeton, b, tel, lundi, &fin)
	horloge(e, mercredi)
	navigation, code, r := e.naviguer(jeton, b, tel, mercredi, nil)
	if code != 201 {
		e.t.Fatalf("démarrage : %d %v", code, r)
	}
	return jeton, navigation, mercredi.Add(14 * time.Hour)
}

// minuteA : tâche de chaque minute jouée à l'heure t.
func (e *essai) minuteA(t time.Time) {
	e.t.Helper()
	horloge(e, t)
	if err := e.a.cloturesAutomatiques(e.t.Context()); err != nil {
		e.t.Fatal(err)
	}
}

func (e *essai) telephonePush(jeton, plateforme, push string) {
	e.t.Helper()
	if code, r := e.appel("PUT", "/appareils/"+uuid(e.t), jeton, map[string]any{"plateforme": plateforme, "jetonPush": push}); code != 200 && code != 201 {
		e.t.Fatalf("téléphone : %d %v", code, r)
	}
}

// Navigateur prévenu à l'épuisement du quota, puis 1 heure avant la clôture,
// une seule fois chacun, sur Android et iPhone (RG-ECO-05, D-39, TODO-4.46).
func TestAvisDeCloture(t *testing.T) {
	e := nouvelEssai(t)
	f := brancherServices(t, e)
	nav, id, epuise := e.quotaEnMer("nav@exemple.org", "Navigateur", "Alizé")
	ami := e.compte("ami@exemple.org", "Ami")
	e.suivre(nav, ami, "ami@exemple.org", "navigateur", "")
	e.telephonePush(nav, "android", "fcm-nav")
	e.telephonePush(nav, "ios", "apns-nav")
	e.telephonePush(ami, "ios", "apns-ami")
	attendus := func(quand string, n int) {
		t.Helper()
		if a, i := f.nombre(routeFCM), f.nombre("POST /3/device/apns-nav"); a != n || i != n {
			t.Fatalf("%s : %d avis Android et %d avis iPhone au lieu de %d", quand, a, i, n)
		}
	}

	e.minuteA(epuise.Add(-time.Minute))
	attendus("avant l'épuisement", 0)
	e.minuteA(epuise)
	attendus("à l'épuisement", 1)
	for _, c := range []string{f.corps[routeFCM], f.corps["POST /3/device/apns-nav"]} {
		for _, x := range []string{"Quota de navigation gratuite épuisé", "Alizé", "2026-11-19 22:00 (21:00 UTC)", `"type":"quota"`, `"navigationId":"` + id + `"`} {
			if !strings.Contains(c, x) {
				t.Fatalf("avis à l'épuisement sans %q : %s", x, c)
			}
		}
	}
	// Marqué dans la base : pas de second envoi, serveur redémarré ou non.
	e.minuteA(epuise.Add(time.Minute))
	e.minuteA(epuise.Add(23*time.Hour - time.Minute))
	attendus("avant la dernière heure", 1)
	e.minuteA(epuise.Add(23 * time.Hour))
	attendus("1 heure avant", 2)
	if c := f.corps[routeFCM]; !strings.Contains(c, "Clôture automatique à 22:00 (21:00 UTC)") || !strings.Contains(c, `"priority":"high"`) {
		t.Fatalf("avis 1 heure avant : %s", c)
	}
	e.minuteA(epuise.Add(23*time.Hour + time.Minute))
	e.minuteA(epuise.Add(24 * time.Hour))
	e.minuteA(epuise.Add(25 * time.Hour))
	attendus("après la clôture", 2)
	if _, n := e.appel("GET", "/navigations/"+id, nav, nil); n["etat"] != "terminee" {
		t.Fatalf("navigation après la clôture : %v", n)
	}
	if f.nombre("POST /3/device/apns-ami") != 0 {
		t.Fatal("avis envoyé à un ami")
	}
}

// Serveur arrêté pendant l'heure d'un avis (TODO-4.46) : l'avis part à la
// reprise ; dans la dernière heure, un seul ; après la clôture, aucun.
func TestAvisDeClotureApresUnArret(t *testing.T) {
	for _, cas := range []struct {
		nom     string
		reprise time.Duration // reprise, après l'épuisement
		avis    int
		texte   string
	}{
		{"repris 5 heures après l'épuisement", 5 * time.Hour, 1, "Quota de navigation gratuite épuisé"},
		{"repris 20 minutes avant la clôture", 23*time.Hour + 40*time.Minute, 1, "Clôture automatique à 22:00"},
		{"repris après la clôture", 24*time.Hour + 30*time.Minute, 0, ""},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			e := nouvelEssai(t)
			f := brancherServices(t, e)
			nav, _, epuise := e.quotaEnMer("nav@exemple.org", "Navigateur", "Alizé")
			e.telephonePush(nav, "android", "fcm-nav")
			e.minuteA(epuise.Add(cas.reprise))
			e.minuteA(epuise.Add(cas.reprise + time.Minute))
			if n := f.nombre(routeFCM); n != cas.avis || !strings.Contains(f.corps[routeFCM], cas.texte) {
				t.Fatalf("%d avis : %s", n, f.corps[routeFCM])
			}
		})
	}
}

// Abonnement souscrit ou navigation terminée entre-temps : plus d'avis ;
// compte sans notifications : heure de clôture donnée par GET /quota, pour
// le message à l'écran ; avis en anglais pour un compte en anglais.
func TestAvisDeClotureCasLimites(t *testing.T) {
	e := nouvelEssai(t)
	f := brancherServices(t, e)
	abonne, idAbonne, epuise := e.quotaEnMer("abonne@exemple.org", "Abonné", "Alizé")
	fini, idFini, _ := e.quotaEnMer("fini@exemple.org", "Fini", "Brise")
	sans, _, _ := e.quotaEnMer("sans@exemple.org", "Sans push", "Courlis")
	anglais, _, _ := e.quotaEnMer("anglais@exemple.org", "English", "Dunlin")
	e.telephonePush(abonne, "ios", "apns-abonne")
	e.telephonePush(fini, "ios", "apns-fini")
	e.telephonePush(anglais, "ios", "apns-anglais")
	if code, r := e.appel("PATCH", "/compte", anglais, map[string]any{"langue": "en"}); code != 200 {
		t.Fatalf("langue : %d %v", code, r)
	}
	e.minuteA(epuise)
	if c := f.corps["POST /3/device/apns-anglais"]; !strings.Contains(c, "Free sailing quota used up") || strings.Contains(c, "épuisé") {
		t.Fatalf("avis en anglais : %s", c)
	}
	if _, q := e.appel("GET", "/quota", sans, nil); q["clotureAutomatiqueLe"] != heure(epuise.Add(24*time.Hour).UTC()) {
		t.Fatalf("clôture annoncée sans notifications : %v", q)
	}

	e.abonner("abonne@exemple.org")
	fin := epuise.Add(2 * time.Hour)
	horloge(e, fin)
	if code, r := e.appel("PUT", "/navigations/"+idFini+"/fin", fini, map[string]any{"id": uuid(t), "type": "fin",
		"heureAcquisition": heure(fin)}); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	e.minuteA(epuise.Add(23 * time.Hour))
	for tel, n := range map[string]int{"apns-abonne": 1, "apns-fini": 1, "apns-anglais": 2} {
		if v := f.nombre("POST /3/device/" + tel); v != n {
			t.Fatalf("%s : %d avis au lieu de %d", tel, v, n)
		}
	}
	if c := f.corps["POST /3/device/apns-anglais"]; !strings.Contains(c, "Automatic closure at 22:00 (21:00 UTC)") {
		t.Fatalf("second avis en anglais : %s", c)
	}
	if e.compter("SELECT count(*) FROM navigations WHERE id = '"+idAbonne+"' AND epuise_le IS NULL AND avis_epuise_le IS NULL") != 1 {
		t.Fatal("avis gardés après l'abonnement")
	}
	if _, q := e.appel("GET", "/quota", abonne, nil); q["clotureAutomatiqueLe"] != nil {
		t.Fatalf("clôture encore annoncée à un abonné : %v", q)
	}
}
