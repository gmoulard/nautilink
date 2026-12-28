package main

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// cibles : « compte:téléphone ou navigateur » notifiés (RG-BAT-08).
func (e *essai) cibles() []string {
	e.t.Helper()
	l, err := e.a.b.pool.Query(e.t.Context(), `SELECT u.email || ':' || ap.id FROM (`+appareilsPush+`) ap
		JOIN utilisateurs u ON u.id = ap.utilisateur_id ORDER BY 1`)
	if err != nil {
		e.t.Fatal(err)
	}
	r, err := pgx.CollectRows(l, pgx.RowTo[string])
	if err != nil {
		e.t.Fatal(err)
	}
	return r
}

// TestPlusieursComptesParTelephone : RG-BAT-08 : une fiche par couple
// téléphone et compte, notifications au dernier connecté, retour au compte
// d'avant à la déconnexion, les deux pendant une navigation.
func TestPlusieursComptesParTelephone(t *testing.T) {
	e := nouvelEssai(t)
	a, bateau, tel := e.marin("a@exemple.org", "Anne", "Alizé")
	b := e.compte("b@exemple.org", "Bruno")
	enregistrer := func(jeton, push string) {
		t.Helper()
		if code, r := e.appel("PUT", "/appareils/"+tel, jeton, map[string]any{"plateforme": "android", "jetonPush": push}); code != 200 {
			t.Fatalf("enregistrement : %d %v", code, r)
		}
	}
	attendre := func(quand string, attendu ...string) {
		t.Helper()
		if c := e.cibles(); !slices.Equal(c, attendu) {
			t.Fatalf("%s : %v, attendu %v", quand, c, attendu)
		}
	}
	A, B := "a@exemple.org:"+tel, "b@exemple.org:"+tel
	enregistrer(a, "j1")
	enregistrer(b, "j2")
	attendre("dernier connecté", B)
	if n := e.compter("SELECT count(*) FROM appareils WHERE id = $1 AND jeton_push = 'j2'", tel); n != 2 {
		t.Fatalf("jeton du téléphone sur les deux fiches : %d", n)
	}
	if code, _ := e.appel("DELETE", "/sessions/courante", b, nil); code != 204 {
		t.Fatal("déconnexion")
	}
	attendre("déconnexion du dernier", A)

	// Navigation d'Anne en cours : les deux comptes jusqu'à la fin.
	d := demarrage(bateau, tel, time.Now().Add(-time.Hour).Truncate(time.Second), 47.7, -3.36)
	d["debut"].(map[string]any)["id"] = uuid(t)
	nav := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+nav, a, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	c := e.compte("c@exemple.org", "Chloé")
	enregistrer(c, "j2")
	attendre("navigation en cours", A, "c@exemple.org:"+tel)
	e.sql("UPDATE navigations SET fin_enregistree = now() WHERE id = $1", nav)
	attendre("navigation finie", "c@exemple.org:"+tel)

	// Navigateur Internet : même règle.
	abonner := func(email string) {
		e.sql(`INSERT INTO abonnements_web_push (endpoint, utilisateur_id, p256dh, auth)
			SELECT 'nav-web', id, 'p', 'a' FROM utilisateurs WHERE email = $1`, email)
	}
	e.sql("DELETE FROM appareils")
	abonner("a@exemple.org")
	abonner("c@exemple.org")
	attendre("navigateur Internet", "c@exemple.org:nav-web")
}

