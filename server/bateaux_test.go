package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	appareil1 = "11111111-1111-4111-8111-111111111111"
	appareil2 = "22222222-2222-4222-8222-222222222222"
)

var jpegEssai = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 100)...)

func TestBateaux(t *testing.T) {
	e := nouvelEssai(t)
	j := e.compte("marin@exemple.org", "Marin")
	autre := e.compte("autre@exemple.org", "Autre")

	if code, _ := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Alizé"}); code != 422 {
		t.Fatalf("sans type : %d", code)
	}
	if code, _ := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Alizé", "type": "voilier", "longueurPieds": -2}); code != 422 {
		t.Fatalf("longueur négative : %d", code)
	}
	// Plusieurs bateaux par compte (RG-CPT-04), fiche complète (RG-BAT-01).
	// Longueur en pieds, largeur en mètres (D-245).
	code, b1 := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Alizé", "type": "voilier", "longueurPieds": 31,
		"largeurMetres": 3.2, "immatriculation": "TL 123456", "portAttache": "Toulon", "moteur": "Yanmar 20 ch", "autonomie": "200 milles",
		"capaciteCarburantLitres": 40, "vitesseNoeuds": 6.5, "tirantEauMetres": 1.6})
	if code != 201 || b1["proprietaireId"] != e.id(j) || b1["longueurPieds"] != 31.0 || b1["largeurMetres"] != 3.2 ||
		b1["longueurMetres"] != 9.45 || b1["aUnePhoto"] != false {
		t.Fatalf("création : %d %v", code, b1)
	}
	// Ancien champ longueurMetres (applications d'avant D-245) : converti en pieds.
	ancien := e.compte("ancien@exemple.org", "Ancien")
	if code, b := e.appel("POST", "/bateaux", ancien, map[string]any{"nom": "Ancien", "type": "moteur", "longueurMetres": 9.5}); code != 201 ||
		b["longueurPieds"] != 31.17 || b["longueurMetres"] != 9.5 {
		t.Fatalf("ancien champ : %d %v", code, b)
	}
	_, b2 := e.appel("POST", "/bateaux", j, map[string]any{"nom": "Mistral", "type": "moteur"})
	id1, id2 := b1["id"].(string), b2["id"].(string)
	if _, l := e.liste("GET", "/bateaux", j, nil); len(l) != 2 {
		t.Fatalf("liste : %v", l)
	}
	if _, l := e.liste("GET", "/bateaux", autre, nil); len(l) != 0 {
		t.Fatal("bateaux d'un autre compte visibles")
	}
	// Modification partielle : les autres champs restent (RG-COM-04).
	code, b1 = e.appel("PATCH", "/bateaux/"+id1, j, map[string]any{"portAttache": "Porquerolles", "vitesseNoeuds": nil})
	if code != 200 || b1["portAttache"] != "Porquerolles" || b1["immatriculation"] != "TL 123456" || b1["vitesseNoeuds"] != nil {
		t.Fatalf("modification : %d %v", code, b1)
	}
	// Un autre compte ne voit ni ne modifie le bateau.
	if code, _ := e.appel("GET", "/bateaux/"+id1, autre, nil); code != 404 {
		t.Fatalf("fiche vue par un autre compte : %d", code)
	}
	if code, _ := e.appel("PATCH", "/bateaux/"+id1, autre, map[string]any{"nom": "Volé"}); code != 404 {
		t.Fatalf("fiche modifiée par un autre compte : %d", code)
	}
	if code, _ := e.appel("GET", "/bateaux/pas-un-uuid", j, nil); code != 404 {
		t.Fatalf("identifiant mal formé : %d", code)
	}

	// Photo.
	req := httptest.NewRequest("PUT", "/nautilink/api/v1/bateaux/"+id1+"/photo", bytes.NewReader([]byte("pas une photo")))
	req.Header.Set("Authorization", "Bearer "+j)
	req.Header.Set("Content-Type", "image/jpeg")
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != 422 {
		t.Fatalf("photo qui n'est pas un JPEG : %d", rec.Code)
	}
	req = httptest.NewRequest("PUT", "/nautilink/api/v1/bateaux/"+id1+"/photo", bytes.NewReader(jpegEssai))
	req.Header.Set("Authorization", "Bearer "+j)
	req.Header.Set("Content-Type", "image/jpeg")
	rec = httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != 204 {
		t.Fatalf("photo : %d %s", rec.Code, rec.Body.String())
	}
	if code, corps := e.appelBrut("GET", "/bateaux/"+id1+"/photo", j, nil); code != 200 || !bytes.Equal(corps, jpegEssai) {
		t.Fatalf("lecture de la photo : %d", code)
	}
	if code, _ := e.appelBrut("GET", "/bateaux/"+id2+"/photo", j, nil); code != 404 {
		t.Fatalf("bateau sans photo : %d", code)
	}

	// Téléphones (RG-BAT-02) : un téléphone peut servir plusieurs bateaux du
	// compte ; associer un autre téléphone remplace le précédent.
	if code, _ := e.appel("PUT", "/appareils/"+appareil1, j, map[string]any{"plateforme": "windows"}); code != 422 {
		t.Fatalf("plateforme inconnue : %d", code)
	}
	if code, ap := e.appel("PUT", "/appareils/"+appareil1, j, map[string]any{"plateforme": "android", "nom": "Pixel 8", "jetonPush": "fcm-1"}); code != 200 || ap["nom"] != "Pixel 8" {
		t.Fatalf("appareil : %d %v", code, ap)
	}
	e.appel("PUT", "/appareils/"+appareil2, j, map[string]any{"plateforme": "ios", "secretAppareil": "secret-du-telephone-2"})
	var appareilSession *string
	_ = e.a.b.pool.QueryRow(t.Context(), "SELECT appareil_id::text FROM sessions WHERE jeton_acces = $1", empreinte(j)).Scan(&appareilSession)
	if appareilSession == nil || *appareilSession != appareil2 {
		t.Fatalf("session non rattachée au téléphone : %v", appareilSession)
	}
	if _, b := e.appel("PUT", "/bateaux/"+id1+"/telephone", j, map[string]string{"appareilId": appareil1}); b["appareilAssocieId"] != appareil1 {
		t.Fatalf("association : %v", b)
	}
	if _, b := e.appel("PUT", "/bateaux/"+id2+"/telephone", j, map[string]string{"appareilId": appareil1}); b["appareilAssocieId"] != appareil1 {
		t.Fatalf("même téléphone, deuxième bateau : %v", b)
	}
	if _, b := e.appel("PUT", "/bateaux/"+id1+"/telephone", j, map[string]string{"appareilId": appareil2}); b["appareilAssocieId"] != appareil2 {
		t.Fatalf("remplacement : %v", b)
	}
	e.appel("PUT", "/appareils/"+"33333333-3333-4333-8333-333333333333", autre, map[string]any{"plateforme": "android"})
	if code, _ := e.appel("PUT", "/bateaux/"+id1+"/telephone", j, map[string]string{"appareilId": "33333333-3333-4333-8333-333333333333"}); code != 403 {
		t.Fatalf("téléphone d'un autre compte associé : %d", code)
	}

	// Seul le propriétaire démarre une navigation avec ce bateau (RG-CPT-05).
	if ok, _ := e.a.peutDemarrer(t.Context(), e.id(j), id1); !ok {
		t.Fatal("le propriétaire ne peut pas démarrer")
	}
	if ok, _ := e.a.peutDemarrer(t.Context(), e.id(autre), id1); ok {
		t.Fatal("un autre compte peut démarrer")
	}

	// RG-BAT-04 : le téléphone du bateau 1 se connecte à un autre compte ; il
	// passe à ce compte, quitte le bateau du premier, qui est prévenu par e-mail.
	// D-429 : sans le secret du téléphone, ou avec un autre, la reprise est
	// refusée avec un message clair, sans rien changer.
	avant := len(e.courrier.recus)
	for _, secret := range []any{nil, "un-autre-secret"} {
		corps := map[string]any{"plateforme": "ios"}
		if secret != nil {
			corps["secretAppareil"] = secret
		}
		if code, r := e.appel("PUT", "/appareils/"+appareil2, autre, corps); code != 403 || r["code"] != "telephone_autre_compte" {
			t.Fatalf("reprise avec le secret %v : %d %v", secret, code, r)
		}
	}
	if _, b := e.appel("GET", "/bateaux/"+id1, j, nil); b["appareilAssocieId"] != appareil2 || len(e.courrier.recus) != avant {
		t.Fatalf("reprise refusée mais téléphone retiré : %v", b)
	}
	if code, ap := e.appel("PUT", "/appareils/"+appareil2, autre, map[string]any{"plateforme": "ios", "nom": "iPhone de Paul", "secretAppareil": "secret-du-telephone-2"}); code != 200 || ap["id"] != appareil2 {
		t.Fatalf("téléphone repris par un autre compte : %d %v", code, ap)
	}
	if _, b := e.appel("GET", "/bateaux/"+id1, j, nil); b["appareilAssocieId"] != nil {
		t.Fatalf("téléphone resté associé au bateau du premier compte : %v", b)
	}
	if _, b := e.appel("GET", "/bateaux/"+id2, j, nil); b["appareilAssocieId"] != appareil1 {
		t.Fatalf("autre téléphone touché : %v", b)
	}
	recus := e.courrier.recus[avant:]
	if len(recus) != 1 || !strings.Contains(recus[0].Texte, "Alizé") {
		t.Fatalf("e-mail au premier propriétaire : %+v", recus)
	}
	if code, _ := e.appel("PUT", "/bateaux/"+id1+"/telephone", j, map[string]string{"appareilId": appareil2}); code != 403 {
		t.Fatalf("téléphone repris encore associable par le premier compte : %d", code)
	}
	// Une nouvelle connexion du même compte ne renvoie pas d'e-mail.
	e.appel("PUT", "/appareils/"+appareil2, autre, map[string]any{"plateforme": "ios"})
	if len(e.courrier.recus) != avant+1 {
		t.Fatal("e-mail renvoyé")
	}
}

