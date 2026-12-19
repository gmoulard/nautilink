package main

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func essaiAdmission(r reglageAdmission, h http.Handler) http.Handler {
	return nouvelleAdmission(r, func(q *http.Request) int {
		if q.URL.Path == "/sante" {
			return -1
		}
		return 0
	}).intergiciel(h)
}

func TestAdmissionFilePleineEtAttente(t *testing.T) {
	r := reglageAdmission{limites: []int{1}, files: []int{1}, attenteMax: 300 * time.Millisecond, retryApres: 7}
	lache := make(chan struct{})
	h := essaiAdmission(r, http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) { <-lache }))
	var wg sync.WaitGroup
	codes := make([]int, 3)
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
			codes[i] = rec.Code
			if rec.Code == 503 && rec.Header().Get("Retry-After") != "7" {
				t.Errorf("Retry-After = %q", rec.Header().Get("Retry-After"))
			}
		}(i)
		time.Sleep(50 * time.Millisecond)
	}
	// La troisième est refusée tout de suite (file pleine), la deuxième
	// attend puis est refusée (attente trop longue).
	time.Sleep(400 * time.Millisecond)
	close(lache)
	wg.Wait()
	if codes[0] != 200 || codes[1] != 503 || codes[2] != 503 {
		t.Fatalf("codes = %v", codes)
	}
}

func TestAdmissionAttendPuisPasse(t *testing.T) {
	r := reglageAdmission{limites: []int{1}, files: []int{5}, attenteMax: 2 * time.Second, retryApres: 7}
	h := essaiAdmission(r, http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) { time.Sleep(50 * time.Millisecond) }))
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
			if rec.Code != 200 {
				t.Errorf("code %d", rec.Code)
			}
		}()
	}
	wg.Wait()
}

func TestAdmissionSanteJamaisRetenue(t *testing.T) {
	r := reglageAdmission{limites: []int{1}, files: []int{0}, attenteMax: time.Second, retryApres: 7}
	lache := make(chan struct{})
	h := essaiAdmission(r, http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path != "/sante" {
			<-lache
		}
	}))
	go h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/x", nil))
	time.Sleep(50 * time.Millisecond)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/sante", nil))
	if rec.Code != 200 {
		t.Fatalf("santé : %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != 503 {
		t.Fatalf("attendu 503, obtenu %d", rec.Code)
	}
	close(lache)
}

func TestClasserChemin(t *testing.T) {
	cas := []struct {
		m, p string
		c    int
	}{
		{"GET", "/api/sante", -1},
		{"PUT", "/api/v1/alertes-sos/x", classeSecurite},
		{"PUT", "/api/v1/alertes-sos/x/position", classeSecurite},
		{"POST", "/sos", classeSecurite},
		{"PUT", "/api/v1/navigations/n/evenements/e", classeSecurite},
		{"GET", "/api/v1/navigations/n/evenements", classeConsultation},
		{"POST", "/api/v1/navigations", classeNavigation},
		{"PATCH", "/api/v1/navigations/n", classeNavigation},
		{"GET", "/navigations/n/pdf", classeLourd},
		{"GET", "/api/v1/navigations/n/export.csv", classeLourd},
		{"GET", "/api/v1/navigations/n/trace.gpx", classeLourd},
		{"GET", "/api/v1/bateaux/b/log.pdf", classeLourd},
		{"POST", "/api/v1/comptes/par-defaut", classeLourd},
		{"POST", "/par-defaut", classeLourd},
		{"GET", "/api/v1/compte/par-defaut", classeConsultation},
		{"GET", "/navigations", classeConsultation},
	}
	for _, c := range cas {
		if g := classerChemin(c.m, c.p); g != c.c {
			t.Errorf("%s %s : classe %d, attendu %d", c.m, c.p, g, c.c)
		}
	}
}

func TestAdmissionPrioriteEtReserve(t *testing.T) {
	r := reglageAdmission{limites: []int{3, 2, 1, 1}, files: []int{5, 5, 5, 0}, attenteMax: 2 * time.Second, retryApres: 7}
	ad := nouvelleAdmission(r, nil)
	nonAnnule := make(chan struct{})
	// Une requête de la dernière classe occupe sa limite : la suivante de
	// cette classe est refusée (file de 0) alors que la classe 0 passe.
	if !ad.admettre(3, nonAnnule) {
		t.Fatal("première lourde refusée")
	}
	if ad.admettre(3, nonAnnule) {
		t.Fatal("seconde lourde admise")
	}
	if !ad.admettre(0, nonAnnule) || !ad.admettre(0, nonAnnule) {
		t.Fatal("la sécurité doit passer")
	}
	// Plein (3 en cours) : une consultation et une sécurité attendent ;
	// à la libération, la sécurité passe d'abord.
	ordre := make(chan string, 2)
	go func() {
		if ad.admettre(2, nonAnnule) {
			ordre <- "consultation"
		}
	}()
	time.Sleep(50 * time.Millisecond)
	go func() {
		if ad.admettre(0, nonAnnule) {
			ordre <- "securite"
		}
	}()
	time.Sleep(50 * time.Millisecond)
	ad.liberer()
	if g := <-ordre; g != "securite" {
		t.Fatalf("premier admis : %s", g)
	}
}
