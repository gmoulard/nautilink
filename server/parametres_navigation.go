package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// « Paramètres navigation » (RG-NAV-42, D-216, D-217, TODO-4.30) : en cours
// de navigation, le navigateur change le bateau, la destination, le nombre
// de personnes à bord, la fréquence des positions automatiques et les
// personnes alertées avec leurs cases. Chaque changement est inscrit dans le
// journal de bord (événement « parametres », ancienne et nouvelle valeur),
// sans e-mail ni SMS ; les paramètres initiaux y sont inscrits au démarrage.
// Un ami ajouté aux personnes alertées reçoit l'e-mail de début avec la
// position actuelle. Le changement de bateau est accepté même si le nouveau
// bateau a déjà une navigation en cours (RG-NAV-03) ; la navigation prend le
// numéro suivant du nouveau bateau (RG-NAV-40) ; le bateau du téléphone ne
// change pas (RG-NAV-34).

// personnesABordMax : plafond de RG-NAV-27 (D-217).
const personnesABordMax = 100

func errPersonnesABord() error {
	return errInvalide(fmt.Sprintf("Indiquez le nombre de personnes à bord : de 1 à %d.", personnesABordMax))
}

// evenementParametres : événement « parametres » du journal, à l'heure h.
func evenementParametres(h time.Time, texte string) evenementJSON {
	return evenementJSON{ID: nouvelUUID(), Type: "parametres", HeureAcquisition: h, Texte: &texte}
}

// texteAlertees : personnes alertées en clair, avec leurs cases
// (RG-NAV-25) ; sans liste, tous les amis.
func (a *app) texteAlertees(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, navigateur string, alertees []string, cases []caseAmiJSON, l string) (string, error) {
	if cases == nil && alertees == nil {
		return enLangue(l, "tous les amis", "all friends"), nil
	}
	lignes, err := q.Query(ctx, "SELECT id::text, nom FROM contacts WHERE navigateur_id = $1", navigateur)
	if err != nil {
		return "", err
	}
	noms := map[string]string{}
	for lignes.Next() {
		var id, nom string
		if err := lignes.Scan(&id, &nom); err != nil {
			lignes.Close()
			return "", err
		}
		noms[id] = nom
	}
	lignes.Close()
	if err := lignes.Err(); err != nil {
		return "", err
	}
	nomDe := func(id string) string {
		if n, ok := noms[id]; ok {
			return n
		}
		return enLangue(l, "ami supprimé", "deleted friend")
	}
	var parties []string
	if cases != nil {
		for _, c := range cases {
			var coches []string
			if c.Email != nil && *c.Email {
				coches = append(coches, "E-mail")
			}
			if c.Sms != nil && *c.Sms {
				coches = append(coches, "SMS")
			}
			if len(coches) == 0 {
				coches = append(coches, enLangue(l, "SOS seulement", "SOS only")) // D-298
			}
			parties = append(parties, nomDe(c.ContactID)+" ("+strings.Join(coches, ", ")+")")
		}
	} else {
		for _, id := range alertees {
			parties = append(parties, nomDe(id))
		}
	}
	if len(parties) == 0 {
		return enLangue(l, "aucun ami", "no friend"), nil
	}
	return strings.Join(parties, ", "), nil
}

func texteDestination(l string, d *destinationJSON) string {
	if d == nil || strings.TrimSpace(d.Texte) == "" {
		return enLangue(l, "aucune", "none")
	}
	return d.Texte
}

// libelleFrequenceDemarrage : fréquence du démarrage, en secondes si
// l'application l'a donnée (D-372), sinon en minutes.
func libelleFrequenceDemarrage(l string, d demarrageJSON) string {
	if d.FrequenceSecondes != 0 {
		return frequenceSecondesDans(l, d.FrequenceSecondes)
	}
	return libelleFrequenceLangue(l, d.FrequenceMinutes)
}

