package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Navigations, positions et journal de bord (TODO-4.5) : RG-NAV-01 à
// RG-NAV-22, RG-JRN-01 à RG-JRN-08, RG-GPS-04, RG-CPT-05, RG-BAT-03,
// RG-PAR-06 à RG-PAR-09. File d'attente et doublons : 08-architecture.md §5
// (RG-COM-05, D-110) : identifiants tirés par le téléphone, envois
// rejouables sans doublon.

type positionJSON struct {
	Latitude         float64   `json:"latitude"`
	Longitude        float64   `json:"longitude"`
	PrecisionMetres  *float64  `json:"precisionMetres,omitempty"`
	HeureAcquisition time.Time `json:"heureAcquisition"`
	// ChoisieSurCarte : position choisie sur la carte de l'Application
	// web, faute de position du navigateur Internet (RG-WEB-05, D-212).
	ChoisieSurCarte bool `json:"choisieSurCarte,omitempty"`
	// VitesseNoeuds, RouteDegres : vitesse et route au fond données par le
	// GPS à l'acquisition (RG-NAV-51, D-371) ; absentes si le GPS ne les
	// donne pas.
	VitesseNoeuds *float64 `json:"vitesseNoeuds,omitempty"`
	RouteDegres   *float64 `json:"routeDegres,omitempty"`
	// VitesseMetresSeconde : vitesse envoyée en m/s par les applications
	// 0.6.26 et 0.6.27 ; changée en nœuds à la réception, jamais renvoyée.
	VitesseMetresSeconde *float64 `json:"vitesseMetresSeconde,omitempty"`
	// AltitudeMetres : altitude donnée par le GPS (Fil de Route, ajout A9 de
	// l'API commune) ; absente si le GPS ne la donne pas ou pour NautiLink.
	AltitudeMetres *float64 `json:"altitudeMetres,omitempty"`
}

func (p *positionJSON) valider() error {
	if p == nil {
		return nil
	}
	if p.Latitude < -90 || p.Latitude > 90 || p.Longitude < -180 || p.Longitude > 180 ||
		math.IsNaN(p.Latitude) || math.IsNaN(p.Longitude) {
		return errInvalide("Position invalide.")
	}
	if p.HeureAcquisition.IsZero() {
		return errInvalide("Heure d'acquisition de la position manquante.")
	}
	// Vitesse ou route que le GPS ne donne pas (valeur négative, comme -1
	// sur iPhone) ou impossible : ignorée, la position est gardée.
	if v := p.VitesseMetresSeconde; v != nil && p.VitesseNoeuds == nil {
		n := *v * 3600 / 1852
		p.VitesseNoeuds = &n
	}
	p.VitesseMetresSeconde = nil
	if v := p.VitesseNoeuds; v != nil && (math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 || *v > 100) {
		p.VitesseNoeuds = nil
	}
	if r := p.RouteDegres; r != nil && (math.IsNaN(*r) || math.IsInf(*r, 0) || *r < 0 || *r >= 360) {
		p.RouteDegres = nil
	}
	if a := p.AltitudeMetres; a != nil && (math.IsNaN(*a) || math.IsInf(*a, 0) || *a < -500 || *a > 9000) {
		p.AltitudeMetres = nil
	}
	return nil
}

type lieuJSON struct {
	Nom      *string       `json:"nom"`
	Position *positionJSON `json:"position"`
}

type destinationJSON struct {
	Texte    string        `json:"texte,omitempty"`
	Position *positionJSON `json:"position,omitempty"`
}

type fichierJSON struct {
	TypeMedia     string `json:"typeMedia"`
	TailleOctets  *int   `json:"tailleOctets,omitempty"`
	DureeSecondes *int   `json:"dureeSecondes,omitempty"`
	Recu          bool   `json:"recu"`
	Efface        bool   `json:"efface,omitempty"` // effacé du serveur (RG-ECO-14)
}

type evenementJSON struct {
	ID               string        `json:"id"`
	Type             string        `json:"type"`
	HeureAcquisition time.Time     `json:"heureAcquisition"`
	NumeroOrdre      *int          `json:"numeroOrdre,omitempty"`
	Position         *positionJSON `json:"position,omitempty"`
	GpsDisponible    *bool         `json:"gpsDisponible,omitempty"`
	Lieu             *string       `json:"lieu"`
	Texte            *string       `json:"texte"`
	Fichier          *fichierJSON  `json:"fichier"`
	Origine          string        `json:"origine,omitempty"`
	Masque           bool          `json:"masque"`
	RecuLe           time.Time     `json:"recuLe"`
	// EnRetard : position reçue plus de 10 minutes après son acquisition
	// (RG-NAV-59), pour dessiner les trous de réseau ; écrit par le serveur.
	EnRetard    bool    `json:"enRetard,omitempty"`
	AlerteSosID *string `json:"alerteSosId"`
	// Etat : « Moteur », « Voilure » ou « Vent » d'un événement
	// « parametres » (RG-NAV-53, D-372) ; écrit par le serveur.
	Etat *etatPolaireJSON `json:"etat,omitempty"`
	// Vent : vent de Météo-France relevé par le serveur pour une position
	// automatique (RG-NAV-55) ; jamais lu dans un envoi du téléphone.
	Vent *ventJSON `json:"vent,omitempty"`
	// MeteoTerre : température à 2 m et pluie de l'heure relevées par le
	// serveur pour une position d'une sortie de Roadlink (lot 23) ; jamais
	// lue dans un envoi du téléphone.
	MeteoTerre *meteoTerreJSON `json:"meteoTerre,omitempty"`
	// AuteurID, Auteur : participant qui a écrit la ligne dans une aventure à
	// plusieurs (RG-GRP-02) ; absents pour le navigateur ; écrits par le serveur.
	AuteurID *string `json:"auteurId,omitempty"`
	Auteur   *string `json:"auteur,omitempty"`
}

// empreinte : contenu envoyé par le téléphone, pour reconnaître un renvoi
// (même contenu : rien de créé) d'un envoi différent sous le même
// identifiant (409 evenement_different).
func (e evenementJSON) empreinte(navigation string) []byte {
	contenu := struct {
		N, T  string
		H     time.Time
		O     *int
		P     *positionJSON
		G     *bool
		X     *string
		F     *fichierJSON
		Or, S string
	}{N: navigation, T: e.Type, H: e.HeureAcquisition.UTC(), O: e.NumeroOrdre, G: e.GpsDisponible, X: e.Texte, Or: e.Origine}
	if e.Position != nil {
		p := *e.Position
		p.HeureAcquisition = p.HeureAcquisition.UTC()
		contenu.P = &p
	}
	if e.Fichier != nil {
		contenu.F = &fichierJSON{TypeMedia: e.Fichier.TypeMedia, TailleOctets: e.Fichier.TailleOctets, DureeSecondes: e.Fichier.DureeSecondes}
	}
	if e.AlerteSosID != nil {
		contenu.S = *e.AlerteSosID
	}
	b, _ := json.Marshal(contenu)
	h := sha256.Sum256(b)
	return h[:]
}

const (
	tailleFichierMax = 5 << 20 // photo d'environ 1 Mo (RG-JRN-08), note vocale d'une minute (RG-JRN-04)
	photosMax        = 20      // RG-JRN-08
	dureeVocaleMax   = 60      // secondes, RG-JRN-04
)

// validerEvenement : type permis, heure, position, fichier annoncé.
func validerEvenement(e *evenementJSON, types ...string) error {
	if !estUUID(e.ID) {
		return errInvalide("Identifiant d'événement invalide.")
	}
	if !slices.Contains(types, e.Type) {
		return errInvalide("Type d'événement invalide ici : " + strings.Join(types, ", ") + ".")
	}
	if e.HeureAcquisition.IsZero() {
		return errInvalide("Heure d'acquisition manquante.")
	}
	if err := e.Position.valider(); err != nil {
		return err
	}
	if e.Origine != "" && e.Origine != "android" && e.Origine != "ios" && e.Origine != "web" {
		return errInvalide("Origine invalide : android, ios ou web.")
	}
	e.Texte = texteOuNul(e.Texte)
	switch e.Type {
	case "photo":
		if e.Fichier == nil || e.Fichier.TypeMedia != "image/jpeg" {
			return errInvalide("Une photo est un fichier image/jpeg.")
		}
	case "note_vocale":
		if e.Fichier == nil || e.Fichier.TypeMedia != "audio/mp4" {
			return errInvalide("Une note vocale est un fichier audio/mp4.")
		}
	case "ajout":
		if e.Fichier != nil && e.Fichier.TypeMedia != "image/jpeg" && e.Fichier.TypeMedia != "audio/mp4" {
			return errInvalide("Fichier image/jpeg ou audio/mp4.")
		}
	case "incident":
		// Incident ou avarie (RG-JRN-11, D-154) : texte facultatif, une
		// photo ou une note vocale facultative (une pièce jointe, D-165).
		if e.Fichier != nil && e.Fichier.TypeMedia != "image/jpeg" && e.Fichier.TypeMedia != "audio/mp4" {
			return errInvalide("Fichier image/jpeg ou audio/mp4.")
		}
	default:
		e.Fichier = nil
	}
	if e.Fichier != nil && e.Fichier.TypeMedia == "audio/mp4" && e.Fichier.DureeSecondes != nil && *e.Fichier.DureeSecondes > dureeVocaleMax {
		return &erreurAPI{http.StatusUnprocessableEntity, "note_vocale_trop_longue", "Une note vocale dure 1 minute au plus.", 0}
	}
	return nil
}

func estPhoto(e evenementJSON) bool {
	return e.Fichier != nil && e.Fichier.TypeMedia == "image/jpeg"
}

// ------------------------------------------------------------------ navigation en base

type navLigne struct {
	id, navigateur, bateau, appareil, nom string
	destination                           *destinationJSON
	frequence, personnes, version         int
	frequenceSecondes                     int // RG-NAV-05, D-372 ; celle en minutes × 60 avant
	parametres                            []byte
	alertees                              []string
	debutEnr                              time.Time
	finEnr                                *time.Time
	debut                                 time.Time
	fin                                   *time.Time
	meteoDepart, meteoArrivee             []byte
	epuise, cloture, supprimee            *time.Time
	empreinte                             []byte
	decalage                              *int
	chef                                  *string       // chef de bord saisi ; nul : le navigateur (RG-NAV-36)
	numero                                int           // numéro de la navigation pour son bateau (RG-NAV-40)
	casesAmis                             []caseAmiJSON // cases de l'écran de démarrage (RG-NAV-25) ; nulles avant TODO-4.26
	jetonPublic                           *string       // lien public (RG-PAR-15) ; nul : pas de lien
	longueProchaine, longueQuestion       *time.Time    // navigation longue (RG-NAV-85, navigation_longue.go)
}

const colonnesNav = `id, navigateur_id, bateau_id, coalesce(appareil_id::text, ''), nom, destination, frequence_minutes, parametres,
	personnes_a_bord, personnes_alertees::text[], debut_enregistre, fin_enregistree, debut, fin, meteo_depart, meteo_arrivee,
	epuise_le, cloture_automatique_le, supprimee_le, empreinte, version, decalage_minutes, chef_de_bord, numero, cases_amis, jeton_public,
	coalesce(frequence_secondes, frequence_minutes * 60), longue_prochaine_le, longue_question_le`

