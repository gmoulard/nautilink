package main

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// Paramètres généraux synchronisés (TODO-4.4) : RG-PRM-01, RG-PRM-02,
// RG-SMS-02, RG-SMS-05, RG-NAV-05, RG-SOS-14, RG-COM-04. Un nouveau compte
// reçoit les valeurs de RG-PRM-06 (D-148, TODO-4.9) ; un compte créé avant
// garde les siennes, null pour un paramètre jamais réglé.

// parametresNouveauCompte : paramètres d'un nouveau compte (RG-PRM-06,
// D-148, D-154, D-304) : SMS activés, types cochés sauf position à la main,
// note, photo et note vocale, et photo jointe en MMS (MMS interdits, D-388),
// fréquence de 5 minutes, la même pour tous (D-342) ; insérés avec le compte (CTE « u »).
const parametresNouveauCompte = `INSERT INTO parametres (utilisateur_id, sms_actifs, sms_debut, sms_positions_automatiques,
	sms_positions_manuelles, sms_notes, sms_photos, sms_notes_vocales, sms_fin, sms_incidents, photo_en_mms, frequence_par_defaut)
	SELECT id, true, true, true, false, false, false, false, true, true, false, 5 FROM u`

// frequenceAutomatique : minutes entre deux positions automatiques, la même
// pour toutes les navigations (RG-NAV-05, D-342).
const frequenceAutomatique = 5

// frequenceAncienneMax : une application d'avant la 0.6.9 garde la fréquence
// choisie, ramenée à 30 minutes au plus pour que l'alerte de 1 heure sans
// position (RG-NOT-09) reste juste.
const frequenceAncienneMax = 30

// frequenceAdmise : fréquence enregistrée pour une demande : 5 minutes, ou
// 15 à 30 minutes pour une ancienne application.
func frequenceAdmise(f int) int {
	if f < 15 {
		return frequenceAutomatique
	}
	return min(f, frequenceAncienneMax)
}

// frequencesSecondes : fréquences au choix du navigateur (RG-NAV-05,
// RG-PRM-12, D-372) ; 5 minutes par défaut.
var frequencesSecondes = []int{30, 60, 120, 300}

const frequenceSecondesParDefaut = 300

func errFrequence() error {
	return errInvalide("Fréquence des positions automatiques : 30 secondes, 1 minute, 2 minutes ou 5 minutes.")
}

// frequenceSecondesValide : une des fréquences de RG-NAV-05.
func frequenceSecondesValide(s int) bool { return slices.Contains(frequencesSecondes, s) }

// minutesDe : fréquence en minutes pour les anciennes applications, qui
// ne lisent que frequenceMinutes : une minute au moins.
func minutesDe(secondes int) int { return max(1, (secondes+59)/60) }

type smsParTypeJSON struct {
	Debut                 *bool `json:"debut"`
	PositionsAutomatiques *bool `json:"positionsAutomatiques"`
	PositionsManuelles    *bool `json:"positionsManuelles"`
	Notes                 *bool `json:"notes"`
	Photos                *bool `json:"photos"`
	NotesVocales          *bool `json:"notesVocales"`
	Incidents             *bool `json:"incidents"` // RG-JRN-11, D-154
	Fin                   *bool `json:"fin"`
	// ToutVaBien : SMS aux amis à chaque « Tout va bien » d'une sortie de
	// Roadlink (lot 23) ; absent tant que jamais réglé.
	ToutVaBien *bool `json:"toutVaBien,omitempty"`
}

type parametresJSON struct {
	Version            int            `json:"version"`
	SmsActifs          *bool          `json:"smsActifs"`
	SmsParType         smsParTypeJSON `json:"smsParType"`
	PhotoEnMms         *bool          `json:"photoEnMms"`
	FrequenceParDefaut *int           `json:"frequenceParDefaut"`
	// FrequenceSecondes : fréquence par défaut des positions automatiques
	// (RG-PRM-12, D-372) : 30, 60, 120 ou 300.
	FrequenceSecondes int        `json:"frequenceSecondes"`
	Mignon            bool       `json:"mignon"` // RG-NAV-77, coché par défaut
	ModifieLe         *time.Time `json:"modifieLe,omitempty"`
	FondEcranVersion  string     `json:"fondEcranVersion,omitempty"` // RG-PRM-08 : change avec l'image, absent sans image
	// Réglages de « Mes sorties » de Roadlink (lot 23), tous facultatifs et
	// absents tant que jamais réglés ; sans effet pour NautiLink.
	LienParAventure             *bool `json:"lienParAventure,omitempty"`             // lien de chaque nouvelle aventure
	RappelArret                 *bool `json:"rappelArret,omitempty"`                 // rappel d'arrêt
	Veille                      *bool `json:"veille,omitempty"`                      // veille
	DelaiEnPauseMinutes         *int  `json:"delaiEnPauseMinutes,omitempty"`         // délai de « En pause »
	DureeToutVaBienEnTeteHeures *int  `json:"dureeToutVaBienEnTeteHeures,omitempty"` // durée du « Tout va bien » en tête
}

