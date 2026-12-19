package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Connexion par Google et par Apple sur l'Application web (RG-CPT-02,
// RG-CPT-11, TODO-6.22) : OpenID Connect, flux « code d'autorisation ».
// « Continuer avec Google » ou « Continuer avec Apple » mène chez le
// fournisseur ; il revient sur <chemin>/connexion/<fournisseur>/retour (Apple
// par un formulaire envoyé de son site, response_mode=form_post) avec un code
// que le serveur échange contre le jeton d'identité, vérifié comme celui de
// l'application mobile (identites.go) ; puis connexionExterne crée le compte
// ou s'y connecte. Un premier compte doit accepter l'avertissement bêta
// (RG-CPT-06) : page « suite » avec la case à cocher, le jeton d'identité
// gardé en mémoire 10 minutes. Sans identifiant client Web configuré, le
// bouton du fournisseur n'est pas affiché.

// fournisseurWeb : réglages OpenID Connect d'un fournisseur pour le Web.
type fournisseurWeb struct {
	nom, libelle string
	autorisation string // adresse d'autorisation (navigateur Internet)
	jetons       string // adresse d'échange du code (serveur)
	client       string
	portee       string
	formPost     bool                   // Apple : retour par un formulaire envoyé de son site
	secret       func() (string, error) // secret client (Google : texte ; Apple : JWT signé)
	client_      *http.Client
}

// fournisseursWebDe : fournisseurs configurés (variables de config.go).
func fournisseursWebDe(cfg config) map[string]*fournisseurWeb {
	f := map[string]*fournisseurWeb{}
	if cfg.GoogleWebClient != "" && cfg.GoogleWebSecret != "" {
		secret := cfg.GoogleWebSecret
		f["google"] = &fournisseurWeb{nom: "google", libelle: "Google",
			autorisation: "https://accounts.google.com/o/oauth2/v2/auth", jetons: "https://oauth2.googleapis.com/token",
			client: cfg.GoogleWebClient, portee: "openid email profile",
			secret: func() (string, error) { return secret, nil }}
	}
	if cfg.AppleWebClient != "" && cfg.AppleEquipe != "" && cfg.AppleCleID != "" && cfg.AppleCle != "" {
		var cle *ecdsa.PrivateKey
		var erreur error
		var une sync.Once
		equipe, cleID, chemin, client := cfg.AppleEquipe, cfg.AppleCleID, cfg.AppleCle, cfg.AppleWebClient
		f["apple"] = &fournisseurWeb{nom: "apple", libelle: "Apple",
			autorisation: "https://appleid.apple.com/auth/authorize", jetons: "https://appleid.apple.com/auth/token",
			client: client, portee: "name email", formPost: true,
			// Secret client d'Apple : JWT ES256 signé avec la clé « Sign in
			// with Apple » de l'équipe, valable 10 minutes.
			secret: func() (string, error) {
				une.Do(func() { cle, erreur = lireCleP8(chemin) })
				if erreur != nil {
					return "", erreur
				}
				maint := time.Now()
				return jwtSigne(map[string]any{"alg": "ES256", "kid": cleID},
					map[string]any{"iss": equipe, "iat": maint.Unix(), "exp": maint.Add(10 * time.Minute).Unix(),
						"aud": "https://appleid.apple.com", "sub": client}, cle)
			}}
	}
	return f
}

const (
	nomCookieOIDC = "nautilink_oidc"
	dureeOIDC     = 10 * time.Minute
)

// connexionEnAttente : jeton d'identité vérifié, en attente de l'acceptation
// de l'avertissement (premier compte) ou d'un message d'erreur à afficher.
type connexionEnAttente struct {
	fournisseur, jeton, nom, retour, erreur string
	expire                                  time.Time
}

type attentesOIDC struct {
	mu sync.Mutex
	m  map[string]connexionEnAttente
}

func (t *attentesOIDC) poser(c connexionEnAttente) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.m == nil {
		t.m = map[string]connexionEnAttente{}
	}
	maint := time.Now()
	for k, v := range t.m {
		if maint.After(v.expire) {
			delete(t.m, k)
		}
	}
	cle := nouveauJeton()
	c.expire = maint.Add(dureeOIDC)
	t.m[cle] = c
	return cle
}

func (t *attentesOIDC) lire(cle string) (connexionEnAttente, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, ok := t.m[cle]
	if !ok || time.Now().After(c.expire) {
		return connexionEnAttente{}, false
	}
	return c, true
}

func (t *attentesOIDC) retirer(cle string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.m, cle)
}

// adresseRetourOIDC : adresse de retour déclarée chez le fournisseur.
func (a *app) adresseRetourOIDC(f *fournisseurWeb) string {
	return a.cfg.AdressePublique + "/connexion/" + f.nom + "/retour"
}

