package main

import (
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// fonctionsPages : petites aides des gabarits.
var fonctionsPages = template.FuncMap{
	// langues : drapeaux des langues (RG-PRM-03, D-413), dans l'ordre de
	// l'application mobile, nom de chaque langue écrit dans cette langue.
	"langues": func() []drapeauLangue { return drapeauxLangues },
	// geste : page de premier geste utile, où un compte par défaut peut
	// être créé (RG-CPT-18).
	"geste": func(retour string) bool { return gesteUtile(retour) },
	// nombre : 12.5 → « 12,5 » ; absent → vide ; remplacé par la version
	// de la langue des pages (fonctionsLangue).
	"nombre": func(n *float64) string { return nombreDans("fr", n) },
	"oui":    func(b *bool) bool { return b != nil && *b },
	// ligne : une navigation du tableau de bord et le chemin des liens.
	"ligne": func(base string, l ligneNav) struct {
		Base string
		L    ligneNav
	} {
		return struct {
			Base string
			L    ligneNav
		}{base, l}
	},
	"previsionArome":        lienPrevisionArome,
	"choixCarte":            choixCarteDe,
	"choixCartePosee":       choixCartePosee,
	"choixCarteDestination": choixCarteDestination,
	"modeleDetresse":        modeleDetresse,
	"modeleAvarie":          modeleAvarie,
	"canalAbonnement":       func(c *string) string { return libellesCanal[texteOuVide(c)] }, // web_admin_abonnements.go
	// heureParis : date et heure de Paris, « — » sans date (RG-ADM-12).
	"heureParis": func(t *time.Time) string {
		if t == nil {
			return "—"
		}
		return t.In(zoneParis()).Format("02/01/2006 15:04")
	},
	// entier : nombre facultatif, 0 s'il est absent.
	"entier": func(n *int) int {
		if n == nil {
			return 0
		}
		return *n
	},
	// tel : numéro lisible, « +33 6 10 99 23 56 » pour un numéro français ;
	// les autres restent tels qu'enregistrés (D-309).
	"tel": func(v any) string {
		switch t := v.(type) {
		case *string:
			if t == nil {
				return ""
			}
			return telephoneLisible(*t)
		case string:
			return telephoneLisible(t)
		}
		return ""
	},
	// etoiles : choix de la note de l'application (RG-WEB-20).
	"etoiles": func() []int { return []int{1, 2, 3, 4, 5} },
	"taille":  tailleTexte,
	"deref": func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	},
}

// Application web (D-147) : pages servies par le serveur, en français ou en
// anglais (langue.go, D-231), sans
// JavaScript sauf la mise à jour en direct de la page d'une navigation
// (web_navigations.go) : inscription, connexion, compte, tableau de bord.
// Elle appelle les mêmes fonctions que l'API.

// donneesPage : données communes à toutes les pages.
type donneesPage struct {
	Titre, Base            string
	BaseAdmin              string // chemin de l'espace administrateur (D-312)
	Langue                 string // « fr » ou « en » : langue des pages (langue.go, RG-PRM-03)
	Version                construction
	Avertissement          string
	VersionAvertissement   string
	Connecte, EmailVerifie bool
	Admin                  bool // menu « Administration » (RG-WEB-03)
	FondPerso              bool // fond d'écran personnel du compte (RG-PRM-08) : body.fond-perso
	Instrument             bool // page dans l'écran « Instruments » (RG-NAV-73) : body.instrument, sans haut ni pied
	Mignon                 bool // static/mignon.js (RG-NAV-77)
	Nom                    string
	Email                  string
	ParDefaut              bool // compte par défaut : bandeau « Protéger mon compte » (RG-CPT-22)
	Message, Erreur        string
	Retour                 string
	DemanderAvertissement  bool
	ConnexionGoogle        bool              // « Continuer avec Google » sur les écrans d'accès (TODO-6.22)
	ConnexionApple         bool              // « Continuer avec Apple »
	CleWebPush             string            // clé publique VAPID : notifications du navigateur Internet proposées (TODO-6.81)
	Annonces               []annonceJSON     // bandeau du tableau de bord (RG-ADM-06)
	Rubrique               string            // entrée du menu de la page ouverte, en bleu foncé (D-178)
	F                      map[string]string // valeurs saisies, renvoyées après une erreur
	D                      any               // données propres à la page
}