func lireNav(l pgx.Row) (navLigne, error) {
	var n navLigne
	err := l.Scan(&n.id, &n.navigateur, &n.bateau, &n.appareil, &n.nom, &n.destination, &n.frequence, &n.parametres,
		&n.personnes, &n.alertees, &n.debutEnr, &n.finEnr, &n.debut, &n.fin, &n.meteoDepart, &n.meteoArrivee,
		&n.epuise, &n.cloture, &n.supprimee, &n.empreinte, &n.version, &n.decalage, &n.chef, &n.numero, &n.casesAmis, &n.jetonPublic,
		&n.frequenceSecondes, &n.longueProchaine, &n.longueQuestion)
	if err == nil {
		n.jetonPublic, err = dechiffrerNul(n.jetonPublic) // D-437
	}
	return n, err
}

func (n navLigne) enCours() bool { return n.finEnr == nil }

// masque : événement hors de la plage affichée, après un changement
// d'heures (RG-NAV-22) ; il est gardé mais masqué du tracé.
func (n navLigne) masque(heure time.Time) bool {
	return heure.Before(n.debut) || (n.fin != nil && heure.After(*n.fin))
}

// lecteur : pool ou transaction.
type lecteur interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (a *app) navigation(ctx context.Context, q lecteur, id string) (navLigne, error) {
	if !estUUID(id) {
		return navLigne{}, errIntrouvable()
	}
	return lireNav(q.QueryRow(ctx, "SELECT "+colonnesNav+" FROM navigations WHERE id = $1", id))
}

// conditionAmi : la navigation n (alias) est visible de l'ami $1 :
// accès de périmètre navigateur, ou de périmètre navigation sur elle
// (RG-PAR-02), sans retrait de cette navigation (RG-PAR-06), hors corbeille
// (RG-NAV-20). Périmètre navigateur : toutes ses navigations, y compris
// celles terminées avant l'accès (RG-PAR-09, D-111).
const conditionAmi = `n.supprimee_le IS NULL AND n.navigateur_id <> $1
	AND EXISTS (SELECT 1 FROM acces ac WHERE ac.ami_id = $1 AND ac.navigateur_id = n.navigateur_id
		AND (ac.perimetre = 'navigateur' OR ac.navigation_id = n.id))
	AND NOT EXISTS (SELECT 1 FROM retraits_navigation r WHERE r.navigation_id = n.id AND r.ami_id = $1)`

// voisines : navigations précédente et suivante de [n] sur le même bateau,
// parmi celles que l'utilisateur voit dans son log de nav (les siennes hors
// corbeille, celles qu'il suit), dans l'ordre de leur début (RG-WEB-13,
// D-202) ; vides en bout de log et pour une navigation de la corbeille.
func (a *app) voisines(ctx context.Context, utilisateur string, n navLigne) (precedente, suivante string, err error) {
	if n.supprimee != nil {
		return "", "", nil
	}
	visible := "((n.navigateur_id = $1 AND n.supprimee_le IS NULL) OR (" + conditionAmi + ")) AND n.bateau_id = $2 AND n.id <> $3"
	for _, c := range []struct {
		cible *string
		sens  string
	}{{&precedente, "(n.debut, n.id) < ($4, $3) ORDER BY n.debut DESC, n.id DESC"},
		{&suivante, "(n.debut, n.id) > ($4, $3) ORDER BY n.debut, n.id"}} {
		err = a.b.pool.QueryRow(ctx, "SELECT n.id::text FROM navigations n WHERE "+visible+" AND "+c.sens+" LIMIT 1",
			utilisateur, n.bateau, n.id, n.debut).Scan(c.cible)
		if errors.Is(err, pgx.ErrNoRows) {
			err = nil
		}
		if err != nil {
			return "", "", err
		}
	}
	return precedente, suivante, nil
}

// navigationVue : la navigation et le rôle de l'utilisateur ; introuvable
// sans accès (le serveur ne distingue pas les deux).
func (a *app) navigationVue(ctx context.Context, utilisateur, id string) (navLigne, string, error) {
	n, err := a.navigation(ctx, a.b.pool, id)
	if err != nil {
		return n, "", err
	}
	if n.navigateur == utilisateur {
		return n, "navigateur", nil
	}
	var ok bool
	if err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM navigations n WHERE n.id = $2 AND "+conditionAmi+")",
		utilisateur, id).Scan(&ok); err != nil {
		return n, "", err
	}
	if !ok && n.supprimee == nil { // participant d'une aventure à plusieurs : lit comme un ami (RG-GRP-01)
		if ok, err = a.estParticipant(ctx, utilisateur, id); err != nil {
			return n, "", err
		}
	}
	if !ok {
		return n, "", errIntrouvable()
	}
	return n, "ami", nil
}

// navigationDuNavigateur : modifications réservées au navigateur ; un
// ami est en lecture seule (RG-PAR-07, RG-PAR-08).
func (a *app) navigationDuNavigateur(ctx context.Context, utilisateur, id string) (navLigne, error) {
	n, role, err := a.navigationVue(ctx, utilisateur, id)
	if err == nil && role != "navigateur" {
		err = errInterdit("interdit", "Seul le navigateur modifie sa navigation.")
	}
	return n, err
}

// perimetreValide : périmètre d'un accès ; pour le périmètre navigation, la
// navigation doit être une navigation du navigateur (RG-PAR-02).
func (a *app) perimetreValide(ctx context.Context, navigateur string, perimetre, navigation *string) error {
	if err := validerPerimetre(perimetre, navigation); err != nil {
		return err
	}
	if *perimetre != "navigation" {
		return nil
	}
	var ok bool
	if err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM navigations WHERE id = $1 AND navigateur_id = $2)",
		*navigation, navigateur).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return errInvalide("Cette navigation n'est pas l'une des vôtres.")
	}
	return nil
}

// ------------------------------------------------------------------ présentation

type resumeBateau struct {
	ID  string `json:"id"`
	Nom string `json:"nom"`
}

type navigationJSON struct {
	ID                        string           `json:"id"`
	Nom                       string           `json:"nom"`
	Numero                    int              `json:"numero,omitempty"` // RG-NAV-40
	Role                      string           `json:"role"`
	Etat                      string           `json:"etat"`
	Bateau                    resumeBateau     `json:"bateau"`
	NomNavigateur             string           `json:"nomNavigateur,omitempty"` // titre du log de nav (D-250)
	Debut                     time.Time        `json:"debut"`
	Fin                       *time.Time       `json:"fin"`
	LieuDepart                *lieuJSON        `json:"lieuDepart"`
	LieuArrivee               *lieuJSON        `json:"lieuArrivee"`
	DureeMinutes              int              `json:"dureeMinutes"`
	DistanceMetres            float64          `json:"distanceMetres"`
	DernierePosition          *lieuJSON        `json:"dernierePosition"`
	MeteoMarine               string           `json:"meteoMarine"` // RG-NAV-37
	SupprimeeDefinitivementLe *time.Time       `json:"supprimeeDefinitivementLe,omitempty"`
	Version                   int              `json:"version,omitempty"`
	Navigateur                *personneJSON    `json:"navigateur,omitempty"`
	ChefDeBord                string           `json:"chefDeBord,omitempty"`
	Destination               *destinationJSON `json:"destination,omitempty"`
	DebutEnregistre           *time.Time       `json:"debutEnregistre,omitempty"`
	FinEnregistree            *time.Time       `json:"finEnregistree,omitempty"`
	FrequenceMinutes          int              `json:"frequenceMinutes,omitempty"`
	FrequenceSecondes         int              `json:"frequenceSecondes,omitempty"` // RG-NAV-05, D-372
	PersonnesABord            int              `json:"personnesABord,omitempty"`
	MeteoDepart               json.RawMessage  `json:"meteoDepart,omitempty"`
	MeteoArrivee              json.RawMessage  `json:"meteoArrivee,omitempty"`
	DerniereMeteoTerre        json.RawMessage  `json:"derniereMeteoTerre,omitempty"` // lot 23 : dernière météo de terre d'une sortie
	DernierVent               json.RawMessage  `json:"dernierVent,omitempty"`        // RG-NAV-55, RG-NAV-56 : vent de la dernière position
	ClotureAutomatiqueLe      *time.Time       `json:"clotureAutomatiqueLe,omitempty"`
	ArretSansReponse          bool             `json:"arretSansReponse,omitempty"` // RG-NAV-87
	// NavigationLongue : question « Est-ce une navigation longue ? »
	// (RG-NAV-85), navigation en cours, pour son navigateur.
	NavigationLongue   *navigationLongueJSON `json:"navigationLongue,omitempty"`
	Fiche              *bateauJSON           `json:"fiche,omitempty"`
	AppareilID         string                `json:"appareilId,omitempty"`         // téléphone qui l'a démarrée (RG-NAV-39), pour son navigateur
	TelephonesRejoints []string              `json:"telephonesRejoints,omitempty"` // téléphones qui l'ont rejointe (RG-NAV-39)
	Amis               []amiJSON             `json:"amis,omitempty"`               // RG-PAR-08, D-186
	CasesAmis          []caseAmiJSON         `json:"casesAmis,omitempty"`          // cases de l'écran de démarrage (RG-NAV-25), pour son navigateur
	AdressePage        string                `json:"adressePage,omitempty"`
	LienPublic         string                `json:"lienPublic,omitempty"`    // lien public valable (RG-PAR-15), pour son navigateur
	SmsParServeur      bool                  `json:"smsParServeur,omitempty"` // le serveur envoie le début et la fin par SMS (RG-SMS-11, D-350), pour son navigateur
	PrecedenteID       string                `json:"precedenteId,omitempty"`  // navigation précédente du même bateau (RG-WEB-13), dans le détail
	SuivanteID         string                `json:"suivanteId,omitempty"`    // navigation suivante du même bateau (RG-WEB-13), dans le détail
	decalage           *int                  // fuseau du téléphone au début (RG-PRM-07), pour l'affichage Web
	destinationTexte   string                // destination en texte, pour le log de nav de l'Application web (D-156)
}

const dureeCorbeille = 30 * 24 * time.Hour // RG-NAV-20

