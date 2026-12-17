package main

import (
	"bytes"
	"image/png"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCaseTrou(t *testing.T) {
	l, c := caseTrou(47.0, -3.0)
	l2, c2 := caseTrou(47.0004, -3.0004)
	if l != l2 || c != c2 {
		t.Errorf("deux points à 50 m dans la même case : %d,%d et %d,%d", l, c, l2, c2)
	}
	if l3, _ := caseTrou(47.002, -3.0); l3 == l {
		t.Error("200 m plus au nord : autre case")
	}
}

// TestTrousDeReseau : RG-NAV-60, RG-DON-04, RG-PRM-11 : une case est marquée
// à partir de 5 navigations de 3 comptes ; un compte qui refuse ne compte
// plus ; la table ne garde que des nombres.
func TestTrousDeReseau(t *testing.T) {
	e := nouvelEssai(t)
	t0 := time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC)
	horloge(e, t0.Add(10*time.Hour))
	var jetons []string
	for i, email := range []string{"a@exemple.org", "b@exemple.org", "c@exemple.org"} {
		nav, bateau, tel := e.marin(email, "Marin", "Bateau")
		jetons = append(jetons, nav)
		n := []int{2, 2, 1}[i]
		for k := 0; k < n; k++ {
			debut := t0.Add(time.Duration(k) * time.Hour)
			fin := debut.Add(30 * time.Minute)
			if _, code, r := e.naviguer(nav, bateau, tel, debut, &fin); code != 201 {
				t.Fatalf("navigation : %d %v", code, r)
			}
		}
	}
	e.sql("UPDATE evenements SET recu_le = heure_acquisition + interval '20 minutes' WHERE latitude IS NOT NULL")
	ctx := t.Context()
	if err := e.a.recompterTrous(ctx); err != nil {
		t.Fatal(err)
	}
	var cases, navs, comptes int
	if err := e.a.b.pool.QueryRow(ctx, "SELECT count(*), coalesce(max(navigations), 0), coalesce(max(comptes), 0) FROM trous_reseau").Scan(&cases, &navs, &comptes); err != nil {
		t.Fatal(err)
	}
	if cases != 1 || navs != 5 || comptes != 3 {
		t.Fatalf("cases %d navigations %d comptes %d, attendu 1, 5, 3", cases, navs, comptes)
	}
	if l, c := caseTrou(47, -3); true {
		var n int
		e.a.b.pool.QueryRow(ctx, "SELECT count(*) FROM trous_reseau WHERE ligne = $1 AND colonne = $2", l, c).Scan(&n)
		if n != 1 {
			t.Errorf("case du point de départ absente")
		}
		if got, err := e.a.casesTrous(ctx, 46.9995, 47.0005, -3.001, -2.999); err != nil || len(got) != 1 {
			t.Errorf("casesTrous : %v %v", got, err)
		}
	}
	// Dalle PNG : à servir, non vide au zoom 14 sur la case, vide au zoom 5.
	rep := httptest.NewRecorder()
	e.h.ServeHTTP(rep, httptest.NewRequest("GET", "/nautilink/couverture/trous/5/16/11.png", nil))
	if rep.Code != 200 || rep.Header().Get("Content-Type") != "image/png" {
		t.Errorf("dalle : %d %s", rep.Code, rep.Header().Get("Content-Type"))
	}
	px, py := pixelMercator(47.00045, -2.99955, 14)
	b, err := e.a.dalleTrous(ctx, 14, int(px/256), int(py/256))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, al := img.At(int(px)%256, int(py)%256).RGBA(); al == 0 {
		t.Error("dalle du zoom 14 : case marquée absente")
	}
	// Un compte refuse (RG-PRM-11) : sous le seuil, la case disparaît.
	if code, r := e.appel("PATCH", "/compte", jetons[2], map[string]any{"contribuerTrousReseau": false}); code != 200 || r["contribuerTrousReseau"] != false {
		t.Fatalf("réglage : %d %v", code, r)
	}
	horloge(e, t0.Add(12*time.Hour))
	if err := e.a.recompterTrous(ctx); err != nil {
		t.Fatal(err)
	}
	e.a.b.pool.QueryRow(ctx, "SELECT count(*) FROM trous_reseau").Scan(&cases)
	if cases != 0 {
		t.Errorf("après refus d'un compte : %d cases, attendu 0", cases)
	}
}
