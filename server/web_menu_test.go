package main

import (
	"strings"
	"testing"
)

// TestRubriqueDe : entrée du menu de chaque page (D-178, RG-WEB-10).
func TestRubriqueDe(t *testing.T) {
	for chemin, attendu := range map[string]string{"/": "log", "": "log", "/navigations/abc": "log", "/navigations/abc/pdf": "log",
		"/demarrer": "log", "/bateaux": "bateaux", "/bateaux/b1": "bateaux", "/contacts/c1": "contacts", "/quota": "quota",
		"/quota/abonnement/retour": "quota", "/alertes-sos": "alertes-sos", "/mot-de-passe": "compte", "/mot-de-passe-oublie": "connexion"} {
		if r := rubriqueDe(chemin); r != attendu {
			t.Errorf("%q : %q, attendu %q", chemin, r, attendu)
		}
	}
}

// TestRenduMenu : boutons du menu, celui de la page ouverte marqué
// (aria-current, bleu foncé), « Se déconnecter » au même style.
func TestRenduMenu(t *testing.T) {
	s := rendu(t, "message.html", &donneesPage{Base: "/nautilink", Connecte: true, Rubrique: "quota"})
	if !strings.Contains(s, `<a href="/nautilink/quota" aria-current="page">Quota et abonnement</a>`) || strings.Count(s, `aria-current="page"`) != 1 ||
		!strings.Contains(s, `<button class="menu" type="submit">Se déconnecter</button>`) {
		t.Fatalf("menu : %s", s)
	}
	if s := rendu(t, "message.html", &donneesPage{Base: "/nautilink", Rubrique: "connexion"}); !strings.Contains(s, `<a href="/nautilink/connexion" aria-current="page">Se connecter</a>`) {
		t.Fatal("menu hors connexion")
	}
}

// TestPiedUtilisateur : nom et adresse du compte connecté dans le pied de
// page (05-identite-marque.md, demande du 2026-12-07) ; rien hors connexion.
func TestPiedUtilisateur(t *testing.T) {
	s := rendu(t, "message.html", &donneesPage{Base: "/nautilink", Connecte: true, Nom: "Guillaume Moulard", Email: "guillaume@exemple.org"})
	if !strings.Contains(s, `<p class="utilisateur">user : Guillaume Moulard &lt;guillaume@exemple.org&gt;</p>`) {
		t.Fatalf("pied de page : %s", s)
	}
	if s := rendu(t, "message.html", &donneesPage{Base: "/nautilink"}); strings.Contains(s, "user :") {
		t.Fatal("pied de page hors connexion")
	}
}

// TestIconeOnglet : logo NautiLink dans l'onglet du navigateur Internet, sur
// les pages de l'Application web et de l'espace administrateur (TODO-6.27).
func TestIconeOnglet(t *testing.T) {
	var web, admin strings.Builder
	if err := pages.ExecuteTemplate(&web, "message.html", &donneesPage{Base: "/nautilink", Connecte: true}); err != nil {
		t.Fatal(err)
	}
	if err := pages.ExecuteTemplate(&admin, "admin-message.html", &donneesAdmin{Base: "/nautilink", BaseAdmin: "/nautilink-admin", Connecte: true}); err != nil {
		t.Fatal(err)
	}
	for nom, s := range map[string]string{"Application web": web.String(), "espace administrateur": admin.String()} {
		if !strings.Contains(s, `<link rel="icon" type="image/png" sizes="96x96" href="/nautilink/static/logo-nautilink.png">`) {
			t.Errorf("%s : icône de l'onglet absente", nom)
		}
	}
}

// TestMenuAdmin : page ouverte du menu de l'administration marquée
// (aria-current, turquoise foncé, D-207).
func TestMenuAdmin(t *testing.T) {
	for chemin, attendu := range map[string]string{"": "tableau", "/": "tableau", "/utilisateurs": "utilisateurs",
		"/utilisateurs/u1": "utilisateurs", "/bateaux/b1": "bateaux", "/reglages": "reglages"} {
		if r := rubriqueAdminDe(chemin); r != attendu {
			t.Errorf("%q : %q, attendu %q", chemin, r, attendu)
		}
	}
	var b strings.Builder
	if err := pages.ExecuteTemplate(&b, "admin-message.html", &donneesAdmin{Base: "/nautilink", BaseAdmin: "/nautilink-admin", Connecte: true, Rubrique: "bateaux"}); err != nil {
		t.Fatal(err)
	}
	if s := b.String(); !strings.Contains(s, `<a href="/nautilink-admin/bateaux" aria-current="page">Bateaux</a>`) || strings.Count(s, `aria-current="page"`) != 1 {
		t.Fatalf("menu de l'administration : %s", s)
	}
}