// distance : formule de haversine, en mètres.
func distance(p, q positionJSON) float64 {
	const r = 6_371_000.0
	rad := math.Pi / 180
	dLat := (q.Latitude - p.Latitude) * rad
	dLon := (q.Longitude - p.Longitude) * rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(p.Latitude*rad)*math.Cos(q.Latitude*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * r * math.Asin(math.Sqrt(h))
}

// resumer : résumé d'une navigation (RG-NAV-16) : lieux de départ et
// d'arrivée (première et dernière position non masquées), durée, distance
// (somme des distances entre positions successives, D-35).
func (a *app) resumer(ctx context.Context, n navLigne, role string) (navigationJSON, error) {
	r := navigationJSON{ID: n.id, Nom: n.nom, Numero: n.numero, Role: role, Debut: n.debut, Fin: n.fin, decalage: n.decalage}
	if role == "navigateur" {
		r.AppareilID = n.appareil // RG-NAV-33, RG-NAV-39 : reprise par ce téléphone, ou rejoindre
	}
	r.Destination = n.destination // log de nav de l'application mobile (TODO-5.17)
	if n.destination != nil {
		r.destinationTexte = n.destination.Texte
	}
	switch {
	case n.supprimee != nil:
		r.Etat = "corbeille"
		fin := n.supprimee.Add(dureeCorbeille)
		r.SupprimeeDefinitivementLe = &fin
	case n.enCours():
		r.Etat = "en_cours"
	default:
		r.Etat = "terminee"
	}
	r.Bateau.ID = n.bateau
	if err := a.b.pool.QueryRow(ctx, "SELECT b.nom, coalesce(u.nom, '') FROM bateaux b LEFT JOIN utilisateurs u ON u.id = $2 WHERE b.id = $1",
		n.bateau, n.navigateur).Scan(&r.Bateau.Nom, &r.NomNavigateur); err != nil {
		return r, err
	}
	fin := a.maintenant()
	if n.fin != nil {
		fin = *n.fin
	}
	r.DureeMinutes = max(0, int(fin.Sub(n.debut).Minutes()))
	lignes, err := a.b.pool.Query(ctx, `SELECT heure_acquisition, latitude, longitude, precision_metres, heure_position, lieu
		FROM evenements WHERE navigation_id = $1 AND latitude IS NOT NULL AND supprime_le IS NULL
		ORDER BY heure_acquisition, numero_ordre NULLS LAST`, n.id)
	if err != nil {
		return r, err
	}
	var precedente *lieuJSON
	for lignes.Next() {
		var heure time.Time
		var hp *time.Time
		l := &lieuJSON{Position: &positionJSON{}}
		if err := lignes.Scan(&heure, &l.Position.Latitude, &l.Position.Longitude, &l.Position.PrecisionMetres, &hp, &l.Nom); err != nil {
			lignes.Close()
			return r, err
		}
		if n.masque(heure) {
			continue
		}
		l.Position.HeureAcquisition = heure
		if hp != nil {
			l.Position.HeureAcquisition = *hp
		}
		if precedente == nil {
			r.LieuDepart = l
		} else {
			r.DistanceMetres += distance(*precedente.Position, *l.Position)
		}
		precedente = l
	}
	lignes.Close()
	if err := lignes.Err(); err != nil {
		return r, err
	}
	r.DistanceMetres = math.Round(r.DistanceMetres)
	r.DernierePosition = precedente
	r.MeteoMarine = lienMeteoMarine(precedente)
	if !n.enCours() {
		r.LieuArrivee = precedente
	}
	return r, nil
}

// amiJSON : ami de la page d'une navigation (RG-PAR-08, D-186) : « suit »
// quand il a un compte qui suit cette navigation ; son identifiant est alors
// celui du compte (retrait de cette navigation, RG-PAR-06), sinon celui du
// contact.
type amiJSON struct {
	personneJSON
	Suit bool `json:"suit"`
}

// detailler : page d'une navigation : fiche du bateau et une seule liste
// « amis » (RG-PAR-08, D-176, D-186) : d'abord les comptes qui suivent la
// navigation, puis les autres amis du navigateur.
func (a *app) detailler(ctx context.Context, n navLigne, role string) (navigationJSON, error) {
	r, err := a.resumer(ctx, n, role)
	if err != nil {
		return r, err
	}
	r.Version = n.version
	r.Destination = n.destination
	r.DebutEnregistre = &n.debutEnr
	r.FinEnregistree = n.finEnr
	r.FrequenceMinutes = n.frequence
	r.FrequenceSecondes = n.frequenceSecondes
	r.PersonnesABord = n.personnes
	r.MeteoDepart, r.MeteoArrivee = n.meteoDepart, n.meteoArrivee // RG-NAV-28, RG-NAV-38 : Météo-France
	if r.DernierVent, err = a.dernierVent(ctx, n.id); err != nil {
		return r, err
	}
	if r.DerniereMeteoTerre, err = a.derniereMeteoTerre(ctx, n.id); err != nil {
		return r, err
	}
	r.ClotureAutomatiqueLe, r.ArretSansReponse = n.cloture, n.arretSansReponse()
	var p personneJSON
	if err := a.b.pool.QueryRow(ctx, "SELECT id, nom, telephone, email FROM utilisateurs WHERE id = $1", n.navigateur).
		Scan(&p.ID, &p.Nom, &p.Telephone, &p.Email); err != nil {
		return r, err
	}
	r.Navigateur = &p
	r.ChefDeBord = chefDeBord(n, p.Nom)
	b, err := lireBateau(a.b.pool.QueryRow(ctx, "SELECT "+colonnesBateau+" FROM bateaux WHERE id = $1", n.bateau))
	if err != nil {
		return r, err
	}
	if role != "navigateur" {
	}
	r.Fiche = &b
	if role == "navigateur" {
		if r.TelephonesRejoints, err = a.telephonesRejoints(ctx, n.id); err != nil {
			return r, err
		}
		r.CasesAmis = n.casesAmis // RG-NAV-25 : pour le navigateur seul
		r.NavigationLongue = n.navigationLongue()
		r.LienPublic = a.lienPublicValable(n)
		// RG-SMS-12, D-350 : le téléphone sans permission n'ouvre pas les
		// SMS de début et de fin que le serveur envoie (RG-SMS-15).
		if a.octopushConfigure() {
			if r.SmsParServeur, err = a.compteValide(ctx, n.navigateur); err != nil {
				return r, err
			}
			if r.SmsParServeur { // et avec un abonnement (RG-ECO-15)
				if r.SmsParServeur, err = a.abonne(ctx, n.navigateur); err != nil {
					return r, err
				}
			}
		}
	}
	if role != "navigateur" {
		return r, nil // RG-PAR-08, D-431 : la liste « Amis » au navigateur seul
	}
	amis, err := a.amisQuiSuivent(ctx, n)
	if err != nil {
		return r, err
	}
	var suivent []string
	for _, s := range amis {
		suivent = append(suivent, s.ID)
		r.Amis = append(r.Amis, amiJSON{personneJSON: s, Suit: true})
	}
	lignes, err := a.b.pool.Query(ctx, `SELECT id, nom, telephone, email FROM contacts
		WHERE navigateur_id = $1 AND supprime_le IS NULL
		AND (utilisateur_id IS NULL OR NOT utilisateur_id::text = ANY($2::text[])) ORDER BY nom`, n.navigateur, suivent)
	if err != nil {
		return r, err
	}
	autres, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (amiJSON, error) {
		var p amiJSON
		err := l.Scan(&p.ID, &p.Nom, &p.Telephone, &p.Email)
		return p, err
	})
	r.Amis = append(r.Amis, autres...)
	return r, err
}

// chefDeBord : chef de bord saisi, sinon le nom du navigateur (RG-NAV-36).
// NavigateurAffiche : la ligne « Navigateur » des informations (page de la
// navigation, PDF) n'est donnée que si le chef de bord est quelqu'un
// d'autre : le navigateur chef de bord n'est nommé qu'une fois, comme chef de
// bord (RG-WEB-12, D-202).
func (n navigationJSON) NavigateurAffiche() bool {
	return n.Navigateur != nil && !strings.EqualFold(strings.TrimSpace(n.ChefDeBord), strings.TrimSpace(n.Navigateur.Nom))
}

func chefDeBord(n navLigne, navigateur string) string {
	if n.chef != nil {
		return *n.chef
	}
	return navigateur
}

// texteChef : chef de bord saisi ; vide : nul, c'est-à-dire le navigateur.
func texteChef(c *string) (*string, error) {
	if c == nil {
		return nil, nil
	}
	t := strings.TrimSpace(*c)
	if t == "" {
		return nil, nil
	}
	if len([]rune(t)) > 200 {
		return nil, errInvalide("Chef de bord : 200 caractères au plus.")
	}
	return &t, nil
}