// messages : messages affichés après un renvoi (?ok=…).
var messages = map[string]string{
	"inscrit":         "Compte créé. Un e-mail vous a été envoyé pour confirmer votre adresse.",
	"verifie":         "Adresse e-mail confirmée.",
	"lien":            "Un nouveau lien vous a été envoyé par e-mail.",
	"enregistre":      "Modifications enregistrées.",
	"reabonne":        "Vous recevez de nouveau les e-mails de NautiLink.",
	"deconnecte":      "Vous êtes déconnecté.",
	"motdepasse":      "Mot de passe changé. Connectez-vous avec le nouveau mot de passe.",
	"compte_supprime": "Votre compte et toutes ses données sont supprimés.",
	"bateau_supprime": "Bateau supprimé.",
	"site_meteo":      "Site vérifié et ajouté : vous pouvez le choisir ; il sera proposé aux autres une fois accepté par un administrateur.",
	"renvoyee":        "Nouvelle invitation envoyée, valable un mois.",
}

// langue : « fr » ou « en » (français si la page n'en a pas reçu).
func (d *donneesPage) langue() string {
	if langueConnue(d.Langue) {
		return d.Langue
	}
	return "fr"
}

// T : texte français traduit dans la langue de la page (langue.go).
func (d *donneesPage) T(texte string, args ...any) string {
	return traduire(d.langue(), texte, args...)
}

type pageWeb func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error

// rubriqueDe : entrée du menu à laquelle appartient une page, d'après le
// premier élément de son chemin (D-178) : la page d'une navigation et le
// démarrage relèvent du log de nav.
func rubriqueDe(chemin string) string {
	premier, _, _ := strings.Cut(strings.TrimPrefix(chemin, "/"), "/")
	switch premier {
	case "", "navigations", "demarrer":
		return "log"
	case "mot-de-passe", "compte", "bateaux", "corbeille", "forum":
		// Rubriques de « Paramètres » (RG-CPT-15, D-413, D-416).
		return "parametres"
	case "mot-de-passe-oublie":
		return "connexion"
	}
	return premier
}

