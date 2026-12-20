package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChargeFileEtRefus(t *testing.T) {
	s, f, a, p, fs := chargeSimultanees, chargeFile, chargeAttente, chargePlaces, chargeFiles
	defer func() { chargeSimultanees, chargeFile, chargeAttente, chargePlaces, chargeFiles = s, f, a, p, fs }()
	chargeSimultanees, chargeFile, chargeAttente = 1, 1, 200*time.Millisecond
	l := nouveauPortillon("")
	bloc := make(chan struct{})
	h := l.limite(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-bloc }))
	appel := func() chan int {
		c := make(chan int, 1)
		go func() {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/x", nil))
			c <- w.Code
		}()
		return c
	}
	un := appel()
	time.Sleep(30 * time.Millisecond)
	deux := appel() // en file
	time.Sleep(30 * time.Millisecond)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/x", nil)) // file pleine
	if w.Code != 503 || w.Header().Get("Retry-After") != "30" {
		t.Fatalf("file pleine : %d %v", w.Code, w.Header())
	}
	if c := <-deux; c != 503 { // attente trop longue
		t.Fatalf("attente : %d", c)
	}
	close(bloc)
	if c := <-un; c != 200 {
		t.Fatalf("première : %d", c)
	}
	// Le point de santé passe toujours.
	w = httptest.NewRecorder()
	l.limite(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(w, httptest.NewRequest("GET", "/nautilink/api/sante", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}

func TestChargeClasses(t *testing.T) {
	for chemin, k := range map[string]int{
		"/api/v1/alertes-sos/x": classeSecurite, "/api/v1/navigations/n/evenements/e": classeSecurite,
		"/api/v1/navigations/n/fin": classeNavigation, "/api/v1/navigations/n/pdf": classeLourde,
		"/navigations/n": classeConsultation, "/par-defaut": classeLourde,
	} {
		m := "GET"
		if k == classeSecurite && chemin[len(chemin)-1] == 'e' || k == classeNavigation {
			m = "PUT"
		}
		if got := classeDe(m, chemin); got != k {
			t.Errorf("%s %s : classe %d, attendue %d", m, chemin, got, k)
		}
	}
}

func TestChargeReserveEtOrdre(t *testing.T) {
	s, a, p := chargeSimultanees, chargeAttente, chargePlaces
	defer func() { chargeSimultanees, chargeAttente, chargePlaces = s, a, p }()
	chargeSimultanees, chargeAttente = 2, 300*time.Millisecond
	chargePlaces = [nbClasses]int{2, 2, 1, 1}
	l := nouveauPortillon("")
	if !l.entrer(classeLourde) {
		t.Fatal("première lourde refusée")
	}
	// Une lourde de plus attend (part atteinte) et est refusée à l'échéance ; la sécurité passe.
	fin := make(chan bool)
	go func() { fin <- l.entrer(classeLourde) }()
	time.Sleep(30 * time.Millisecond)
	if !l.entrer(classeSecurite) {
		t.Fatal("la sécurité doit garder sa réserve")
	}
	if <-fin {
		t.Fatal("la lourde devait être refusée")
	}
}

func TestChargeTachesEtDelai(t *testing.T) {
	a := &app{charge: nouveauPortillon("")}
	if a.serveurCharge() {
		t.Fatal("serveur au repos jugé chargé")
	}
	a.charge.enCours = chargeSimultanees
	for i := 0; i < 5; i++ {
		if !a.serveurCharge() {
			t.Fatalf("tour %d : tâches non différées", i)
		}
	}
	if a.serveurCharge() {
		t.Fatal("tâches différées plus de 5 tours de suite")
	}
	if tacheDifferable(1) || tacheDifferable(4) || tacheDifferable(10) || !tacheDifferable(6) {
		t.Fatal("mauvaises tâches différées")
	}
	if e := enErreurAPI(context.DeadlineExceeded); e.statut != 503 || e.attente == 0 {
		t.Fatalf("délai de la base : %+v", e)
	}
}
