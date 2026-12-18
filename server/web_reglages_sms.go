package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Identifiants Octopush posés dans l'espace administrateur (RG-ADM-17,
// D-314) : ils l'emportent sur les variables NAUTILINK_OCTOPUSH_… et restent
// après une réinstallation qui garde les données. La clé de l'API n'est
// jamais réaffichée ni écrite dans le journal.

const cleOctopush = "octopush"

// reglageOctopush : identifiants et options des SMS du serveur.
type reglageOctopush struct {
	Login      string `json:"login"`
	Cle        string `json:"cle"`
	Expediteur string `json:"expediteur"`
	Simulation bool   `json:"simulation"`
	Jeton      string `json:"jeton"` // secret de l'adresse des accusés de réception
}

func (o reglageOctopush) configure() bool { return o.Login != "" && o.Cle != "" }

func octopushDeConfig(c config) reglageOctopush {
	return reglageOctopush{Login: c.OctopushLogin, Cle: c.OctopushCle, Expediteur: c.OctopushExpediteur,
		Simulation: c.OctopushSimulation, Jeton: c.OctopushJetonRappel}
}

// reglageOctopushEcran : réglage posé sur l'écran « Réglages » ; faux sans
// réglage.
func (a *app) reglageOctopushEcran(ctx context.Context) (o reglageOctopush, le time.Time, par string, ok bool, err error) {
	var v string
	err = a.b.pool.QueryRow(ctx, "SELECT valeur, modifie_le, modifie_par FROM reglages WHERE cle = $1", cleOctopush).Scan(&v, &le, &par)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, le, par, false, nil
	}
	if err != nil {
		return o, le, par, false, err
	}
	if v, err = dechiffrer(v); err != nil { // D-437
		return o, le, par, false, err
	}
	if err := json.Unmarshal([]byte(v), &o); err != nil {
		return o, le, par, false, err
	}
	return o, le, par, true, nil
}

// reglageOctopushEnService : celui de l'écran, sinon celui des variables.
func (a *app) reglageOctopushEnService() reglageOctopush {
	if a.b == nil || a.b.pool == nil || !a.b.prete() {
		return octopushDeConfig(a.cfg)
	}
	ctx, fin := context.WithTimeout(context.Background(), 5*time.Second)
	defer fin()
	o, _, _, ok, err := a.reglageOctopushEcran(ctx)
	if err != nil {
		log.Printf("réglage Octopush illisible, variables utilisées : %v", err)
	}
	if !ok {
		return octopushDeConfig(a.cfg)
	}
	return o
}

// donneesOctopush : ce que l'écran montre (jamais la clé).
type donneesOctopush struct {
	Ecran, Variables bool
	Le               time.Time
	Par              string
	Login            string
	Cle              bool
	Expediteur       string
	Simulation       bool
	AdresseAccuses   string // à coller dans « Callbacks » d'Octopush
}

func (d donneesOctopush) Actif() bool { return d.Login != "" && d.Cle }

func (a *app) donneesReglageOctopush(ctx context.Context) (donneesOctopush, error) {
	o, le, par, ok, err := a.reglageOctopushEcran(ctx)
	if err != nil {
		return donneesOctopush{}, err
	}
	if !ok {
		o = octopushDeConfig(a.cfg)
	}
	d := donneesOctopush{Ecran: ok, Variables: octopushDeConfig(a.cfg).configure(), Le: le, Par: par, Login: o.Login,
		Cle: o.Cle != "", Expediteur: o.Expediteur, Simulation: o.Simulation}
	if o.Jeton != "" {
		d.AdresseAccuses = a.cfg.AdressePublique + "/api/v1/octopush/livraison/" + o.Jeton
	}
	return d, nil
}

var reExpediteurSms = regexp.MustCompile(`^[A-Za-z0-9]{3,11}$`)

// lireReglageOctopush : champs du formulaire ; clé vide : celle déjà posée
// sur l'écran pour le même identifiant.
func lireReglageOctopush(r *http.Request, avant reglageOctopush, avantOK bool) (reglageOctopush, error) {
	n := reglageOctopush{
		Login:      strings.TrimSpace(r.FormValue("login")),
		Cle:        strings.TrimSpace(r.FormValue("cle")),
		Expediteur: strings.TrimSpace(r.FormValue("expediteur")),
		Simulation: r.FormValue("simulation") == "oui",
	}
	if n.Expediteur == "" {
		n.Expediteur = "NautiLink"
	}
	if n.Login == "" || len(n.Login) > 254 || strings.ContainsAny(n.Login, " \t\r\n") {
		return n, errInvalide("L'identifiant Octopush est l'adresse e-mail du compte (« api-login »).")
	}
	if len(n.Cle) > 500 || strings.ContainsAny(n.Cle, " \t\r\n") {
		return n, errInvalide("Clé de l'API invalide.")
	}
	if n.Cle == "" {
		if avantOK && avant.Login == n.Login && avant.Cle != "" {
			n.Cle = avant.Cle
		} else {
			return n, errInvalide("Saisissez la clé de l'API Octopush (« api-key »).")
		}
	}
	if !reExpediteurSms.MatchString(n.Expediteur) {
		return n, errInvalide("L'expéditeur compte 3 à 11 lettres ou chiffres, sans espace ni accent, par exemple « NautiLink ».")
	}
	n.Jeton = avant.Jeton
	if n.Jeton == "" {
		b := make([]byte, 24)
		_, _ = rand.Read(b)
		n.Jeton = base64.RawURLEncoding.EncodeToString(b)
	}
	return n, nil
}