func TestPagesWebBateaux(t *testing.T) {
	e := nouvelEssai(t)
	n := e.navigateur()
	n.envoyer("POST", "/nautilink/inscription", map[string]string{"nom": "Paul", "email": "paul@exemple.org",
		"motdepasse": "essai-nautilink", "avertissement": versionAvertissement})
	if rec := n.envoyer("GET", "/nautilink/bateaux", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "pas encore de bateau") {
		t.Fatalf("liste vide : %d", rec.Code)
	}
	rec := n.envoyer("POST", "/nautilink/bateaux", map[string]string{"nom": "Alizé", "type": "voilier", "longueurPieds": "abc"})
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), "Alizé") {
		t.Fatalf("saisie invalide : %d", rec.Code)
	}
	rec = n.envoyer("POST", "/nautilink/bateaux", map[string]string{"nom": "Alizé", "type": "voilier", "longueurPieds": "31,5", "largeurMetres": "3,2", "portAttache": "Toulon"})
	if rec.Code != 303 {
		t.Fatalf("ajout : %d %s", rec.Code, rec.Body.String())
	}
	fiche := strings.Split(rec.Header().Get("Location"), "?")[0]
	if rec := n.envoyer("GET", fiche, nil); !strings.Contains(rec.Body.String(), `value="31,5"`) || !strings.Contains(rec.Body.String(), `value="3,2"`) || !strings.Contains(rec.Body.String(), "Aucun téléphone") {
		t.Fatalf("fiche : %s", rec.Body.String())
	}
	if rec := n.envoyer("POST", fiche, map[string]string{"nom": "Alizé II", "type": "voilier"}); rec.Code != 303 {
		t.Fatalf("modification : %d", rec.Code)
	}
	// Photo envoyée par le formulaire.
	var corps bytes.Buffer
	mp := multipart.NewWriter(&corps)
	p, _ := mp.CreateFormFile("photo", "bateau.jpg")
	p.Write(jpegEssai)
	mp.Close()
	req := httptest.NewRequest("POST", fiche+"/photo", &corps)
	req.Header.Set("Content-Type", mp.FormDataContentType())
	for _, c := range n.cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	e.h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("photo : %d %s", rr.Code, rr.Body.String())
	}
	if rec := n.envoyer("GET", fiche, nil); !strings.Contains(rec.Body.String(), "/photo\" alt=") {
		t.Fatal("photo non affichée")
	}
	if rec := n.envoyer("GET", "/nautilink/api/v1/bateaux/"+strings.TrimPrefix(fiche, "/nautilink/bateaux/")+"/photo", nil); rec.Code != 200 {
		t.Fatalf("photo par cookie : %d", rec.Code)
	}
	// Fiche d'un autre compte : introuvable.
	n2 := e.navigateur()
	n2.envoyer("POST", "/nautilink/inscription", map[string]string{"nom": "Eve", "email": "eve@exemple.org",
		"motdepasse": "essai-nautilink", "avertissement": versionAvertissement})
	if rec := n2.envoyer("GET", fiche, nil); rec.Code != 404 {
		t.Fatalf("fiche d'un autre compte : %d", rec.Code)
	}
}