// web : enveloppe commune des pages : base prête, session (renvoi vers la
// connexion si elle est exigée), refus des formulaires venus d'un autre site,
// cookie de session prolongé.
func (a *app) web(connecte bool, p pageWeb) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d := &donneesPage{Base: a.cfg.Chemin, BaseAdmin: a.cfg.cheminAdmin(), Langue: langueDePage(r), Mignon: true, Version: constructionServeur(), Avertissement: adresseAvertissement,
			VersionAvertissement: versionAvertissement, Message: messages[r.URL.Query().Get("ok")], F: map[string]string{},
			Rubrique: rubriqueDe(strings.TrimPrefix(r.URL.Path, a.cfg.Chemin))}
		if a.push != nil && a.push.vapid != nil {
			d.CleWebPush = a.push.vapid.publique
		}
		d.ConnexionGoogle, d.ConnexionApple = a.fournisseursWeb["google"] != nil, a.fournisseursWeb["apple"] != nil
		if !a.b.prete() && (connecte || r.Method != http.MethodGet) {
			w.WriteHeader(http.StatusServiceUnavailable)
			d.Titre = "Service momentanément indisponible"
			a.rendre(w, "message.html", d)
			return
		}
		if r.Method == http.MethodPost && memeOrigine(r) != nil {
			http.Error(w, traduire(d.Langue, "requête refusée"), http.StatusForbidden)
			return
		}
		taille := int64(12 << 20)
		if strings.HasPrefix(strings.TrimPrefix(r.URL.Path, a.cfg.Chemin), "/forum") {
			taille = forumRequeteMax // photos du forum (RG-WEB-21)
		}
		r.Body = http.MaxBytesReader(w, r.Body, taille)
		var s *session
		if jeton, parCookie := jetonDe(r); parCookie && a.b.prete() {
			var err error
			if s, err = a.sessionDe(r.Context(), r); err != nil {
				a.erreurPage(w, d, err)
				return
			}
			if s == nil {
				a.effacerCookie(w)
			} else {
				a.poserCookie(w, jeton, s.persistante)
				p, err := a.profil(r.Context(), s.utilisateur)
				if err != nil {
					a.erreurPage(w, d, err)
					return
				}
				d.Connecte, d.Nom, d.Email, d.EmailVerifie, d.ParDefaut = true, p.Nom, p.Email, p.EmailVerifie, p.ParDefaut
				if p.ParDefaut {
					a.poserCookieParDefaut(w, jeton) // RG-CPT-19 : la session ne s'expire pas
				}
				if langueConnue(p.Langue) {
					d.Langue = p.Langue // langue du compte (RG-PRM-03, D-231)
				}
				// Administrateur (RG-ADM-07) : lien vers l'espace administrateur,
				// qui garde sa propre connexion (RG-WEB-03, RG-ADM-01).
				if p.EmailVerifie {
					if d.Admin, err = a.estAdmin(r.Context(), p.Email); err != nil {
						a.erreurPage(w, d, err)
						return
					}
				}
				d.Mignon = a.mignonCoche(r.Context(), s.utilisateur)
				if v, err := a.versionFond(r.Context(), s.utilisateur); err == nil {
					d.FondPerso = v != versionFondNulle
				}
			}
		}
		if s == nil && r.Method == http.MethodGet && a.b.prete() {
			// Compte par défaut gardé de côté, l'autre compte quitté (session
			// perdue) : repris sans écran de connexion (RG-CPT-23, D-412).
			if jeton := a.reprendreGarde(r.Context(), w, r); jeton != "" {
				http.Redirect(w, r, r.URL.RequestURI(), http.StatusSeeOther)
				return
			}
		}
		if connecte && s == nil {
			// Geste utile hors session (« Démarrer navigation », « SOS -
			// Mayday ») : entrée sans compte, l'avertissement à cocher (D-307).
			page := "/connexion"
			if gesteUtile(r.URL.Path) {
				page = "/sans-compte"
			}
			http.Redirect(w, r, a.cfg.Chemin+page+"?retour="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		w, r, fin := a.suivreAction(w, r, s, true)
		defer fin()
		if err := p(w, r, s, d); err != nil {
			a.erreurPage(w, d, err)
		}
	}
}

// rendre : page dans la langue de [d] ; titre, message et erreur, composés
// en français par le serveur, traduits par le catalogue (langue.go).
func (a *app) rendre(w http.ResponseWriter, nom string, d *donneesPage) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Language", d.langue())
	w.Header().Set("Cache-Control", "no-store")
	d.Titre, d.Message, d.Erreur = d.T(d.Titre), d.T(d.Message), d.T(d.Erreur)
	if err := pagesDe(d.langue()).ExecuteTemplate(w, nom, d); err != nil {
		log.Printf("page %s : %v", nom, err)
	}
}

func (a *app) erreurPage(w http.ResponseWriter, d *donneesPage, err error) {
	e := enErreurAPI(err)
	if e.attente > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(e.attente.Seconds())+1))
	}
	w.WriteHeader(e.statut)
	d.Titre, d.Erreur = "Impossible d'afficher cette page", e.message
	a.rendre(w, "message.html", d)
}

// messageErreur : texte d'une erreur à afficher dans le formulaire, ou
// l'erreur elle-même si elle n'est pas due à la saisie.
func messageErreur(err error) (string, error) {
	var e *erreurAPI
	if errors.As(err, &e) && e.statut < 500 {
		return e.message, nil
	}
	return "", err
}

// retourSur : adresse de retour après connexion, limitée aux pages du site.
func (a *app) retourSur(v string) string {
	if strings.HasPrefix(v, a.cfg.Chemin+"/") && !strings.HasPrefix(v, "//") && !strings.Contains(v, "\\") {
		return v
	}
	return a.cfg.Chemin + "/"
}

func ajouterOK(adresse, ok string) string {
	if strings.Contains(adresse, "?") {
		return adresse + "&ok=" + ok
	}
	return adresse + "?ok=" + ok
}

