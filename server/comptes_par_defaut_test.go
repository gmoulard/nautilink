package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// compteParDefaut : crée un compte par défaut et rend son jeton d'accès,
// son jeton de renouvellement et son libellé (RG-CPT-18, RG-CPT-19).
func (e *essai) compteParDefaut() (acces, renouv, libelle string) {
	e.t.Helper()
	code, s := e.appel("POST", "/comptes/par-defaut", "", map[string]string{"avertissementVersion": versionAvertissement})
	if code != http.StatusCreated {
		e.t.Fatalf("compte par défaut : %d %v", code, s)
	}
	return s["jetonAcces"].(string), s["jetonRenouvellement"].(string), s["libelle"].(string)
}

func TestCompteParDefautCreation(t *testing.T) {
	e := nouvelEssai(t)
	if code, _ := e.appel("POST", "/comptes/par-defaut", "", map[string]string{}); code != 422 {
		t.Fatalf("sans avertissement : %d", code)
	}
	j, _, libelle := e.compteParDefaut()
	if !strings.HasPrefix(libelle, "anonyme_") || len(libelle) != len("anonyme_")+6 {
		t.Fatalf("libellé %q", libelle)
	}
	// Deux comptes par défaut coexistent sans adresse (index d'unicité partiel).
	j2, _, libelle2 := e.compteParDefaut()
	if libelle2 == libelle || e.id(j2) == e.id(j) {
		t.Fatal("deux comptes par défaut identiques")
	}
	_, c := e.appel("GET", "/compte/par-defaut", j, nil)
	if c["parDefaut"] != true || c["libelle"] != libelle || c["vide"] != true {
		t.Fatalf("état : %v", c)
	}
	// Bateau « Mon bateau » créé d'office (RG-CPT-20).
	_, bateaux := e.liste("GET", "/bateaux", j, nil)
	if len(bateaux) != 1 || bateaux[0]["nom"] != nomBateauParDefaut {
		t.Fatalf("bateaux : %v", bateaux)
	}
	// Au plus 5 créations par adresse IP et par jour (RG-CPT-18).
	for i := 0; i < 3; i++ {
		e.compteParDefaut()
	}
	if code, _ := e.appel("POST", "/comptes/par-defaut", "", map[string]string{"avertissementVersion": versionAvertissement}); code != 429 {
		t.Fatalf("sixième création : %d", code)
	}
	// La session ne s'expire pas (RG-CPT-19).
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE sessions SET derniere_utilisation = now() - interval '400 days'"); err != nil {
		t.Fatal(err)
	}
	if code, _ := e.appel("GET", "/compte", j, nil); code != 200 {
		t.Fatalf("session d'un compte par défaut expirée : %d", code)
	}
	// Abonnement refusé (RG-ECO-07, RG-CPT-22).
	if err := e.a.ouvrirAbonnement(t.Context(), e.id(j), "web", "x"); err == nil {
		t.Fatal("abonnement d'un compte par défaut accepté")
	}
	// Suppression sans mot de passe (RG-CPT-25).
	if code, _ := e.appel("POST", "/compte/suppression", j2, map[string]any{}); code != 204 {
		t.Fatalf("suppression : %d", code)
	}
}

