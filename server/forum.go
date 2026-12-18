package main

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Mini forum de l'Application web (RG-WEB-17 à RG-WEB-21, D-317) : sujets
// et réponses à plat, lus et écrits par tout compte connecté, comptes par
// défaut compris ; auteur affiché par le nom du compte, jamais l'adresse ni
// le téléphone ; modération après coup : l'auteur supprime son message, un
// administrateur masque un message ou un sujet ; 10 messages par heure au
// plus par compte et par adresse IP. Un sujet est une discussion ou un
// retour d'expérience ; chaque compte peut noter l'application de 1 à 5
// étoiles (RG-WEB-20).

const (
	forumTitreMax    = 120
	forumTexteMax    = 4000
	forumParHeure    = 10
	forumSujetsListe = 100
)

type sujetForum struct {
	ID, Titre, Auteur string
	Retour            bool // retour d'expérience
	Reponses          int
	ActifLe           time.Time
	Masque            bool
}

type messageForum struct {
	ID, Auteur, Texte string
	CreeLe            time.Time
	Masque, Mien      bool
	Photos            []string // identifiants des photos (RG-WEB-21)
}

// Quand : date et heure de Paris du dernier message du sujet.
func (s sujetForum) Quand() string { return s.ActifLe.In(zoneParis()).Format("02/01/2006 15:04") }

// Quand : date et heure de Paris du message.
func (m messageForum) Quand() string { return m.CreeLe.In(zoneParis()).Format("02/01/2006 15:04") }

// nomForum : nom du compte, libellé anonyme_… d'un compte par défaut sans
// nom (RG-CPT-19), « Anonyme » sinon, compte supprimé compris (rempli par
// le gabarit).
const nomForum = `coalesce(nullif(u.nom, ''), u.libelle, '')`

func errForumLimite() error {
	return &erreurAPI{http.StatusTooManyRequests, "limite_forum",
		"Limite atteinte : 10 messages par heure. Réessayez plus tard.", 0}
}

// forumTexte : texte nettoyé et vérifié (non vide, longueur maximale).
func forumTexte(v string, max int, vide string) (string, error) {
	v = strings.TrimSpace(strings.ReplaceAll(v, "\r\n", "\n"))
	if v == "" {
		return "", errInvalide(vide)
	}
	if utf8.RuneCountInString(v) > max {
		return "", errInvalide("Texte trop long.")
	}
	return v, nil
}

// forumMessage : texte d'un message, facultatif quand il porte des photos
// (RG-WEB-21).
func forumMessage(v string, photos int) (string, error) {
	if photos > 0 && strings.TrimSpace(v) == "" {
		return "", nil
	}
	return forumTexte(v, forumTexteMax, "Écrivez un message ou ajoutez une photo.")
}