func (a *app) routesWebComptes(mux *http.ServeMux, c string) {
	a.routesWebMotDePasse(mux, c)
	a.routesWebSuppressionCompte(mux, c)

	mux.HandleFunc("GET "+c+"/{$}", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if s != nil {
			// Connecté : tableau de bord (TODO-6.1, web_navigations.go).
			return a.pageTableau(w, r, s, d)
		}
		// Première ouverture hors session : compte par défaut créé d'office,
		// une fois l'avertissement accepté et le défi anti-robot passé
		// (RG-CPT-18, D-412) ; après « Supprimer mon compte » ou un lien de
		// confirmation, la page « Se connecter ».
		if ok := r.URL.Query().Get("ok"); ok != "verifie" && ok != "compte_supprime" && a.b.prete() {
			http.Redirect(w, r, c+"/sans-compte", http.StatusSeeOther)
			return nil
		}
		// Hors session, l'accueil est la page « Se connecter », avec la
		// présentation, « Démarrer navigation » et « SOS - Mayday » (D-306).
		// Lien de confirmation ouvert hors session (souvent sur le téléphone,
		// depuis l'application mobile) : pas de « Créer un compte » (D-285).
		d.Titre, d.D = "Se connecter", "accueil"
		if r.URL.Query().Get("ok") == "verifie" {
			d.D = "verifie"
		}
		d.F["rester"] = "oui" // « Rester connecté » coché par défaut (D-160)
		a.rendre(w, "connexion.html", d)
		return nil
	}))

	mux.HandleFunc("GET "+c+"/inscription", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		d.Titre, d.Retour = "Créer un compte", r.URL.Query().Get("retour")
		a.rendre(w, "inscription.html", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/inscription", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		d.Titre, d.Retour = "Créer un compte", r.FormValue("retour")
		d.F["nom"], d.F["email"], d.F["telephone"] = r.FormValue("nom"), r.FormValue("email"), r.FormValue("telephone")
		// Création ouverte par un lien d'invitation : téléphone facultatif, et
		// l'invitation suivie est acceptée même si l'e-mail a changé
		// (RG-PAR-13, D-207).
		invitation := r.FormValue("invitation")
		var err error
		if invitation != "" {
			var nomNavigateur string
			if _, _, nomNavigateur, _, _, err = a.invitationParJeton(r.Context(), invitation); err != nil {
				return err
			}
			d.D = map[string]string{"Navigateur": nomNavigateur, "Invitation": invitation}
			if t := strings.TrimSpace(d.F["telephone"]); t != "" {
				_, err = normaliserTelephone(t)
			}
		}
		var id string
		if err == nil {
			id, err = a.creerCompte(r.Context(), r, r.FormValue("email"), r.FormValue("motdepasse"), r.FormValue("nom"), "", r.FormValue("avertissement"))
		}
		if err == nil && invitation != "" && strings.TrimSpace(d.F["telephone"]) != "" {
			_, err = a.modifierProfil(r.Context(), id, champs{"telephone": enJSON(d.F["telephone"])})
		}
		if err == nil {
			var jeton string
			// Pas de case à l'inscription : comme « Rester connecté », coché par défaut (D-160).
			if jeton, _, err = a.ouvrirSession(r.Context(), id, "web", true); err == nil {
				a.poserCookie(w, jeton, true)
				retour := a.retourSur(d.Retour)
				if invitation != "" {
					if _, e := a.accepterInvitation(r.Context(), id, invitation); e != nil {
						log.Printf("invitation suivie à la création du compte %s : %v", id, e)
					} else {
						retour = a.retourSur("")
					}
				}
				http.Redirect(w, r, ajouterOK(retour, "inscrit"), http.StatusSeeOther)
				return nil
			}
		}
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		a.rendre(w, "inscription.html", d)
		return nil
	}))

	mux.HandleFunc("GET "+c+"/connexion", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		d.Titre, d.Retour = "Se connecter", r.URL.Query().Get("retour")
		d.F["rester"] = "oui" // « Rester connecté » coché par défaut (D-160)
		a.rendre(w, "connexion.html", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/connexion", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		d.Titre, d.Retour, d.F["email"] = "Se connecter", r.FormValue("retour"), r.FormValue("email")
		d.F["rester"] = r.FormValue("rester")
		rester := d.F["rester"] != ""
		id, err := a.connexionEmail(r.Context(), r, r.FormValue("email"), r.FormValue("motdepasse"), r.FormValue("avertissement"))
		if err == nil {
			var jeton string
			if jeton, _, err = a.ouvrirSession(r.Context(), id, "web", rester); err == nil {
				suite := a.apresConnexion(r.Context(), w, r, id, a.retourSur(d.Retour)) // RG-CPT-23, D-412
				a.poserCookie(w, jeton, rester)
				http.Redirect(w, r, suite, http.StatusSeeOther)
				return nil
			}
		}
		d.DemanderAvertissement = err == errAvertissement
		if d.Erreur, err = messageErreur(err); err != nil {
			return err
		}
		w.WriteHeader(http.StatusUnauthorized)
		a.rendre(w, "connexion.html", d)
		return nil
	}))

	mux.HandleFunc("POST "+c+"/deconnexion", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if s != nil {
			if err := a.quitterTelephone(r.Context(), s.id, s.utilisateur); err != nil {
				return err
			}
			if _, err := a.b.pool.Exec(r.Context(), "DELETE FROM sessions WHERE id = $1", s.id); err != nil {
				return err
			}
		}
		// Compte par défaut gardé de côté : repris (RG-CPT-23, D-412).
		if a.reprendreGarde(r.Context(), w, r) != "" {
			http.Redirect(w, r, c+"/?ok=deconnecte", http.StatusSeeOther)
			return nil
		}
		a.effacerCookie(w)
		http.Redirect(w, r, c+"/?ok=deconnecte", http.StatusSeeOther)
		return nil
	}))

	mux.HandleFunc("GET "+c+"/verification", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if _, err := a.verifierEmail(r.Context(), r.URL.Query().Get("jeton")); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/?ok=verifie", http.StatusSeeOther)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/verification/envoi", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := a.envoyerVerification(r.Context(), r, s.utilisateur); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/?ok=lien", http.StatusSeeOther)
		return nil
	}))

	mux.HandleFunc("GET "+c+"/compte", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		p, err := a.profil(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		d.Titre, d.D = "Mon compte", p
		a.rendre(w, "compte.html", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/compte", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		f := formulaireEnChamps(r, map[string]string{"nom": "texte", "telephone": "texte", "langue": "texte",
			"recevoirSms": "case", "emailsDebut": "case", "lienPublic": "case"})
		f["push"] = enJSON(map[string]bool{"debut": r.FormValue("pushDebut") != "", "fin": r.FormValue("pushFin") != "",
			"photo": r.FormValue("pushPhoto") != ""}) // alerte de retard non désactivable (D-218)
		// Premier numéro renseigné : « Recevoir les SMS » s'active (RG-SMS-01).
		if avant, err := a.profil(r.Context(), s.utilisateur); err == nil && avant.Telephone == nil {
			delete(f, "recevoirSms")
		}
		p, err := a.modifierProfil(r.Context(), s.utilisateur, f)
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			p, _ = a.profil(r.Context(), s.utilisateur)
			w.WriteHeader(http.StatusUnprocessableEntity)
			d.Titre, d.D = "Mon compte", p
			a.rendre(w, "compte.html", d)
			return nil
		}
		http.Redirect(w, r, c+"/compte?ok=enregistre", http.StatusSeeOther)
		return nil
	}))
}

func enJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// formulaireEnChamps : champs d'un formulaire, tous présents (une case non
// cochée vaut faux), au format d'une modification partielle de l'API.
func formulaireEnChamps(r *http.Request, sorte map[string]string) champs {
	c := champs{}
	for nom, s := range sorte {
		switch s {
		case "case":
			c[nom] = enJSON(r.FormValue(nom) != "")
		case "texte":
			c[nom] = enJSON(strings.TrimSpace(r.FormValue(nom)))
		case "lignes": // une valeur par ligne (voiles du bateau, RG-BAT-01)
			l := []string{}
			for _, v := range strings.Split(r.FormValue(nom), "\n") {
				l = append(l, strings.TrimSpace(v))
			}
			c[nom] = enJSON(l)
		case "nombre":
			// Virgule ou point décimal ; vide : effacé ; illisible : refusé par l'API.
			v := strings.ReplaceAll(strings.TrimSpace(r.FormValue(nom)), ",", ".")
			if v == "" {
				c[nom] = enJSON(nil)
			} else if n, err := strconv.ParseFloat(v, 64); err == nil {
				c[nom] = enJSON(n)
			} else {
				c[nom] = enJSON(v)
			}
		}
	}
	return c
}