func TestCompteParDefautNomEtLimites(t *testing.T) {
	e := nouvelEssai(t)
	j, _, _ := e.compteParDefaut()
	_, bateaux := e.liste("GET", "/bateaux", j, nil)
	bateau := bateaux[0]["id"].(string)
	appareil := uuid(t)
	e.appel("PUT", "/appareils/"+appareil, j, map[string]any{"plateforme": "android"})
	e.appel("PUT", "/bateaux/"+bateau+"/telephone", j, map[string]any{"appareilId": appareil})

	// Sans nom : pas d'invitation (RG-CPT-20).
	if code, r := e.appel("POST", "/contacts", j, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "perimetre": "navigateur"}); code != 422 || r["code"] != "nom_requis" {
		t.Fatalf("invitation sans nom : %d %v", code, r)
	}
	// Avec un nom, sans adresse confirmée : invitation permise (RG-CPT-21).
	e.appel("PATCH", "/compte", j, map[string]any{"nom": "Pierre"})
	for i, ami := range []string{"lea", "tom"} {
		if code, r := e.appel("POST", "/contacts", j, map[string]any{"nom": ami, "email": ami + "@exemple.org", "perimetre": "navigateur"}); code != 201 {
			t.Fatalf("ami %d : %d %v", i, code, r)
		}
	}
	e.courrier.dernier(t, "lea@exemple.org")
	// Au plus 2 amis.
	if code, r := e.appel("POST", "/contacts", j, map[string]any{"nom": "Zoé", "telephone": "06 11 22 33 44", "inviter": false}); code != 403 || r["code"] != "limite_compte_par_defaut" {
		t.Fatalf("troisième ami : %d %v", code, r)
	}
	// Démarrage permis ; e-mails limités à 20 par jour.
	if _, code, r := e.naviguer(j, bateau, appareil, time.Now(), nil); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	id := e.id(j)
	if n := e.a.reserverEmails(t.Context(), id, 100); n < 1 || n > maxEmailsParDefautParJour-2 {
		t.Fatalf("e-mails réservés : %d", n)
	}
	if n := e.a.reserverEmails(t.Context(), id, 1); n != 0 {
		t.Fatalf("au-delà de 20 : %d", n)
	}
	// La limite atteinte se lit dans le profil, pour l'application.
	if _, p := e.appel("GET", "/compte", j, nil); p["emailsRestants"] != float64(0) {
		t.Fatalf("e-mails restants : %v", p["emailsRestants"])
	}
	// Un autre compte : 50 e-mails et 10 invitations par jour (RG-PAR-16, D-434).
	autre := e.compte("marin@exemple.org", "Marin")
	if n := e.a.reserverEmails(t.Context(), e.id(autre), 60); n != maxEmailsParJour {
		t.Fatalf("compte ordinaire : %d", n)
	}
	if n := e.a.reserverEmails(t.Context(), e.id(autre), 1); n != 0 {
		t.Fatalf("au-delà de 50 : %d", n)
	}
	for i := range maxInvitationsParJour {
		if !e.a.reserverInvitation(t.Context(), e.id(autre)) {
			t.Fatalf("invitation %d refusée", i+1)
		}
	}
	if e.a.reserverInvitation(t.Context(), e.id(autre)) {
		t.Fatal("onzième invitation permise")
	}
	if _, p := e.appel("GET", "/compte", autre, nil); p["emailsRestants"] != nil {
		t.Fatalf("e-mails restants d'un compte ordinaire : %v", p["emailsRestants"])
	}
	// Aucun e-mail vers une adresse vide (copies au navigateur, RG-NOT-03).
	for _, r := range e.courrier.recus {
		if r.A == "" {
			t.Fatal("e-mail envoyé à une adresse vide")
		}
	}
}

// Compte par défaut sans nom : démarrage permis sans ami, personne n'étant
// prévenu ; refusé dès qu'il a un ami (RG-CPT-20, D-397).
func TestCompteParDefautSansNomSansAmi(t *testing.T) {
	e := nouvelEssai(t)
	j, _, _ := e.compteParDefaut()
	_, bateaux := e.liste("GET", "/bateaux", j, nil)
	bateau := bateaux[0]["id"].(string)
	appareil := uuid(t)
	e.appel("PUT", "/appareils/"+appareil, j, map[string]any{"plateforme": "android"})
	e.appel("PUT", "/bateaux/"+bateau+"/telephone", j, map[string]any{"appareilId": appareil})

	fin := time.Now().Add(time.Minute)
	if _, code, r := e.naviguer(j, bateau, appareil, time.Now(), &fin); code != 201 {
		t.Fatalf("démarrage sans nom ni ami : %d %v", code, r)
	}
	if code, r := e.appel("POST", "/contacts", j, map[string]any{"nom": "Léa", "telephone": "06 11 22 33 44", "inviter": false}); code != 201 {
		t.Fatalf("ami sans invitation : %d %v", code, r)
	}
	if _, code, r := e.naviguer(j, bateau, appareil, time.Now().Add(2*time.Minute), nil); code != 422 || r["code"] != "nom_requis" {
		t.Fatalf("démarrage sans nom avec un ami : %d %v", code, r)
	}
}

