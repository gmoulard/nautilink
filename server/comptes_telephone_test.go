package main

import (
	"slices"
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
