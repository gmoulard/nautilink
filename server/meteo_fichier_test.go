package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// grib2Vent : message GRIB2 d'un champ de vent (discipline 0, catégorie 2,
// paramètre num) à 10 m, calculé à ref, valable ref + echeance heures,
// sur une grille de 3 × 3 points au pas de 0,1° depuis (la1, lo1).
func grib2Vent(num int, ref time.Time, echeance int, la1, lo1 float64, valeurs []float64) []byte {
	return grib2Champ(0, 2, num, ref, echeance, la1, lo1, valeurs)
}

// grib2Vagues : hauteur significative des vagues (10.0.3).
func grib2Vagues(ref time.Time, echeance int, la1, lo1 float64, valeurs []float64) []byte {
	return grib2Champ(10, 0, 3, ref, echeance, la1, lo1, valeurs)
}

func grib2Champ(disc, cat, num int, ref time.Time, echeance int, la1, lo1 float64, valeurs []float64) []byte {
	b := grib2Simple(disc, cat, num, 3, 3, la1, lo1, 0.1, valeurs, 1)
	for p := 16; p+5 <= len(b); {
		l := int(binary.BigEndian.Uint32(b[p:]))
		if string(b[p:p+4]) == "7777" || l < 5 {
			break
		}
		s := b[p : p+l]
		switch s[4] {
		case 1:
			binary.BigEndian.PutUint16(s[12:], uint16(ref.Year()))
			s[14], s[15], s[16], s[17], s[18] = byte(ref.Month()), byte(ref.Day()), byte(ref.Hour()), byte(ref.Minute()), 0
		case 4:
			s[17] = 1 // heures
			binary.BigEndian.PutUint32(s[18:], uint32(echeance))
			s[22], s[23] = 103, 0
			binary.BigEndian.PutUint32(s[24:], 10)
		}
		p += l
	}
	return b
}

func neuf(v float64) []float64 { return []float64{v, v, v, v, v, v, v, v, v} }

// TestVentFichier : RG-NAV-61, D-383 : vent à 10 m d'un fichier GRIB2, en
// composantes U et V ou en force et direction ; entre deux heures ; hors
// du fichier ; fichiers refusés.
func TestVentFichier(t *testing.T) {
	ref := time.Date(2026, 12, 17, 6, 0, 0, 0, time.UTC)
	var b []byte
	// 06 h : vent du nord, 5 m/s (U = 0, V = -5) ; 07 h : vent d'ouest, 5 m/s.
	b = append(b, grib2Vent(2, ref, 0, 47.8, -3.5, neuf(0))...)
	b = append(b, grib2Vent(3, ref, 0, 47.8, -3.5, neuf(-5))...)
	b = append(b, grib2Vent(2, ref, 1, 47.8, -3.5, neuf(5))...)
	b = append(b, grib2Vent(3, ref, 1, 47.8, -3.5, neuf(0))...)
	f, err := lireVentFichier(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Pas) != 2 || !f.debut().Equal(ref) || !f.fin().Equal(ref.Add(time.Hour)) || !f.Reference.Equal(ref) {
		t.Fatalf("heures : %d pas, %v à %v, calcul %v", len(f.Pas), f.debut(), f.fin(), f.Reference)
	}
	if f.LatMin < 47.59 || f.LatMax > 47.81 || f.LonMin < -3.51 || f.LonMax > -3.29 {
		t.Errorf("zone : %v %v %v %v", f.LatMin, f.LatMax, f.LonMin, f.LonMax)
	}
	v, ok := f.ventAu(47.7, -3.4, ref)
	if !ok || v.DirectionDegres != 0 || math.Abs(v.VitesseNoeuds-9.7) > 0.05 {
		t.Errorf("06 h : %+v %v", v, ok)
	}
	v, ok = f.ventAu(47.7, -3.4, ref.Add(45*time.Minute))
	if !ok || v.DirectionDegres < 280 || v.DirectionDegres > 295 || !v.Heure.Equal(ref.Add(time.Hour)) {
		t.Errorf("06 h 45 : %+v %v", v, ok)
	}
	if _, ok := f.ventAu(47.7, -3.4, ref.Add(2*time.Hour)); ok {
		t.Error("après le fichier : vent donné")
	}
	if _, ok := f.ventAu(45, -3.4, ref); ok {
		t.Error("hors de la grille : vent donné")
	}

	// Vagues (D-390) : absentes du premier fichier ; 1,0 m à 06 h et 2,0 m
	// à 07 h, donc 1,5 m à 06 h 30.
	if v, _ := f.ventAu(47.7, -3.4, ref); v.AVagues {
		t.Errorf("vagues données sans fichier de vagues : %+v", v)
	}
	w := append([]byte{}, b...)
	w = append(w, grib2Vagues(ref, 0, 47.8, -3.5, neuf(1))...)
	w = append(w, grib2Vagues(ref, 1, 47.8, -3.5, neuf(2))...)
	fw, err := lireVentFichier(w)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := fw.ventAu(47.7, -3.4, ref.Add(30*time.Minute)); !ok || !v.AVagues || v.HauteurVaguesM != 1.5 {
		t.Errorf("vagues 06 h 30 : %+v %v", v, ok)
	}
	if v, _ := fw.ventAu(47.7, -3.4, ref); !v.AVagues || v.HauteurVaguesM != 1 {
		t.Errorf("vagues 06 h : %+v", v)
	}

	// Force et direction ; heures trop espacées.
	var c []byte
	c = append(c, grib2Vent(1, ref, 0, 47.8, -3.5, neuf(10))...)
	c = append(c, grib2Vent(0, ref, 0, 47.8, -3.5, neuf(250))...)
	c = append(c, grib2Vent(1, ref, 12, 47.8, -3.5, neuf(10))...)
	c = append(c, grib2Vent(0, ref, 12, 47.8, -3.5, neuf(250))...)
	g, err := lireVentFichier(c)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := g.ventAu(47.7, -3.4, ref); !ok || v.DirectionDegres != 250 || math.Abs(v.VitesseNoeuds-19.4) > 0.05 {
		t.Errorf("force et direction : %+v %v", v, ok)
	}
	if _, ok := g.ventAu(47.7, -3.4, ref.Add(6*time.Hour)); ok {
		t.Error("heures à 12 h d'écart : vent donné")
	}

	// Refus.
	if _, err := lireVentFichier([]byte("pas un GRIB")); !errors.Is(err, errMeteoGRIB) {
		t.Errorf("fichier quelconque : %v", err)
	}
	pression := grib2Simple(0, 3, 1, 3, 3, 47.8, -3.5, 0.1, neuf(101300), 0)
	if _, err := lireVentFichier(pression); !errors.Is(err, errMeteoSansVent) {
		t.Errorf("fichier sans vent : %v", err)
	}
}