// hotePublic : hôte de l'adresse publique (vide si elle n'est pas posée).
func hotePublic(adresse string) string {
	u, err := url.Parse(adresse)
	if err != nil {
		return ""
	}
	return u.Host
}

// echangerCode : code d'autorisation contre le jeton d'identité.
func (f *fournisseurWeb) echangerCode(ctx context.Context, code, retour string) (string, error) {
	secret, err := f.secret()
	if err != nil {
		return "", err
	}
	corps := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {retour},
		"client_id": {f.client}, "client_secret": {secret}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.jetons, strings.NewReader(corps.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	client := f.client_
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("échange du code %s : %w", f.nom, err)
	}
	defer resp.Body.Close()
	// Réponse du fournisseur, avec son motif de refus (« invalid_client » :
	// secret faux ; « redirect_uri_mismatch » : adresse de retour non
	// déclarée ; « invalid_grant » : code déjà utilisé ou expiré) pour le
	// journal du serveur.
	var r struct {
		IDToken     string `json:"id_token"`
		Erreur      string `json:"error"`
		Description string `json:"error_description"`
	}
	lu := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&r)
	if resp.StatusCode != http.StatusOK || lu != nil || r.IDToken == "" {
		return "", fmt.Errorf("échange du code %s : réponse %d %s %s (client %s, retour %s)",
			f.nom, resp.StatusCode, r.Erreur, r.Description, f.client, retour)
	}
	return r.IDToken, nil
}

func init() {
	messages["fournisseur"] = "Connecté."
}

// nomApple : nom donné par Apple à la première autorisation seulement
// (champ « user » du formulaire de retour).
func nomApple(v string) string {
	var u struct {
		Name struct{ FirstName, LastName string } `json:"name"`
	}
	if json.Unmarshal([]byte(v), &u) != nil {
		return ""
	}
	return strings.TrimSpace(u.Name.FirstName + " " + u.Name.LastName)
}