// amisQuiSuivent : comptes ayant accès à la navigation (RG-PAR-02, RG-PAR-06).
func (a *app) amisQuiSuivent(ctx context.Context, n navLigne) ([]personneJSON, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT DISTINCT u.id, u.nom, u.telephone, u.email FROM acces ac
		JOIN utilisateurs u ON u.id = ac.ami_id
		WHERE ac.navigateur_id = $1 AND (ac.perimetre = 'navigateur' OR ac.navigation_id = $2)
		AND NOT EXISTS (SELECT 1 FROM retraits_navigation r WHERE r.navigation_id = $2 AND r.ami_id = u.id)
		ORDER BY u.nom, u.id`, n.navigateur, n.id)
	if err != nil {
		return nil, err
	}
	l, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (personneJSON, error) {
		var p personneJSON
		err := l.Scan(&p.ID, &p.Nom, &p.Telephone, &p.Email)
		return p, err
	})
	if l == nil {
		l = []personneJSON{}
	}
	return l, err
}

// ------------------------------------------------------------------ démarrage

type demarrageJSON struct {
	BateauID         string           `json:"bateauId"`
	AppareilID       string           `json:"appareilId"`
	Destination      *destinationJSON `json:"destination"`
	FrequenceMinutes int              `json:"frequenceMinutes"`
	// FrequenceSecondes : 30, 60, 120 ou 300 (RG-NAV-05, D-372) ; absente
	// (ancienne application) : celle en minutes.
	FrequenceSecondes int             `json:"frequenceSecondes,omitempty"`
	Parametres        json.RawMessage `json:"parametres"`
	PersonnesABord    int             `json:"personnesABord"`
	PersonnesAlertees *[]string       `json:"personnesAlertees"`
	CasesAmis         *[]caseAmiJSON  `json:"casesAmis"`
	ChefDeBord        *string         `json:"chefDeBord"`
	Debut             evenementJSON   `json:"debut"`
	// DeclareSms : le téléphone (ou la page de l'Application web ouverte
	// sur un téléphone) déclarera les SMS ordinaires qu'il envoie (PUT
	// /v1/navigations/{id}/sms) ; sans déclaration 10 minutes après, le
	// serveur les envoie (RG-SMS-12, D-313, D-411). Faux pour une ancienne
	// application : le serveur n'envoie rien pour elle ; faux pour une page
	// qui n'ouvre pas de SMS : le serveur envoie sans attendre.
	DeclareSms bool `json:"declareSms"`
	// DelaiSansPointMinutes et Veille : sorties de Roadlink seulement (API
	// commune, A4) ; ignorés pour une navigation NautiLink.
	DelaiSansPointMinutes *int  `json:"delaiSansPointMinutes,omitempty"`
	Veille                *bool `json:"veille,omitempty"`
	web                   bool  // démarrage depuis l'Application web, sans téléphone (RG-WEB-06)
}

func (d *demarrageJSON) empreinte() []byte {
	var p bytes.Buffer
	if len(d.Parametres) > 0 {
		_ = json.Compact(&p, d.Parametres)
	}
	l := []any{d.BateauID, d.AppareilID, d.Destination, d.FrequenceMinutes, p.String(),
		d.PersonnesABord, d.PersonnesAlertees, d.Debut.empreinte("")}
	if d.ChefDeBord != nil { // absent : même empreinte qu'avant le chef de bord
		l = append(l, *d.ChefDeBord)
	}
	if d.CasesAmis != nil { // absentes : même empreinte qu'avant les cases (TODO-4.26)
		l = append(l, *d.CasesAmis)
	}
	if d.FrequenceSecondes != 0 { // absente : même empreinte qu'avant D-372
		l = append(l, "s", d.FrequenceSecondes)
	}
	if d.DelaiSansPointMinutes != nil || d.Veille != nil { // absents : même empreinte qu'avant A4
		l = append(l, "v", d.DelaiSansPointMinutes, d.Veille)
	}
	b, _ := json.Marshal(l)
	h := sha256.Sum256(b)
	return h[:]
}

// errVerificationEmail : un compte dont l'adresse n'est pas vérifiée ne
// démarre pas de navigation (RG-CPT-09, D-105) ; le SOS, lui, n'est jamais
// bloqué (RG-SOS-03).
var errVerificationEmail = &erreurAPI{http.StatusForbidden, "email_non_verifie",
	"Vérifiez d'abord votre adresse e-mail : ouvrez le lien que NautiLink vous a envoyé, puis démarrez la navigation.", 0}

// demarrer : PUT /v1/navigations/{id} (RG-NAV-01 à RG-NAV-08, RG-CPT-05).
// Rend le code (201 créée, 200 déjà reçue) et la navigation.
func (a *app) demarrer(ctx context.Context, utilisateur, id string, d demarrageJSON) (int, navigationJSON, error) {
	if !estUUID(id) {
		return 0, navigationJSON{}, errInvalide("Identifiant de navigation invalide.")
	}
	if d.Debut.Type == "" {
		d.Debut.Type = "debut"
	}
	if err := validerEvenement(&d.Debut, "debut"); err != nil {
		return 0, navigationJSON{}, err
	}
	// RG-NAV-05 : le Web prend le délai réglé dans « Paramètres » ; une
	// application dit celui qu'elle suit, 5 minutes sans lui.
	if d.web {
		p, err := a.parametres(ctx, utilisateur)
		if err != nil {
			return 0, navigationJSON{}, err
		}
		d.FrequenceSecondes = p.FrequenceSecondes
	}
	if !frequenceSecondesAdmise(d.FrequenceSecondes) {
		d.FrequenceSecondes = frequenceSecondesParDefaut
	}
	d.FrequenceMinutes = minutesDe(d.FrequenceSecondes)
	if m := d.DelaiSansPointMinutes; m != nil && (*m < 15 || *m > 720 || *m%15 != 0) { // RG-SOR-02 de Roadlink
		return 0, navigationJSON{}, errInvalide("Délai sans position invalide : de 15 à 720 minutes, de quart d'heure en quart d'heure.")
	}
	if d.PersonnesABord < 1 || d.PersonnesABord > personnesABordMax { // RG-NAV-27
		return 0, navigationJSON{}, errPersonnesABord()
	}
	if d.PersonnesAlertees != nil {
		for _, c := range *d.PersonnesAlertees {
			if !estUUID(c) {
				return 0, navigationJSON{}, errInvalide("Personne alertée invalide.")
			}
		}
	}
	if err := d.normaliserCases(); err != nil {
		return 0, navigationJSON{}, err
	}
	var err error
	if d.ChefDeBord, err = texteChef(d.ChefDeBord); err != nil {
		return 0, navigationJSON{}, err
	}
	if d.Destination != nil {
		d.Destination.Texte = strings.TrimSpace(d.Destination.Texte)
		if err := d.Destination.Position.valider(); err != nil {
			return 0, navigationJSON{}, err
		}
		if d.Destination.Texte == "" && d.Destination.Position == nil {
			d.Destination = nil
		}
	}
	emp := d.empreinte()
	// Renvoi : même identifiant, même contenu → 200 sans rien créer.
	if n, err := a.navigation(ctx, a.b.pool, id); err == nil {
		if n.navigateur != utilisateur || !bytes.Equal(n.empreinte, emp) {
			return 0, navigationJSON{}, errEvenementDifferent()
		}
		r, err := a.detailler(ctx, n, "navigateur")
		return http.StatusOK, r, err
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return 0, navigationJSON{}, err
	}
	// Démarrage rejoué par le téléphone : ne recrée pas la navigation (RG-ADM-19).
	if oui, err := a.supprimeeParAdmin(ctx, id); err != nil {
		return 0, navigationJSON{}, err
	} else if oui {
		return 0, navigationJSON{}, errSupprimeeAdmin()
	}
	if ok, err := a.peutDemarrer(ctx, utilisateur, d.BateauID); err != nil {
		return 0, navigationJSON{}, err
	} else if !ok {
		return 0, navigationJSON{}, errInterdit("pas_proprietaire", "Seul le propriétaire du bateau peut démarrer une navigation avec ce bateau.")
	}
	if err := a.peutEnvoyerAuxAmis(ctx, a.b.pool, utilisateur, true, errVerificationEmail); err != nil { // RG-CPT-09, RG-CPT-20, D-397
		return 0, navigationJSON{}, err
	}
	var nomBateau string
	if err := a.b.pool.QueryRow(ctx, "SELECT nom FROM bateaux WHERE id = $1", d.BateauID).Scan(&nomBateau); err != nil {
		return 0, navigationJSON{}, err
	}
	var appareil *string // nul : navigation sans téléphone, démarrée sur le Web (RG-WEB-06)
	if !d.web {
		var enregistre bool
		if estUUID(d.AppareilID) {
			if err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM appareils WHERE id = $1 AND utilisateur_id = $2)",
				d.AppareilID, utilisateur).Scan(&enregistre); err != nil {
				return 0, navigationJSON{}, err
			}
		}
		if !enregistre {
			return 0, navigationJSON{}, errInterdit("interdit", "Ce téléphone n'est pas enregistré sur votre compte.")
		}
		appareil = &d.AppareilID
	}
	// Nom généré (RG-NAV-17, D-15), date dans le fuseau du téléphone.
	nom := nomBateau + " — " + d.Debut.HeureAcquisition.Format("2006-01-02 15:04")
	if d.Destination != nil && d.Destination.Texte != "" {
		nom = nomBateau + " — " + d.Destination.Texte
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return 0, navigationJSON{}, err
	}
	defer tx.Rollback(ctx)
	if appareil != nil {
		if err := verrouTelephone(ctx, tx, *appareil); err != nil {
			return 0, navigationJSON{}, err
		}
		if occupe, err := telephoneOccupe(ctx, tx, *appareil, id); err != nil {
			return 0, navigationJSON{}, err
		} else if occupe {
			return 0, navigationJSON{}, errTelephoneOccupe()
		}
	}
	// Numéro de la navigation pour son bateau (RG-NAV-40) : le suivant du
	// compteur du bateau, jamais réutilisé ; la ligne du bateau reste
	// verrouillée jusqu'à la fin de la transaction.
	var numero int
	if err := tx.QueryRow(ctx, `UPDATE bateaux SET navigations_numerotees = navigations_numerotees + 1 WHERE id = $1
		RETURNING navigations_numerotees`, d.BateauID).Scan(&numero); err != nil {
		return 0, navigationJSON{}, err
	}
	// Une navigation en cours par bateau au démarrage (RG-NAV-03) ; une
	// navigation rattachée par « Paramètres navigation » peut s'y ajouter
	// (RG-NAV-42) : vérifié ici, la ligne du bateau étant verrouillée.
	var occupe bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM navigations WHERE bateau_id = $1 AND fin_enregistree IS NULL)",
		d.BateauID).Scan(&occupe); err != nil {
		return 0, navigationJSON{}, err
	} else if occupe {
		return 0, navigationJSON{}, &erreurAPI{http.StatusConflict, "navigation_en_cours",
			"Une navigation est déjà en cours sur ce bateau ou sur ce téléphone.", 0}
	}
	jetonPublic := nouveauJeton()
	_, err = tx.Exec(ctx, `INSERT INTO navigations (id, navigateur_id, bateau_id, appareil_id, nom, destination, frequence_minutes,
		parametres, personnes_a_bord, personnes_alertees, debut_enregistre, debut, empreinte, decalage_minutes, chef_de_bord, numero, cases_amis,
		jeton_public, frequence_secondes, application, jeton_public_empreinte)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $11, $12, $13, $14, $15, $16,
		CASE WHEN CASE WHEN (SELECT application FROM bateaux WHERE id = $3) = 'fil_de_route'
			THEN coalesce((SELECT lien_par_aventure FROM parametres WHERE utilisateur_id = $2), (SELECT lien_public FROM utilisateurs WHERE id = $2))
			ELSE (SELECT lien_public FROM utilisateurs WHERE id = $2) END THEN $17 END, nullif($18, 0),
		(SELECT application FROM bateaux WHERE id = $3),
		CASE WHEN CASE WHEN (SELECT application FROM bateaux WHERE id = $3) = 'fil_de_route'
			THEN coalesce((SELECT lien_par_aventure FROM parametres WHERE utilisateur_id = $2), (SELECT lien_public FROM utilisateurs WHERE id = $2))
			ELSE (SELECT lien_public FROM utilisateurs WHERE id = $2) END THEN $19::bytea END)`, // application : celle du bateau (API commune, A1)
		id, utilisateur, d.BateauID, appareil, nom, d.Destination, d.FrequenceMinutes, jsonOuNul(d.Parametres),
		d.PersonnesABord, d.PersonnesAlertees, d.Debut.HeureAcquisition, emp, decalageHoraire(d.Debut.HeureAcquisition), d.ChefDeBord, numero, d.CasesAmis,
		chiffrer(jetonPublic), d.FrequenceSecondes, empreinte(jetonPublic)) // RG-PAR-15 : selon le réglage du compte ; D-437
	if estDoublon(err) {
		return 0, navigationJSON{}, &erreurAPI{http.StatusConflict, "navigation_en_cours",
			"Une navigation est déjà en cours sur ce bateau ou sur ce téléphone.", 0}
	}
	if err != nil {
		return 0, navigationJSON{}, err
	}
	if err := insererEvenement(ctx, tx, id, d.Debut); err != nil {
		return 0, navigationJSON{}, err
	}
	if err := a.insererParametresInitiaux(ctx, tx, id, utilisateur, nomBateau, d); err != nil { // RG-NAV-42
		return 0, navigationJSON{}, err
	}
	if err := a.rattacherAlertes(ctx, tx, utilisateur, id); err != nil { // RG-SOS-25
		return 0, navigationJSON{}, err
	}
	if (d.DelaiSansPointMinutes != nil || d.Veille != nil) && esFilDeRoute(ctx, tx, d.BateauID) { // A4
		if _, err := tx.Exec(ctx, "UPDATE navigations SET delai_sans_point_minutes = $2, veille = coalesce($3, true) WHERE id = $1",
			id, d.DelaiSansPointMinutes, d.Veille); err != nil {
			return 0, navigationJSON{}, err
		}
	}
	if d.DeclareSms { // RG-SMS-12, D-313 : le téléphone déclare ses SMS de début et de fin
		if _, err := tx.Exec(ctx, "UPDATE navigations SET declare_sms = true WHERE id = $1", id); err != nil {
			return 0, navigationJSON{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, navigationJSON{}, err
	}
	n, err := a.navigation(ctx, a.b.pool, id)
	if err != nil {
		return 0, navigationJSON{}, err
	}
	a.apresDemarrage(ctx, n)
	a.noterAction(ctx, "Navigation démarrée") // RG-ADM-12
	r, err := a.detailler(ctx, n, "navigateur")
	return http.StatusCreated, r, err
}

func jsonOuNul(b json.RawMessage) any {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	return []byte(b)
}

func errEvenementDifferent() error {
	return &erreurAPI{http.StatusConflict, "evenement_different", "Cet identifiant a déjà servi pour un envoi différent.", 0}
}

func errCloturee() error {
	return &erreurAPI{http.StatusConflict, "navigation_cloturee",
		"Cette navigation a été clôturée automatiquement : le quota gratuit est épuisé depuis plus de 24 heures.", 0}
}

func insererEvenement(ctx context.Context, tx pgx.Tx, navigation string, e evenementJSON) error {
	var lat, lon, prec, vitesse, route, altitude *float64
	var hp *time.Time
	choisie := false
	if e.Position != nil {
		lat, lon, prec, hp = &e.Position.Latitude, &e.Position.Longitude, e.Position.PrecisionMetres, &e.Position.HeureAcquisition
		choisie = e.Position.ChoisieSurCarte
		vitesse, route, altitude = e.Position.VitesseNoeuds, e.Position.RouteDegres, e.Position.AltitudeMetres
	}
	var ft *string
	var taille, duree *int
	if e.Fichier != nil {
		ft, taille, duree = &e.Fichier.TypeMedia, e.Fichier.TailleOctets, e.Fichier.DureeSecondes
	}
	_, err := tx.Exec(ctx, `INSERT INTO evenements (id, navigation_id, type, heure_acquisition, numero_ordre, latitude, longitude,
		precision_metres, heure_position, gps_disponible, texte, fichier_type, fichier_taille, fichier_duree, origine, alerte_sos_id, empreinte, position_choisie,
		vitesse_noeuds, route_degres, etat, altitude_metres, auteur_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, nullif($15, ''), $16, $17, $18, $19, $20, $21, $22, $23)`,
		e.ID, navigation, e.Type, e.HeureAcquisition, e.NumeroOrdre, lat, lon, prec, hp, e.GpsDisponible, e.Texte,
		ft, taille, duree, e.Origine, e.AlerteSosID, e.empreinte(navigation), choisie, vitesse, route, e.Etat, altitude, e.AuteurID)
	if estDoublon(err) {
		return errEvenementDifferent()
	}
	return err
}

// ------------------------------------------------------------------ fin

// terminer : PUT /v1/navigations/{id}/fin (RG-NAV-13, RG-NAV-14) : fin
// avec son heure réelle, même arrivée tard ; rejouable.
func (a *app) terminer(ctx context.Context, utilisateur, id string, e evenementJSON) (navigationJSON, error) {
	if e.Type == "" {
		e.Type = "fin"
	}
	if err := validerEvenement(&e, "fin"); err != nil {
		return navigationJSON{}, err
	}
	n, err := a.navigationDuNavigateur(ctx, utilisateur, id)
	if err != nil {
		return navigationJSON{}, err
	}
	finEnr := e.HeureAcquisition
	if !n.enCours() {
		var emp []byte
		err := a.b.pool.QueryRow(ctx, "SELECT empreinte FROM evenements WHERE id = $1 AND navigation_id = $2", e.ID, id).Scan(&emp)
		switch {
		case err == nil && bytes.Equal(emp, e.empreinte(id)):
			return a.detailler(ctx, n, "navigateur") // renvoi
		case err == nil:
			return navigationJSON{}, errEvenementDifferent()
		case !errors.Is(err, pgx.ErrNoRows):
			return navigationJSON{}, err
		case n.cloture == nil:
			return navigationJSON{}, &erreurAPI{http.StatusConflict, "evenement_different", "Cette navigation est déjà terminée.", 0}
		case n.arretSansReponse():
			// « Je suis arrivé » après un arrêt sans réponse (RG-NAV-87) : la
			// fin est confirmée, l'heure de l'arrêt reste si elle est avant.
			if e.HeureAcquisition.After(*n.cloture) {
				finEnr = *n.cloture
			}
		case e.HeureAcquisition.After(*n.cloture):
			return navigationJSON{}, errCloturee() // RG-ECO-12
		}
		// Fin acquise avant la clôture automatique, reçue après : gardée
		// (RG-ECO-12) ; la navigation finit à son heure réelle.
	}
	if e.HeureAcquisition.Before(n.debutEnr) {
		return navigationJSON{}, errInvalide("La fin ne peut pas précéder le début.")
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return navigationJSON{}, err
	}
	defer tx.Rollback(ctx)
	if err := insererEvenement(ctx, tx, id, e); err != nil {
		return navigationJSON{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE navigations SET fin_enregistree = $2, fin = CASE WHEN fin IS NULL OR fin = fin_enregistree
		THEN $2 ELSE fin END, epuise_le = NULL, cloture_automatique_le = NULL, version = version + 1, modifiee_le = now(),
		fin_recue_le = CASE WHEN $3 THEN now() ELSE coalesce(fin_recue_le, now()) END,
		sms_fin_traite_le = CASE WHEN $3 THEN NULL ELSE sms_fin_traite_le END
		WHERE id = $1`, id, finEnr, n.arretSansReponse()); err != nil {
		return navigationJSON{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return navigationJSON{}, err
	}
	if n, err = a.navigation(ctx, a.b.pool, id); err != nil {
		return navigationJSON{}, err
	}
	if err := a.emailsFin(ctx, n); err != nil { // RG-NOT-02, D-366
		log.Printf("navigation %s : e-mails de fin : %v", id, err)
	}
	a.notifierNavigation(ctx, id, "fin", e.HeureAcquisition) // RG-IOS-06
	a.recapitulatifNavigation(ctx, id)                       // RG-NOT-06, en dernier
	a.noterAction(ctx, "Navigation terminée")                // RG-ADM-12
	return a.detailler(ctx, n, "navigateur")
}