// Valeurs admises des réglages de « Mes sorties » (lot 23).
var (
	delaisEnPauseMinutes   = []int{15, 30, 45, 60, 120}
	dureesToutVaBienHeures = []int{1, 2, 4, 8, 12}
)

func (p *parametresJSON) types() map[string]**bool {
	t := &p.SmsParType
	return map[string]**bool{"debut": &t.Debut, "positionsAutomatiques": &t.PositionsAutomatiques,
		"positionsManuelles": &t.PositionsManuelles, "notes": &t.Notes, "photos": &t.Photos,
		"notesVocales": &t.NotesVocales, "incidents": &t.Incidents, "fin": &t.Fin, "toutVaBien": &t.ToutVaBien}
}

func (a *app) parametres(ctx context.Context, utilisateur string) (parametresJSON, error) {
	p := parametresJSON{Mignon: true}
	t := &p.SmsParType
	err := a.b.pool.QueryRow(ctx, `SELECT version, sms_actifs, sms_debut, sms_positions_automatiques, sms_positions_manuelles,
		sms_notes, sms_photos, sms_notes_vocales, sms_fin, photo_en_mms, frequence_par_defaut, modifie_le, sms_incidents,
		coalesce(frequence_secondes_defaut, $2), sms_tout_va_bien, lien_par_aventure, rappel_arret, veille,
		delai_en_pause_minutes, duree_tout_va_bien_heures,
		coalesce(mignon, true)
		FROM parametres WHERE utilisateur_id = $1`, utilisateur, frequenceSecondesParDefaut).Scan(&p.Version, &p.SmsActifs, &t.Debut,
		&t.PositionsAutomatiques, &t.PositionsManuelles, &t.Notes, &t.Photos, &t.NotesVocales, &t.Fin,
		&p.PhotoEnMms, &p.FrequenceParDefaut, &p.ModifieLe, &t.Incidents, &p.FrequenceSecondes,
		&t.ToutVaBien, &p.LienParAventure, &p.RappelArret, &p.Veille, &p.DelaiEnPauseMinutes, &p.DureeToutVaBienEnTeteHeures, &p.Mignon)
	// MMS interdits par le serveur (D-388) : toujours rendu décoché.
	non := false
	p.PhotoEnMms = &non
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	// Fréquence par défaut : 5 minutes pour tous, plus de choix dans
	// « Paramètres » (RG-PRM-12, D-409).
	p.FrequenceSecondes = frequenceSecondesParDefaut
	if err != nil {
		return p, err
	}
	p.FondEcranVersion, err = a.versionFond(ctx, utilisateur)
	return p, err
}

// mignonCoche : case « Mignon » du compte (RG-NAV-77), cochée tant qu'elle
// n'a pas été décochée ; lue seule pour chaque page du Web.
func (a *app) mignonCoche(ctx context.Context, utilisateur string) bool {
	oui := true
	err := a.b.pool.QueryRow(ctx, "SELECT coalesce(mignon, true) FROM parametres WHERE utilisateur_id = $1", utilisateur).Scan(&oui)
	return err != nil || oui
}