// RG-BAT-07, D-297 : suppression d'un bateau, confirmée s'il a des navigations.
func TestSupprimerBateau(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("marin@exemple.org", "Marin", "Alizé")
	autre := e.compte("autre@exemple.org", "Autre")
	_, vide := e.appel("POST", "/bateaux", nav, map[string]any{"nom": "Vide", "type": "voilier"})
	idVide := vide["id"].(string)

	// Un autre compte ne voit pas le bateau.
	if code, _ := e.appel("DELETE", "/bateaux/"+bateau, autre, nil); code != 404 {
		t.Fatalf("autre compte : %d", code)
	}
	// Sans navigation : supprimé sans autre confirmation côté serveur.
	if code, _ := e.appel("DELETE", "/bateaux/"+idVide, nav, nil); code != 204 {
		t.Fatalf("bateau sans navigation : %d", code)
	}
	if code, _ := e.appel("GET", "/bateaux/"+idVide, nav, nil); code != 404 {
		t.Fatalf("bateau encore là : %d", code)
	}
	// Navigation en cours : refus, même confirmé.
	d := demarrage(bateau, tel, time.Now().Add(-time.Hour), 47.7, -3.3)
	d["debut"].(map[string]any)["id"] = uuid(t)
	idNav := uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+idNav, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	if code, r := e.appel("DELETE", "/bateaux/"+bateau+"?avecNavigations=true", nav, nil); code != 409 || r["code"] != "navigation_en_cours" {
		t.Fatalf("navigation en cours : %d %v", code, r)
	}
	// Navigation terminée : confirmation exigée, puis tout part avec le bateau.
	if _, err := e.a.b.pool.Exec(t.Context(), "UPDATE navigations SET fin_enregistree = now() WHERE id = $1", idNav); err != nil {
		t.Fatal(err)
	}
	if code, r := e.appel("DELETE", "/bateaux/"+bateau, nav, nil); code != 409 || r["code"] != "confirmation_requise" {
		t.Fatalf("sans confirmation : %d %v", code, r)
	}
	if code, _ := e.appel("DELETE", "/bateaux/"+bateau+"?avecNavigations=true", nav, nil); code != 204 {
		t.Fatalf("avec confirmation : %d", code)
	}
	var n int
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT count(*) FROM navigations WHERE id = $1", idNav).Scan(&n); err != nil || n != 0 {
		t.Fatalf("navigation restante : %d %v", n, err)
	}
}

