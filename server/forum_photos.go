package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // format accepté pour les photos du forum
	"io"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// Photos des messages du forum (RG-WEB-21, D-317) : 4 au plus par message,
// JPEG ou PNG de 10 Mo au plus chacune. Le serveur les redresse (orientation
// de l'appareil photo), les réduit à 1600 pixels de côté au plus et les
// réenregistre en JPEG : les métadonnées (position GPS de la prise de vue,
// appareil, date) ne sont pas gardées.

const (
	forumPhotosMax      = 4
	forumPhotoTailleMax = 10 << 20 // 10 Mo par photo envoyée
	forumPhotoCote      = 1600     // pixels, plus grand côté gardé
	forumPhotoPixelsMax = 60e6     // au-delà, image refusée (mémoire du Pi)
	// forumRequeteMax : taille d'un envoi du forum (4 photos et le texte).
	forumRequeteMax = forumPhotosMax*forumPhotoTailleMax + 1<<20
)

var errPhotoForum = errInvalide("Photo refusée : choisissez une image JPEG ou PNG de 10 Mo au plus.")

// photosFormulaire : photos du champ « photos » d'un formulaire, prêtes à
// enregistrer (redressées, réduites, en JPEG, sans métadonnées).
func photosFormulaire(r *http.Request) ([][]byte, error) {
	if err := r.ParseMultipartForm(8 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
		var trop *http.MaxBytesError
		if errors.As(err, &trop) {
			return nil, errInvalide("Envoi trop gros : 4 photos de 10 Mo au plus.")
		}
		return nil, err
	}
	if r.MultipartForm == nil {
		return nil, nil
	}
	var fichiers []*multipart.FileHeader
	for _, f := range r.MultipartForm.File["photos"] {
		if f.Size > 0 { // champ envoyé sans fichier choisi
			fichiers = append(fichiers, f)
		}
	}
	if len(fichiers) > forumPhotosMax {
		return nil, errInvalide("4 photos au plus par message.")
	}
	var photos [][]byte
	for _, f := range fichiers {
		if f.Size > forumPhotoTailleMax {
			return nil, errInvalide("Photo trop grosse (10 Mo au plus).")
		}
		fic, err := f.Open()
		if err != nil {
			return nil, err
		}
		donnees, err := io.ReadAll(io.LimitReader(fic, forumPhotoTailleMax+1))
		fic.Close()
		if err != nil {
			return nil, err
		}
		p, err := preparerPhotoForum(donnees)
		if err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	return photos, nil
}

// preparerPhotoForum : image décodée (JPEG ou PNG), redressée selon son
// orientation EXIF, posée sur du blanc (transparence d'un PNG), réduite à
// forumPhotoCote pixels de côté au plus et réenregistrée en JPEG.
func preparerPhotoForum(donnees []byte) ([]byte, error) {
	if len(donnees) > forumPhotoTailleMax {
		return nil, errInvalide("Photo trop grosse (10 Mo au plus).")
	}
	c, format, err := image.DecodeConfig(bytes.NewReader(donnees))
	if err != nil || (format != "jpeg" && format != "png") || c.Width < 1 || c.Height < 1 {
		return nil, errPhotoForum
	}
	if float64(c.Width)*float64(c.Height) > forumPhotoPixelsMax {
		return nil, errInvalide("Photo trop grande (60 millions de pixels au plus).")
	}
	src, _, err := image.Decode(bytes.NewReader(donnees))
	if err != nil {
		return nil, errPhotoForum
	}
	img := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Over)
	if format == "jpeg" {
		img = orienter(img, orientationExif(donnees))
	}
	img = reduire(img, forumPhotoCote)
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// orientationExif : valeur de l'étiquette Orientation (0x0112) du bloc EXIF
// d'un JPEG ; 1 (droite) si absente ou illisible.
func orientationExif(j []byte) int {
	for i := 2; i+4 <= len(j); {
		if j[i] != 0xFF {
			return 1
		}
		marque := j[i+1]
		if marque == 0xD8 || (marque >= 0xD0 && marque <= 0xD7) || marque == 0x01 {
			i += 2
			continue
		}
		if marque == 0xDA || marque == 0xD9 { // début de l'image : plus d'en-tête
			return 1
		}
		long := int(binary.BigEndian.Uint16(j[i+2:]))
		if long < 2 || i+2+long > len(j) {
			return 1
		}
		seg := j[i+4 : i+2+long]
		if marque == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			return orientationTiff(seg[6:])
		}
		i += 2 + long
	}
	return 1
}

