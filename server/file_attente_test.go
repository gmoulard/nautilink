package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFileAttenteBorneEtRefuse(t *testing.T) {
	f := nouvelleFileAttente()
	f.enCoursMax = [nbClasses]int{1, 1, 1, 1}
	f.attenteMax = [nbClasses]int{1, 1, 1, 1}
	f.delai = 100 * time.Millisecond
	ctx := context.Background()
	if !f.entrer(ctx, 2) {
		t.Fatal("première requête admise")
	}
	fait := make(chan bool)
	go func() { fait <- f.entrer(ctx, 2) }()
	time.Sleep(20 * time.Millisecond)
	if f.entrer(ctx, 2) {
		t.Fatal("file pleine : refus attendu")
	}
	if <-fait {
		t.Fatal("attente dépassée : refus attendu")
	}
}

func TestFileAttentePriorite(t *testing.T) {
	f := nouvelleFileAttente()
	f.enCoursMax = [nbClasses]int{1, 1, 1, 1}
	f.delai = 2 * time.Second
	ctx := context.Background()
	f.entrer(ctx, 2)
	ordre := make(chan int, 2)
	go func() { f.entrer(ctx, 3); ordre <- 3; f.sortir() }()
	time.Sleep(30 * time.Millisecond)
	go func() { f.entrer(ctx, 0); ordre <- 0; f.sortir() }()
	time.Sleep(30 * time.Millisecond)
	f.sortir()
	if c := <-ordre; c != 0 {
		t.Fatalf("la classe 0 passe avant : %d", c)
	}
}

func TestFileAttenteReserve(t *testing.T) {
	f := nouvelleFileAttente()
	for i := 0; i < plafondEnCours[3]; i++ {
		if !f.entrer(context.Background(), 3) {
			t.Fatal("admise")
		}
	}
	f.delai = 10 * time.Millisecond
	if f.entrer(context.Background(), 3) {
		t.Fatal("classe 3 limitée à son plafond")
	}
	if !f.entrer(context.Background(), 0) {
		t.Fatal("classe 0 garde une réserve")
	}
}

func TestEntree503(t *testing.T) {
	a := &app{cfg: config{Chemin: "/n"}, file: nouvelleFileAttente()}
	a.file.enCoursMax = [nbClasses]int{0, 0, 0, 0}
	a.file.attenteMax = [nbClasses]int{0, 0, 0, 0}
	h := a.entreeAvecFile(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/n/navigations", nil))
	if w.Code != 503 || w.Header().Get("Retry-After") != "30" {
		t.Fatalf("503 + Retry-After 30 attendus : %d %q", w.Code, w.Header().Get("Retry-After"))
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/n/api/sante", nil))
	if w.Code != 200 {
		t.Fatal("la santé n'attend pas")
	}
}

func TestClasseRequete(t *testing.T) {
	for chemin, want := range map[string]int{
		"/api/v1/alertes-sos":              0,
		"/api/v1/navigations/x/evenements": 0,
		"/api/v1/navigations/x/pdf":        3,
		"/api/v1/comptes/par-defaut":       3,
		"/api/v1/navigations":              2,
		"/navigations/x/direct":            2,
	} {
		if got := classeRequete("GET", chemin); got != want {
			t.Errorf("%s : %d, attendu %d", chemin, got, want)
		}
	}
	if classeRequete("POST", "/api/v1/navigations") != 1 {
		t.Error("démarrage : classe 1")
	}
}

func TestSiCalmeEtBase(t *testing.T) {
	a := &app{file: nouvelleFileAttente()}
	n := 0
	t1 := a.siCalme(func(context.Context) error { n++; return nil })
	_ = t1(context.Background())
	a.file.attentes[2] = append(a.file.attentes[2], &attenteRequete{})
	_ = t1(context.Background())
	if n != 1 {
		t.Fatalf("tâche non urgente sautée quand la file est chargée : %d", n)
	}
	e := enErreurAPI(context.DeadlineExceeded)
	if e.statut != 503 || e.attente != 30*time.Second {
		t.Fatalf("503 attendu : %+v", e)
	}
	if navigationSupprimee(context.Canceled) {
		t.Fatal("pas une clé étrangère")
	}
}
