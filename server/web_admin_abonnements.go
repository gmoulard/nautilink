package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Gestion des abonnements dans la fiche d'un utilisateur de l'espace
// administrateur (RG-ADM-09, D-196) : voir l'état, offrir un abonnement de
// 10 ans, modifier chaque information (canal, début, fin, référence du
// paiement), mettre fin à l'abonnement. Un seul état par compte (RG-ECO-07) ;
// chaque action est tracée (RG-ADM-03). Aucun remboursement n'est fait ici.

// canauxAbonnement : canaux possibles, dans l'ordre du formulaire.
var canauxAbonnement = []string{"stripe", "google_play", "app_store", "administration"}

func init() {
	libellesCanal["administration"] = "offert par l'équipe NautiLink"
	messagesAdmin["abonnement-offert"] = "Abonnement offert pour 10 ans ; e-mail envoyé au compte (s'il a une adresse), en copie aux administrateurs."
	messagesAdmin["abonnement-termine"] = "Abonnement terminé : le compte est revenu en version gratuite."
}

type abonnementAdminJSON struct {
	abonnementJSON
	Existe    bool   `json:"existe"`
	Reference string `json:"reference"`
}

func (a *app) abonnementAdmin(ctx context.Context, utilisateur string) (abonnementAdminJSON, error) {
	var ab abonnementAdminJSON
	err := a.b.pool.QueryRow(ctx, "SELECT canal, debut, fin, reference FROM abonnements WHERE utilisateur_id = $1", utilisateur).
		Scan(&ab.Canal, &ab.Debut, &ab.Fin, &ab.Reference)
	if errors.Is(err, pgx.ErrNoRows) {
		return abonnementAdminJSON{}, nil
	}
	if err != nil {
		return ab, err
	}
	t := a.maintenant()
	ab.Existe, ab.Actif = true, !ab.Debut.After(t) && ab.Fin.After(t)
	return ab, nil
}

