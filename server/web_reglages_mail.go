package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Serveur d'envoi des e-mails posé dans l'espace administrateur (RG-ADM-11,
// D-205) : il l'emporte sur les variables NAUTILINK_SMTP_… et
// NAUTILINK_EXPEDITEUR, et reste après une réinstallation qui garde les
// données. Le mot de passe n'est jamais réaffiché ni écrit dans le journal.

const cleSMTP = "smtp"

// reglageSMTPEcran : réglage posé sur l'écran « Réglages » ; faux sans réglage.
func (a *app) reglageSMTPEcran(ctx context.Context) (r reglageSMTP, le time.Time, par string, ok bool, err error) {
	var v string
	err = a.b.pool.QueryRow(ctx, "SELECT valeur, modifie_le, modifie_par FROM reglages WHERE cle = $1", cleSMTP).Scan(&v, &le, &par)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, le, par, false, nil
	}
	if err != nil {
		return r, le, par, false, err
	}
	if v, err = dechiffrer(v); err != nil { // D-437
		return r, le, par, false, err
	}
	if err := json.Unmarshal([]byte(v), &r); err != nil {
		return r, le, par, false, err
	}
	return r, le, par, true, nil
}

// reglageSMTPEnService : celui de l'écran, sinon celui des variables ; la
// base illisible n'empêche pas l'envoi (les variables servent de secours).
func (a *app) reglageSMTPEnService() reglageSMTP {
	if a.b == nil || a.b.pool == nil {
		return smtpDeConfig(a.cfg)
	}
	ctx, fin := context.WithTimeout(context.Background(), 5*time.Second)
	defer fin()
	r, _, _, ok, err := a.reglageSMTPEcran(ctx)
	if err != nil {
		log.Printf("réglage d'envoi des e-mails illisible, variables utilisées : %v", err)
	}
	if !ok {
		return smtpDeConfig(a.cfg)
	}
	return r
}

// donneesSMTP : ce que l'écran montre (jamais le mot de passe).
type donneesSMTP struct {
	Ecran                         bool
	Le                            time.Time
	Par                           string
	Hote, Port, Utilisateur       string
	Expediteur                    string
	MotDePasse                    bool // un mot de passe est enregistré
	VariableHote, VariableExpedit string
}

func (a *app) donneesReglageSMTP(ctx context.Context) (donneesSMTP, error) {
	r, le, par, ok, err := a.reglageSMTPEcran(ctx)
	if err != nil {
		return donneesSMTP{}, err
	}
	if !ok {
		r = smtpDeConfig(a.cfg)
	}
	return donneesSMTP{Ecran: ok, Le: le, Par: par, Hote: r.Hote, Port: r.Port, Utilisateur: r.Utilisateur,
		Expediteur: r.Expediteur, MotDePasse: r.MotDePasse != "",
		VariableHote: a.cfg.SMTPHote, VariableExpedit: a.cfg.Expediteur}, nil
}

// lireReglageSMTP : champs du formulaire ; mot de passe vide : celui déjà
// posé sur l'écran, s'il y en a un et que l'utilisateur ne change pas.
func lireReglageSMTP(r *http.Request, avant reglageSMTP, avantOK bool) (reglageSMTP, error) {
	n := reglageSMTP{
		Hote:        strings.ToLower(strings.TrimSpace(r.FormValue("hote"))),
		Port:        strings.TrimSpace(r.FormValue("port")),
		Utilisateur: strings.TrimSpace(r.FormValue("utilisateur")),
		MotDePasse:  r.FormValue("motdepasse"),
		Expediteur:  strings.TrimSpace(r.FormValue("expediteur")),
	}
	if n.Expediteur == "" {
		n.Expediteur = n.Utilisateur
	}
	if p, err := strconv.Atoi(n.Port); n.Port == "" || err != nil || p < 1 || p > 65535 {
		return n, errInvalide("Le port est un nombre de 1 à 65535 (465 pour OVH).")
	}
	if n.Hote == "" || len(n.Hote) > 253 || strings.ContainsAny(n.Hote, " \t\r\n/:@") {
		return n, errInvalide("Le serveur d'envoi est un nom comme « ssl0.ovh.net », sans « https:// » ni port.")
	}
	if len(n.Utilisateur) > 254 || strings.ContainsAny(n.Utilisateur, "\r\n") || len(n.MotDePasse) > 200 || strings.ContainsAny(n.MotDePasse, "\r\n\x00") {
		return n, errInvalide("Utilisateur ou mot de passe trop long ou invalide.")
	}
	if n.Expediteur == "" || len(n.Expediteur) > 254 || strings.ContainsAny(n.Expediteur, " \t\r\n<>\"") || strings.Count(n.Expediteur, "@") != 1 ||
		strings.HasPrefix(n.Expediteur, "@") || strings.HasSuffix(n.Expediteur, "@") {
		return n, errInvalide("L'adresse de l'expéditeur doit être une adresse e-mail, par exemple « nautilink@nautilink.org ».")
	}
	if n.Utilisateur != "" && n.MotDePasse == "" {
		if avantOK && avant.Utilisateur == n.Utilisateur && avant.MotDePasse != "" {
			n.MotDePasse = avant.MotDePasse
		} else {
			return n, errInvalide("Saisissez le mot de passe de la boîte e-mail.")
		}
	}
	if n.Utilisateur == "" {
		n.MotDePasse = ""
	}
	return n, nil
}

