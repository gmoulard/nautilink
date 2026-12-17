package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// lignesQuiCitent : nombre de lignes, toutes tables confondues, dont le texte
// contient l'une des valeurs (identifiants, adresse e-mail), sauf les tables
// exclues.
func (e *essai) lignesQuiCitent(sauf []string, valeurs ...string) map[string]int {
	e.t.Helper()
	rows, err := e.a.b.pool.Query(e.t.Context(), `SELECT table_name FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE'`)
	if err != nil {
		e.t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			e.t.Fatal(err)
		}
		tables = append(tables, n)
	}
	rows.Close()
	trouve := map[string]int{}
	for _, t := range tables {
		exclue := false
		for _, s := range sauf {
			exclue = exclue || s == t
		}
		if exclue {
			continue
		}
		for _, v := range valeurs {
			if n := e.compter("SELECT count(*) FROM "+t+" x WHERE x::text ILIKE '%' || $1 || '%'", v); n > 0 {
				trouve[t+" ("+v+")"] += n
			}
		}
	}
	return trouve
}

// TestSupprimerMonCompte : RG-CPT-14 (TS-CPT-13) : mot de passe exigé, puis
// plus aucune ligne du compte dans aucune table, fichiers compris ; les amis
// qui suivaient ses navigations n'y ont plus accès ; e-mail de confirmation.
func TestSupprimerMonCompte(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	idNav := e.id(nav)
	e.abonner("nav@exemple.org")
	e.appel("PATCH", "/parametres", nav, map[string]any{"frequenceParDefaut": 30})
	e.appel("PUT", "/appareils/"+tel, nav, map[string]any{"plateforme": "android", "jetonPush": "jeton-push-nav"})

	// Une navigation avec positions, une photo et une note vocale (fichiers).
	t0 := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	navigation := uuid(t)
	d := demarrage(bateau, tel, t0, 47, -3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+navigation, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	pos := uuid(t)
	if code, _ := e.appel("PUT", "/navigations/"+navigation+"/evenements/"+pos, nav, position(pos, t0.Add(30*time.Minute), 2, 47.1, -3.1)); code != 201 {
		t.Fatalf("position : %d", code)
	}
	photo, vocale := uuid(t), uuid(t)
	if code, _ := e.appel("PUT", "/navigations/"+navigation+"/evenements/"+photo, nav, map[string]any{"type": "photo",
		"heureAcquisition": heure(time.Now()), "fichier": map[string]any{"typeMedia": "image/jpeg"}}); code != 201 {
		t.Fatal("photo")
	}
	if code := e.fichier("PUT", photo, nav, "image/jpeg", append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 100)...)); code != 204 {
		t.Fatalf("fichier de la photo : %d", code)
	}
	if code, r := e.appel("PUT", "/navigations/"+navigation+"/evenements/"+vocale, nav, map[string]any{"type": "note_vocale",
		"heureAcquisition": heure(time.Now()), "fichier": map[string]any{"typeMedia": "audio/mp4", "dureeSecondes": 10}}); code != 201 {
		t.Fatalf("note vocale : %d %v", code, r)
	}
	if code := e.fichier("PUT", vocale, nav, "audio/mp4", append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p'}, bytes.Repeat([]byte{2}, 100)...)); code != 204 {
		t.Fatalf("fichier de la note vocale : %d", code)
	}
	if e.compter("SELECT count(*) FROM fichiers") != 2 {
		t.Fatal("deux fichiers attendus avant la suppression")
	}

	// Léa suit ses navigations ; il suit celles de Tom ; un ami sans compte.
	lea := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, lea, "lea@exemple.org", "navigateur", "")
	if code, _ := e.appel("GET", "/navigations/"+navigation, lea, nil); code != 200 {
		t.Fatalf("Léa suit la navigation : %d", code)
	}
	tom, _, _ := e.marin("tom@exemple.org", "Tom", "Mistral")
	e.suivreParLeLien(tom, nav, "navigateur")
	e.appel("POST", "/contacts", nav, map[string]any{"nom": "Paul", "telephone": "06 11 22 33 44"})
	// Une alerte SOS.
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, alerteSos(bateau, navigation, t0.Add(time.Hour), true)); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	// Chaque invitant devient ami de son invité (RG-PAR-14) : deux accès
	// donnés, deux reçus.
	if e.compter("SELECT count(*) FROM acces WHERE navigateur_id = $1 OR ami_id = $1", idNav) != 4 {
		t.Fatal("accès donnés et reçus attendus")
	}

	// Le profil dit que le compte a un mot de passe.
	if _, p := e.appel("GET", "/compte", nav, nil); p["avecMotDePasse"] != true {
		t.Fatalf("avecMotDePasse : %v", p)
	}
	// Mauvais mot de passe : rien n'est supprimé.
	if code, r := e.appel("POST", "/compte/suppression", nav, map[string]any{"motDePasse": "faux"}); code != 403 {
		t.Fatalf("mauvais mot de passe : %d %v", code, r)
	}
	if code, _ := e.appel("GET", "/compte", nav, nil); code != 200 {
		t.Fatal("compte supprimé malgré un mauvais mot de passe")
	}
	if code, _ := e.appel("POST", "/compte/suppression", "", map[string]any{"motDePasse": "motdepasse"}); code != 401 {
		t.Fatalf("sans session : %d", code)
	}

	// Avant : le compte est cité par plusieurs tables (la recherche les trouve).
	if l := e.lignesQuiCitent(nil, idNav); len(l) < 8 {
		t.Fatalf("tables qui citent le compte avant la suppression : %v", l)
	}
	n0 := e.courrier.nombre()
	if code, r := e.appel("POST", "/compte/suppression", nav, map[string]any{"motDePasse": "motdepasse"}); code != 204 {
		t.Fatalf("suppression : %d %v", code, r)
	}
	if e.courrier.nombre() != n0+1 || !strings.Contains(e.courrier.dernier(t, "nav@exemple.org"), "supprimés") {
		t.Fatal("e-mail de confirmation attendu")
	}
	// Plus aucune ligne du compte, de son bateau ni de sa navigation, dans aucune table.
	if l := e.lignesQuiCitent(nil, idNav, bateau, navigation, tel, "jeton-push-nav", "Alizé"); len(l) > 0 {
		t.Fatalf("lignes restantes : %v", l)
	}
	// Son adresse ne reste que dans le carnet d'amis de Tom (ses données à lui).
	if l := e.lignesQuiCitent([]string{"contacts", "invitations"}, "nav@exemple.org"); len(l) > 0 {
		t.Fatalf("adresse restante : %v", l)
	}
	if e.compter("SELECT count(*) FROM fichiers") != 0 {
		t.Fatal("fichiers restants")
	}
	// Session fermée ; Léa n'a plus accès à la navigation ; Tom garde son bateau.
	if code, _ := e.appel("GET", "/compte", nav, nil); code != 401 {
		t.Fatalf("session après suppression : %d", code)
	}
	if code, _ := e.appel("GET", "/navigations/"+navigation, lea, nil); code != 404 {
		t.Fatalf("Léa après la suppression : %d", code)
	}
	if code, _ := e.appel("GET", "/compte", tom, nil); code != 200 {
		t.Fatal("le compte de Tom doit rester")
	}
	// Plus de connexion possible avec l'adresse ; elle peut créer un nouveau compte.
	if code, _ := e.appel("POST", "/sessions", "", map[string]string{"email": "nav@exemple.org", "motDePasse": "motdepasse"}); code != 401 {
		t.Fatalf("connexion après suppression : %d", code)
	}
	e.compte("nav@exemple.org", "Navigateur")
}