// insererParametresInitiaux : paramètres du démarrage inscrits dans le
// journal (RG-NAV-42, RG-NAV-08).
func (a *app) insererParametresInitiaux(ctx context.Context, tx pgx.Tx, id, navigateur, bateau string, d demarrageJSON) error {
	var l string
	if err := tx.QueryRow(ctx, "SELECT langue FROM utilisateurs WHERE id = $1", navigateur).Scan(&l); err != nil {
		return err
	}
	var alertees []string
	if d.PersonnesAlertees != nil {
		alertees = *d.PersonnesAlertees
	}
	var cases []caseAmiJSON
	if d.CasesAmis != nil {
		cases = *d.CasesAmis
	}
	pers, err := a.texteAlertees(ctx, tx, navigateur, alertees, cases, l)
	if err != nil {
		return err
	}
	texte := enLangue(l, "Paramètres initiaux : bateau ", "Initial settings: boat ") + bateau +
		enLangue(l, " ; destination : ", "; destination: ") + texteDestination(l, d.Destination) +
		enLangue(l, " ; personnes à bord : ", "; people on board: ") + fmt.Sprint(d.PersonnesABord) +
		enLangue(l, " ; positions automatiques : ", "; automatic positions: ") + libelleFrequenceDemarrage(l, d) +
		enLangue(l, " ; amis alertés : ", "; alerted friends: ") + pers + "."
	if err := insererEvenement(ctx, tx, id, evenementParametres(d.Debut.HeureAcquisition, texte)); err != nil {
		return err
	}
	return a.voilureInitiale(ctx, tx, id, d.BateauID, l, d.Debut.HeureAcquisition) // RG-NAV-53
}