func TestCompteParDefautSos(t *testing.T) {
	e := nouvelEssai(t)
	j, _, _ := e.compteParDefaut()
	_, bateaux := e.liste("GET", "/bateaux", j, nil)
	bateau := bateaux[0]["id"].(string)
	e.appel("PATCH", "/compte", j, map[string]any{"nom": "X"})
	e.appel("POST", "/contacts", j, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE utilisateurs SET nom = '' WHERE id = $1", e.id(j)); err != nil {
		t.Fatal(err)
	}
	// SOS sans nom : signé « Un utilisateur de NautiLink » (RG-CPT-20, D-266).
	depuis := e.courrier.nombre()
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), j, alerteSos(bateau, nil, time.Now(), true)); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	if txt := e.courrier.texte(depuis, "lea@exemple.org", "SOS"); !strings.Contains(txt, signatureSansNom) {
		t.Fatalf("signature sans nom absente : %q", txt)
	}
	// « Votre nom » rempli : devient le nom du compte.
	al := alerteSos(bateau, nil, time.Now(), true)
	al["nomNavigateur"] = "Pierre"
	e.appel("PUT", "/alertes-sos/"+uuid(t), j, al)
	_, p := e.appel("GET", "/compte", j, nil)
	if p["nom"] != "Pierre" {
		t.Fatalf("nom du SOS : %v", p["nom"])
	}
	// Au plus 5 alertes SOS par e-mail par jour (RG-CPT-21).
	for i := 0; i < 3; i++ {
		e.appel("PUT", "/alertes-sos/"+uuid(t), j, alerteSos(bateau, nil, time.Now(), true))
	}
	depuis = e.courrier.nombre()
	e.appel("PUT", "/alertes-sos/"+uuid(t), j, alerteSos(bateau, nil, time.Now(), true))
	if l := e.courrier.recusPar(depuis, "SOS"); len(l) != 0 {
		t.Fatalf("sixième SOS envoyé par e-mail : %v", l)
	}
}

func TestCompteParDefautProtection(t *testing.T) {
	e := nouvelEssai(t)
	j, _, _ := e.compteParDefaut()
	id := e.id(j)
	if code, r := e.appel("POST", "/compte/protection", j, map[string]string{"email": "pierre@exemple.org", "motDePasse": "essai-nautilink"}); code != 200 {
		t.Fatalf("protection : %d %v", code, r)
	}
	// Même compte ; limites levées à la confirmation de l'adresse (RG-CPT-22).
	if !e.a.estParDefaut(t.Context(), id) {
		t.Fatal("limites levées avant la confirmation")
	}
	jeton := jetonDuTexte(t, e.courrier.dernier(t, "pierre@exemple.org"))
	if _, err := e.a.verifierEmail(t.Context(), jeton); err != nil {
		t.Fatal(err)
	}
	if e.a.estParDefaut(t.Context(), id) || e.id(j) != id {
		t.Fatal("compte non protégé après confirmation")
	}
	// Connexion par mot de passe.
	if code, _ := e.appel("POST", "/sessions", "", map[string]string{"email": "pierre@exemple.org", "motDePasse": "essai-nautilink"}); code != 200 {
		t.Fatalf("connexion : %d", code)
	}
}