// ------------------------------------------------------------------ journal

const colonnesEvenement = `id, type, heure_acquisition, numero_ordre, latitude, longitude, precision_metres, heure_position,
	gps_disponible, lieu, texte, fichier_type, fichier_taille, fichier_duree,
	EXISTS (SELECT 1 FROM fichiers f WHERE f.evenement_id = e.id), fichier_efface_le IS NOT NULL, coalesce(origine, ''), recu_le, alerte_sos_id::text, position_choisie,
	vitesse_noeuds, route_degres, etat, vent, altitude_metres, auteur_id::text, (SELECT u.nom FROM utilisateurs u WHERE u.id = e.auteur_id), meteo_terre`

func lireEvenement(l pgx.Row, n navLigne) (evenementJSON, error) {
	var e evenementJSON
	var lat, lon, prec, vitesse, route, altitude *float64
	var hp *time.Time
	var ft *string
	var taille, duree *int
	var recu, efface, choisie bool
	var vent, terre []byte
	err := l.Scan(&e.ID, &e.Type, &e.HeureAcquisition, &e.NumeroOrdre, &lat, &lon, &prec, &hp, &e.GpsDisponible, &e.Lieu,
		&e.Texte, &ft, &taille, &duree, &recu, &efface, &e.Origine, &e.RecuLe, &e.AlerteSosID, &choisie, &vitesse, &route, &e.Etat, &vent, &altitude, &e.AuteurID, &e.Auteur, &terre)
	if terre != nil {
		var v meteoTerreJSON
		if json.Unmarshal(terre, &v) == nil {
			e.MeteoTerre = &v
		}
	}
	if vent != nil {
		var v ventJSON
		if json.Unmarshal(vent, &v) == nil {
			e.Vent = &v
		}
	}
	if lat != nil && lon != nil {
		e.Position = &positionJSON{Latitude: *lat, Longitude: *lon, PrecisionMetres: prec, HeureAcquisition: e.HeureAcquisition, ChoisieSurCarte: choisie,
			VitesseNoeuds: vitesse, RouteDegres: route, AltitudeMetres: altitude}
		if hp != nil {
			e.Position.HeureAcquisition = *hp
		}
	}
	e.EnRetard = positionEnRetard(e.Position != nil, e.HeureAcquisition, e.RecuLe)
	if ft != nil {
		e.Fichier = &fichierJSON{TypeMedia: *ft, TailleOctets: taille, DureeSecondes: duree, Recu: recu, Efface: efface && !recu}
	}
	// Un SOS n'est jamais masqué du journal, même hors de la plage affichée
	// ou déclenché après la fin (RG-SOS-19, D-120) ; un ajout non plus : il
	// porte l'heure à laquelle il est fait, après la fin (RG-JRN-05, D-152).
	e.Masque = e.Type != "sos" && e.Type != "ajout" && n.masque(e.HeureAcquisition)
	return e, err
}

// journalDeBord : événements dans l'ordre de l'heure d'acquisition (RG-JRN-03) ;
// depuis : seulement ce qui a été reçu, modifié ou supprimé après ce curseur.
func (a *app) journalDeBord(ctx context.Context, n navLigne, depuis int64) (evts []evenementJSON, supprimes []string, curseur int64, err error) {
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesEvenement+` FROM evenements e
		WHERE navigation_id = $1 AND modification > $2 AND supprime_le IS NULL
		ORDER BY heure_acquisition, numero_ordre NULLS LAST, recu_le`, n.id, depuis)
	if err != nil {
		return
	}
	if evts, err = pgx.CollectRows(lignes, func(l pgx.CollectableRow) (evenementJSON, error) { return lireEvenement(l, n) }); err != nil {
		return
	}
	if evts == nil {
		evts = []evenementJSON{}
	}
	supprimes = []string{}
	if depuis > 0 {
		lignes, err = a.b.pool.Query(ctx, `SELECT id::text FROM evenements WHERE navigation_id = $1 AND modification > $2
			AND supprime_le IS NOT NULL`, n.id, depuis)
		if err != nil {
			return
		}
		if supprimes, err = pgx.CollectRows(lignes, pgx.RowTo[string]); err != nil {
			return
		}
	}
	err = a.b.pool.QueryRow(ctx, "SELECT coalesce(max(modification), 0) FROM evenements WHERE navigation_id = $1", n.id).Scan(&curseur)
	return
}