// TestFichiersMeteoAPI : RG-NAV-51, RG-NAV-61 : import par l'API, envoi
// repris sans doublon, vent du fichier dans la polaire entre le vent saisi
// et Météo-France, suppression.
func TestFichiersMeteoAPI(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("grib@exemple.org", "Navigateur", "Alizé")
	autre, _, _ := e.marin("autre@exemple.org", "Autre", "Mistral")
	t0 := time.Now().Add(-3 * time.Hour).Truncate(time.Hour).UTC()

	// Vent du fichier : 16 nœuds (8,23 m/s) du nord sur toute la navigation.
	var b []byte
	for h := 0; h <= 2; h++ {
		b = append(b, grib2Vent(2, t0, h, 47.8, -3.5, neuf(0))...)
		b = append(b, grib2Vent(3, t0, h, 47.8, -3.5, neuf(-8.23))...)
	}
	deposer := func(jeton, id string, contenu []byte) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest("PUT", "/nautilink/api/v1/bateaux/"+bateau+"/fichiers-meteo/"+id+"?nom=arome%2Fbretagne.grib2", bytes.NewReader(contenu))
		req.Header.Set("Authorization", "Bearer "+jeton)
		req.Header.Set("Content-Type", "application/octet-stream")
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		var m map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &m)
		return rec.Code, m
	}
	fid := uuid(t)
	if code, _ := deposer(autre, fid, b); code != 404 {
		t.Fatalf("bateau d'un autre : %d", code)
	}
	if code, r := deposer(nav, uuid(t), []byte("pas un GRIB")); code != 422 {
		t.Fatalf("fichier illisible : %d %v", code, r)
	}
	code, f := deposer(nav, fid, b)
	if code != 200 || f["nom"] != "bretagne.grib2" || f["id"] != fid {
		t.Fatalf("import : %d %v", code, f)
	}
	if code, f2 := deposer(nav, fid, b); code != 200 || f2["importeLe"] != f["importeLe"] {
		t.Fatalf("envoi repris : %d %v", code, f2)
	}
	if code, l := e.liste("GET", "/bateaux/"+bateau+"/fichiers-meteo", nav, nil); code != 200 || len(l) != 1 {
		t.Fatalf("liste : %d %v", code, l)
	}
	if code, brut := e.appelBrut("GET", "/bateaux/"+bateau+"/fichiers-meteo/"+fid, nav, nil); code != 200 || !bytes.Equal(brut, b) {
		t.Fatalf("contenu : %d, %d octets", code, len(brut))
	}
	if code, _ := e.appelBrut("GET", "/bateaux/"+bateau+"/fichiers-meteo/"+fid, autre, nil); code != 404 {
		t.Fatalf("contenu pour un autre : %d", code)
	}

	// Navigation : 4 positions sous le fichier (vent 16 nœuds du nord,
	// route 090 : 90° bâbord), Météo-France donnerait 12 nœuds.
	id := uuid(t)
	d := demarrage(bateau, tel, t0, 47.70, -3.40)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	for i := 0; i < 4; i++ {
		p := positionGPS(uuid(t), t0.Add(time.Duration(5+i)*time.Minute), 2+i, 47.70, -3.40+float64(i)*0.001, 6, 90)
		if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
			t.Fatalf("position : %d %v", code, r)
		}
	}
	e.ventDesPositions(t, id, 12, 0)
	fin := map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(t0.Add(20 * time.Minute)), "numeroOrdre": 6,
		"position": map[string]any{"latitude": 47.70, "longitude": -3.39, "heureAcquisition": heure(t0.Add(20 * time.Minute))}}
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	code, p := e.appel("GET", "/navigations/"+id+"/polaire?forces=navigation", nav, nil)
	courbes, _ := p["courbes"].([]any)
	if code != 200 || p["points"] != 4.0 || len(courbes) != 1 || courbes[0].(map[string]any)["forceNoeuds"] != 16.0 {
		t.Fatalf("polaire avec le fichier : %d %v", code, p)
	}

	// Suppression : Météo-France reprend.
	if code, _ := e.appel("DELETE", "/bateaux/"+bateau+"/fichiers-meteo/"+fid, autre, nil); code != 404 {
		t.Fatalf("suppression par un autre : %d", code)
	}
	if code, _ := e.appel("DELETE", "/bateaux/"+bateau+"/fichiers-meteo/"+fid, nav, nil); code != 204 {
		t.Fatalf("suppression : %d", code)
	}
	_, p = e.appel("GET", "/navigations/"+id+"/polaire?forces=navigation", nav, nil)
	courbes, _ = p["courbes"].([]any)
	if len(courbes) != 1 || courbes[0].(map[string]any)["forceNoeuds"] != 12.0 {
		t.Fatalf("polaire sans le fichier : %v", p)
	}
}

