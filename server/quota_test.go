package main

import (
	"crypto/rand"
	"strings"
	"testing"
	"time"
)

// naviguer : navigation de debut à fin (fin nulle : laissée en cours).
func (e *essai) naviguer(jeton, bateau, tel string, debut time.Time, fin *time.Time) (string, int, map[string]any) {
	e.t.Helper()
	id := uuid(e.t)
	d := demarrage(bateau, tel, debut, 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(e.t)
	code, r := e.appel("PUT", "/navigations/"+id, jeton, d)
	if code == 201 && fin != nil {
		if c, x := e.appel("PUT", "/navigations/"+id+"/fin", jeton, map[string]any{"id": uuid(e.t), "type": "fin",
			"heureAcquisition": heure(*fin)}); c != 200 {
			e.t.Fatalf("fin : %d %v", c, x)
		}
	}
	return id, code, r
}

func horloge(e *essai, t time.Time) { e.a.maintenant = func() time.Time { return t } }

// Navigation gratuite sans limite (RG-ECO-13, D-367) : 60 heures de suite,
// puis une autre navigation, sans abonnement ; GET /quota reste lisible par
// les applications installées et n'est jamais épuisé.
func TestNavigationSansLimite(t *testing.T) {
	e := nouvelEssai(t)
	debut := time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	horloge(e, debut)
	id, code, r := e.naviguer(nav, bateau, tel, debut, nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	fin := debut.Add(60 * time.Hour)
	horloge(e, fin)
	if err := e.a.alertesDeRetard(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, n := e.appel("GET", "/navigations/"+id, nav, nil); n["etat"] != "en_cours" {
		t.Fatalf("navigation après 60 heures : %v", n)
	}
	_, q := e.appel("GET", "/quota", nav, nil)
	if q["consommeMinutes"] != 0.0 || q["disponibleMinutes"] != 1440.0 || q["epuise"] != false || q["clotureAutomatiqueLe"] != nil ||
		len(q["prochainesMinutes"].([]any)) != 0 || q["abonnement"].(map[string]any)["actif"] != false {
		t.Fatalf("quota : %v", q)
	}
	if c, x := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(fin)}); c != 200 {
		t.Fatalf("fin : %d %v", c, x)
	}
	if _, code, r := e.naviguer(nav, bateau, tel, fin.Add(time.Hour), nil); code != 201 {
		t.Fatalf("seconde navigation : %d %v", code, r)
	}
	page := e.webConnecte("nav@exemple.org").envoyer("GET", "/nautilink/quota", nil).Body.String()
	for _, x := range []string{"Offre et abonnement", "Version gratuite", "Navigation gratuite, sans limite de temps.", "gardées au moins 7 jours", "même pour un SOS"} {
		if !strings.Contains(page, x) {
			t.Errorf("page « Offre et abonnement » sans %q : %s", x, page)
		}
	}
	e.abonner("nav@exemple.org")
	page = e.webConnecte("nav@exemple.org").envoyer("GET", "/nautilink/quota", nil).Body.String()
	if !strings.Contains(page, "Version abonné") || strings.Contains(page, "même pour un SOS") {
		t.Errorf("page d'un abonné : %s", page)
	}
}

// fichierEssai : photo du journal déposée à l'heure [recu].
func (e *essai) fichierEssai(jeton, nav string, recu time.Time) string {
	e.t.Helper()
	id := uuid(e.t)
	if code, r := e.appel("PUT", "/navigations/"+nav+"/evenements/"+id, jeton, map[string]any{"id": id, "type": "photo",
		"heureAcquisition": heure(recu), "fichier": map[string]any{"typeMedia": "image/jpeg"}}); code != 201 {
		e.t.Fatalf("photo : %d %v", code, r)
	}
	contenu := make([]byte, 100<<10) // au hasard : PostgreSQL ne le comprime pas, comme un JPEG
	_, _ = rand.Read(contenu)
	e.sql("INSERT INTO fichiers (evenement_id, type_media, contenu, recu_le) VALUES ($1, 'image/jpeg', $2, $3)",
		id, contenu, recu)
	return id
}

// Photos effacées quand le disque se remplit (RG-ECO-14, D-367) : plus de 7
// jours, sans abonnement, pas celles d'avant la règle, les plus anciennes
// d'abord et jamais plus que la place demandée.
func TestEffacementMedias(t *testing.T) {
	e := nouvelEssai(t)
	t0 := time.Now().Add(-30 * 24 * time.Hour)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	abo, bateau2, tel2 := e.marin("abo@exemple.org", "Abonné", "Brise")
	e.abonner("abo@exemple.org")
	horloge(e, t0)
	id, _, _ := e.naviguer(nav, bateau, tel, t0, nil)
	id2, _, _ := e.naviguer(abo, bateau2, tel2, t0, nil)
	garde := e.fichierEssai(nav, id, t0)
	e.sql("UPDATE fichiers SET a_garder = true WHERE evenement_id = $1", garde)
	vieille := e.fichierEssai(nav, id, t0.Add(time.Hour))
	abonnee := e.fichierEssai(abo, id2, t0)
	suivante := e.fichierEssai(nav, id, t0.Add(2*time.Hour))
	maintenant := t0.Add(20 * 24 * time.Hour)
	recente := e.fichierEssai(nav, id, maintenant.Add(-6*24*time.Hour))
	horloge(e, maintenant)
	presents := func(quand string, attendus ...string) {
		t.Helper()
		if n := e.compter("SELECT count(*) FROM fichiers"); n != len(attendus) {
			t.Fatalf("%s : %d fichiers, %d attendus", quand, n, len(attendus))
		}
		for _, x := range attendus {
			if e.compter("SELECT count(*) FROM fichiers WHERE evenement_id = '"+x+"'") != 1 {
				t.Fatalf("%s : fichier %s effacé", quand, x)
			}
		}
	}
	avant := margeMedias
	t.Cleanup(func() { margeMedias = avant })
	jouer := func(part float64, marge int64) {
		t.Helper()
		e.a.systeme.disque = func(string) (float64, error) { return part, nil }
		margeMedias = marge
		if err := e.a.effacerMedias(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	var libre int64
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT pg_total_relation_size('fichiers') - (sum(octet_length(contenu)) * 1.05)::bigint FROM fichiers").Scan(&libre); err != nil {
		t.Fatal(err)
	}
	libre = max(0, libre)
	jouer(84, 1<<30)
	presents("sous le seuil", garde, vieille, abonnee, suivante, recente)
	jouer(90, libre+50<<10)
	presents("un peu de place", garde, abonnee, suivante, recente)
	jouer(90, libre+50<<10)
	presents("place déjà libre dans la table", garde, abonnee, suivante, recente)
	jouer(90, 1<<30)
	presents("beaucoup de place", garde, abonnee, recente)
	if code, _ := e.appel("GET", "/fichiers/"+vieille, nav, nil); code != 404 {
		t.Fatalf("fichier effacé : %d", code)
	}
	if e.compter("SELECT count(*) FROM evenements WHERE id = '"+vieille+"' AND fichier_efface_le IS NOT NULL AND supprime_le IS NULL") != 1 {
		t.Fatal("événement du journal perdu ou non marqué")
	}
	if page := e.webConnecte("nav@exemple.org").envoyer("GET", "/nautilink/navigations/"+id, nil).Body.String(); !strings.Contains(page, "Photo effacée du serveur") {
		t.Fatal("effacement non dit sur la page de la navigation")
	}
}

func (e *essai) abonner(email string) {
	e.t.Helper()
	if _, err := e.a.b.pool.Exec(e.t.Context(), `INSERT INTO abonnements (utilisateur_id, canal, debut, fin)
		SELECT id, 'web', '2026-01-01T00:00:00Z', '2036-01-01T00:00:00Z' FROM utilisateurs WHERE email = $1`, email); err != nil {
		e.t.Fatal(err)
	}
}

const routeFCM = "POST /v1/projects/nautilink-essai/messages:send"

func (e *essai) telephonePush(jeton, plateforme, push string) {
	e.t.Helper()
	if code, r := e.appel("PUT", "/appareils/"+uuid(e.t), jeton, map[string]any{"plateforme": plateforme, "jetonPush": push}); code != 200 && code != 201 {
		e.t.Fatalf("téléphone : %d %v", code, r)
	}
}