// changerParametres : PATCH /v1/navigations/{id}/parametres : seuls les
// champs présents changent.
func (a *app) changerParametres(ctx context.Context, utilisateur, id string, c champs) (navigationJSON, error) {
	n, err := a.navigationModifiable(ctx, utilisateur, id)
	if err != nil {
		return navigationJSON{}, err
	}
	if !n.enCours() {
		return navigationJSON{}, &erreurAPI{http.StatusConflict, "navigation_terminee",
			"Cette navigation est terminée : modifiez-la depuis « Modification ».", 0}
	}
	var l string
	if err := a.b.pool.QueryRow(ctx, "SELECT langue FROM utilisateurs WHERE id = $1", utilisateur).Scan(&l); err != nil {
		return navigationJSON{}, err
	}
	avant := n
	var changements []string
	fleche := " → "
	if c.a("bateauId") {
		var b string
		if err := c.lire("bateauId", &b); err != nil {
			return navigationJSON{}, err
		}
		if !strings.EqualFold(b, n.bateau) {
			if ok, err := a.peutDemarrer(ctx, utilisateur, b); err != nil {
				return navigationJSON{}, err
			} else if !ok {
				return navigationJSON{}, errInterdit("pas_proprietaire", "Choisissez l'un de vos bateaux.")
			}
			var ancien, nouveau string
			if err := a.b.pool.QueryRow(ctx, "SELECT (SELECT nom FROM bateaux WHERE id = $1), (SELECT nom FROM bateaux WHERE id = $2)",
				n.bateau, b).Scan(&ancien, &nouveau); err != nil {
				return navigationJSON{}, err
			}
			n.bateau = b
			changements = append(changements, enLangue(l, "Bateau : ", "Boat: ")+ancien+fleche+nouveau)
		}
	}
	if c.a("destination") {
		var d *destinationJSON
		if err := c.lire("destination", &d); err != nil {
			return navigationJSON{}, err
		}
		if d != nil {
			d.Texte = strings.TrimSpace(d.Texte)
			if err := d.Position.valider(); err != nil {
				return navigationJSON{}, err
			}
		}
		if ancien, nouveau := texteDestination(l, n.destination), texteDestination(l, d); ancien != nouveau {
			changements = append(changements, enLangue(l, "Destination : ", "Destination: ")+ancien+fleche+nouveau)
		}
		n.destination = d
	}
	if c.a("personnesABord") {
		var p int
		if err := c.lire("personnesABord", &p); err != nil {
			return navigationJSON{}, err
		}
		if p < 1 || p > personnesABordMax {
			return navigationJSON{}, errPersonnesABord()
		}
		if p != n.personnes {
			changements = append(changements, enLangue(l, "Personnes à bord : ", "People on board: ")+fmt.Sprint(n.personnes)+fleche+fmt.Sprint(p))
			n.personnes = p
		}
	}
	if c.a("frequenceMinutes") {
		var f int
		if err := c.lire("frequenceMinutes", &f); err != nil {
			return navigationJSON{}, err
		}
		f = frequenceAdmise(f)
		if f != n.frequence {
			changements = append(changements, enLangue(l, "Positions automatiques : ", "Automatic positions: ")+
				libelleFrequenceLangue(l, n.frequence)+fleche+libelleFrequenceLangue(l, f))
			n.frequence = f
		}
	}
	if c.a("frequenceSecondes") { // RG-NAV-05, RG-NAV-42, D-372
		var s int
		if err := c.lire("frequenceSecondes", &s); err != nil {
			return navigationJSON{}, err
		}
		if !frequenceSecondesValide(s) {
			return navigationJSON{}, errFrequence()
		}
		if s != n.frequenceSecondes {
			changements = append(changements, enLangue(l, "Positions automatiques : ", "Automatic positions: ")+
				frequenceSecondesDans(l, n.frequenceSecondes)+fleche+frequenceSecondesDans(l, s))
			n.frequenceSecondes, n.frequence = s, minutesDe(s)
		}
	}
	alerteesChangees := false
	if c.a("casesAmis") || c.a("personnesAlertees") {
		var d demarrageJSON
		if err := c.lire("casesAmis", &d.CasesAmis); c.a("casesAmis") && err != nil {
			return navigationJSON{}, err
		}
		if err := c.lire("personnesAlertees", &d.PersonnesAlertees); c.a("personnesAlertees") && err != nil {
			return navigationJSON{}, err
		}
		if d.PersonnesAlertees != nil {
			for _, x := range *d.PersonnesAlertees {
				if !estUUID(x) {
					return navigationJSON{}, errInvalide("Personne alertée invalide.")
				}
			}
		}
		if err := d.normaliserCases(); err != nil {
			return navigationJSON{}, err
		}
		ancien, err := a.texteAlertees(ctx, a.b.pool, n.navigateur, n.alertees, n.casesAmis, l)
		if err != nil {
			return navigationJSON{}, err
		}
		if d.PersonnesAlertees != nil {
			n.alertees = *d.PersonnesAlertees
		} else {
			n.alertees = nil
		}
		if d.CasesAmis != nil {
			n.casesAmis = *d.CasesAmis
		}
		nouveau, err := a.texteAlertees(ctx, a.b.pool, n.navigateur, n.alertees, n.casesAmis, l)
		if err != nil {
			return navigationJSON{}, err
		}
		if ancien != nouveau {
			changements = append(changements, enLangue(l, "Amis alertés : ", "Alerted friends: ")+ancien+fleche+nouveau)
			alerteesChangees = true
		}
	}
	polaire, err := a.changementsPolaire(ctx, n, c, l) // RG-NAV-53
	if err != nil {
		return navigationJSON{}, err
	}
	if len(changements) == 0 && len(polaire) == 0 {
		return a.detailler(ctx, n, "navigateur")
	}
	// Adresses de l'e-mail de début avant le changement (RG-NAV-42).
	var deja []string
	if alerteesChangees {
		dests, sansCompte, err := a.destinatairesDebut(ctx, avant)
		if err != nil {
			return navigationJSON{}, err
		}
		deja = append(append([]string{}, dests...), sansCompte...)
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return navigationJSON{}, err
	}
	defer tx.Rollback(ctx)
	var cases any
	if n.casesAmis != nil {
		cases = n.casesAmis
	}
	if _, err := tx.Exec(ctx, `WITH nouveau AS (
			UPDATE bateaux SET navigations_numerotees = navigations_numerotees + 1
			WHERE id = $2 AND id <> (SELECT bateau_id FROM navigations WHERE id = $1)
			RETURNING navigations_numerotees)
		UPDATE navigations SET bateau_id = $2, destination = $3, personnes_a_bord = $4, frequence_minutes = $5,
		personnes_alertees = $6, cases_amis = $7, numero = coalesce((SELECT navigations_numerotees FROM nouveau), numero),
		frequence_secondes = CASE WHEN $8 = frequence_minutes * 60 AND frequence_secondes IS NULL THEN NULL ELSE $8 END,
		version = version + 1, modifiee_le = now() WHERE id = $1`,
		id, n.bateau, n.destination, n.personnes, n.frequence, n.alertees, cases, n.frequenceSecondes); err != nil {
		return navigationJSON{}, err
	}
	h := a.maintenant()
	for _, x := range changements {
		if err := insererEvenement(ctx, tx, id, evenementParametres(h, x)); err != nil {
			return navigationJSON{}, err
		}
	}
	for _, e := range polaire {
		e.HeureAcquisition = h
		if err := insererEvenement(ctx, tx, id, e); err != nil {
			return navigationJSON{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return navigationJSON{}, err
	}
	if n, err = a.navigation(ctx, a.b.pool, id); err != nil {
		return navigationJSON{}, err
	}
	if alerteesChangees {
		pos, err := a.derniereDe(ctx, id)
		if err == nil {
			err = a.emailsDebutA(ctx, n, deja, pos)
		}
		if err != nil {
			log.Printf("navigation %s : e-mail de début aux nouvelles personnes alertées : %v", id, err)
		}
	}
	return a.detailler(ctx, n, "navigateur")
}
