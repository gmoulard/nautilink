package main

import (
	"strings"
	"testing"
)

const cleEssai = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

func avecCle(t *testing.T) {
	c, err := nouveauChiffreur(cleEssai)
	if err != nil {
		t.Fatal(err)
	}
	coffreSecrets = c
	t.Cleanup(func() { coffreSecrets = nil })
}

// TestChiffrer : D-437, aller et retour, valeur en clair d'avant la clé.
func TestChiffrer(t *testing.T) {
	if _, err := nouveauChiffreur("court"); err == nil {
		t.Fatal("clé invalide acceptée")
	}
	if chiffrer("x") != "x" {
		t.Fatal("chiffré sans clé")
	}
	avecCle(t)
	c := chiffrer("secret")
	if !strings.HasPrefix(c, prefixeChiffre) || c == chiffrer("secret") {
		t.Fatalf("chiffrement : %q", c)
	}
	if v, err := dechiffrer(c); err != nil || v != "secret" {
		t.Fatalf("déchiffrement : %q %v", v, err)
	}
	if v, _ := dechiffrer("clair"); v != "clair" {
		t.Fatal("valeur en clair")
	}
	if _, err := dechiffrer(prefixeChiffre + "AAAA"); err == nil {
		t.Fatal("valeur abîmée acceptée")
	}
}

// TestSecretsEnBase : D-437, liens d'invitation et lien public chiffrés en
// base, toujours valables ; valeurs en clair d'avant la clé chiffrées.
func TestSecretsEnBase(t *testing.T) {
	avecCle(t)
	TestInvitationsEtAcces(t)
	TestLienPublic(t)
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	id, _, _ := e.naviguer(nav, bateau, tel, e.a.maintenant(), nil)
	if e.compter("SELECT count(*) FROM navigations WHERE id = $1 AND jeton_public LIKE 'c1:%'", id) != 1 {
		t.Fatal("jeton public en clair")
	}
	ctx := t.Context()
	if _, err := e.a.b.pool.Exec(ctx, "INSERT INTO reglages (cle, valeur, modifie_par) VALUES ($1, '{}', 'essai')", cleSMTP); err != nil {
		t.Fatal(err)
	}
	if _, err := e.a.b.pool.Exec(ctx, "UPDATE navigations SET jeton_public = 'clair-0123456789-0123456789-0123456789' WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if err := chiffrerExistants(ctx, e.a.b.pool.Pool); err != nil {
		t.Fatal(err)
	}
	if e.compter("SELECT count(*) FROM reglages WHERE cle = $1 AND valeur LIKE 'c1:%'", cleSMTP) != 1 ||
		e.compter("SELECT count(*) FROM navigations WHERE id = $1 AND jeton_public LIKE 'c1:%'", id) != 1 {
		t.Fatal("valeurs en clair restées")
	}
	if _, _, _, ok, err := e.a.reglageSMTPEcran(ctx); !ok || err != nil {
		t.Fatalf("réglage SMTP illisible : %v", err)
	}
}
