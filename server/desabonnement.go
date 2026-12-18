package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Désabonnement (RG-NOT-12, D-440, TODO-4.76) : chaque e-mail, sauf le SOS,
// la confirmation d'adresse et le mot de passe oublié, porte un lien signé
// propre à son destinataire, sans limite de durée, et l'en-tête
// List-Unsubscribe (un clic, RFC 8058). Le lien inscrit l'adresse dans
// emails_desabonnes : plus aucun e-mail de NautiLink n'y part, invitations
// comprises, sauf ces trois-là. La personne se réabonne en se connectant,
// depuis « Mon compte ».

var (
	cleDesabMu sync.Mutex
	cleDesab   []byte
)

// cleDesabonnement : clé de signature des liens, tirée une fois et gardée
// en base (les liens restent valables après un redémarrage).
func (a *app) cleDesabonnement(ctx context.Context) ([]byte, error) {
	cleDesabMu.Lock()
	defer cleDesabMu.Unlock()
	if cleDesab != nil {
		return cleDesab, nil
	}
	if a.b == nil || !a.b.prete() {
		return nil, errors.New("base non prête")
	}
	nouvelle := make([]byte, 32)
	if _, err := rand.Read(nouvelle); err != nil {
		return nil, err
	}
	var cle []byte
	if err := a.b.pool.QueryRow(ctx, `WITH n AS (INSERT INTO cle_desabonnement (id, cle) VALUES (1, $1) ON CONFLICT DO NOTHING RETURNING cle)
		SELECT cle FROM n UNION ALL SELECT cle FROM cle_desabonnement WHERE id = 1 LIMIT 1`, nouvelle).Scan(&cle); err != nil {
		return nil, err
	}
	cleDesab = cle
	return cle, nil
}

func signatureDesab(cle []byte, email string) []byte {
	m := hmac.New(sha256.New, cle)
	m.Write([]byte("desabonnement:" + email))
	return m.Sum(nil)[:16]
}

// jetonDesabonnement : « <adresse en base64url>.<signature> ».
func jetonDesabonnement(cle []byte, email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	return base64.RawURLEncoding.EncodeToString([]byte(email)) + "." + base64.RawURLEncoding.EncodeToString(signatureDesab(cle, email))
}

// adresseDuJeton : adresse d'un jeton bien signé, sinon "".
func adresseDuJeton(cle []byte, jeton string) string {
	e, s, ok := strings.Cut(jeton, ".")
	if !ok {
		return ""
	}
	email, err1 := base64.RawURLEncoding.DecodeString(e)
	sig, err2 := base64.RawURLEncoding.DecodeString(s)
	if err1 != nil || err2 != nil || !strings.Contains(string(email), "@") {
		return ""
	}
	if subtle.ConstantTimeCompare(sig, signatureDesab(cle, string(email))) != 1 {
		return ""
	}
	return string(email)
}

// lienDesabonnementSigne : lien « Se désabonner » de l'adresse ; sans base
// ni adresse publique, page « Comment se désabonner ».
func (a *app) lienDesabonnementSigne(ctx context.Context, email, l string) string {
	base := a.cfg.AdressePublique
	cle, err := a.cleDesabonnement(ctx)
	if base == "" || err != nil || strings.TrimSpace(email) == "" {
		return lienDesabonnement(base, l)
	}
	lien := base + "/desabonnement/" + jetonDesabonnement(cle, email)
	if l != "fr" && langueConnue(l) {
		lien += "?langue=en"
	}
	return lien
}

// desabonne : l'adresse a cliqué « Se désabonner ».
func (a *app) desabonne(ctx context.Context, email string) bool {
	if a.b == nil || !a.b.prete() {
		return false
	}
	var oui bool
	if err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM emails_desabonnes WHERE email = lower($1))", strings.TrimSpace(email)).Scan(&oui); err != nil {
		log.Printf("désabonnement : %v", err)
	}
	return oui
}

func (a *app) desabonner(ctx context.Context, email string, t time.Time) error {
	_, err := a.b.pool.Exec(ctx, "INSERT INTO emails_desabonnes (email, desabonne_le) VALUES (lower($1), $2) ON CONFLICT DO NOTHING", email, t)
	return err
}

// reabonner : la personne connectée reçoit de nouveau les e-mails.
func (a *app) reabonner(ctx context.Context, utilisateur string) error {
	_, err := a.b.pool.Exec(ctx, "DELETE FROM emails_desabonnes WHERE email = (SELECT lower(email) FROM utilisateurs WHERE id = $1)", utilisateur)
	return err
}

// routesDesabonnement : lien signé (page puis bouton, ou un clic depuis la
// messagerie) et réabonnement depuis « Mon compte ».
func (a *app) routesDesabonnement(mux *http.ServeMux, c, v string) {
	page := func(w http.ResponseWriter, r *http.Request, d *donneesPage, fait bool) error {
		if l := r.URL.Query().Get("langue"); langueConnue(l) {
			d.Langue = l
		}
		cle, err := a.cleDesabonnement(r.Context())
		if err != nil {
			return err
		}
		email := adresseDuJeton(cle, r.PathValue("jeton"))
		if email == "" {
			w.WriteHeader(http.StatusNotFound)
			d.Titre = "Lien de désabonnement invalide"
			a.rendre(w, "message.html", d)
			return nil
		}
		if fait {
			if err := a.desabonner(r.Context(), email, a.maintenant()); err != nil {
				return err
			}
		}
		d.Titre = "Se désabonner"
		d.D = map[string]any{"Email": email, "Fait": fait || a.desabonne(r.Context(), email), "Jeton": r.PathValue("jeton")}
		a.rendre(w, "desabonnement-lien.html", d)
		return nil
	}
	mux.HandleFunc("GET "+c+"/desabonnement/{jeton}", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		return page(w, r, d, false)
	}))
	// Bouton de la page, ou un clic de la messagerie (List-Unsubscribe-Post).
	mux.HandleFunc("POST "+c+"/desabonnement/{jeton}", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		return page(w, r, d, true)
	}))
	mux.HandleFunc("POST "+c+"/compte/reabonnement", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := a.reabonner(r.Context(), s.utilisateur); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/compte?ok=reabonne", http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/compte/desabonnement", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.reabonner(r.Context(), s.utilisateur); err != nil {
			return err
		}
		p, err := a.profil(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, p)
		return nil
	}))
}