func TestCompteParDefautFusion(t *testing.T) {
	e := nouvelEssai(t)
	ancien := e.compte("pierre@exemple.org", "Pierre")
	e.verifier("pierre@exemple.org")
	j, _, _ := e.compteParDefaut()
	e.appel("PATCH", "/compte", j, map[string]any{"nom": "Pierre"})
	e.appel("POST", "/contacts", j, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	// Accès donné et téléphone du compte par défaut : ne passent pas (D-426).
	tiers := e.compte("tiers@exemple.org", "Tiers")
	e.sql("INSERT INTO acces (navigateur_id, ami_id, perimetre) VALUES ($1, $2, 'navigateur')", e.id(j), e.id(tiers))
	appareil := uuid(t)
	e.appel("PUT", "/appareils/"+appareil, j, map[string]any{"plateforme": "android"})
	// Adresse déjà prise : lien envoyé à cette adresse, puis fusion.
	if code, r := e.appel("POST", "/compte/protection", j, map[string]string{"email": "pierre@exemple.org", "motDePasse": "autremotdepasse"}); code != 409 || r["code"] != "email_deja_utilise_lien_envoye" {
		t.Fatalf("adresse prise : %d %v", code, r)
	}
	jeton := jetonDuTexte(t, e.courrier.dernier(t, "pierre@exemple.org"))
	if code, _ := e.appel("POST", "/compte/fusion", "", map[string]string{"jeton": jeton, "choix": "fusionner"}); code != 204 {
		t.Fatalf("fusion : %d", code)
	}
	if code, _ := e.appel("GET", "/compte", j, nil); code != 401 {
		t.Fatalf("compte par défaut encore ouvert : %d", code)
	}
	_, l := e.appel("GET", "/contacts", ancien, nil)
	amis := l["contacts"].([]any)
	if len(amis) != 1 || amis[0].(map[string]any)["nom"] != "Léa" {
		t.Fatalf("amis après fusion : %v", amis)
	}
	if n := e.compter("SELECT count(*) FROM acces WHERE navigateur_id = $1", e.id(ancien)); n != 0 {
		t.Fatalf("accès du compte par défaut passés : %d", n)
	}
	if n := e.compter("SELECT count(*) FROM appareils WHERE id = $1", appareil); n != 0 {
		t.Fatalf("téléphone du compte par défaut passé : %d", n)
	}
	// « Mon bateau » vide ne passe pas.
	_, bateaux := e.liste("GET", "/bateaux", ancien, nil)
	if len(bateaux) != 0 {
		t.Fatalf("bateaux après fusion : %v", bateaux)
	}
	// Lien à usage unique.
	if code, _ := e.appel("POST", "/compte/fusion", "", map[string]string{"jeton": jeton, "choix": "ancien"}); code != 404 {
		t.Fatalf("lien réutilisé : %d", code)
	}
}

func TestCompteParDefautAbsorption(t *testing.T) {
	e := nouvelEssai(t)
	marin := e.compte("marin@exemple.org", "Marin")
	// Compte par défaut vide : supprimé sans question (RG-CPT-23).
	vide, _, _ := e.compteParDefaut()
	_, r := e.appel("POST", "/compte/absorption", marin, map[string]string{"jetonCompteParDefaut": vide})
	if r["resultat"] != "supprime" {
		t.Fatalf("compte vide : %v", r)
	}
	// Compte avec un ami : choix requis, puis fusion.
	plein, _, _ := e.compteParDefaut()
	e.appel("POST", "/contacts", plein, map[string]any{"nom": "Léa", "telephone": "06 11 22 33 44", "inviter": false})
	if code, _ := e.appel("POST", "/compte/absorption", marin, map[string]string{"jetonCompteParDefaut": plein}); code != 409 {
		t.Fatalf("sans choix : %d", code)
	}
	if _, r := e.appel("POST", "/compte/absorption", marin, map[string]string{"jetonCompteParDefaut": plein, "choix": "fusionner"}); r["resultat"] != "fusionne" {
		t.Fatalf("fusion : %v", r)
	}
	_, l := e.appel("GET", "/contacts", marin, nil)
	if amis := l["contacts"].([]any); len(amis) != 1 {
		t.Fatalf("amis : %v", l)
	}
	// Application mobile (D-289) : le téléphone garde le compte par défaut,
	// vide ou au choix « garder » ; il reste utilisable.
	garde, _, _ := e.compteParDefaut()
	if _, r := e.appel("POST", "/compte/absorption", marin, map[string]any{"jetonCompteParDefaut": garde, "garder": true}); r["resultat"] != "garde" {
		t.Fatalf("compte vide gardé : %v", r)
	}
	e.appel("POST", "/contacts", garde, map[string]any{"nom": "Paul", "telephone": "06 22 33 44 55", "inviter": false})
	if code, _ := e.appel("POST", "/compte/absorption", marin, map[string]any{"jetonCompteParDefaut": garde, "garder": true}); code != 409 {
		t.Fatalf("garder, sans choix : %d", code)
	}
	if _, r := e.appel("POST", "/compte/absorption", marin, map[string]any{"jetonCompteParDefaut": garde, "choix": "garder", "garder": true}); r["resultat"] != "garde" {
		t.Fatalf("choix garder : %v", r)
	}
	if code, _ := e.appel("GET", "/compte", garde, nil); code != 200 {
		t.Fatalf("compte gardé inutilisable : %d", code)
	}
	// Un compte ordinaire ne peut pas être absorbé.
	autre := e.compte("autre@exemple.org", "Autre")
	if code, _ := e.appel("POST", "/compte/absorption", marin, map[string]string{"jetonCompteParDefaut": autre, "choix": "fusionner"}); code != 404 {
		t.Fatalf("absorption d'un compte ordinaire : %d", code)
	}
}

func TestCompteParDefautPurge(t *testing.T) {
	e := nouvelEssai(t)
	vide, _, _ := e.compteParDefaut()
	actif, _, _ := e.compteParDefaut()
	e.appel("POST", "/contacts", actif, map[string]any{"nom": "Léa", "telephone": "06 11 22 33 44", "inviter": false})
	idVide, idActif := e.id(vide), e.id(actif)
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE sessions SET derniere_utilisation = now() - interval '31 days'"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE utilisateurs SET cree_le = now() - interval '31 days'"); err != nil {
		t.Fatal(err)
	}
	if err := e.a.purgerComptesParDefaut(t.Context()); err != nil {
		t.Fatal(err)
	}
	if e.compter("SELECT count(*) FROM utilisateurs WHERE id = $1", idVide) != 0 {
		t.Fatal("compte vide inactif depuis 31 jours non supprimé")
	}
	if e.compter("SELECT count(*) FROM utilisateurs WHERE id = $1", idActif) != 1 {
		t.Fatal("compte avec un ami supprimé avant un an")
	}
}