// TestFichiersMeteoWeb : RG-NAV-61, RG-NAV-62 : import par le formulaire
// sous le log de nav, liste, ligne « Vent prévu (GRIB) » pendant la
// navigation, suppression ; un ami ne voit pas le cadre.
func TestFichiersMeteoWeb(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("gribweb@exemple.org", "Navigateur", "Alizé")
	t0 := time.Now().Add(-time.Hour).Truncate(time.Hour).UTC()
	var b []byte
	for h := 0; h <= 3; h++ {
		b = append(b, grib2Vent(2, t0, h, 47.8, -3.5, neuf(0))...)
		b = append(b, grib2Vent(3, t0, h, 47.8, -3.5, neuf(-7.2))...)
	}
	id := uuid(t)
	d := demarrage(bateau, tel, t0, 47.70, -3.40)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	web := e.webConnecte("gribweb@exemple.org")
	cadre := "/nautilink/log/" + bateau + "/fichiers-meteo"
	// Plus de cadre « Fichiers météo » sous le log de nav (D-398).
	if rec := web.envoyer("GET", "/nautilink/", nil); rec.Code != 200 || strings.Contains(rec.Body.String(), `/fichiers-meteo"`) {
		t.Fatalf("tableau de bord : cadre « Fichiers météo » encore là (%d)", rec.Code)
	}
	if rec := web.envoyerFichier(cadre, nil, []byte("pas un GRIB")); rec.Code != 422 || !strings.Contains(rec.Body.String(), "pas un GRIB2") {
		t.Fatalf("fichier illisible : %d %s", rec.Code, rec.Body.String())
	}
	rec := web.envoyerFichier(cadre, nil, b)
	if rec.Code != 303 {
		t.Fatalf("import : %d %s", rec.Code, rec.Body.String())
	}
	rec = web.envoyer("GET", cadre+"?ok=importe", nil)
	page := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(page, "Fichier météo importé.") || !strings.Contains(page, "47.6° N – 47.8° N") || !strings.Contains(page, "Supprimer") {
		t.Fatalf("liste : %d %s", rec.Code, page)
	}

	// Ligne pendant la navigation : 14 nœuds (7,2 m/s) du nord.
	rec = web.envoyer("GET", "/nautilink/navigations/"+id, nil)
	if !strings.Contains(rec.Body.String(), "Vent prévu (GRIB) : 14 nœuds du 000° à ") {
		t.Fatalf("ligne « Vent prévu (GRIB) » absente : %d", rec.Code)
	}

	l, err := e.a.fichiersMeteo(t.Context(), bateau)
	if err != nil || len(l) != 1 {
		t.Fatal(l, err)
	}
	if rec := web.envoyer("POST", cadre+"/"+l[0].ID+"/supprimer", nil); rec.Code != 303 {
		t.Fatalf("suppression : %d", rec.Code)
	}
	rec = web.envoyer("GET", "/nautilink/navigations/"+id, nil)
	if strings.Contains(rec.Body.String(), "Vent prévu (GRIB)") {
		t.Fatal("ligne affichée sans fichier")
	}
}