// forumLimite : 10 messages (sujets compris) dans l'heure, par compte et par
// adresse IP (RG-WEB-18). Les messages supprimés par leur auteur ne
// comptent plus ; les messages masqués comptent.
func forumLimite(ctx context.Context, tx pgx.Tx, maintenant time.Time, auteur, ip string) error {
	var parCompte, parIP int
	if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE auteur_id = $1), count(*) FILTER (WHERE ip = $2 AND $2 <> '')
		FROM forum_messages WHERE cree_le > $3 AND (auteur_id = $1 OR ip = $2)`,
		auteur, ip, maintenant.Add(-time.Hour)).Scan(&parCompte, &parIP); err != nil {
		return err
	}
	if parCompte >= forumParHeure || parIP >= forumParHeure {
		return errForumLimite()
	}
	return nil
}

func (a *app) creerSujetForum(ctx context.Context, auteur, ip, titre, texte string, retour bool, photos [][]byte) (string, error) {
	titre, err := forumTexte(titre, forumTitreMax, "Donnez un titre au sujet.")
	if err != nil {
		return "", err
	}
	if texte, err = forumMessage(texte, len(photos)); err != nil {
		return "", err
	}
	genre := "discussion"
	if retour {
		genre = "retour"
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	// Verrou par compte : deux envois simultanés ne dépassent pas la limite.
	if _, err := tx.Exec(ctx, "SELECT 1 FROM utilisateurs WHERE id = $1 FOR UPDATE", auteur); err != nil {
		return "", err
	}
	t := a.maintenant()
	if err := forumLimite(ctx, tx, t, auteur, ip); err != nil {
		return "", err
	}
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO forum_sujets (auteur_id, titre, genre, cree_le, actif_le) VALUES ($1, $2, $4, $3, $3) RETURNING id`,
		auteur, titre, t, genre).Scan(&id); err != nil {
		return "", err
	}
	var message string
	if err := tx.QueryRow(ctx, `INSERT INTO forum_messages (sujet_id, auteur_id, texte, ip, cree_le) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		id, auteur, texte, ip, t).Scan(&message); err != nil {
		return "", err
	}
	if err := enregistrerPhotosForum(ctx, tx, message, photos); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	a.copieForum(ctx, auteur, id, titre, texte, len(photos), true)
	return id, nil
}

func (a *app) repondreForum(ctx context.Context, auteur, ip, sujet, texte string, admin bool, photos [][]byte) (string, error) {
	if !estUUID(sujet) {
		return "", errIntrouvable()
	}
	texte, err := forumMessage(texte, len(photos))
	if err != nil {
		return "", err
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var masque bool
	if err := tx.QueryRow(ctx, "SELECT masque_le IS NOT NULL FROM forum_sujets WHERE id = $1 FOR UPDATE", sujet).Scan(&masque); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errIntrouvable()
		}
		return "", err
	}
	if masque && !admin {
		return "", errIntrouvable()
	}
	if _, err := tx.Exec(ctx, "SELECT 1 FROM utilisateurs WHERE id = $1 FOR UPDATE", auteur); err != nil {
		return "", err
	}
	t := a.maintenant()
	if err := forumLimite(ctx, tx, t, auteur, ip); err != nil {
		return "", err
	}
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO forum_messages (sujet_id, auteur_id, texte, ip, cree_le) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		sujet, auteur, texte, ip, t).Scan(&id); err != nil {
		return "", err
	}
	if err := enregistrerPhotosForum(ctx, tx, id, photos); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, "UPDATE forum_sujets SET actif_le = $2 WHERE id = $1", sujet, t); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	var titre string
	_ = a.b.pool.QueryRow(ctx, "SELECT titre FROM forum_sujets WHERE id = $1", sujet).Scan(&titre)
	a.copieForum(ctx, auteur, sujet, titre, texte, len(photos), false)
	return id, nil
}

// copieForum : copie de chaque message du forum par e-mail à l'adresse de
// NAUTILINK_COPIE_FORUM (RG-WEB-18, D-317), par la file des e-mails : nom et
// adresse de l'auteur, titre, texte, nombre de photos, lien vers le sujet.
func (a *app) copieForum(ctx context.Context, auteur, sujet, titre, texte string, photos int, nouveau bool) {
	dest := strings.TrimSpace(a.cfg.CopieForum)
	if dest == "" || dest == "-" {
		return
	}
	var nom, email string
	_ = a.b.pool.QueryRow(ctx, "SELECT "+nomForum+", u.email FROM utilisateurs u WHERE u.id = $1", auteur).Scan(&nom, &email)
	if nom == "" {
		nom = "Anonyme"
	}
	quoi := "Réponse"
	if nouveau {
		quoi = "Nouveau sujet"
	}
	corps := quoi + " sur le forum NautiLink\n\nSujet : " + titre + "\nAuteur : " + nom
	if email != "" {
		corps += " <" + email + ">"
	}
	corps += "\n\n" + texte
	if photos > 0 {
		corps += "\n\n[" + strconv.Itoa(photos) + " photo(s) : voir le sujet]"
	}
	corps += "\n\n" + a.cfg.AdressePublique + "/forum/" + sujet + "\n"
	a.mettreEnFile(dest, nil, "Nautilink - Forum - "+titre, corps, "", nil, a.lienDesabonnementSigne(context.Background(), dest, "fr"))
}

// sujetsForum : sujets, le plus récemment actif d'abord ; les sujets masqués
// et les messages masqués ne sont vus que d'un administrateur.
func (a *app) sujetsForum(ctx context.Context, admin bool) ([]sujetForum, error) {
	rows, err := a.b.pool.Query(ctx, `SELECT s.id, s.titre, `+nomForum+`, s.actif_le, s.masque_le IS NOT NULL, s.genre = 'retour',
			(SELECT count(*) FROM forum_messages m WHERE m.sujet_id = s.id AND ($1 OR m.masque_le IS NULL))
		FROM forum_sujets s LEFT JOIN utilisateurs u ON u.id = s.auteur_id
		WHERE ($1 OR s.masque_le IS NULL) AND EXISTS (SELECT 1 FROM forum_messages m WHERE m.sujet_id = s.id)
		ORDER BY s.actif_le DESC LIMIT $2`, admin, forumSujetsListe)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	l := []sujetForum{}
	for rows.Next() {
		var s sujetForum
		var n int
		if err := rows.Scan(&s.ID, &s.Titre, &s.Auteur, &s.ActifLe, &s.Masque, &s.Retour, &n); err != nil {
			return nil, err
		}
		if n > 0 {
			s.Reponses = n - 1
		}
		l = append(l, s)
	}
	return l, rows.Err()
}

func (a *app) sujetForum(ctx context.Context, id, lecteur string, admin bool) (sujetForum, []messageForum, error) {
	var s sujetForum
	if !estUUID(id) {
		return s, nil, errIntrouvable()
	}
	err := a.b.pool.QueryRow(ctx, `SELECT s.id, s.titre, `+nomForum+`, s.actif_le, s.masque_le IS NOT NULL, s.genre = 'retour'
		FROM forum_sujets s LEFT JOIN utilisateurs u ON u.id = s.auteur_id WHERE s.id = $1`, id).
		Scan(&s.ID, &s.Titre, &s.Auteur, &s.ActifLe, &s.Masque, &s.Retour)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && s.Masque && !admin) {
		return s, nil, errIntrouvable()
	}
	if err != nil {
		return s, nil, err
	}
	rows, err := a.b.pool.Query(ctx, `SELECT m.id, `+nomForum+`, m.texte, m.cree_le, m.masque_le IS NOT NULL, coalesce(m.auteur_id = $2, false)
		FROM forum_messages m LEFT JOIN utilisateurs u ON u.id = m.auteur_id
		WHERE m.sujet_id = $1 AND ($3 OR m.masque_le IS NULL) ORDER BY m.cree_le, m.id`, id, lecteur, admin)
	if err != nil {
		return s, nil, err
	}
	defer rows.Close()
	l := []messageForum{}
	for rows.Next() {
		var m messageForum
		if err := rows.Scan(&m.ID, &m.Auteur, &m.Texte, &m.CreeLe, &m.Masque, &m.Mien); err != nil {
			return s, nil, err
		}
		l = append(l, m)
	}
	if err := rows.Err(); err != nil {
		return s, nil, err
	}
	if len(l) == 0 {
		return s, nil, errIntrouvable()
	}
	photos, err := a.b.pool.Query(ctx, `SELECT p.message_id, p.id FROM forum_photos p JOIN forum_messages m ON m.id = p.message_id
		WHERE m.sujet_id = $1 ORDER BY p.rang`, id)
	if err != nil {
		return s, nil, err
	}
	defer photos.Close()
	parMessage := map[string][]string{}
	for photos.Next() {
		var m, p string
		if err := photos.Scan(&m, &p); err != nil {
			return s, nil, err
		}
		parMessage[m] = append(parMessage[m], p)
	}
	if err := photos.Err(); err != nil {
		return s, nil, err
	}
	for i := range l {
		l[i].Photos = parMessage[l[i].ID]
	}
	return s, l, nil
}

// supprimerMessageForum : par son auteur seulement (RG-WEB-19) ; un sujet
// sans message disparaît. Rend le sujet du message.
func (a *app) supprimerMessageForum(ctx context.Context, auteur, id string) (string, error) {
	if !estUUID(id) {
		return "", errIntrouvable()
	}
	var sujet string
	err := a.b.pool.QueryRow(ctx, "DELETE FROM forum_messages WHERE id = $1 AND auteur_id = $2 RETURNING sujet_id", id, auteur).Scan(&sujet)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errIntrouvable()
	}
	if err != nil {
		return "", err
	}
	_, err = a.b.pool.Exec(ctx, "DELETE FROM forum_sujets s WHERE s.id = $1 AND NOT EXISTS (SELECT 1 FROM forum_messages m WHERE m.sujet_id = s.id)", sujet)
	return sujet, err
}

// masquerForum : un administrateur masque ou réaffiche un message ou un
// sujet (RG-WEB-19). Rend le sujet concerné.
func (a *app) masquerForum(ctx context.Context, table, id string, masquer bool) (string, error) {
	if !estUUID(id) {
		return "", errIntrouvable()
	}
	requete := "UPDATE forum_messages SET masque_le = CASE WHEN $2 THEN now() END WHERE id = $1 RETURNING sujet_id"
	if table == "sujet" {
		requete = "UPDATE forum_sujets SET masque_le = CASE WHEN $2 THEN now() END WHERE id = $1 RETURNING id"
	}
	var sujet string
	err := a.b.pool.QueryRow(ctx, requete, id, masquer).Scan(&sujet)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errIntrouvable()
	}
	return sujet, err
}

func init() {
	messages["sujet_cree"] = "Sujet publié."
	messages["message_supprime"] = "Message supprimé."
	messages["masque"] = "Masqué pour les utilisateurs."
	messages["affiche"] = "De nouveau visible."
	messages["note"] = "Merci pour votre note."
}

// notesForum : note de l'application (RG-WEB-20) : moyenne, nombre de notes
// et note du compte (0 sans note).
type notesForum struct {
	Moyenne      float64
	Nombre, Mien int
}

func (a *app) notesForum(ctx context.Context, utilisateur string) (notesForum, error) {
	var n notesForum
	err := a.b.pool.QueryRow(ctx, `SELECT coalesce(avg(note), 0)::float8, count(*),
		coalesce(max(note) FILTER (WHERE utilisateur_id = $1), 0) FROM forum_notes`, utilisateur).Scan(&n.Moyenne, &n.Nombre, &n.Mien)
	return n, err
}

func (a *app) noterApplication(ctx context.Context, utilisateur string, note int) error {
	if note < 1 || note > 5 {
		return errInvalide("Choisissez de 1 à 5 étoiles.")
	}
	_, err := a.b.pool.Exec(ctx, `INSERT INTO forum_notes (utilisateur_id, note, modifiee_le) VALUES ($1, $2, $3)
		ON CONFLICT (utilisateur_id) DO UPDATE SET note = $2, modifiee_le = $3`, utilisateur, note, a.maintenant())
	return err
}

type donneesForum struct {
	Notes    notesForum
	Sujets   []sujetForum
	Sujet    sujetForum
	Messages []messageForum
}

func (a *app) routesWebForum(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/forum", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		return a.pageForum(w, r, s, d)
	}))
	mux.HandleFunc("POST "+c+"/forum", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		photos, err := photosFormulaire(r)
		d.F["titre"], d.F["texte"], d.F["genre"] = r.FormValue("titre"), r.FormValue("texte"), r.FormValue("genre")
		id := ""
		if err == nil {
			id, err = a.creerSujetForum(r.Context(), s.utilisateur, adresseClient(r), d.F["titre"], d.F["texte"], d.F["genre"] == "retour", photos)
		}
		if err == nil {
			http.Redirect(w, r, c+"/forum/"+id+"?ok=sujet_cree", http.StatusSeeOther)
			return nil
		}
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		return a.pageForum(w, r, s, d)
	}))
	mux.HandleFunc("POST "+c+"/forum/note", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		note, _ := strconv.Atoi(r.FormValue("note"))
		err := a.noterApplication(r.Context(), s.utilisateur, note)
		if err == nil {
			http.Redirect(w, r, c+"/forum?ok=note#note", http.StatusSeeOther)
			return nil
		}
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		return a.pageForum(w, r, s, d)
	}))
	mux.HandleFunc("GET "+c+"/forum/{id}", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		return a.pageSujetForum(w, r, s, d)
	}))
	mux.HandleFunc("POST "+c+"/forum/{id}", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		photos, err := photosFormulaire(r)
		d.F["texte"] = r.FormValue("texte")
		id := ""
		if err == nil {
			id, err = a.repondreForum(r.Context(), s.utilisateur, adresseClient(r), r.PathValue("id"), d.F["texte"], d.Admin, photos)
		}
		if err == nil {
			http.Redirect(w, r, c+"/forum/"+r.PathValue("id")+"#m-"+id, http.StatusSeeOther)
			return nil
		}
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		return a.pageSujetForum(w, r, s, d)
	}))
	mux.HandleFunc("POST "+c+"/forum/messages/{id}/suppression", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		sujet, err := a.supprimerMessageForum(r.Context(), s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		var reste int
		_ = a.b.pool.QueryRow(r.Context(), "SELECT count(*) FROM forum_sujets WHERE id = $1", sujet).Scan(&reste)
		if reste == 0 {
			http.Redirect(w, r, c+"/forum?ok=message_supprime", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, c+"/forum/"+sujet+"?ok=message_supprime", http.StatusSeeOther)
		}
		return nil
	}))
	masquage := func(table string) pageWeb {
		return func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
			if !d.Admin {
				return errIntrouvable()
			}
			masquer := r.FormValue("masquer") != ""
			sujet, err := a.masquerForum(r.Context(), table, r.PathValue("id"), masquer)
			if err != nil {
				return err
			}
			ok := "affiche"
			if masquer {
				ok = "masque"
			}
			http.Redirect(w, r, c+"/forum/"+sujet+"?ok="+ok, http.StatusSeeOther)
			return nil
		}
	}
	mux.HandleFunc("POST "+c+"/forum/messages/{id}/masquage", a.web(true, masquage("message")))
	mux.HandleFunc("POST "+c+"/forum/{id}/masquage", a.web(true, masquage("sujet")))
}

func (a *app) pageForum(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
	l, err := a.sujetsForum(r.Context(), d.Admin)
	if err != nil {
		return err
	}
	notes, err := a.notesForum(r.Context(), s.utilisateur)
	if err != nil {
		return err
	}
	if d.F["genre"] == "" && r.URL.Query().Get("genre") == "retour" {
		d.F["genre"] = "retour"
	}
	d.F["moyenne"] = decimalDans(d.langue(), notes.Moyenne, 1)
	d.Titre, d.D = "Forum", donneesForum{Sujets: l, Notes: notes}
	a.rendre(w, "forum.html", d)
	return nil
}

func (a *app) pageSujetForum(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
	sujet, l, err := a.sujetForum(r.Context(), r.PathValue("id"), s.utilisateur, d.Admin)
	if err != nil {
		return err
	}
	d.Titre, d.D = sujet.Titre, donneesForum{Sujet: sujet, Messages: l}
	a.rendre(w, "forum-sujet.html", d)
	return nil
}