// enregistrerAbonnement : crée ou remplace l'abonnement du compte. Une
// référence de paiement déjà gardée pour un autre compte est refusée, comme
// à l'achat (ouvrirAbonnement).
func (a *app) enregistrerAbonnement(ctx context.Context, utilisateur, canal string, debut, fin time.Time, reference string) error {
	if reference != "" {
		var autre string
		err := a.b.pool.QueryRow(ctx, "SELECT utilisateur_id FROM abonnements WHERE reference = $1 AND utilisateur_id <> $2",
			reference, utilisateur).Scan(&autre)
		if err == nil {
			return errInvalide("Cette référence de paiement est déjà celle de l'abonnement d'un autre compte.")
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}
	_, err := a.b.pool.Exec(ctx, `INSERT INTO abonnements (utilisateur_id, canal, debut, fin, reference)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (utilisateur_id) DO UPDATE SET canal = EXCLUDED.canal, debut = EXCLUDED.debut,
			fin = EXCLUDED.fin, reference = EXCLUDED.reference`, utilisateur, canal, debut, fin, reference)
	return err
}

// offrirAbonnement : 10 ans à partir de maintenant (RG-ECO-06), canal
// « administration », refusé si le compte a déjà un abonnement actif.
func (a *app) offrirAbonnement(ctx context.Context, utilisateur string) (champs, error) {
	ab, err := a.abonnementAdmin(ctx, utilisateur)
	if err != nil {
		return nil, err
	}
	if ab.Actif {
		return nil, errInvalide("Ce compte a déjà un abonnement actif : modifiez-le plutôt.")
	}
	t := a.maintenant()
	fin := t.AddDate(10, 0, 0)
	if err := a.enregistrerAbonnement(ctx, utilisateur, "administration", t, fin, ""); err != nil {
		return nil, err
	}
	if p, err := a.profil(ctx, utilisateur); err == nil {
		a.envoyerAbonnementOffert(p.Email)
	}
	return champs{"canal": enJSON("administration"), "debut": enJSON(t), "fin": enJSON(fin)}, nil
}

// Liens de l'e-mail de l'abonnement offert (D-316).
const (
	lienTesteurPlay = "https://play.google.com/apps/testing/fr.nautilink.nautilink"
	lienPlay        = "https://play.google.com/store/apps/details?id=fr.nautilink.nautilink"
	lienAppStore    = "https://apps.apple.com/app/nautilink/id6840381632"
)

// texteAbonnementOffert : e-mail envoyé au compte à qui un abonnement est
// offert (RG-ADM-09, D-316) : français puis anglais, liens d'installation
// Android (testeur puis Google Play) et iPhone (App Store), signé Guillaume.
var texteAbonnementOffert = []string{
	"Bonjour,",
	"Merci beaucoup de vos tests et de votre prochain usage de NautiLink. Comme promis, je vous offre l'application gratuitement.",
	"Côté Android, pour télécharger l'application, les 2 liens à ouvrir, dans l'ordre, sur votre téléphone Android :",
	"1. Devenir testeur :\n" + lienTesteurPlay + "\nTouchez « Devenir testeur ».",
	"2. Installer l'application :\n" + lienPlay + "\nTouchez « Installer », puis démarrez NautiLink !",
	"Côté Apple, pour télécharger l'application : pas besoin de période d'essai ni de m'envoyer votre adresse, l'application est déjà sur l'App Store. Installez-la directement ici :\n" + lienAppStore,
	"Guillaume\n06 30 51 40 19",
	"— English —",
	"Hello,",
	"Thank you very much for testing NautiLink and for using it soon. As promised, I am giving you the app for free.",
	"On Android, to download the app, open these 2 links, in this order, on your Android phone:",
	"1. Become a tester:\n" + lienTesteurPlay + "\nTap “Become a tester”.",
	"2. Install the app:\n" + lienPlay + "\nTap “Install”, then start NautiLink!",
	"On Apple, to download the app: no trial period needed and no need to send me your address, the app is already on the App Store. Install it directly here:\n" + lienAppStore,
	"Guillaume\n+33 6 30 51 40 19",
}

// envoyerAbonnementOffert : e-mail bilingue au compte, en copie (Cc, et
// adresse de réponse) aux administrateurs (NAUTILINK_ADMINS). Compte sans
// adresse (compte par défaut, RG-CPT-18) : rien n'est envoyé.
func (a *app) envoyerAbonnementOffert(email string) {
	a.envoyerMessage(email, "NautiLink : votre abonnement offert / your free subscription",
		messageNL{langue: "fr", gras: texteAbonnementOffert, copie: a.cfg.Admins})
}

// terminerAbonnement : fin posée à maintenant ; le compte revient aussitôt en
// version gratuite (RG-ECO-06), un nouvel achat redevient possible.
func (a *app) terminerAbonnement(ctx context.Context, utilisateur string) (champs, error) {
	t := a.maintenant()
	tag, err := a.b.pool.Exec(ctx, "UPDATE abonnements SET fin = $2, debut = least(debut, $2) WHERE utilisateur_id = $1 AND fin > $2",
		utilisateur, t)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, errInvalide("Ce compte n'a pas d'abonnement en cours.")
	}
	return champs{"fin": enJSON(t)}, nil
}

const formatHeureFormulaire = "2006-01-02T15:04"

func zoneParis() *time.Location {
	if paris, err := time.LoadLocation("Europe/Paris"); err == nil {
		return paris
	}
	return time.UTC
}

// heureFormulaire : valeur d'un champ datetime-local, heure de Paris.
func heureFormulaire(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.In(zoneParis()).Format(formatHeureFormulaire)
}

func lireHeureFormulaire(v, nom string) (time.Time, error) {
	t, err := time.ParseInLocation(formatHeureFormulaire, strings.TrimSpace(v), zoneParis())
	if err != nil {
		return time.Time{}, errInvalide(nom + " illisible.")
	}
	return t, nil
}

