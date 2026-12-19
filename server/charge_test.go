package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChargeFileEtRefus(t *testing.T) {
	s, f, a := chargeSimultanees, chargeFile, chargeAttente
	defer func() { chargeSimultanees, chargeFile, chargeAttente = s, f, a }()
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