// TestMigrationPlusieursComptes : les fiches et abonnements existants sont
// gardés et restent notifiés.
func TestMigrationPlusieursComptes(t *testing.T) {
	e := nouvelEssai(t)
	toutes := migrations
	t.Cleanup(func() { migrations = toutes })
	e.sql("DROP SCHEMA public CASCADE; CREATE SCHEMA public")
	migrations = toutes[:len(toutes)-1]
	if err := migrer(t.Context(), e.a.b.pool); err != nil {
		t.Fatal(err)
	}
	const tel = "11111111-1111-4111-8111-111111111111"
	e.sql(`INSERT INTO utilisateurs (email, nom, avertissement_version, avertissement_accepte_le) VALUES ('a@exemple.org', 'Anne', '1', now())`)
	e.sql(`INSERT INTO appareils (id, utilisateur_id, plateforme, jeton_push, secret_empreinte)
		SELECT '` + tel + `', id, 'android', 'j1', 'x' FROM utilisateurs`)
	e.sql(`INSERT INTO abonnements_web_push (endpoint, utilisateur_id, p256dh, auth) SELECT 'nav-web', id, 'p', 'a' FROM utilisateurs`)
	migrations = toutes
	if err := migrer(t.Context(), e.a.b.pool); err != nil {
		t.Fatal(err)
	}
	if c := e.cibles(); !slices.Equal(c, []string{"a@exemple.org:" + tel, "a@exemple.org:nav-web"}) {
		t.Fatalf("après migration : %v", c)
	}
	if n := e.compter("SELECT count(*) FROM appareils WHERE connecte_le = mis_a_jour_le AND secret_empreinte = 'x'"); n != 1 {
		t.Fatalf("fiche existante : %d", n)
	}
}

// TestDeconnexionCompteQuitte : RG-BAT-08 : un compte déconnecté ne redevient
// pas destinataire, sauf s'il est le seul encore connecté.
func TestDeconnexionCompteQuitte(t *testing.T) {
	for _, cas := range []struct {
		comptes, sorties []string
		reste            string
	}{
		{[]string{"a", "b", "c"}, []string{"c", "b"}, "a"},
		{[]string{"a", "b"}, []string{"b", "a"}, "a"},
		{[]string{"a", "b", "c"}, []string{"a", "c"}, "b"},
	} {
		e := nouvelEssai(t)
		tel, jetons := uuid(t), map[string]string{}
		enregistrer := func(x string) {
			t.Helper()
			if code, r := e.appel("PUT", "/appareils/"+tel, jetons[x], map[string]any{"plateforme": "android", "jetonPush": "j"}); code != 200 {
				t.Fatalf("enregistrement : %d %v", code, r)
			}
		}
		for _, x := range cas.comptes {
			jetons[x] = e.compte(x+"@exemple.org", x)
			enregistrer(x)
		}
		for _, x := range cas.sorties {
			if code, _ := e.appel("DELETE", "/sessions/courante", jetons[x], nil); code != 204 {
				t.Fatal("déconnexion")
			}
		}
		if c := e.cibles(); !slices.Equal(c, []string{cas.reste + "@exemple.org:" + tel}) {
			t.Errorf("%v puis déconnexion de %v : %v", cas.comptes, cas.sorties, c)
		}
		if e.compter("SELECT count(*) FROM appareils WHERE quitte") == 0 {
			t.Error("aucune fiche marquée")
		}
	}
}

// TestFinAlerteCompteDuTelephone : la fin de l'alerte de retard ne part pas à
// un autre compte du téléphone, même ami, qui n'a pas reçu l'alerte.
func TestFinAlerteCompteDuTelephone(t *testing.T) {
	e, _, f, nav, id, _, t0 := navigationEnRetard(t)
	var tel string
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT id::text FROM appareils WHERE jeton_push = 'apns-anne'").Scan(&tel); err != nil {
		t.Fatal(err)
	}
	zoe := e.compte("zoe@exemple.org", "Zoé")
	e.suivre(nav, zoe, "zoe@exemple.org", "navigateur", "")
	e.appel("PUT", "/appareils/"+tel, zoe, map[string]any{"plateforme": "ios", "jetonPush": "apns-anne"})
	avant := f.nombre("POST /3/device/apns-anne")
	p := position(uuid(t), t0.Add(62*time.Minute), 2, 47.1, -3.1)
	if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
		t.Fatalf("position : %d %v", code, r)
	}
	e.sql("UPDATE evenements SET recu_le = $2 WHERE id = $1", p["id"], t0.Add(62*time.Minute))
	e.jouerRetard(t0.Add(63 * time.Minute))
	if n := f.nombre("POST /3/device/apns-anne") - avant; n != 0 {
		t.Errorf("fin d'alerte envoyée au compte de Zoé : %d", n)
	}
}