// TestSupprimerMonCompteGoogle : compte sans mot de passe : nouvelle
// connexion par Google (jeton d'identité de ce compte) exigée.
func TestSupprimerMonCompteGoogle(t *testing.T) {
	e := nouvelEssai(t)
	f := nouveauFournisseurEssai(t)
	e.a.verificateurs["google"] = &verificateurIdentite{nom: "google", emetteurs: []string{"https://accounts.google.com"},
		adresseCles: f.srv.URL, clients: []string{"client-nautilink"}}
	jeton := func(sujet, email string) string {
		return f.jeton(map[string]any{"iss": "https://accounts.google.com", "aud": "client-nautilink", "sub": sujet,
			"email": email, "email_verified": true, "name": "Voile", "exp": time.Now().Add(time.Hour).Unix()})
	}
	code, s := e.appel("POST", "/sessions", "", map[string]string{"fournisseur": "google",
		"jetonIdentite": jeton("g-1", "voile@exemple.org"), "avertissementVersion": versionAvertissement})
	if code != 200 {
		t.Fatalf("connexion Google : %d %v", code, s)
	}
	j := s["jetonAcces"].(string)
	id := e.id(j)
	if _, p := e.appel("GET", "/compte", j, nil); p["avecMotDePasse"] != false {
		t.Fatalf("avecMotDePasse : %v", p)
	}
	autre := e.compte("autre@exemple.org", "Autre")
	_ = autre
	// Trois confirmations fausses, puis le compte est bloqué 1 minute (RG-CPT-17).
	for _, c := range []struct {
		nom   string
		corps map[string]any
		code  int
	}{
		{"sans confirmation", map[string]any{}, 403},
		{"mot de passe", map[string]any{"motDePasse": ""}, 403},
		{"autre identité", map[string]any{"fournisseur": "google", "jetonIdentite": jeton("g-2", "autre@exemple.org")}, 403},
		{"jeton faux après 3 essais", map[string]any{"fournisseur": "google", "jetonIdentite": "faux"}, 429},
	} {
		if code, r := e.appel("POST", "/compte/suppression", j, c.corps); code != c.code {
			t.Fatalf("%s : %d %v", c.nom, code, r)
		}
	}
	// Une minute plus tard, le blocage est levé.
	e.a.limConnexionEmail.maint = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if code, r := e.appel("POST", "/compte/suppression", j, map[string]any{"fournisseur": "google",
		"jetonIdentite": jeton("g-1", "voile@exemple.org")}); code != 204 {
		t.Fatalf("suppression : %d %v", code, r)
	}
	if l := e.lignesQuiCitent(nil, id, "g-1", "voile@exemple.org"); len(l) > 0 {
		t.Fatalf("lignes restantes : %v", l)
	}
}