func TestPageWebSupprimerBateau(t *testing.T) {
	e := nouvelEssai(t)
	n := e.navigateur()
	n.envoyer("POST", "/nautilink/inscription", map[string]string{"nom": "Paul", "email": "paul@exemple.org",
		"motdepasse": "essai-nautilink", "avertissement": versionAvertissement})
	rec := n.envoyer("POST", "/nautilink/bateaux", map[string]string{"nom": "Alizé", "type": "voilier"})
	fiche := strings.Split(rec.Header().Get("Location"), "?")[0]
	// RG-BAT-07 : boîtes de bateau.js, pages de confirmation sans JavaScript.
	if rec := n.envoyer("GET", fiche, nil); !strings.Contains(rec.Body.String(), `data-question="Supprimer ce bateau ?"`) || strings.Contains(rec.Body.String(), "Je confirme") {
		t.Fatalf("fiche sans suppression : %s", rec.Body.String())
	}
	if rec := n.envoyer("POST", fiche+"/suppression", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "<strong>Supprimer ce bateau ?</strong>") {
		t.Fatalf("première confirmation : %d", rec.Code)
	}
	rec = n.envoyer("POST", fiche+"/suppression", map[string]string{"confirme": "1"})
	if rec.Code != 303 || !strings.Contains(rec.Header().Get("Location"), "ok=bateau_supprime") {
		t.Fatalf("suppression : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := n.envoyer("GET", fiche, nil); rec.Code != 404 {
		t.Fatalf("fiche après suppression : %d", rec.Code)
	}
}
