package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

// imageForumEssai : image de l×h, rouge à gauche, bleue à droite.
func imageForumEssai(l, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, l, h))
	for y := 0; y < h; y++ {
		for x := 0; x < l; x++ {
			c := color.RGBA{255, 0, 0, 255}
			if x >= l/2 {
				c = color.RGBA{0, 0, 255, 255}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

// jpegAvecOrientation : JPEG portant un bloc EXIF (avec une fausse position
// GPS dans le texte) et l'orientation o.
func jpegAvecOrientation(t *testing.T, img image.Image, o uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	tiff := []byte("MM\x00\x2a\x00\x00\x00\x08\x00\x01")
	e := make([]byte, 12)
	binary.BigEndian.PutUint16(e[0:], 0x0112)
	binary.BigEndian.PutUint16(e[2:], 3)
	binary.BigEndian.PutUint32(e[4:], 1)
	binary.BigEndian.PutUint16(e[8:], o)
	tiff = append(append(tiff, e...), 0, 0, 0, 0)
	seg := append([]byte("Exif\x00\x00"), tiff...)
	seg = append(seg, []byte("GPS 47.1234N 2.5678W")...)
	app1 := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(app1[2:], uint16(len(seg)+2))
	j := b.Bytes()
	return append(append(append([]byte{}, j[:2]...), append(app1, seg...)...), j[2:]...)
}

// TestPreparerPhotoForum : réduction, redressement et métadonnées retirées
// (RG-WEB-21), sans base.
func TestPreparerPhotoForum(t *testing.T) {
	var p bytes.Buffer
	if err := png.Encode(&p, imageForumEssai(3200, 1000)); err != nil {
		t.Fatal(err)
	}
	sortie, err := preparerPhotoForum(p.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	c, format, err := image.DecodeConfig(bytes.NewReader(sortie))
	if err != nil || format != "jpeg" || c.Width != 1600 || c.Height != 500 {
		t.Fatalf("PNG réduit : %v %s %dx%d", err, format, c.Width, c.Height)
	}
	// Orientation 6 (rotation de 90° à droite) : 400×200 devient 200×400,
	// rouge en haut ; le bloc EXIF et le texte GPS ne sont pas gardés.
	j := jpegAvecOrientation(t, imageForumEssai(400, 200), 6)
	if orientationExif(j) != 6 {
		t.Fatalf("orientation lue : %d", orientationExif(j))
	}
	sortie, err = preparerPhotoForum(j)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(sortie))
	if err != nil || img.Bounds().Dx() != 200 || img.Bounds().Dy() != 400 {
		t.Fatalf("JPEG redressé : %v %v", err, img.Bounds())
	}
	if r, _, b, _ := img.At(100, 50).RGBA(); r < b {
		t.Fatal("rouge attendu en haut après rotation")
	}
	if bytes.Contains(sortie, []byte("Exif")) || bytes.Contains(sortie, []byte("GPS")) {
		t.Fatal("métadonnées gardées")
	}
	for _, mauvais := range [][]byte{[]byte("pas une image"), {}} {
		if _, err := preparerPhotoForum(mauvais); err == nil {
			t.Fatal("fichier qui n'est pas une image accepté")
		}
	}
}

// formulairePhotos : formulaire multipart avec des champs et n photos.
func formulairePhotos(t *testing.T, champs map[string]string, n int) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	for k, v := range champs {
		_ = m.WriteField(k, v)
	}
	for i := 0; i < n; i++ {
		f, err := m.CreateFormFile("photos", "photo.png")
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, imageForumEssai(40, 30)); err != nil {
			t.Fatal(err)
		}
	}
	m.Close()
	return &b, m.FormDataContentType()
}

// TestForumPhotos : sujet avec photos, réponse avec une photo seule, photo
// lue, 5 photos refusées, photo d'un message masqué cachée (RG-WEB-21).
func TestForumPhotos(t *testing.T) {
	e := nouvelEssai(t)
	e.a.cfg.Admins = []string{"marie@exemple.org"}
	e.h = e.a.routeur()
	e.compte("paul@exemple.org", "Paul")
	paul := e.webConnecte("paul@exemple.org")

	corps, typ := formulairePhotos(t, map[string]string{"titre": "Mouillage", "texte": "Belle vue"}, 2)
	rec := paul.envoyerCorps("POST", "/nautilink/forum", corps, typ)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("sujet avec photos : %d %s", rec.Code, rec.Body.String())
	}
	sujet := strings.TrimPrefix(strings.SplitN(rec.Header().Get("Location"), "?", 2)[0], "/nautilink/forum/")
	// Réponse sans texte, avec une photo.
	corps, typ = formulairePhotos(t, nil, 1)
	if rec := paul.envoyerCorps("POST", "/nautilink/forum/"+sujet, corps, typ); rec.Code != http.StatusSeeOther {
		t.Fatalf("réponse avec photo seule : %d %s", rec.Code, rec.Body.String())
	}
	// Ni texte ni photo : refusé.
	corps, typ = formulairePhotos(t, nil, 0)
	if rec := paul.envoyerCorps("POST", "/nautilink/forum/"+sujet, corps, typ); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "ajoutez une photo") {
		t.Fatalf("message vide : %d", rec.Code)
	}
	// 5 photos : refusé.
	corps, typ = formulairePhotos(t, map[string]string{"texte": "Trop"}, 5)
	if rec := paul.envoyerCorps("POST", "/nautilink/forum/"+sujet, corps, typ); rec.Code != 422 ||
		!strings.Contains(rec.Body.String(), "4 photos au plus") {
		t.Fatalf("5 photos : %d", rec.Code)
	}
	if n := e.compter("SELECT count(*) FROM forum_photos"); n != 3 {
		t.Fatalf("photos enregistrées : %d", n)
	}
	page := paul.envoyer("GET", "/nautilink/forum/"+sujet, nil).Body.String()
	if strings.Count(page, `<img src="/nautilink/forum/photos/`) != 3 {
		t.Fatal("3 photos attendues sur la page du sujet")
	}
	var photo string
	if err := e.a.b.pool.QueryRow(t.Context(), "SELECT id FROM forum_photos ORDER BY rang LIMIT 1").Scan(&photo); err != nil {
		t.Fatal(err)
	}
	rec = paul.envoyer("GET", "/nautilink/forum/photos/"+photo, nil)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("lecture de la photo : %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if _, err := jpeg.Decode(rec.Body); err != nil {
		t.Fatal(err)
	}
	if rec := paul.envoyer("GET", "/nautilink/forum/photos/pas-un-uuid", nil); rec.Code != 404 {
		t.Fatalf("identifiant invalide : %d", rec.Code)
	}
	// Sujet masqué : la photo n'est plus vue que d'un administrateur.
	if _, err := e.a.masquerForum(t.Context(), "sujet", sujet, true); err != nil {
		t.Fatal(err)
	}
	if rec := paul.envoyer("GET", "/nautilink/forum/photos/"+photo, nil); rec.Code != 404 {
		t.Fatalf("photo d'un sujet masqué : %d", rec.Code)
	}
	if _, err := e.a.photoForum(t.Context(), photo, true); err != nil {
		t.Fatalf("photo vue de l'administrateur : %v", err)
	}
}