// TestSupprimerMonCompteWeb : « Mon compte » de l'Application web : case et
// mot de passe exigés, puis déconnexion et message.
func TestSupprimerMonCompteWeb(t *testing.T) {
	e := nouvelEssai(t)
	e.compte("web@exemple.org", "Web")
	web := e.webConnecte("web@exemple.org")
	if rec := web.envoyer("GET", "/nautilink/compte", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Supprimer mon compte") {
		t.Fatalf("page Mon compte : %d", rec.Code)
	}
	if rec := web.envoyer("POST", "/nautilink/compte/suppression", map[string]string{"motdepasse": "motdepasse"}); rec.Code != 422 {
		t.Fatalf("sans la case : %d", rec.Code)
	}
	if rec := web.envoyer("POST", "/nautilink/compte/suppression", map[string]string{"motdepasse": "faux", "confirmation": "oui"}); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "Mot de passe incorrect") {
		t.Fatalf("mauvais mot de passe : %d", rec.Code)
	}
	rec := web.envoyer("POST", "/nautilink/compte/suppression", map[string]string{"motdepasse": "motdepasse", "confirmation": "oui"})
	if rec.Code != 303 || !strings.Contains(rec.Header().Get("Location"), "ok=compte_supprime") {
		t.Fatalf("suppression : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if e.compter("SELECT count(*) FROM utilisateurs WHERE email = 'web@exemple.org'") != 0 {
		t.Fatal("compte non supprimé")
	}
	if rec := web.envoyer("GET", "/nautilink/compte", nil); rec.Code != 303 {
		t.Fatalf("Mon compte après suppression : %d", rec.Code)
	}
}

// TestRenduSuppressionCompteParDefaut : « Mon compte » de l'Application web
// propose « Supprimer mon compte » à un compte par défaut, sans mot de passe
// (RG-CPT-14, RG-CPT-25, TS-CPT-26) ; avec un mot de passe, il est demandé ;
// un autre compte sans mot de passe (Google, Apple) est renvoyé à
// l'application mobile.
func TestRenduSuppressionCompteParDefaut(t *testing.T) {
	// Seule la carte « Supprimer mon compte » compte : celle de « Protéger
	// mon compte » a ses propres champs de mot de passe.
	carte := func(p profilJSON) string {
		page := rendu(t, "compte.html", &donneesPage{Base: "/nautilink", Connecte: true, EmailVerifie: true, D: p})
		i := strings.Index(page, `id="suppression"`)
		if i < 0 {
			t.Fatal("carte « Supprimer mon compte » absente")
		}
		return page[i:]
	}
	const formulaire = `action="/nautilink/compte/suppression"`
	const renvoi = "supprimez-le depuis l'application mobile"

	pd := carte(profilJSON{ParDefaut: true})
	if !strings.Contains(pd, formulaire) || !strings.Contains(pd, `name="confirmation"`) || strings.Contains(pd, `name="motdepasse"`) || strings.Contains(pd, renvoi) {
		t.Errorf("compte par défaut : suppression sans mot de passe attendue :\n%s", pd)
	}
	mdp := carte(profilJSON{AvecMotDePasse: true})
	if !strings.Contains(mdp, formulaire) || !strings.Contains(mdp, `name="confirmation"`) || !strings.Contains(mdp, `name="motdepasse"`) || strings.Contains(mdp, renvoi) {
		t.Errorf("compte avec mot de passe : confirmation et mot de passe attendus :\n%s", mdp)
	}
	autre := carte(profilJSON{})
	if strings.Contains(autre, formulaire) || !strings.Contains(autre, renvoi) {
		t.Errorf("compte sans mot de passe (Google, Apple) : renvoi à l'application mobile attendu :\n%s", autre)
	}
}
