package main

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestNavigationSupprimee(t *testing.T) {
	if !navigationSupprimee(&pgconn.PgError{Code: "23503", ConstraintName: "evenements_navigation_id_fkey"}) {
		t.Error("clé étrangère non reconnue")
	}
	if navigationSupprimee(errors.New("autre")) || navigationSupprimee(nil) {
		t.Error("faux positif")
	}
}

func TestErreurBaseChargee503(t *testing.T) {
	e := enErreurAPI(errBaseChargee)
	if e.statut != 503 || e.attente != 30*time.Second {
		t.Fatalf("%+v", e)
	}
}

func TestLigneEnErreur(t *testing.T) {
	if err := (ligneEnErreur{errBaseChargee}).Scan(); !errors.Is(err, errBaseChargee) {
		t.Fatal(err)
	}
}

func TestTachesSautéesQuandFileChargee(t *testing.T) {
	a := &app{}
	if a.fileChargee() {
		t.Fatal("sans file, jamais chargée")
	}
	a.adm = nouvelleAdmission(reglageAdmission{limites: []int{4}, files: []int{1}, attenteMax: time.Second, retryApres: 1}, nil)
	if a.fileChargee() {
		t.Fatal("vide : pas chargée")
	}
	a.adm.enCours = 3
	if !a.fileChargee() {
		t.Fatal("3 sur 4 : chargée")
	}
	if len(a.tachesUrgentes()) >= len(a.tachesMinute()) {
		t.Fatal("les tâches urgentes doivent être moins nombreuses")
	}
}