func (a *app) routesWebIdentites(mux *http.ServeMux, c string) {
	fournisseur := func(r *http.Request) (*fournisseurWeb, bool) {
		f, ok := a.fournisseursWeb[r.PathValue("fournisseur")]
		return f, ok
	}
	// Départ vers le fournisseur : état et nonce tirés au hasard, gardés dans
	// un cookie de 10 minutes (SameSite=None : Apple revient par un formulaire
	// envoyé de son site).
	mux.HandleFunc("GET "+c+"/connexion/{fournisseur}", func(w http.ResponseWriter, r *http.Request) {
		f, ok := fournisseur(r)
		if !ok {
			http.NotFound(w, r)
			return
		}
		retour := a.retourSur(r.URL.Query().Get("retour"))
		suiteDepart := url.Values{"retour": {retour}}
		// Départ de la page de connexion de l'espace administrateur (D-375) :
		// même adresse de retour chez Google, repère dans le cookie d'état.
		if r.URL.Query().Get("admin") != "" && f.nom == "google" {
			retour, suiteDepart = retourAdmin, url.Values{"admin": {"1"}}
		}
		// Le fournisseur revient sur l'adresse publique (adresseRetourOIDC) :
		// parti d'une autre adresse du même serveur (nautilink.vdl… au lieu
		// de app.nautilink.org), le cookie d'état ne reviendrait pas. Le
		// départ repasse donc d'abord par l'adresse publique (D-306).
		if hote := hotePublic(a.cfg.AdressePublique); hote != "" && !strings.EqualFold(r.Host, hote) {
			http.Redirect(w, r, a.cfg.AdressePublique+"/connexion/"+f.nom+"?"+suiteDepart.Encode(), http.StatusSeeOther)
			return
		}
		etat, nonce := nouveauJeton(), nouveauJeton()
		http.SetCookie(w, &http.Cookie{Name: nomCookieOIDC, Value: etat + "." + nonce + "." + url.QueryEscape(retour),
			Path: c + "/connexion/", MaxAge: int(dureeOIDC.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteNoneMode})
		q := url.Values{"response_type": {"code"}, "client_id": {f.client}, "redirect_uri": {a.adresseRetourOIDC(f)},
			"scope": {f.portee}, "state": {etat}, "nonce": {nonce}}
		if f.formPost {
			q.Set("response_mode", "form_post")
		} else {
			q.Set("prompt", "select_account")
		}
		http.Redirect(w, r, f.autorisation+"?"+q.Encode(), http.StatusSeeOther)
	})
	retour := func(w http.ResponseWriter, r *http.Request) {
		f, ok := fournisseur(r)
		if !ok || !a.b.prete() {
			http.NotFound(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "requête refusée", http.StatusBadRequest)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: nomCookieOIDC, Path: c + "/connexion/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteNoneMode})
		suite := func(att connexionEnAttente) {
			att.fournisseur = f.nom
			http.Redirect(w, r, c+"/connexion/"+f.nom+"/suite?cle="+a.attentesOIDC.poser(att), http.StatusSeeOther)
		}
		ck, err := r.Cookie(nomCookieOIDC)
		parties := []string{}
		if err == nil {
			parties = strings.SplitN(ck.Value, ".", 3)
		}
		if len(parties) != 3 || subtle.ConstantTimeCompare([]byte(parties[0]), []byte(r.FormValue("state"))) != 1 {
			log.Printf("connexion %s depuis le Web : état absent ou différent (cookie reçu : %t, hôte %s)", f.nom, err == nil, r.Host)
			suite(connexionEnAttente{erreur: "La connexion par " + f.libelle + " a expiré ou n'a pas abouti : recommencez."})
			return
		}
		adresseRetour, _ := url.QueryUnescape(parties[2])
		admin := adresseRetour == retourAdmin
		adresseRetour = a.retourSur(adresseRetour)
		if admin {
			// Une erreur s'affiche sur la page de connexion de l'espace administrateur.
			suite = func(att connexionEnAttente) { a.pageConnexionAdmin(w, r, http.StatusUnauthorized, att.erreur) }
		}
		if r.FormValue("error") != "" || r.FormValue("code") == "" {
			log.Printf("connexion %s depuis le Web (IP %s) : annulée chez le fournisseur : erreur %q %q, code reçu : %t",
				f.nom, adresseClient(r), r.FormValue("error"), r.FormValue("error_description"), r.FormValue("code") != "")
			suite(connexionEnAttente{retour: adresseRetour, erreur: "Connexion par " + f.libelle + " annulée."})
			return
		}
		jeton, err := f.echangerCode(r.Context(), r.FormValue("code"), a.adresseRetourOIDC(f))
		var idt identiteExterne
		if err == nil {
			idt, err = a.verifierNonce(r.Context(), f.nom, jeton, parties[1])
		}
		if err != nil {
			log.Printf("connexion %s depuis le Web : %v", f.nom, err)
			suite(connexionEnAttente{retour: adresseRetour, erreur: "La connexion par " + f.libelle + " n'a pas abouti : recommencez ou connectez-vous par e-mail."})
			return
		}
		if admin {
			a.connexionAdminFournisseur(w, r, f, jeton, idt)
			return
		}
		att := connexionEnAttente{jeton: jeton, retour: adresseRetour, nom: nomApple(r.FormValue("user"))}
		id, err := a.connexionExterne(r.Context(), r, f.nom, jeton, "", att.nom)
		if errors.Is(err, errAvertissement) {
			suite(att) // premier compte : avertissement à accepter
			return
		}
		suiteConnexion := adresseRetour
		if err == nil {
			suiteConnexion, err = a.ouvrirSessionWeb(r.Context(), w, r, id, adresseRetour)
		}
		if err != nil {
			m, err2 := messageErreur(err)
			if err2 != nil {
				log.Printf("connexion %s depuis le Web : %v", f.nom, err2)
				m = "La connexion par " + f.libelle + " n'a pas abouti : recommencez."
			}
			suite(connexionEnAttente{retour: adresseRetour, erreur: m})
			return
		}
		http.Redirect(w, r, suiteConnexion, http.StatusSeeOther)
	}
	mux.HandleFunc("GET "+c+"/connexion/{fournisseur}/retour", retour)
	mux.HandleFunc("POST "+c+"/connexion/{fournisseur}/retour", retour)

	// Connexion par Apple depuis l'application Android (RG-CPT-02, D-263) : le
	// paquet sign_in_with_apple ouvre la page d'Apple dans le navigateur avec
	// le Services ID et cette adresse de retour ; Apple y envoie un formulaire
	// (code, id_token, state, user), renvoyé tel quel à l'application par une
	// adresse intent:// que son activité SignInWithAppleCallback reçoit.
	// Le serveur ne garde rien : l'application envoie ensuite le jeton
	// d'identité à POST /v1/sessions, qui le vérifie.
	retourAndroid := func(paquet string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "requête refusée", http.StatusBadRequest)
				return
			}
			http.Redirect(w, r, adresseRetourAndroid(r.PostForm, paquet), http.StatusTemporaryRedirect)
		}
	}
	mux.HandleFunc("POST "+c+"/connexion/apple/android", retourAndroid(a.cfg.GooglePlayPaquet))
	// Même retour pour l'application Android de Roadlink (D-423), qui partage
	// le Services ID : adresse à part, déclarée sur le Services ID.
	mux.HandleFunc("POST "+c+"/connexion/apple/android/roadlink", retourAndroid(paquetRoadlink))

	// Suite : avertissement à accepter pour un premier compte, ou erreur.
	mux.HandleFunc("GET "+c+"/connexion/{fournisseur}/suite", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		f, ok := fournisseur(r)
		att, ok2 := a.attentesOIDC.lire(r.URL.Query().Get("cle"))
		if !ok || !ok2 || att.fournisseur != f.nom {
			return errIntrouvable()
		}
		d.Titre, d.Erreur, d.Retour = "Continuer avec "+f.libelle, att.erreur, att.retour
		d.D = map[string]string{"fournisseur": f.nom, "libelle": f.libelle, "cle": r.URL.Query().Get("cle")}
		if att.erreur == "" {
			d.DemanderAvertissement = true
		}
		a.rendre(w, "connexion-externe.html", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/connexion/{fournisseur}/suite", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		f, ok := fournisseur(r)
		cle := r.FormValue("cle")
		att, ok2 := a.attentesOIDC.lire(cle)
		if !ok || !ok2 || att.fournisseur != f.nom || att.jeton == "" {
			return errIntrouvable()
		}
		id, err := a.connexionExterne(r.Context(), r, f.nom, att.jeton, r.FormValue("avertissement"), att.nom)
		suiteConnexion := att.retour
		if err == nil {
			suiteConnexion, err = a.ouvrirSessionWeb(r.Context(), w, r, id, att.retour)
		}
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			d.Titre, d.Retour, d.DemanderAvertissement = "Continuer avec "+f.libelle, att.retour, true
			d.D = map[string]string{"fournisseur": f.nom, "libelle": f.libelle, "cle": cle}
			w.WriteHeader(http.StatusUnprocessableEntity)
			a.rendre(w, "connexion-externe.html", d)
			return nil
		}
		a.attentesOIDC.retirer(cle)
		http.Redirect(w, r, suiteConnexion, http.StatusSeeOther)
		return nil
	}))
}