// TestFusionNavigationsRejointes : la fusion par lien n'efface que les
// navigations rejointes du compte fusionné.
func TestFusionNavigationsRejointes(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("x@exemple.org", "Xavier", "Alizé")
	_, _, telB := e.marin("d@exemple.org", "Défaut", "Brise")
	e.compte("k@exemple.org", "Karim")
	autre, code, r := e.naviguer(nav, bateau, tel, time.Now().Add(-time.Hour), nil)
	if code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	e.sql("INSERT INTO navigations_rejointes (navigation_id, appareil_id) VALUES ($1, $2)", autre, telB)
	var d, k string
	if err := e.a.b.pool.QueryRow(t.Context(), `SELECT (SELECT id::text FROM utilisateurs WHERE email = 'd@exemple.org'),
		(SELECT id::text FROM utilisateurs WHERE email = 'k@exemple.org')`).Scan(&d, &k); err != nil {
		t.Fatal(err)
	}
	e.sql("UPDATE utilisateurs SET par_defaut = true WHERE id = $1", d)
	if err := e.a.fusionner(t.Context(), d, k, true); err != nil {
		t.Fatal(err)
	}
	if n := e.compter("SELECT count(*) FROM navigations_rejointes WHERE navigation_id = $1", autre); n != 1 {
		t.Errorf("navigation rejointe d'un autre compte : %d", n)
	}
}

// TestNotificationsWebParCompte : « Désactiver » ne coupe que le compte qui le
// demande, et un compte ne réécrit pas les clés des autres (RG-BAT-08).
func TestNotificationsWebParCompte(t *testing.T) {
	e := nouvelEssai(t)
	e.a.push = &envoiPush{vapid: cleVapidEssai(t), synchrone: true}
	e.compte("a@exemple.org", "Anne")
	e.compte("b@exemple.org", "Bruno")
	a, b := e.webConnecte("a@exemple.org"), e.webConnecte("b@exemple.org")
	const adresse = "https://fcm.googleapis.com/essai"
	_, abA := nouveauNavigateurPush(t, adresse)
	_, abB := nouveauNavigateurPush(t, adresse)
	poster := func(n *navigateurWeb, chemin string, ab abonnementWeb) *httptest.ResponseRecorder {
		t.Helper()
		c, _ := json.Marshal(ab)
		return n.envoyerCorps("POST", "/nautilink/notifications-navigateur"+chemin, strings.NewReader(string(c)), "application/json")
	}
	attendre := func(quand string, code, attendu int, comptes ...string) {
		t.Helper()
		var voulu []string
		for _, x := range comptes {
			voulu = append(voulu, x+"@exemple.org:"+adresse)
		}
		if code != attendu || !slices.Equal(e.cibles(), voulu) {
			t.Fatalf("%s : %d %v, attendu %d %v", quand, code, e.cibles(), attendu, voulu)
		}
	}
	attendre("abonnement d'Anne", poster(a, "", abA).Code, 204, "a")
	attendre("abonnement de Bruno", poster(b, "", abB).Code, 204, "b")
	if e.compter("SELECT count(*) FROM abonnements_web_push WHERE p256dh = $1", abA.Keys.P256dh) != 1 {
		t.Fatal("clés d'Anne réécrites")
	}
	attendre("Bruno désactive", poster(b, "/retrait", abB).Code, 200, "a")
	attendre("page suivante de Bruno", poster(b, "", abB).Code, 200, "a")
	attendre("Bruno active", poster(b, "?activer=1", abB).Code, 204, "b")
	attendre("Bruno désactive de nouveau", poster(b, "/retrait", abB).Code, 200, "a")
	attendre("Anne désactive, dernière", poster(a, "/retrait", abA).Code, 204)
	if e.compter("SELECT count(*) FROM abonnements_web_push") != 0 {
		t.Fatal("fiches gardées après désabonnement")
	}
}