func orientationTiff(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var o binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		o = binary.LittleEndian
	case "MM":
		o = binary.BigEndian
	default:
		return 1
	}
	ifd := int(o.Uint32(t[4:]))
	if ifd < 8 || ifd+2 > len(t) {
		return 1
	}
	n := int(o.Uint16(t[ifd:]))
	for k := 0; k < n; k++ {
		e := ifd + 2 + 12*k
		if e+12 > len(t) {
			return 1
		}
		if o.Uint16(t[e:]) == 0x0112 {
			if v := int(o.Uint16(t[e+8:])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

// orienter : applique l'orientation EXIF (2 à 8) pour que l'image s'affiche
// droite sans ses métadonnées.
func orienter(src *image.RGBA, o int) *image.RGBA {
	if o < 2 || o > 8 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch o {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			si, di := src.PixOffset(x, y), dst.PixOffset(dx, dy)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
	return dst
}

// reduire : moyenne des pixels sources de chaque pixel d'arrivée, pour que
// le plus grand côté ne dépasse pas cote.
func reduire(src *image.RGBA, cote int) *image.RGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if w <= cote && h <= cote {
		return src
	}
	dw, dh := cote, h*cote/w
	if h > w {
		dw, dh = w*cote/h, cote
	}
	dw, dh = max(dw, 1), max(dh, 1)
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for dy := 0; dy < dh; dy++ {
		y0, y1 := dy*h/dh, max((dy+1)*h/dh, dy*h/dh+1)
		for dx := 0; dx < dw; dx++ {
			x0, x1 := dx*w/dw, max((dx+1)*w/dw, dx*w/dw+1)
			var r, g, b, n int
			for y := y0; y < y1; y++ {
				i := src.PixOffset(x0, y)
				for x := x0; x < x1; x++ {
					r, g, b = r+int(src.Pix[i]), g+int(src.Pix[i+1]), b+int(src.Pix[i+2])
					i += 4
					n++
				}
			}
			j := dst.PixOffset(dx, dy)
			dst.Pix[j], dst.Pix[j+1], dst.Pix[j+2], dst.Pix[j+3] = uint8(r/n), uint8(g/n), uint8(b/n), 255
		}
	}
	return dst
}

// enregistrerPhotosForum : photos d'un message, dans l'ordre d'envoi.
func enregistrerPhotosForum(ctx context.Context, tx pgx.Tx, message string, photos [][]byte) error {
	for i, p := range photos {
		if _, err := tx.Exec(ctx, "INSERT INTO forum_photos (message_id, rang, contenu) VALUES ($1, $2, $3)", message, i, p); err != nil {
			return err
		}
	}
	return nil
}

// photoForum : contenu d'une photo, pour un compte connecté ; celle d'un
// message ou d'un sujet masqué n'est vue que d'un administrateur.
func (a *app) photoForum(ctx context.Context, id string, admin bool) ([]byte, error) {
	if !estUUID(id) {
		return nil, errIntrouvable()
	}
	var contenu []byte
	var masque bool
	err := a.b.pool.QueryRow(ctx, `SELECT p.contenu, m.masque_le IS NOT NULL OR s.masque_le IS NOT NULL
		FROM forum_photos p JOIN forum_messages m ON m.id = p.message_id JOIN forum_sujets s ON s.id = m.sujet_id
		WHERE p.id = $1`, id).Scan(&contenu, &masque)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && masque && !admin) {
		return nil, errIntrouvable()
	}
	return contenu, err
}

func (a *app) routesWebPhotosForum(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/forum/photos/{id}", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		contenu, err := a.photoForum(r.Context(), r.PathValue("id"), d.Admin)
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		w.Header().Set("Content-Length", strconv.Itoa(len(contenu)))
		_, _ = w.Write(contenu)
		return nil
	}))
}