// modifierAbonnementAdmin : toutes les informations de l'abonnement, saisies
// dans le formulaire de la fiche (heures de Paris).
func (a *app) modifierAbonnementAdmin(ctx context.Context, utilisateur string, r *http.Request) (champs, error) {
	canal := r.FormValue("canal")
	connu := false
	for _, c := range canauxAbonnement {
		connu = connu || c == canal
	}
	if !connu {
		return nil, errInvalide("Canal inconnu.")
	}
	debut, err := lireHeureFormulaire(r.FormValue("debut"), "Début")
	if err != nil {
		return nil, err
	}
	fin, err := lireHeureFormulaire(r.FormValue("fin"), "Fin")
	if err != nil {
		return nil, err
	}
	if !fin.After(debut) {
		return nil, errInvalide("La fin doit être après le début.")
	}
	ref := strings.TrimSpace(r.FormValue("reference"))
	if len(ref) > 500 {
		return nil, errInvalide("Référence trop longue.")
	}
	if err := a.enregistrerAbonnement(ctx, utilisateur, canal, debut, fin, ref); err != nil {
		return nil, err
	}
	return champs{"canal": enJSON(canal), "debut": enJSON(debut), "fin": enJSON(fin), "reference": enJSON(ref)}, nil
}

type canalFormulaire struct{ Valeur, Libelle string }

// donneesAbonnementFiche : carte « Abonnement » de la fiche d'un utilisateur.
type donneesAbonnementFiche struct {
	A          abonnementAdminJSON
	Libelle    string
	Etat       string // « Actif », « À venir » ou « Terminé : version gratuite »
	Debut, Fin string // champs du formulaire, heure de Paris
	Canaux     []canalFormulaire
}

func (a *app) abonnementFiche(ctx context.Context, utilisateur string) (donneesAbonnementFiche, error) {
	ab, err := a.abonnementAdmin(ctx, utilisateur)
	if err != nil {
		return donneesAbonnementFiche{}, err
	}
	d := donneesAbonnementFiche{A: ab, Libelle: libellesCanal[texteOuVide(ab.Canal)],
		Debut: heureFormulaire(ab.Debut), Fin: heureFormulaire(ab.Fin)}
	switch t := a.maintenant(); {
	case ab.Actif:
		d.Etat = "Actif"
	case ab.Existe && ab.Debut.After(t):
		d.Etat = "À venir"
	case ab.Existe:
		d.Etat = "Terminé : version gratuite"
	}
	if !ab.Existe {
		t := a.maintenant()
		f := t.AddDate(10, 0, 0)
		d.Debut, d.Fin = heureFormulaire(&t), heureFormulaire(&f)
	}
	for _, c := range canauxAbonnement {
		d.Canaux = append(d.Canaux, canalFormulaire{c, libellesCanal[c]})
	}
	return d, nil
}

func (a *app) routesAbonnementsAdmin(mux *http.ServeMux, ca string,
	tracer func(*http.Request, *sessionAdmin, string, string, string, any) error,
	vers func(http.ResponseWriter, *http.Request, string, string) error,
	fiche func(http.ResponseWriter, *http.Request, *sessionAdmin, *donneesAdmin) error) {
	mux.HandleFunc("POST "+ca+"/utilisateurs/{id}/abonnement", a.webAdmin(true, func(w http.ResponseWriter, r *http.Request, s *sessionAdmin, d *donneesAdmin) error {
		id := r.PathValue("id")
		if !estUUID(id) {
			return errIntrouvable()
		}
		if _, err := a.profil(r.Context(), id); err != nil {
			return err
		}
		var f champs
		var err error
		action, ok := r.FormValue("action"), "enregistre"
		switch action {
		case "offrir":
			ok = "abonnement-offert"
			f, err = a.offrirAbonnement(r.Context(), id)
		case "modifier":
			f, err = a.modifierAbonnementAdmin(r.Context(), id, r)
		case "terminer":
			ok = "abonnement-termine"
			if r.FormValue("confirmation") == "" {
				err = errInvalide("Cochez la case de confirmation pour mettre fin à l'abonnement.")
			} else {
				f, err = a.terminerAbonnement(r.Context(), id)
			}
		default:
			err = errInvalide("Action inconnue.")
		}
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			w.WriteHeader(http.StatusUnprocessableEntity)
			return fiche(w, r, s, d)
		}
		f["action"] = enJSON(action)
		if err := tracer(r, s, "modification", "abonnements", id, f); err != nil {
			return err
		}
		return vers(w, r, "/utilisateurs/"+id, ok)
	}))
}