// envoyerEvenement : PUT /v1/navigations/{id}/evenements/{evenementId} ;
// idempotent (08-architecture.md §5). Rend 201 (enregistré) ou 200 (déjà reçu).
func (a *app) envoyerEvenement(ctx context.Context, utilisateur, navID string, e evenementJSON) (int, evenementJSON, error) {
	if err := validerEvenement(&e, "position_automatique", "position_manuelle", "note", "photo", "note_vocale", "ajout", "incident", "tout_va_bien", "ne_repond_pas", typeNavigationLongue); err != nil {
		return 0, e, err
	}
	e.AuteurID, e.Auteur = nil, nil // écrits par le serveur
	n, participant, err := a.navigationEcriture(ctx, utilisateur, navID)
	if err != nil {
		return 0, e, err
	}
	if participant { // aventure à plusieurs (RG-GRP-02) : ses notes, photos et positions, avec son nom
		if !slices.Contains([]string{"position_automatique", "position_manuelle", "note", "photo", "note_vocale"}, e.Type) || !n.enCours() {
			return 0, e, errInterdit("interdit", "Un participant écrit des notes, des photos et ses positions pendant l'aventure.")
		}
		e.AuteurID = &utilisateur
	}
	if e.Type == "tout_va_bien" || e.Type == "ne_repond_pas" { // sorties de Fil de Route seules (API commune, A3, A11)
		var application string
		if err := a.b.pool.QueryRow(ctx, "SELECT application FROM navigations WHERE id = $1", navID).Scan(&application); err != nil {
			return 0, e, err
		}
		if application != appFilDeRoute {
			return 0, e, errInvalide("Type d'événement invalide ici : « " + e.Type + " » est réservé aux sorties de Fil de Route.")
		}
	}
	if e.Type == "incident" { // RG-JRN-11, D-211 : le texte modèle seul compte comme vide, texte facultatif
		nom, err := a.nomBateau(ctx, n.bateau)
		if err != nil {
			return 0, e, err
		}
		e.Texte = sansModele(e.Texte, modeleAvarie(nom))
	}
	var emp []byte
	var nav string
	err = a.b.pool.QueryRow(ctx, "SELECT empreinte, navigation_id FROM evenements WHERE id = $1", e.ID).Scan(&emp, &nav)
	if err == nil {
		if nav != navID || !bytes.Equal(emp, e.empreinte(navID)) {
			return 0, e, errEvenementDifferent()
		}
		r, err := lireEvenement(a.b.pool.QueryRow(ctx, "SELECT "+colonnesEvenement+" FROM evenements e WHERE id = $1", e.ID), n)
		return http.StatusOK, r, err
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return 0, e, err
	}
	if e.Type == "ajout" && n.enCours() {
		return 0, e, &erreurAPI{http.StatusConflict, "navigation_en_cours", "Les ajouts se font une fois la navigation terminée.", 0}
	}
	if e.Type != "ajout" && e.Type != typeNavigationLongue && n.cloture != nil && e.HeureAcquisition.After(*n.cloture) {
		if n.arretSansReponse() {
			return 0, e, errArreteeSansReponse() // RG-NAV-87
		}
		return 0, e, errCloturee() // RG-ECO-12
	}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return 0, e, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT 1 FROM navigations WHERE id = $1 FOR UPDATE", navID); err != nil {
		return 0, e, err
	}
	if estPhoto(e) {
		var nb int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM evenements WHERE navigation_id = $1 AND fichier_type = 'image/jpeg'
			AND supprime_le IS NULL`, navID).Scan(&nb); err != nil {
			return 0, e, err
		}
		if nb >= photosMax {
			return 0, e, &erreurAPI{http.StatusConflict, "limite_photos", "Une navigation compte au plus 20 photos.", 0}
		}
	}
	if err := insererEvenement(ctx, tx, navID, e); err != nil {
		return 0, e, err
	}
	rouverte := false
	if e.Type == typeNavigationLongue {
		if rouverte, err = confirmerNavigationLongue(ctx, tx, navID, e.HeureAcquisition, a.maintenant()); err != nil {
			return 0, e, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, e, err
	}
	if rouverte { // les amis avaient été prévenus de l'arrêt (RG-NAV-87)
		if n, err = a.navigation(ctx, a.b.pool, navID); err != nil {
			return 0, e, err
		}
		if err := a.emailsReprise(ctx, n); err != nil {
			log.Printf("navigation %s : e-mails de reprise : %v", navID, err)
		}
		a.notifierNavigation(ctx, navID, "reprise", e.HeureAcquisition)
	}
	if estPhoto(e) && e.Type != "incident" { // incident : sans notification push (RG-JRN-11)
		a.notifierNavigation(ctx, navID, "photo", e.HeureAcquisition) // RG-IOS-06
	}
	switch e.Type {
	case "ajout":
	case "incident": // e-mail aux amis et copie, qui remplace la trace (RG-JRN-11, RG-NOT-06, D-224, D-227)
		a.emailsIncident(ctx, navID, e)
	case typeNavigationLongue: // sans e-mail de trace (RG-NAV-86)
	case "position_automatique": // toutes les 5 minutes : sans e-mail de trace (D-342)
	case "tout_va_bien": // notification aux amis, sans e-mail (RG-SOR-05 de Fil de Route)
		a.notifierNavigation(ctx, navID, "tout_va_bien", e.HeureAcquisition)
	case "ne_repond_pas": // alerte à tous les amis, par tous les moyens (RG-VEI-03)
		a.alerteSansReponse(ctx, navID, e.HeureAcquisition)
	default:
		a.traceEvenement(ctx, navID, e) // RG-NOT-06
	}
	if l := actionsEvenement[e.Type]; l != "" {
		a.noterAction(ctx, l) // RG-ADM-12
	}
	r, err := lireEvenement(a.b.pool.QueryRow(ctx, "SELECT "+colonnesEvenement+" FROM evenements e WHERE id = $1", e.ID), n)
	return http.StatusCreated, r, err
}

// evenementModifiable : notes, photos, notes vocales, incidents et avaries,
// et ajouts, quelle que soit leur origine (RG-JRN-06, RG-JRN-11) ; jamais
// début, fin, positions ni SOS (RG-JRN-07). Rend aussi le type.
func (a *app) evenementModifiable(ctx context.Context, utilisateur, navID, id string) (navLigne, string, error) {
	n, participant, err := a.navigationEcriture(ctx, utilisateur, navID)
	if err == nil && !participant {
		n, err = a.navigationModifiable(ctx, utilisateur, navID)
	}
	if err != nil {
		return n, "", err
	}
	if !estUUID(id) {
		return n, "", errIntrouvable()
	}
	if err := a.ligneModifiable(ctx, utilisateur, navID, id); err != nil { // RG-GRP-02
		return n, "", err
	}
	var typ string
	if err := a.b.pool.QueryRow(ctx, "SELECT type FROM evenements WHERE id = $1 AND navigation_id = $2 AND supprime_le IS NULL",
		id, navID).Scan(&typ); err != nil {
		return n, "", err
	}
	if !slices.Contains([]string{"note", "photo", "note_vocale", "ajout", "incident", "parametres"}, typ) { // RG-JRN-06
		return n, "", errInterdit("evenement_non_modifiable", "Le début, la fin, les positions et les alertes SOS ne se modifient pas.")
	}
	return n, typ, nil
}

// ------------------------------------------------------------------ liste

// navigations : GET /v1/navigations : en cours d'abord, puis de la plus
// récente à la plus ancienne ; comme navigateur et comme ami.
func (a *app) navigations(ctx context.Context, utilisateur, role, etat, bateau string, decalage int) ([]navigationJSON, int, error) {
	return a.navigationsDe(ctx, utilisateur, role, etat, bateau, appNautiLink, decalage)
}

// navigationsDe : navigations de l'application donnée (« tous » pour l'export
// du compte) ; sans filtre, une application NautiLink déjà installée ne voit
// pas les sorties de Fil de Route (RG-APP-05, RG-APP-08).
func (a *app) navigationsDe(ctx context.Context, utilisateur, role, etat, bateau, application string, decalage int) ([]navigationJSON, int, error) {
	const parPage = 50
	conditions := []string{}
	if application != "tous" {
		if application != appFilDeRoute {
			application = appNautiLink
		}
		conditions = append(conditions, "n.application = '"+application+"'") // valeur fixe, jamais celle de la requête
	}
	switch role {
	case "navigateur":
		conditions = append(conditions, "n.navigateur_id = $1 AND n.supprimee_le IS NULL")
	case "ami":
		conditions = append(conditions, conditionAmi)
	default:
		conditions = append(conditions, "((n.navigateur_id = $1 AND n.supprimee_le IS NULL) OR ("+conditionAmi+"))")
	}
	switch etat {
	case "en_cours":
		conditions = append(conditions, "n.fin_enregistree IS NULL")
	case "terminee":
		conditions = append(conditions, "n.fin_enregistree IS NOT NULL")
	}
	args := []any{utilisateur}
	if bateau != "" {
		if !estUUID(bateau) {
			return nil, 0, errInvalide("Bateau invalide.")
		}
		args = append(args, bateau)
		conditions = append(conditions, "n.bateau_id = $2")
	}
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesNav+" FROM navigations n WHERE "+strings.Join(conditions, " AND ")+
		" ORDER BY n.fin_enregistree IS NULL DESC, n.debut DESC, n.id LIMIT "+strconv.Itoa(parPage+1)+
		" OFFSET "+strconv.Itoa(decalage), args...)
	if err != nil {
		return nil, 0, err
	}
	navs, err := pgx.CollectRows(lignes, func(l pgx.CollectableRow) (navLigne, error) { return lireNav(l) })
	if err != nil {
		return nil, 0, err
	}
	suivant := 0
	if len(navs) > parPage {
		navs, suivant = navs[:parPage], decalage+parPage
	}
	liste := []navigationJSON{}
	for _, n := range navs {
		r := "ami"
		if n.navigateur == utilisateur {
			r = "navigateur"
		}
		s, err := a.resumer(ctx, n, r)
		if err != nil {
			return nil, 0, err
		}
		liste = append(liste, s)
	}
	return liste, suivant, nil
}

// modifierNavigation : PATCH (RG-NAV-17, RG-NAV-22) : nom à tout moment ;
// destination, bateau (parmi les siens) et heures une fois la navigation
// terminée : le bateau d'une navigation en cours est refusé
// (navigation_en_cours, D-199). Le quota reste calculé sur les heures
// enregistrées (RG-ECO-02).
func (a *app) modifierNavigation(ctx context.Context, utilisateur, id string, c champs) (navigationJSON, error) {
	n, err := a.navigationModifiable(ctx, utilisateur, id)
	if err != nil {
		return navigationJSON{}, err
	}
	if n.enCours() && (c.a("destination") || c.a("bateauId") || c.a("debut") || c.a("fin")) {
		return navigationJSON{}, &erreurAPI{http.StatusConflict, "navigation_en_cours",
			"La destination, le bateau et les heures se modifient une fois la navigation terminée.", 0}
	}
	// Copie de l'heure, pas du pointeur : la lecture de « fin » écrit dans
	// la valeur pointée par n.fin.
	var finAvant *time.Time
	if n.fin != nil {
		f := *n.fin
		finAvant = &f
	}
	if c.a("nom") {
		var nom string
		if err := c.lire("nom", &nom); err != nil {
			return navigationJSON{}, err
		}
		if nom = strings.TrimSpace(nom); nom == "" {
			return navigationJSON{}, errInvalide("Le nom ne peut pas être vide.")
		}
		n.nom = nom
	}
	if c.a("chefDeBord") { // à tout moment, comme le nom (RG-NAV-36)
		var chef *string
		if err := c.lire("chefDeBord", &chef); err != nil {
			return navigationJSON{}, err
		}
		if n.chef, err = texteChef(chef); err != nil {
			return navigationJSON{}, err
		}
	}
	if c.a("destination") {
		if err := c.lire("destination", &n.destination); err != nil {
			return navigationJSON{}, err
		}
		if n.destination != nil {
			n.destination.Texte = strings.TrimSpace(n.destination.Texte)
			if err := n.destination.Position.valider(); err != nil {
				return navigationJSON{}, err
			}
		}
	}
	if c.a("bateauId") {
		if err := c.lire("bateauId", &n.bateau); err != nil {
			return navigationJSON{}, err
		}
		if ok, err := a.peutDemarrer(ctx, utilisateur, n.bateau); err != nil {
			return navigationJSON{}, err
		} else if !ok {
			return navigationJSON{}, errInterdit("pas_proprietaire", "Choisissez l'un de vos bateaux.")
		}
	}
	if c.a("debut") {
		if err := c.lire("debut", &n.debut); err != nil {
			return navigationJSON{}, err
		}
	}
	if c.a("fin") {
		if err := c.lire("fin", &n.fin); err != nil || n.fin == nil {
			return navigationJSON{}, errInvalide("Heure de fin invalide.")
		}
	}
	if n.fin != nil && n.fin.Before(n.debut) {
		return navigationJSON{}, errInvalide("La fin ne peut pas précéder le début.")
	}
	var lienPublic *bool // ajout compatible : lien public créé (true) ou désactivé (false)
	if c.a("lienPublic") {
		var actif bool
		if err := c.lire("lienPublic", &actif); err != nil {
			return navigationJSON{}, err
		}
		lienPublic = &actif
	}
	// Changement de bateau : la navigation prend le numéro suivant de son
	// nouveau bateau (RG-NAV-40).
	if _, err := a.b.pool.Exec(ctx, `WITH nouveau AS (
			UPDATE bateaux SET navigations_numerotees = navigations_numerotees + 1
			WHERE id = $4 AND id <> (SELECT bateau_id FROM navigations WHERE id = $1)
			RETURNING navigations_numerotees)
		UPDATE navigations SET nom = $2, destination = $3, bateau_id = $4, debut = $5, fin = $6,
		chef_de_bord = $7, numero = coalesce((SELECT navigations_numerotees FROM nouveau), numero),
		version = version + 1, modifiee_le = now() WHERE id = $1`, id, n.nom, n.destination, n.bateau, n.debut, n.fin, n.chef); err != nil {
		return navigationJSON{}, err
	}
	if lienPublic != nil {
		if err := a.changerLienPublic(ctx, utilisateur, id, *lienPublic); err != nil {
			return navigationJSON{}, err
		}
	}
	if finAvant != nil && c.a("fin") && n.fin != nil && !n.fin.Equal(*finAvant) {
		a.noterArretCorrige(ctx, id, *n.fin, n.decalage)
	}
	if n, err = a.navigation(ctx, a.b.pool, id); err != nil {
		return navigationJSON{}, err
	}
	return a.detailler(ctx, n, "navigateur")
}

// noterArretCorrige : ligne du journal d'une sortie de Roadlink quand
// l'heure de fin est corrigée après un arrêt oublié : « Corrigée : arrêt
// oublié jusqu'à <heure> » (ajout compatible ; rien pour NautiLink).
func (a *app) noterArretCorrige(ctx context.Context, id string, fin time.Time, decalage *int) {
	var application, langue string
	if err := a.b.pool.QueryRow(ctx, `SELECT n.application, u.langue FROM navigations n
		JOIN utilisateurs u ON u.id = n.navigateur_id WHERE n.id = $1`, id).Scan(&application, &langue); err != nil || application != appFilDeRoute {
		return
	}
	h := heureEnvoyee(fin, decalage, false)
	t := enLangue(langue, "Corrigée : arrêt oublié jusqu'à "+h, "Corrected: forgotten stop until "+h,
		"Corregida: parada olvidada hasta las "+h, "Corretta: arresto dimenticato fino alle "+h, "Korrigiert: Stopp vergessen bis "+h)
	e := evenementJSON{ID: nouvelUUID(), Type: "note", HeureAcquisition: fin, Texte: &t}
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)
	if err := insererEvenement(ctx, tx, id, e); err != nil {
		log.Printf("navigation %s : ligne de correction : %v", id, err)
		return
	}
	tx.Commit(ctx)
}

// ------------------------------------------------------------------ fichiers

func (a *app) deposerFichier(ctx context.Context, utilisateur, id, typeMedia string, donnees []byte) error {
	if !estUUID(id) {
		return errIntrouvable()
	}
	var navID string
	var attendu *string
	if err := a.b.pool.QueryRow(ctx, "SELECT navigation_id, fichier_type FROM evenements WHERE id = $1 AND supprime_le IS NULL",
		id).Scan(&navID, &attendu); err != nil {
		return err
	}
	if _, _, err := a.navigationEcriture(ctx, utilisateur, navID); err != nil {
		return err
	}
	if err := a.ligneModifiable(ctx, utilisateur, navID, id); err != nil { // RG-GRP-02
		return err
	}
	if attendu == nil || !strings.HasPrefix(typeMedia, *attendu) {
		return errInvalide("Ce fichier ne correspond pas à l'événement.")
	}
	if len(donnees) > tailleFichierMax {
		return &erreurAPI{http.StatusRequestEntityTooLarge, "invalide", "Fichier trop gros (5 Mo au plus).", 0}
	}
	if *attendu == "image/jpeg" && !bytes.HasPrefix(donnees, []byte{0xFF, 0xD8, 0xFF}) {
		return errInvalide("La photo doit être au format JPEG.")
	}
	if *attendu == "audio/mp4" && (len(donnees) < 12 || string(donnees[4:8]) != "ftyp") {
		return errInvalide("La note vocale doit être au format AAC (.m4a).")
	}
	_, err := a.b.pool.Exec(ctx, `INSERT INTO fichiers (evenement_id, type_media, contenu) VALUES ($1, $2, $3)
		ON CONFLICT (evenement_id) DO UPDATE SET contenu = EXCLUDED.contenu, recu_le = now()`, id, *attendu, donnees)
	if err != nil {
		return err
	}
	_, err = a.b.pool.Exec(ctx, "UPDATE evenements SET modification = nextval('modifications') WHERE id = $1", id)
	return err
}

// ------------------------------------------------------------------ synchronisation

// operation : traitement d'un élément de la file d'attente du téléphone,
// identique à l'appel unitaire correspondant (POST /v1/synchronisation).
type operation func(ctx context.Context, r *http.Request, s *session, id, navigation string, contenu json.RawMessage) (int, any, error)

func (a *app) operations() map[string]operation {
	ops := map[string]operation{
		"demarrage": func(ctx context.Context, r *http.Request, s *session, id, _ string, contenu json.RawMessage) (int, any, error) {
			var d demarrageJSON
			if err := json.Unmarshal(contenu, &d); err != nil {
				return 0, nil, errInvalide("Démarrage illisible.")
			}
			return a.demarrer(ctx, s.utilisateur, id, d)
		},
		"evenement": func(ctx context.Context, r *http.Request, s *session, id, navigation string, contenu json.RawMessage) (int, any, error) {
			var e evenementJSON
			if err := json.Unmarshal(contenu, &e); err != nil {
				return 0, nil, errInvalide("Événement illisible.")
			}
			e.ID = id
			code, ev, err := a.envoyerEvenement(ctx, s.utilisateur, navigation, e)
			if err == nil {
				a.rattacherAuTelephone(ctx, s, navigation)
			}
			return code, ev, err
		},
		"fin": func(ctx context.Context, r *http.Request, s *session, id, navigation string, contenu json.RawMessage) (int, any, error) {
			var e evenementJSON
			if err := json.Unmarshal(contenu, &e); err != nil {
				return 0, nil, errInvalide("Fin illisible.")
			}
			if navigation == "" {
				navigation = id
			}
			n, err := a.terminer(ctx, s.utilisateur, navigation, e)
			n.AdressePage = a.adressePublique(r) + "/navigations/" + navigation
			return http.StatusOK, n, err
		},
	}
	ops["rejoindre"] = func(ctx context.Context, r *http.Request, s *session, id, _ string, contenu json.RawMessage) (int, any, error) {
		var c struct {
			AppareilID string `json:"appareilId"`
		}
		if err := json.Unmarshal(contenu, &c); err != nil {
			return 0, nil, errInvalide("Demande illisible.")
		}
		return a.rejoindre(ctx, s.utilisateur, id, c.AppareilID)
	}
	maps.Copy(ops, a.operationsSos())
	return ops
}

// rattacherAuTelephone : une navigation démarrée sur le Web, sans téléphone,
// passe au premier téléphone du compte qui y envoie un événement (RG-WEB-06,
// RG-NAV-33), s'il n'a pas d'autre navigation en cours (RG-NAV-03).
func (a *app) rattacherAuTelephone(ctx context.Context, s *session, navigation string) {
	if _, err := a.b.pool.Exec(ctx, `UPDATE navigations n SET appareil_id = se.appareil_id, modifiee_le = now()
		FROM sessions se
		WHERE n.id = $1 AND n.appareil_id IS NULL AND n.fin_enregistree IS NULL AND se.id = $2
		AND se.appareil_id IS NOT NULL AND se.utilisateur_id = n.navigateur_id
		AND NOT EXISTS (SELECT 1 FROM navigations m WHERE m.appareil_id = se.appareil_id AND m.fin_enregistree IS NULL)
		AND NOT EXISTS (SELECT 1 FROM navigations_rejointes r JOIN navigations m ON m.id = r.navigation_id
			WHERE r.appareil_id = se.appareil_id AND m.fin_enregistree IS NULL)`,
		navigation, s.id); err != nil && !estDoublon(err) {
		log.Printf("navigation %s : rattachement au téléphone : %v", navigation, err)
	}
}

type resultatElement struct {
	ID     string            `json:"id"`
	Statut int               `json:"statut"`
	Erreur map[string]string `json:"erreur,omitempty"`
}

func (a *app) synchroniser(ctx context.Context, r *http.Request, s *session, elements []struct {
	Operation    string          `json:"operation"`
	ID           string          `json:"id"`
	NavigationID string          `json:"navigationId"`
	Contenu      json.RawMessage `json:"contenu"`
}) []resultatElement {
	ops := a.operations()
	resultats := make([]resultatElement, 0, len(elements))
	for _, el := range elements {
		op, ok := ops[el.Operation]
		var statut int
		var err error
		if !ok {
			err = errInvalide("Opération inconnue : " + el.Operation + ".")
		} else {
			statut, _, err = op(ctx, r, s, el.ID, el.NavigationID, el.Contenu)
		}
		re := resultatElement{ID: el.ID, Statut: statut}
		if err != nil {
			e := enErreurAPI(err)
			re.Statut, re.Erreur = e.statut, map[string]string{"code": e.code, "message": e.message}
		}
		resultats = append(resultats, re)
	}
	return resultats
}

// ------------------------------------------------------------------ routes de l'API

func (a *app) routesNavigations(mux *http.ServeMux, v string) {
	a.routesTraces(mux, v)
	ops := a.operations()
	unitaire := func(nom string, navigationDuChemin bool) gestionnaire {
		return func(w http.ResponseWriter, r *http.Request, s *session) error {
			contenu, err := lireCorps(r)
			if err != nil {
				return err
			}
			id, nav := r.PathValue("navigationId"), ""
			if e := r.PathValue("evenementId"); e != "" {
				id, nav = e, r.PathValue("navigationId")
			} else if a := r.PathValue("alerteId"); a != "" {
				id = a
			}
			if navigationDuChemin {
				nav = r.PathValue("navigationId")
			}
			statut, corps, err := ops[nom](r.Context(), r, s, id, nav, contenu)
			if err != nil {
				return err
			}
			ecrireJSON(w, statut, corps)
			return nil
		}
	}
	mux.HandleFunc("PUT "+v+"/navigations/{navigationId}", a.api(true, unitaire("demarrage", false)))
	mux.HandleFunc("PUT "+v+"/navigations/{navigationId}/fin", a.api(true, unitaire("fin", true)))
	a.routesParticipants(mux, v)
	mux.HandleFunc("PUT "+v+"/navigations/{navigationId}/rejoindre", a.api(true, unitaire("rejoindre", false)))
	mux.HandleFunc("PUT "+v+"/navigations/{navigationId}/evenements/{evenementId}", a.api(true, unitaire("evenement", true)))

	mux.HandleFunc("GET "+v+"/navigations", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		q := r.URL.Query()
		decalage, _ := strconv.Atoi(q.Get("curseur"))
		app, err := normaliserApplication(q.Get("application"))
		if err != nil {
			return err
		}
		l, suivant, err := a.navigationsDe(r.Context(), s.utilisateur, q.Get("role"), q.Get("etat"), q.Get("bateauId"), enBase(app), max(0, decalage))
		if err != nil {
			return err
		}
		var curseur *string
		if suivant > 0 {
			c := strconv.Itoa(suivant)
			curseur = &c
		}
		ecrireJSON(w, http.StatusOK, map[string]any{"navigations": l, "curseurSuivant": curseur})
		return nil
	}))
	mux.HandleFunc("GET "+v+"/navigations/{navigationId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		n, role, err := a.navigationVue(r.Context(), s.utilisateur, r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		d, err := a.detailler(r.Context(), n, role)
		if err != nil {
			return err
		}
		if d.PrecedenteID, d.SuivanteID, err = a.voisines(r.Context(), s.utilisateur, n); err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, d)
		return nil
	}))
	mux.HandleFunc("PATCH "+v+"/navigations/{navigationId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		d, err := a.modifierNavigation(r.Context(), s.utilisateur, r.PathValue("navigationId"), c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, d)
		return nil
	}))

	mux.HandleFunc("PATCH "+v+"/navigations/{navigationId}/parametres", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		d, err := a.changerParametres(r.Context(), s.utilisateur, r.PathValue("navigationId"), c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, d)
		return nil
	}))

	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/evenements", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		n, _, err := a.navigationVue(r.Context(), s.utilisateur, r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		depuis, _ := strconv.ParseInt(r.URL.Query().Get("depuis"), 10, 64)
		evts, supprimes, curseur, err := a.journalDeBord(r.Context(), n, depuis)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, map[string]any{"evenements": evts, "supprimes": supprimes, "curseur": strconv.FormatInt(curseur, 10)})
		return nil
	}))
	mux.HandleFunc("PATCH "+v+"/navigations/{navigationId}/evenements/{evenementId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c struct {
			Texte *string `json:"texte"`
		}
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		e, err := a.modifierTexteEvenement(r.Context(), s.utilisateur, r.PathValue("navigationId"), r.PathValue("evenementId"), c.Texte)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, e)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/navigations/{navigationId}/evenements/{evenementId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.supprimerEvenement(r.Context(), s.utilisateur, r.PathValue("navigationId"), r.PathValue("evenementId")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))

	mux.HandleFunc("PUT "+v+"/fichiers/{evenementId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		donnees, err := lireTout(r, tailleFichierMax)
		if err != nil {
			return err
		}
		if err := a.deposerFichier(r.Context(), s.utilisateur, r.PathValue("evenementId"), r.Header.Get("Content-Type"), donnees); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("GET "+v+"/fichiers/{evenementId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		id := r.PathValue("evenementId")
		if !estUUID(id) {
			return errIntrouvable()
		}
		var navID string
		if err := a.b.pool.QueryRow(r.Context(), "SELECT navigation_id FROM evenements WHERE id = $1 AND supprime_le IS NULL", id).Scan(&navID); err != nil {
			return err
		}
		if _, _, err := a.navigationVue(r.Context(), s.utilisateur, navID); err != nil {
			return err
		}
		var typ string
		var contenu []byte
		if err := a.b.pool.QueryRow(r.Context(), "SELECT type_media, contenu FROM fichiers WHERE evenement_id = $1", id).Scan(&typ, &contenu); err != nil {
			return err
		}
		w.Header().Set("Content-Type", typ)
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("Content-Length", strconv.Itoa(len(contenu)))
		_, _ = w.Write(contenu)
		return nil
	}))

	mux.HandleFunc("GET "+v+"/navigations/{navigationId}/amis", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		n, role, err := a.navigationVue(r.Context(), s.utilisateur, r.PathValue("navigationId"))
		if err != nil {
			return err
		}
		l := []personneJSON{} // RG-PAR-08, D-431 : rien pour un ami
		if role == "navigateur" {
			if l, err = a.amisQuiSuivent(r.Context(), n); err != nil {
				return err
			}
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/navigations/{navigationId}/amis/{utilisateurId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.retirerDeLaNavigation(r.Context(), s.utilisateur, r.PathValue("navigationId"), r.PathValue("utilisateurId")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))

	mux.HandleFunc("POST "+v+"/synchronisation", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var corps struct {
			AppareilID string `json:"appareilId"`
			Elements   []struct {
				Operation    string          `json:"operation"`
				ID           string          `json:"id"`
				NavigationID string          `json:"navigationId"`
				Contenu      json.RawMessage `json:"contenu"`
			} `json:"elements"`
		}
		if err := lireJSONTaille(r, &corps, 8<<20); err != nil {
			return err
		}
		if len(corps.Elements) > 200 {
			return errInvalide("200 éléments au plus par lot.")
		}
		ecrireJSON(w, http.StatusOK, map[string]any{"resultats": a.synchroniser(r.Context(), r, s, corps.Elements)})
		return nil
	}))
}

// modifierTexteEvenement : texte d'une note, d'une photo, d'une note vocale
// ou d'un ajout (RG-JRN-06), depuis l'API ou la page de la navigation.
func (a *app) modifierTexteEvenement(ctx context.Context, utilisateur, navID, id string, texte *string) (evenementJSON, error) {
	n, typ, err := a.evenementModifiable(ctx, utilisateur, navID, id)
	if err != nil {
		return evenementJSON{}, err
	}
	if typ == "incident" { // texte facultatif, modèle seul compté comme vide (RG-JRN-11, D-211)
		nom, err := a.nomBateau(ctx, n.bateau)
		if err != nil {
			return evenementJSON{}, err
		}
		texte = sansModele(texte, modeleAvarie(nom))
	}
	if _, err := a.b.pool.Exec(ctx, `UPDATE evenements SET texte = $2, modification = nextval('modifications')
		WHERE id = $1`, id, texteOuNul(texte)); err != nil {
		return evenementJSON{}, err
	}
	return lireEvenement(a.b.pool.QueryRow(ctx, "SELECT "+colonnesEvenement+" FROM evenements e WHERE id = $1", id), n)
}

// supprimerEvenement : note, photo, note vocale ou ajout, avec son fichier
// (RG-JRN-06) ; jamais début, fin, positions ni SOS (RG-JRN-07).
func (a *app) supprimerEvenement(ctx context.Context, utilisateur, navID, id string) error {
	if _, _, err := a.evenementModifiable(ctx, utilisateur, navID, id); err != nil {
		return err
	}
	if _, err := a.b.pool.Exec(ctx, `UPDATE evenements SET supprime_le = now(), texte = NULL,
		modification = nextval('modifications') WHERE id = $1`, id); err != nil {
		return err
	}
	_, err := a.b.pool.Exec(ctx, "DELETE FROM fichiers WHERE evenement_id = $1", id)
	return err
}

// retirerDeLaNavigation : retrait d'un ami de cette navigation seulement,
// effet immédiat (RG-PAR-06) ; API et page de la navigation sur le Web.
func (a *app) retirerDeLaNavigation(ctx context.Context, utilisateur, navID, ami string) error {
	n, err := a.navigationModifiable(ctx, utilisateur, navID)
	if err != nil {
		return err
	}
	if !estUUID(ami) {
		return errIntrouvable()
	}
	if _, err := a.b.pool.Exec(ctx, `INSERT INTO retraits_navigation (navigation_id, ami_id)
		SELECT $1, $2 WHERE EXISTS (SELECT 1 FROM utilisateurs WHERE id = $2) ON CONFLICT DO NOTHING`, n.id, ami); err != nil {
		return err
	}
	_, err = a.b.pool.Exec(ctx, "DELETE FROM acces WHERE navigateur_id = $1 AND ami_id = $2 AND navigation_id = $3",
		n.navigateur, ami, n.id)
	return err
}

func lireCorps(r *http.Request) (json.RawMessage, error) {
	var brut json.RawMessage
	if err := lireJSON(r, &brut); err != nil {
		return nil, err
	}
	return brut, nil
}

func lireJSONTaille(r *http.Request, v any, taille int64) error {
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, taille)).Decode(v); err != nil {
		return errInvalide("Corps de la requête illisible.")
	}
	return nil
}

func lireTout(r *http.Request, taille int) ([]byte, error) {
	var b bytes.Buffer
	n, err := b.ReadFrom(http.MaxBytesReader(nil, r.Body, int64(taille)+1))
	if n > int64(taille) {
		return nil, &erreurAPI{http.StatusRequestEntityTooLarge, "invalide", "Fichier trop gros (5 Mo au plus).", 0}
	}
	if err != nil {
		var trop *http.MaxBytesError
		if errors.As(err, &trop) {
			return nil, &erreurAPI{http.StatusRequestEntityTooLarge, "invalide", "Fichier trop gros (5 Mo au plus).", 0}
		}
		return nil, errInvalide("Fichier illisible.")
	}
	return b.Bytes(), nil
}

// apresDemarrage : traitements qui suivent le démarrage : e-mail de début
// (RG-NOT-02, sos.go) et notification push (RG-IOS-06, push.go) ; la météo
// est relevée à part (meteo.go, RG-NAV-28, D-172).
func (a *app) apresDemarrage(ctx context.Context, n navLigne) {
	if err := a.emailsDebut(ctx, n); err != nil {
		log.Printf("navigation %s : e-mails de début : %v", n.id, err)
	}
	a.notifierNavigation(ctx, n.id, "debut", n.debutEnr)
}

// esFilDeRoute : le bateau est un type de sortie de Roadlink (A1, A2).
func esFilDeRoute(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, bateau string) bool {
	var app string
	_ = q.QueryRow(ctx, "SELECT application FROM bateaux WHERE id = $1", bateau).Scan(&app)
	return app == appFilDeRoute
}