// messageEchecSMTP : raison lisible d'un échec, sans le mot de passe.
func messageEchecSMTP(err error) string {
	var id errIdentificationSMTP
	var tp *textproto.Error
	switch {
	case errors.As(err, &id):
		return "Le serveur refuse l'utilisateur ou le mot de passe (" + id.Error() + ")."
	case errors.As(err, &tp):
		return "Le serveur a répondu : " + tp.Error() + "."
	}
	return "Échec : " + err.Error() + "."
}

func (a *app) routesReglagesMail(mux *http.ServeMux, ca string,
	tracer func(*http.Request, *sessionAdmin, string, string, string, any) error,
	vers func(http.ResponseWriter, *http.Request, string, string) error,
	refus func(http.ResponseWriter, *http.Request, *donneesAdmin, error) error) {
	mux.HandleFunc("POST "+ca+"/reglages/email", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		avant, _, _, avantOK, err := a.reglageSMTPEcran(r.Context())
		if err != nil {
			return err
		}
		d.F = map[string]string{"hote": r.FormValue("hote"), "port": r.FormValue("port"),
			"utilisateur": r.FormValue("utilisateur"), "expediteur": r.FormValue("expediteur")}
		n, err := lireReglageSMTP(r, avant, avantOK)
		if err != nil {
			return refus(w, r, d, err)
		}
		if err := a.verifSMTP(n); err != nil {
			return refus(w, r, d, errInvalide(messageEchecSMTP(err)+" Le réglage en service est inchangé."))
		}
		v, _ := json.Marshal(n)
		if _, err := a.b.pool.Exec(r.Context(), `INSERT INTO reglages (cle, valeur, modifie_par) VALUES ($1, $2, $3)
			ON CONFLICT (cle) DO UPDATE SET valeur = excluded.valeur, modifie_le = now(), modifie_par = excluded.modifie_par`,
			cleSMTP, chiffrer(string(v)), s.email); err != nil { // D-437
			return err
		}
		if err := tracer(r, s, "modification", "reglages", cleSMTP, map[string]string{"hote": n.Hote, "port": n.Port, "expediteur": n.Expediteur}); err != nil {
			return err
		}
		return vers(w, r, "/reglages", "email-accepte")
	}))
	mux.HandleFunc("POST "+ca+"/reglages/email/suppression", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		if _, err := a.b.pool.Exec(r.Context(), "DELETE FROM reglages WHERE cle = $1", cleSMTP); err != nil {
			return err
		}
		if err := tracer(r, s, "suppression", "reglages", cleSMTP, nil); err != nil {
			return err
		}
		return vers(w, r, "/reglages", "email-retire")
	}))
	mux.HandleFunc("POST "+ca+"/reglages/email/essai", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		essai := messageNL{langue: "fr", gras: []string{"Bonjour,", "Cet e-mail d'essai a été envoyé depuis l'écran « Réglages » de l'espace administrateur de NautiLink.\nL'envoi des e-mails marche."},
			desabonnement: lienDesabonnement(a.adressePublique(r), "fr")}
		err := a.envoyer(s.email, nil, titreMail("fr", false, "E-mail d'essai"), essai.texte(), essai.html(), "")
		if e := tracer(r, s, "essai", "reglages", cleSMTP, map[string]bool{"envoye": err == nil}); e != nil {
			return e
		}
		if err != nil {
			log.Printf("e-mail d'essai (@%s) non envoyé : %v", domaineEmail(s.email), err)
			return refus(w, r, d, errInvalide("L'e-mail d'essai n'est pas parti. "+messageEchecSMTP(err)))
		}
		return vers(w, r, "/reglages", "email-essai")
	}))
}
