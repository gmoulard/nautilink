package main

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

// « Supprimer mon compte » (RG-CPT-14, D-195) : après confirmation, avec le
// mot de passe du compte (ou, pour un compte sans mot de passe, une nouvelle
// connexion par Google ou par Apple), suppression immédiate et définitive du
// compte et de tout ce qui lui appartient. Les tables qui citent le compte le
// suppriment avec lui (ON DELETE CASCADE, migrations.go) : bateaux,
// navigations, événements du journal, fichiers (photos et notes vocales,
// gardés dans la base), alertes SOS, contacts, invitations, accès donnés et
// reçus, retraits, appareils et leurs jetons push, sessions, paramètres,
// abonnement, identités Google et Apple, liens envoyés par e-mail. Restent,
// sans lien vers le compte : les contacts des autres navigateurs qui le
// citaient (leur carnet d'amis) et le journal d'administration (RG-DON-02).

var errConfirmationSuppression = errInterdit("interdit", "Mot de passe incorrect : le compte n'est pas supprimé.")

// confirmationSuppression : mot de passe, ou jeton d'identité Google ou Apple
// d'une nouvelle connexion pour un compte sans mot de passe.
type confirmationSuppression struct {
	MotDePasse    string
	Fournisseur   string
	JetonIdentite string
}

// supprimerCompte : vérifie la confirmation, supprime le compte et envoie un
// e-mail court à son adresse.
func (a *app) supprimerCompte(ctx context.Context, r *http.Request, utilisateur string, c confirmationSuppression) error {
	var email, nom, hache, l string
	err := a.b.pool.QueryRow(ctx, "SELECT email, nom, mot_de_passe, langue FROM utilisateurs WHERE id = $1",
		utilisateur).Scan(&email, &nom, &hache, &l)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNonAuthentifie()
	}
	if err != nil {
		return err
	}
	cle := "email:" + email
	if attente := a.limConnexionEmail.bloque(cle); attente > 0 {
		return errTropDEssais(attente)
	}
	if a.estParDefaut(ctx, utilisateur) {
		// Compte par défaut : confirmé sans mot de passe (RG-CPT-25).
	} else if hache != "" {
		if !verifierMotDePasse(hache, c.MotDePasse) {
			a.limConnexionEmail.noter(cle)
			return errConfirmationSuppression
		}
	} else if err := a.verifierNouvelleConnexion(ctx, utilisateur, c); err != nil {
		a.limConnexionEmail.noter(cle)
		return err
	}
	t, err := a.b.pool.Exec(ctx, "DELETE FROM utilisateurs WHERE id = $1", utilisateur)
	if err != nil {
		return err
	}
	if t.RowsAffected() == 0 {
		return errNonAuthentifie()
	}
	a.limConnexionEmail.oublier(cle)
	a.courriel(email, l, titreMail(l, false, enLangue(l, "Compte supprimé", "Account deleted")),
		enLangue(l, "Bonjour "+nom+",\n\nVotre compte NautiLink et toutes ses données (bateaux, navigations, journaux, "+
			"photos, notes vocales, amis et accès) ont été supprimés à votre demande. Ils ne peuvent pas être "+
			"récupérés. Les sauvegardes du serveur s'en vident sous 30 jours.\n\n"+
			"Si vous n'avez pas demandé cette suppression, écrivez à l'équipe NautiLink : "+adresseContact,
			"Hello "+nom+",\n\nYour NautiLink account and all its data (boats, trips, logbooks, "+
				"photos, voice notes, friends and accesses) have been deleted at your request. They cannot be "+
				"recovered. The server backups are emptied of them within 30 days.\n\n"+
				"If you did not ask for this deletion, write to the NautiLink team: "+adresseContact, "Hola, "+nom+":\n\nSu cuenta NautiLink y todos sus datos (barcos, navegaciones, cuadernos de bitácora, fotos, notas de voz, amigos y accesos) se han eliminado a petición suya. No se pueden recuperar. Las copias de seguridad del servidor se vacían de ellos en un plazo de 30 días.\n\nSi no ha pedido esta eliminación, escriba al equipo de NautiLink: "+adresseContact, "Buongiorno "+nom+",\n\nil suo account NautiLink e tutti i suoi dati (barche, navigazioni, giornali di bordo, foto, note vocali, amici e accessi) sono stati eliminati su sua richiesta. Non possono essere recuperati. I backup del server ne vengono svuotati entro 30 giorni.\n\nSe non ha chiesto questa eliminazione, scriva al team NautiLink: "+adresseContact, "Hallo "+nom+",\n\nIhr NautiLink-Konto und alle seine Daten (Boote, Törns, Logbücher, Fotos, Sprachnotizen, Freunde und Zugriffe) wurden auf Ihren Wunsch gelöscht. Sie können nicht wiederhergestellt werden. Die Sicherungen des Servers werden innerhalb von 30 Tagen davon geleert.\n\nWenn Sie diese Löschung nicht verlangt haben, schreiben Sie an das NautiLink-Team: "+adresseContact))
	return nil
}

// verifierNouvelleConnexion : compte sans mot de passe (créé par Google ou
// par Apple) : le jeton d'identité, vérifié comme à la connexion, doit être
// celui d'une identité rattachée à ce compte.
func (a *app) verifierNouvelleConnexion(ctx context.Context, utilisateur string, c confirmationSuppression) error {
	refus := errInterdit("interdit",
		"Pour supprimer ce compte, confirmez avec Google ou Apple, comme pour vous connecter.")
	v, ok := a.verificateurs[strings.TrimSpace(c.Fournisseur)]
	if !ok || c.JetonIdentite == "" {
		return refus
	}
	idt, err := v.verifier(ctx, c.JetonIdentite)
	if err != nil {
		return refus
	}
	var lie bool
	if err := a.b.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM identites_externes
		WHERE fournisseur = $1 AND sujet = $2 AND utilisateur_id = $3)`, c.Fournisseur, idt.Sujet, utilisateur).Scan(&lie); err != nil {
		return err
	}
	if !lie {
		return refus
	}
	return nil
}

func (a *app) routesSuppressionCompte(mux *http.ServeMux, v string) {
	mux.HandleFunc("POST "+v+"/compte/suppression", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c confirmationSuppression
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		if err := a.supprimerCompte(r.Context(), r, s.utilisateur, c); err != nil {
			return err
		}
		if s.parCookie {
			a.effacerCookie(w)
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
}

func (a *app) routesWebSuppressionCompte(mux *http.ServeMux, c string) {
	mux.HandleFunc("POST "+c+"/compte/suppression", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		var err error
		if r.FormValue("confirmation") == "" {
			err = errInvalide("Cochez la case pour confirmer la suppression du compte.")
		} else {
			err = a.supprimerCompte(r.Context(), r, s.utilisateur, confirmationSuppression{MotDePasse: r.FormValue("motdepasse")})
		}
		if err != nil {
			if d.Erreur, err = messageErreur(err); err != nil {
				return err
			}
			p, _ := a.profil(r.Context(), s.utilisateur)
			w.WriteHeader(http.StatusUnprocessableEntity)
			d.Titre, d.D = "Mon compte", p
			a.rendre(w, "compte.html", d)
			return nil
		}
		a.effacerCookie(w)
		http.Redirect(w, r, c+"/?ok=compte_supprime", http.StatusSeeOther)
		return nil
	}))
}