// TestAvisDePurge : RG-CPT-25, D-349 (TS-CPT-18) : aucun avis pour un compte
// par défaut vide, de sa création à sa suppression ; avis 30 puis 7 jours
// avant pour un compte avec un ami, une fois chacun ; redevenu actif, il est
// prévenu de nouveau avant d'être supprimé.
func TestAvisDePurge(t *testing.T) {
	e := nouvelEssai(t)
	f := brancherServices(t, e)
	vide, _, _ := e.compteParDefaut()
	plein, _, _ := e.compteParDefaut()
	e.appel("POST", "/contacts", plein, map[string]any{"nom": "Léa", "telephone": "06 11 22 33 44", "inviter": false})
	for jeton, push := range map[string]string{vide: "apns-vide", plein: "apns-plein"} {
		if code, r := e.appel("PUT", "/appareils/"+uuid(t), jeton, map[string]any{"plateforme": "ios", "jetonPush": push}); code != 200 {
			t.Fatalf("téléphone : %d %v", code, r)
		}
	}
	idVide, idPlein := e.id(vide), e.id(plein)
	const jour = 24 * time.Hour
	t0 := time.Now()
	activite := func(id string, quand time.Time) {
		e.sql("UPDATE sessions SET derniere_utilisation = $2 WHERE utilisateur_id = $1", id, quand)
	}
	purger := func(apres time.Duration, avisPlein int) {
		t.Helper()
		horloge(e, t0.Add(apres))
		for range 2 { // la purge suivante ne répète pas l'avis
			if err := e.a.purgerComptesParDefaut(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		if n := f.nombre("POST /3/device/apns-vide"); n != 0 {
			t.Fatalf("à %v : %d avis au compte vide", apres, n)
		}
		if n := f.nombre("POST /3/device/apns-plein"); n != avisPlein {
			t.Fatalf("à %v : %d avis, attendu %d", apres, n, avisPlein)
		}
	}
	existe := func(id string) bool { return e.compter("SELECT count(*) FROM utilisateurs WHERE id = $1", id) == 1 }
	activite(idVide, t0)
	activite(idPlein, t0)
	purger(time.Minute, 0) // juste après la création
	purger(24*jour, 0)
	if !existe(idVide) {
		t.Fatal("compte vide supprimé avant 30 jours")
	}
	purger(31*jour, 0)
	if existe(idVide) {
		t.Fatal("compte vide non supprimé après 30 jours")
	}
	an := purgeCompteParDefaut
	purger(an-31*jour, 0)
	purger(an-29*jour, 1)
	if c := f.corps["POST /3/device/apns-plein"]; !strings.Contains(c, "dans 30 jours") {
		t.Fatalf("premier avis : %s", c)
	}
	purger(an-6*jour, 2)
	if c := f.corps["POST /3/device/apns-plein"]; !strings.Contains(c, "dans 7 jours") {
		t.Fatalf("second avis : %s", c)
	}
	// Redevenu actif : les deux avis repartent avant la suppression.
	retour := an - 5*jour
	activite(idPlein, t0.Add(retour))
	purger(retour+time.Hour, 2)
	purger(retour+an-29*jour, 3)
	purger(retour+an-6*jour, 4)
	if !existe(idPlein) {
		t.Fatal("compte redevenu actif supprimé trop tôt")
	}
	purger(retour+an+jour, 4)
	if existe(idPlein) {
		t.Fatal("compte inactif depuis un an non supprimé")
	}
}

func TestPagesWebCompteParDefaut(t *testing.T) {
	e := nouvelEssai(t)
	web := e.navigateur()
	// Le visiteur qui veut démarrer arrive sur la connexion, qui propose de
	// continuer sans mot de passe (RG-CPT-18) ; pas sur la connexion seule.
	if rec := web.envoyer("GET", "/nautilink/connexion?retour=/nautilink/demarrer", nil); !strings.Contains(rec.Body.String(), "Continuer sans mot de passe") {
		t.Fatal("« Continuer sans mot de passe » absent au premier geste")
	}
	if rec := web.envoyer("GET", "/nautilink/connexion", nil); strings.Contains(rec.Body.String(), "Continuer sans mot de passe") {
		t.Fatal("« Continuer sans mot de passe » proposé hors geste utile")
	}
	// « Démarrer navigation » et « SOS - Mayday » hors session mènent à
	// l'entrée sans compte, pas à la connexion (D-307).
	for _, p := range []string{"/nautilink/demarrer", "/nautilink/sos"} {
		rec := web.envoyer("GET", p, nil)
		if rec.Code != 303 || !strings.HasPrefix(rec.Header().Get("Location"), "/nautilink/sans-compte?retour=") {
			t.Fatalf("%s hors session : %d %s", p, rec.Code, rec.Header().Get("Location"))
		}
	}
	if rec := web.envoyer("GET", "/nautilink/sans-compte?retour=/nautilink/demarrer", nil); rec.Code != 200 ||
		!strings.Contains(rec.Body.String(), "Continuer sans compte") || !strings.Contains(rec.Body.String(), `name="avertissement"`) {
		t.Fatalf("page sans compte : %d", rec.Code)
	}
	if rec := web.envoyer("GET", "/nautilink/sans-compte?retour=/nautilink/compte", nil); rec.Code != 303 {
		t.Fatalf("page sans compte hors geste utile : %d", rec.Code)
	}
	// Avertissement non coché : la page revient, sans compte créé.
	if rec := web.envoyer("POST", "/nautilink/par-defaut", map[string]string{"retour": "/nautilink/demarrer"}); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "Continuer sans compte") {
		t.Fatalf("sans avertissement : %d", rec.Code)
	}
	// Robot (champ piège rempli) : refusé.
	if rec := web.envoyer("POST", "/nautilink/par-defaut", map[string]string{"retour": "/nautilink/demarrer",
		"avertissement": versionAvertissement, "site": "x"}); rec.Code != 403 {
		t.Fatalf("robot : %d", rec.Code)
	}
	rec := web.envoyer("POST", "/nautilink/par-defaut", map[string]string{"retour": "/nautilink/demarrer", "avertissement": versionAvertissement})
	if rec.Code != 303 || rec.Header().Get("Location") != "/nautilink/demarrer" {
		t.Fatalf("création : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if c := web.cookies[nomCookie]; c == nil || c.MaxAge < 365*24*3600 {
		t.Fatalf("cookie du compte par défaut : %+v", c)
	}
	// Bandeau dans « Paramètres » seulement et « Protéger mon compte »
	// (RG-CPT-22, D-412) ; « Se connecter » à la place de « Se déconnecter ».
	const bandeau = "Compte sans mot de passe : perdu si vous changez de téléphone."
	if page := web.envoyer("GET", "/nautilink/parametres", nil).Body.String(); !strings.Contains(page, bandeau) ||
		strings.Contains(page, "Se déconnecter") || !strings.Contains(page, `href="/nautilink/connexion"`) {
		t.Fatal("« Paramètres » : bandeau absent ou « Se déconnecter » présent")
	}
	page := web.envoyer("GET", "/nautilink/compte", nil).Body.String()
	if strings.Contains(page, bandeau) || !strings.Contains(page, `id="proteger"`) || !strings.Contains(page, "anonyme_") {
		t.Fatal("« Mon compte » : bandeau présent, identifiant ou « Protéger mon compte » absents")
	}
	if rec := web.envoyer("POST", "/nautilink/compte/protection", map[string]string{"email": "web@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != 303 {
		t.Fatalf("protection : %d", rec.Code)
	}
	// Lien de fusion : page de choix.
	ancien := e.compte("ancien@exemple.org", "Ancien")
	_ = ancien
	j, _, _ := e.compteParDefaut()
	e.appel("POST", "/compte/protection", j, map[string]string{"email": "ancien@exemple.org", "motDePasse": "essai-nautilink"})
	jeton := jetonDuTexte(t, e.courrier.dernier(t, "ancien@exemple.org"))
	if page := web.envoyer("GET", "/nautilink/fusion?jeton="+jeton, nil).Body.String(); !strings.Contains(page, "Fusionner dans mon compte") || !strings.Contains(page, "Amis : 0") {
		t.Fatal("page de fusion : ce qui sera repris")
	}
	if rec := web.envoyer("POST", "/nautilink/fusion", map[string]string{"jeton": jeton, "choix": "ancien"}); rec.Code != 303 {
		t.Fatalf("choix : %d", rec.Code)
	}
	if code, _ := e.appel("GET", "/compte", j, nil); code != 401 {
		t.Fatalf("compte par défaut gardé : %d", code)
	}
}

func TestAdminComptesParDefaut(t *testing.T) {
	e := nouvelEssai(t)
	e.compte("marin@exemple.org", "Marin")
	_, _, libelle := e.compteParDefaut()
	l, err := e.a.utilisateursAdmin(t.Context(), "", "sans_mot_de_passe", 0)
	if err != nil || len(l) != 1 || l[0].Libelle != libelle || !l[0].ParDefaut {
		t.Fatalf("filtre « sans mot de passe » : %v %v", l, err)
	}
	if l, _ := e.a.utilisateursAdmin(t.Context(), libelle, "", 0); len(l) != 1 {
		t.Fatalf("recherche par libellé : %v", l)
	}
}

// Premier lancement sans Internet : « Mon bateau » reprend l'identifiant
// tiré par le téléphone ; déjà pris, le serveur en donne un autre (D-267).
func TestCompteParDefautBateauDuTelephone(t *testing.T) {
	e := nouvelEssai(t)
	const id = "6f1d2c3b-4a59-4e7d-8c6b-0123456789ab"
	corps := map[string]string{"avertissementVersion": versionAvertissement, "bateauId": id}
	for i, attendu := range []bool{true, false} {
		code, s := e.appel("POST", "/comptes/par-defaut", "", corps)
		if code != http.StatusCreated {
			t.Fatalf("création %d : %d %v", i, code, s)
		}
		_, bateaux := e.liste("GET", "/bateaux", s["jetonAcces"].(string), nil)
		if len(bateaux) != 1 || (bateaux[0]["id"] == id) != attendu {
			t.Fatalf("création %d, bateaux : %v", i, bateaux)
		}
	}
}
