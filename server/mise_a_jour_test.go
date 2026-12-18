package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fauxWatchtower : compte les demandes portant le bon jeton.
func fauxWatchtower(t *testing.T) (*httptest.Server, *atomic.Int32) {
	var n atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/update" || r.Header.Get("Authorization") != "Bearer jeton" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		n.Add(1)
	}))
	t.Cleanup(s.Close)
	return s, &n
}

// TestDemanderMiseAJour : D-292 : POST avec le jeton ; jeton refusé : erreur.
func TestDemanderMiseAJour(t *testing.T) {
	s, n := fauxWatchtower(t)
	a := &app{cfg: config{MiseAJour: s.URL + "/v1/update", MiseAJourJeton: "jeton"}}
	if err := a.demanderMiseAJour(t.Context()); err != nil || n.Load() != 1 {
		t.Fatalf("demande : %v, %d", err, n.Load())
	}
	a.cfg.MiseAJourJeton = "autre"
	if err := a.demanderMiseAJour(t.Context()); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("jeton refusé : %v", err)
	}
}

// attendreDemandes : la demande part en arrière-plan.
func attendreDemandes(t *testing.T, a *app, n *atomic.Int32, attendu int32) {
	t.Helper()
	for i := 0; i < 200; i++ {
		a.miseAJour.mu.Lock()
		fini := !a.miseAJour.enCours
		a.miseAJour.mu.Unlock()
		if fini && n.Load() == attendu {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("demandes : %d, attendu %d", n.Load(), attendu)
}

// TestMiseAJourAutoAdmin : avec PostgreSQL : RG-ADM-13, TS-ADM-12 : activée par défaut,
// une demande toutes les 5 minutes au plus ; sélecteur « Mise à jour
// automatique » dans « Réglages » ; désactivée, plus de demande.
func TestMiseAJourAutoAdmin(t *testing.T) {
	e := nouvelEssai(t)
	s, n := fauxWatchtower(t)
	e.a.cfg.Admins = []string{"admin@exemple.org"}
	e.a.cfg.MiseAJour, e.a.cfg.MiseAJourJeton = s.URL+"/v1/update", "jeton"
	e.h = e.a.routeur()
	e.compte("admin@exemple.org", "Admin")
	e.confirmerEmail("admin@exemple.org")

	// Par défaut : activée.
	if err := e.a.miseAJourAuto(t.Context()); err != nil {
		t.Fatal(err)
	}
	attendreDemandes(t, e.a, n, 1)
	// Moins de 5 minutes après : pas de nouvelle demande.
	if err := e.a.miseAJourAuto(t.Context()); err != nil {
		t.Fatal(err)
	}
	attendreDemandes(t, e.a, n, 1)
	e.a.miseAJour.le = time.Now().Add(-6 * time.Minute)
	if err := e.a.miseAJourAuto(t.Context()); err != nil {
		t.Fatal(err)
	}
	attendreDemandes(t, e.a, n, 2)

	nav := e.navigateur()
	if rec := nav.envoyer("POST", "/nautilink-admin/connexion", map[string]string{"email": "admin@exemple.org", "motdepasse": "essai-nautilink"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("connexion : %d", rec.Code)
	}
	rec := nav.envoyer("GET", "/nautilink-admin/reglages", nil)
	page := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(page, "Mise à jour automatique") || !strings.Contains(page, `<option value="oui" selected>Activée</option>`) || !strings.Contains(page, "Activée par défaut.") || !strings.Contains(page, "le serveur est à jour") {
		t.Fatalf("page : %d %s", rec.Code, page)
	}
	if rec := nav.envoyer("POST", "/nautilink-admin/reglages/mise-a-jour", map[string]string{"auto": "non"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("désactivation : %d", rec.Code)
	}
	page = nav.envoyer("GET", "/nautilink-admin/reglages", nil).Body.String()
	if !strings.Contains(page, `<option value="non" selected>Désactivée</option>`) || !strings.Contains(page, "par admin@exemple.org") {
		t.Fatalf("page désactivée : %s", page)
	}
	e.a.miseAJour.le = time.Now().Add(-6 * time.Minute)
	if err := e.a.miseAJourAuto(t.Context()); err != nil {
		t.Fatal(err)
	}
	attendreDemandes(t, e.a, n, 2)
	if rec := nav.envoyer("POST", "/nautilink-admin/reglages/mise-a-jour", map[string]string{"auto": "oui"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("activation : %d", rec.Code)
	}
	if err := e.a.miseAJourAuto(t.Context()); err != nil {
		t.Fatal(err)
	}
	attendreDemandes(t, e.a, n, 3)

	// Sans service : rien.
	e.a.cfg.MiseAJour = ""
	e.a.miseAJour.le = time.Time{}
	if err := e.a.miseAJourAuto(t.Context()); err != nil {
		t.Fatal(err)
	}
	attendreDemandes(t, e.a, n, 3)
}