// modifierParametres : depuis l'application mobile ou le Web ; seuls les
// champs présents changent, la dernière modification reçue l'emporte, champ
// par champ, sans refus (RG-COM-04). Ces réglages ne touchent jamais aux SMS
// SOS (RG-SOS-14).
func (a *app) modifierParametres(ctx context.Context, utilisateur string, c champs) (parametresJSON, error) {
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return parametresJSON{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "INSERT INTO parametres (utilisateur_id) VALUES ($1) ON CONFLICT DO NOTHING", utilisateur); err != nil {
		return parametresJSON{}, err
	}
	if _, err := tx.Exec(ctx, "SELECT 1 FROM parametres WHERE utilisateur_id = $1 FOR UPDATE", utilisateur); err != nil {
		return parametresJSON{}, err
	}
	p, err := a.parametres(ctx, utilisateur)
	if err != nil {
		return p, err
	}
	if c.a("mignon") {
		if err := c.lire("mignon", &p.Mignon); err != nil {
			return p, err
		}
	}
	// photoEnMms reçu : ignoré, les MMS sont interdits (D-388).
	for nom, v := range map[string]**bool{"smsActifs": &p.SmsActifs} {
		if c.a(nom) {
			if err := c.lire(nom, v); err != nil {
				return p, err
			}
		}
	}
	if c.a("smsParType") {
		var t champs
		if err := c.lire("smsParType", &t); err != nil {
			return p, err
		}
		for nom, v := range p.types() {
			if t.a(nom) {
				if err := t.lire(nom, v); err != nil {
					return p, err
				}
			}
		}
	}
	for nom, v := range map[string]**bool{"lienParAventure": &p.LienParAventure, "rappelArret": &p.RappelArret, "veille": &p.Veille} {
		if c.a(nom) {
			if err := c.lire(nom, v); err != nil {
				return p, err
			}
		}
	}
	for nom, r := range map[string]struct {
		v       **int
		admises []int
	}{"delaiEnPauseMinutes": {&p.DelaiEnPauseMinutes, delaisEnPauseMinutes},
		"dureeToutVaBienEnTeteHeures": {&p.DureeToutVaBienEnTeteHeures, dureesToutVaBienHeures}} {
		if c.a(nom) {
			if err := c.lire(nom, r.v); err != nil {
				return p, err
			}
			if *r.v != nil && !slices.Contains(r.admises, **r.v) {
				return p, errInvalide("Champ « " + nom + " » : valeur non admise.")
			}
		}
	}
	// frequenceParDefaut, en minutes, d'une ancienne application : ignorée
	// (D-342). frequenceSecondes d'une application d'avant D-409 : ignorée
	// aussi, la fréquence par défaut est 5 minutes pour tous (RG-PRM-12) ;
	// elle se change pour une navigation dans « Paramètres navigation ».
	f := frequenceAutomatique
	p.FrequenceParDefaut = &f
	p.FrequenceSecondes = frequenceSecondesParDefaut
	t := &p.SmsParType
	if _, err := tx.Exec(ctx, `UPDATE parametres SET sms_actifs = $2, sms_debut = $3, sms_positions_automatiques = $4,
		sms_positions_manuelles = $5, sms_notes = $6, sms_photos = $7, sms_notes_vocales = $8, sms_fin = $9,
		photo_en_mms = $10, frequence_par_defaut = $11, sms_incidents = $12, frequence_secondes_defaut = $13,
		version = version + 1, modifie_le = now()
		WHERE utilisateur_id = $1`, utilisateur, p.SmsActifs, t.Debut, t.PositionsAutomatiques, t.PositionsManuelles,
		t.Notes, t.Photos, t.NotesVocales, t.Fin, p.PhotoEnMms, p.FrequenceParDefaut, t.Incidents, p.FrequenceSecondes); err != nil {
		return p, err
	}
	if _, err := tx.Exec(ctx, `UPDATE parametres SET sms_tout_va_bien = $2, lien_par_aventure = $3, rappel_arret = $4, veille = $5,
		delai_en_pause_minutes = $6, duree_tout_va_bien_heures = $7, mignon = $8 WHERE utilisateur_id = $1`, utilisateur, t.ToutVaBien,
		p.LienParAventure, p.RappelArret, p.Veille, p.DelaiEnPauseMinutes, p.DureeToutVaBienEnTeteHeures, p.Mignon); err != nil {
		return p, err
	}
	if err := tx.Commit(ctx); err != nil {
		return p, err
	}
	return a.parametres(ctx, utilisateur)
}

func (a *app) routesParametres(mux *http.ServeMux, v string) {
	mux.HandleFunc("GET "+v+"/parametres", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		p, err := a.parametres(r.Context(), s.utilisateur)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, p)
		return nil
	}))
	mux.HandleFunc("PATCH "+v+"/parametres", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		p, err := a.modifierParametres(r.Context(), s.utilisateur, c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, p)
		return nil
	}))
}