// verifierNonce : jeton d'identité valable pour ce fournisseur et portant le
// nonce tiré au départ (rejeu d'un ancien jeton refusé).
func (a *app) verifierNonce(ctx context.Context, fournisseur, jeton, nonce string) (identiteExterne, error) {
	v, ok := a.verificateurs[fournisseur]
	if !ok {
		return identiteExterne{}, errJetonIdentite
	}
	idt, err := v.verifier(ctx, jeton)
	if err != nil {
		// Pour le journal : destinataire et émetteur annoncés par le jeton
		// (lus sans vérification), comparés aux identifiants clients attendus.
		var r struct {
			Iss string          `json:"iss"`
			Aud json.RawMessage `json:"aud"`
		}
		if p := strings.Split(jeton, "."); len(p) == 3 {
			_ = decoderPartie(p[1], &r)
		}
		return identiteExterne{}, fmt.Errorf("jeton %s (émetteur %s, destinataire %s, clients attendus %v) : %w", fournisseur, r.Iss, r.Aud, v.clients, err)
	}
	if subtle.ConstantTimeCompare([]byte(idt.Nonce), []byte(nonce)) != 1 {
		return identiteExterne{}, fmt.Errorf("jeton %s : nonce différent : %w", fournisseur, errJetonIdentite)
	}
	return idt, nil
}

// ouvrirSessionWeb : session de l'Application web, « Rester connecté »
// comme la case cochée par défaut de la page de connexion (D-160).
// Rend la page qui suit : [retour], ou le choix pour le compte par défaut
// mis de côté (RG-CPT-23, D-412).
func (a *app) ouvrirSessionWeb(ctx context.Context, w http.ResponseWriter, r *http.Request, id, retour string) (string, error) {
	jeton, _, err := a.ouvrirSession(ctx, id, "web", true)
	if err != nil {
		return "", err
	}
	suite := a.apresConnexion(ctx, w, r, id, retour)
	a.poserCookie(w, jeton, true)
	return suite, nil
}

// paquetRoadlink : nom du paquet de l'application Android de Roadlink (D-423).
const paquetRoadlink = "org.moulard.roadlink"

// adresseRetourAndroid : adresse intent:// qui rend à l'application Android
// le formulaire envoyé par Apple (D-263) ; format attendu par le paquet
// sign_in_with_apple (schéma « signinwithapple », chemin « callback »).
func adresseRetourAndroid(formulaire url.Values, paquet string) string {
	return "intent://callback?" + formulaire.Encode() + "#Intent;package=" + paquet + ";scheme=signinwithapple;end"
}
