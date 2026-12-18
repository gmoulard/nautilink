package main

import (
	"errors"
	"sync"
	"testing"
)

// TODO-4.79 : deux demandes simultanées avec le même achat n'ouvrent
// qu'un abonnement.
func TestAchatSimultane(t *testing.T) {
	e := nouvelEssai(t)
	ids := []string{e.id(e.compte("a@exemple.org", "A")), e.id(e.compte("b@exemple.org", "B"))}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = e.a.ouvrirAbonnement(t.Context(), ids[i], "google", "achat-1")
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		} else if !errors.Is(err, error(errAchatDejaUtilise)) {
			t.Fatal(err)
		}
	}
	if ok != 1 || e.compter("SELECT count(*) FROM abonnements WHERE reference = 'achat-1'") != 1 {
		t.Fatalf("achat ouvert %d fois", ok)
	}
}