// numeroEssaiSms : numéro du SMS d'essai.
var numeroEssaiSms = "+33600000000"

// verifOctopush : envoi en mode simulation, gratuit, pour faire vérifier les
// identifiants par Octopush avant de les enregistrer.
func (a *app) verifOctopush(ctx context.Context, o reglageOctopush) error {
	o.Simulation = true
	_, err := a.envoyerOctopush(ctx, &http.Client{Timeout: 15 * time.Second}, o, "", numeroEssaiSms,
		"NautiLink : vérification des identifiants.")
	return err
}

func (a *app) routesReglagesSms(mux *http.ServeMux, ca string,
	tracer func(*http.Request, *sessionAdmin, string, string, string, any) error,
	vers func(http.ResponseWriter, *http.Request, string, string) error,
	refus func(http.ResponseWriter, *http.Request, *donneesAdmin, error) error) {
	mux.HandleFunc("POST "+ca+"/reglages/sms", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		avant, _, _, avantOK, err := a.reglageOctopushEcran(r.Context())
		if err != nil {
			return err
		}
		if !avantOK { // garder le jeton des variables : l'adresse déjà collée chez Octopush reste bonne
			avant.Jeton = a.cfg.OctopushJetonRappel
		}
		d.F = map[string]string{"login": r.FormValue("login"), "expediteur": r.FormValue("expediteur"), "simulation": r.FormValue("simulation")}
		n, err := lireReglageOctopush(r, avant, avantOK)
		if err != nil {
			return refus(w, r, d, err)
		}
		if err := a.verifOctopush(r.Context(), n); err != nil {
			return refus(w, r, d, errInvalide("Octopush refuse ces identifiants ("+err.Error()+"). Le réglage en service est inchangé."))
		}
		v, _ := json.Marshal(n)
		if _, err := a.b.pool.Exec(r.Context(), `INSERT INTO reglages (cle, valeur, modifie_par) VALUES ($1, $2, $3)
			ON CONFLICT (cle) DO UPDATE SET valeur = excluded.valeur, modifie_le = now(), modifie_par = excluded.modifie_par`,
			cleOctopush, chiffrer(string(v)), s.email); err != nil { // D-437
			return err
		}
		if err := tracer(r, s, "modification", "reglages", cleOctopush, map[string]any{"login": n.Login, "expediteur": n.Expediteur, "simulation": n.Simulation}); err != nil {
			return err
		}
		return vers(w, r, "/reglages", "sms-accepte")
	}))
	mux.HandleFunc("POST "+ca+"/reglages/sms/suppression", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		if _, err := a.b.pool.Exec(r.Context(), "DELETE FROM reglages WHERE cle = $1", cleOctopush); err != nil {
			return err
		}
		if err := tracer(r, s, "suppression", "reglages", cleOctopush, nil); err != nil {
			return err
		}
		return vers(w, r, "/reglages", "sms-retire")
	}))
	// SMS d'essai : vrai envoi (facturé, sauf en simulation) au numéro saisi.
	mux.HandleFunc("POST "+ca+"/reglages/sms/essai", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		o := a.reglageOctopushEnService()
		if !o.configure() {
			return refus(w, r, d, errInvalide("Aucun identifiant Octopush en service."))
		}
		tel, err := normaliserTelephone(r.FormValue("telephone"))
		if err != nil {
			d.F = map[string]string{"telephone": r.FormValue("telephone")}
			return refus(w, r, d, err)
		}
		_, err = a.envoyerOctopush(r.Context(), &http.Client{Timeout: 15 * time.Second}, o, "", tel,
			"NautiLink : SMS d'essai envoyé depuis l'espace administrateur. L'envoi des SMS du serveur marche.")
		if e := tracer(r, s, "essai", "reglages", cleOctopush, map[string]bool{"envoye": err == nil}); e != nil {
			return e
		}
		if err != nil {
			d.F = map[string]string{"telephone": r.FormValue("telephone")}
			return refus(w, r, d, errInvalide("Le SMS d'essai n'est pas parti : "+err.Error()+"."))
		}
		return vers(w, r, "/reglages", "sms-essai")
	}))
}
