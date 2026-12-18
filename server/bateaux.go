package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Appareils, bateaux, fiche bateau, téléphone associé (TODO-4.2) : RG-CPT-04,
// RG-CPT-05, RG-BAT-01, RG-BAT-02, RG-BAT-03, RG-IOS-01.

const taillePhotoBateauMax = 5 << 20 // 5 Mo

type appareilJSON struct {
	ID                 string  `json:"id"`
	Plateforme         string  `json:"plateforme"`
	Nom                string  `json:"nom"`
	JetonPush          *string `json:"jetonPush"`
	VersionApplication string  `json:"versionApplication"`
	Application        string  `json:"application,omitempty"` // absent pour NautiLink (RG-APP-05)
	// Operateur : MCC+MNC du réseau du téléphone (RG-PRM-10) ; vide : inconnu.
	Operateur string `json:"operateur,omitempty"`
}

type bateauJSON struct {
	ID                      string   `json:"id"`
	ProprietaireID          string   `json:"proprietaireId"`
	Nom                     string   `json:"nom"`
	Type                    string   `json:"type"`
	LongueurPieds           *float64 `json:"longueurPieds,omitempty"`
	LongueurMetres          *float64 `json:"longueurMetres,omitempty"` // calculée, pour les applications d'avant D-245
	LargeurMetres           *float64 `json:"largeurMetres,omitempty"`
	Immatriculation         string   `json:"immatriculation"`
	PortAttache             string   `json:"portAttache"`
	Moteur                  string   `json:"moteur"`
	Autonomie               string   `json:"autonomie"`
	CapaciteCarburantLitres *float64 `json:"capaciteCarburantLitres,omitempty"`
	VitesseNoeuds           *float64 `json:"vitesseNoeuds,omitempty"`
	TirantEauMetres         *float64 `json:"tirantEauMetres,omitempty"`
	AppareilAssocieID       *string  `json:"appareilAssocieId"`
	AUnePhoto               bool     `json:"aUnePhoto"`
	// Voiles : voiles du bateau, nommées par le propriétaire, pour la
	// voilure de la polaire (RG-BAT-01, RG-NAV-53, D-372).
	Voiles      []string `json:"voiles"`
	Application string   `json:"application,omitempty"` // absent pour NautiLink (RG-APP-05)
	Masque      bool     `json:"masque,omitempty"`      // type de sortie retiré (Fil de Route)
}

// Applications qui partagent le serveur ; sans champ, c'est NautiLink.
const (
	appNautiLink  = "nautilink"
	appFilDeRoute = "fil_de_route"
)

// lireApplication : champ facultatif « application » ; vide pour NautiLink,
// afin que les réponses de NautiLink restent identiques (RG-APP-05).
func lireApplication(c champs) (string, error) {
	if !c.a("application") {
		return "", nil
	}
	var v string
	if err := c.lire("application", &v); err != nil {
		return "", err
	}
	return normaliserApplication(v)
}

func normaliserApplication(v string) (string, error) {
	switch v {
	case "", appNautiLink:
		return "", nil
	case appFilDeRoute:
		return v, nil
	}
	return "", errInvalide("Application invalide : nautilink ou fil_de_route.")
}

// enBase : valeur de la colonne « application ».
func enBase(application string) string {
	if application == "" {
		return appNautiLink
	}
	return application
}

const (
	voilesMax        = 20
	longueurVoileMax = 40
)

// normaliserVoiles : noms sans blancs autour, sans vide ni doublon
// (majuscules et accents comptés), 20 voiles de 40 caractères au plus.
func normaliserVoiles(v []string) ([]string, error) {
	r := []string{}
	for _, x := range v {
		x = strings.TrimSpace(x)
		if x == "" || slices.ContainsFunc(r, func(y string) bool { return strings.EqualFold(x, y) }) {
			continue
		}
		if len([]rune(x)) > longueurVoileMax || strings.ContainsAny(x, "\r\n,") {
			return nil, errInvalide("Nom de voile invalide : 40 caractères au plus, sans virgule.")
		}
		r = append(r, x)
	}
	if len(r) > voilesMax {
		return nil, errInvalide("20 voiles au plus.")
	}
	return r, nil
}

const colonnesBateau = `id, proprietaire_id, nom, type, longueur_pieds, largeur_metres, immatriculation, port_attache,
	moteur, autonomie, capacite_carburant_litres, vitesse_noeuds, tirant_eau_metres, appareil_associe_id, photo IS NOT NULL, voiles, application, masque`

// metresParPied : un pied international.
const metresParPied = 0.3048

func lireBateau(l pgx.Row) (bateauJSON, error) {
	var b bateauJSON
	err := l.Scan(&b.ID, &b.ProprietaireID, &b.Nom, &b.Type, &b.LongueurPieds, &b.LargeurMetres, &b.Immatriculation,
		&b.PortAttache, &b.Moteur, &b.Autonomie, &b.CapaciteCarburantLitres, &b.VitesseNoeuds, &b.TirantEauMetres,
		&b.AppareilAssocieID, &b.AUnePhoto, &b.Voiles, &b.Application, &b.Masque)
	if b.Application == appNautiLink {
		b.Application = ""
	}
	b.longueurEnMetres()
	return b, err
}

// longueurEnMetres : longueur en mètres calculée depuis les pieds (D-245),
// lue par les applications d'avant la longueur en pieds.
func (b *bateauJSON) longueurEnMetres() {
	b.LongueurMetres = nil
	if b.LongueurPieds != nil {
		m := math.Round(*b.LongueurPieds*metresParPied*100) / 100
		b.LongueurMetres = &m
	}
}

// estUUID : identifiant au format UUID, sans quoi PostgreSQL refuserait la
// requête ; un identifiant mal formé est traité comme introuvable.
func estUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch {
		case i == 8 || i == 13 || i == 18 || i == 23:
			if c != '-' {
				return false
			}
		case !strings.ContainsRune("0123456789abcdefABCDEF", c):
			return false
		}
	}
	return true
}

// ------------------------------------------------------------------ appareils

// enregistrerAppareil : téléphone de l'utilisateur, identifiant tiré par
// l'application. Un téléphone enregistré par un autre compte passe au compte
// qui s'y connecte : il est retiré des bateaux du premier compte, dont le
// propriétaire est prévenu par e-mail (RG-BAT-04, D-107).
func (a *app) enregistrerAppareil(ctx context.Context, s *session, id string, c champs) (appareilJSON, error) {
	var ap appareilJSON
	if !estUUID(id) {
		return ap, errInvalide("Identifiant d'appareil invalide.")
	}
	if err := c.lire("plateforme", &ap.Plateforme); err != nil || (ap.Plateforme != "android" && ap.Plateforme != "ios") {
		return ap, errInvalide("Plateforme invalide : android ou ios.")
	}
	for nom, v := range map[string]any{"nom": &ap.Nom, "jetonPush": &ap.JetonPush, "versionApplication": &ap.VersionApplication} {
		if c.a(nom) {
			if err := c.lire(nom, v); err != nil {
				return ap, err
			}
		}
	}
	var err error
	if ap.Application, err = lireApplication(c); err != nil {
		return ap, err
	}
	if c.a("operateur") {
		if err := c.lire("operateur", &ap.Operateur); err != nil {
			return ap, err
		}
		if ap.Operateur != "" && reseauDe(ap.Operateur) == "" {
			return ap, errInvalide("Opérateur inconnu : orange, sfr, bouygues, free, un réseau d'outre-mer (orca, omt, frca, dauph, uts, digic, srr, telc, maor, zeop) ou un code MCC+MNC connu.")
		}
	}
	if len(ap.Nom) > 100 || len(ap.VersionApplication) > 50 || (ap.JetonPush != nil && len(*ap.JetonPush) > 4096) {
		return ap, errInvalide("Champ trop long.")
	}
	var secret string
	if c.a("secretAppareil") {
		if err := c.lire("secretAppareil", &secret); err != nil {
			return ap, err
		}
		if len(secret) > 200 {
			return ap, errInvalide("Champ trop long.")
		}
	}
	empreinte := empreinteSecret(secret)
	if err := a.reprendreAppareil(ctx, s.utilisateur, id, empreinte); err != nil {
		return ap, err
	}
	var proprietaire string
	err = a.b.pool.QueryRow(ctx, `INSERT INTO appareils (id, utilisateur_id, plateforme, nom, jeton_push, version_application, application, secret_empreinte)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET plateforme = EXCLUDED.plateforme, nom = EXCLUDED.nom,
			jeton_push = EXCLUDED.jeton_push, version_application = EXCLUDED.version_application,
			application = EXCLUDED.application, mis_a_jour_le = now(),
			secret_empreinte = coalesce(appareils.secret_empreinte, EXCLUDED.secret_empreinte)
			WHERE appareils.utilisateur_id = EXCLUDED.utilisateur_id
		RETURNING utilisateur_id`, id, s.utilisateur, ap.Plateforme, ap.Nom, ap.JetonPush, ap.VersionApplication,
		enBase(ap.Application), empreinte).Scan(&proprietaire)
	if errors.Is(err, pgx.ErrNoRows) {
		return ap, errInterdit("interdit", "Ce téléphone est enregistré par un autre compte.")
	}
	if err != nil {
		return ap, err
	}
	ap.ID = id
	if c.a("operateur") { // absent : réglage gardé (RG-PRM-10)
		if _, err = a.b.pool.Exec(ctx, "UPDATE appareils SET operateur = $2 WHERE id = $1", id, ap.Operateur); err != nil {
			return ap, err
		}
	} else if err = a.b.pool.QueryRow(ctx, "SELECT operateur FROM appareils WHERE id = $1", id).Scan(&ap.Operateur); err != nil {
		return ap, err
	}
	// La session de ce téléphone le connaît : elle n'expire pas pendant une
	// navigation en cours (RG-CPT-08).
	if !s.parCookie {
		_, err = a.b.pool.Exec(ctx, "UPDATE sessions SET appareil_id = $2 WHERE id = $1", s.id, id)
		if err == nil { // support des actions déjà notées par cette session (RG-ADM-12)
			_, err = a.b.pool.Exec(ctx, "UPDATE actions_compte SET support = $2 WHERE session_id = $1 AND support = 'mobile'",
				s.id, ap.Plateforme)
		}
	}
	return ap, err
}

// empreinteSecret : SHA-256 du secret tiré par le téléphone (D-429) ; nil
// sans secret.
func empreinteSecret(secret string) *string {
	if secret == "" {
		return nil
	}
	h := sha256.Sum256([]byte(secret))
	e := hex.EncodeToString(h[:])
	return &e
}

// errSecretAppareil : reprise d'un téléphone refusée (RG-BAT-04, D-429).
var errSecretAppareil = errInterdit("telephone_autre_compte", "Ce téléphone est enregistré par un autre compte NautiLink. Pour l'utiliser avec ce compte, mettez à jour l'application NautiLink, puis connectez-vous de nouveau. Si le message reste, déconnectez-vous de l'autre compte sur ce téléphone, ou écrivez à contact@nautilink.org.")

// reprendreAppareil : téléphone enregistré par un autre compte, repris par
// [utilisateur] (RG-BAT-04, D-107) : retiré des bateaux du premier compte,
// rattaché au nouveau, et le premier propriétaire est prévenu par e-mail.
// Seulement avec le secret tiré par ce téléphone, celui gardé à son
// enregistrement ([empreinte], D-429) ; sans secret, refusé.
func (a *app) reprendreAppareil(ctx context.Context, utilisateur, id string, empreinte *string) error {
	tx, err := a.b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var ancien, nomAppareil string
	var garde *string
	err = tx.QueryRow(ctx, "SELECT utilisateur_id, nom, secret_empreinte FROM appareils WHERE id = $1 FOR UPDATE", id).Scan(&ancien, &nomAppareil, &garde)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && ancien == utilisateur) {
		return nil
	}
	if err != nil {
		return err
	}
	if empreinte == nil || garde == nil || subtle.ConstantTimeCompare([]byte(*empreinte), []byte(*garde)) != 1 {
		return errSecretAppareil
	}
	lignes, err := tx.Query(ctx, `UPDATE bateaux SET appareil_associe_id = NULL
		WHERE appareil_associe_id = $1 AND proprietaire_id = $2 RETURNING nom`, id, ancien)
	if err != nil {
		return err
	}
	bateaux, err := pgx.CollectRows(lignes, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE appareils SET utilisateur_id = $2, mis_a_jour_le = now() WHERE id = $1", id, utilisateur); err != nil {
		return err
	}
	var email, langue string
	if err := tx.QueryRow(ctx, "SELECT email, langue FROM utilisateurs WHERE id = $1", ancien).Scan(&email, &langue); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	telephone := nomAppareil
	if telephone == "" {
		telephone = enLangue(langue, "votre téléphone", "your phone")
	}
	liste := strings.Join(bateaux, ", ")
	if liste == "" {
		liste = enLangue(langue, "aucun", "none")
	}
	a.courriel(email, langue,
		titreMail(langue, false, enLangue(langue, "Téléphone connecté à un autre compte", "Phone signed in to another account")),
		enLangue(langue,
			"Bonjour,\n\nLe téléphone « "+telephone+" » vient d'être connecté à un autre compte NautiLink. Il n'est plus associé à vos bateaux : "+liste+".\nPour démarrer une navigation, associez un téléphone à votre bateau dans « Bateaux » sur l'Application web, ou connectez-vous depuis l'application.\n\nNautiLink — Version bêta\n",
			"Hello,\n\nThe phone “"+telephone+"” has just been signed in to another NautiLink account. It is no longer associated with your boats: "+liste+".\nTo start a trip, associate a phone with your boat in “Boats” in the web app, or sign in from the app.\n\nNautiLink — Beta version\n", "Hola:\n\nEl teléfono «"+telephone+"» acaba de conectarse a otra cuenta de NautiLink. Ya no está asociado a sus barcos: "+liste+".\nPara iniciar una navegación, asocie un teléfono a su barco en «Barcos» en la aplicación web, o conéctese desde la aplicación.\n\nNautiLink — Versión beta\n", "Buongiorno,\n\nil telefono «"+telephone+"» è stato appena collegato a un altro account NautiLink. Non è più associato alle sue barche: "+liste+".\nPer iniziare una navigazione, associ un telefono alla sua barca in «Barche» nell'applicazione web, oppure si colleghi dall'applicazione.\n\nNautiLink — Versione beta\n", "Hallo,\n\ndas Telefon „"+telephone+"“ wurde soeben mit einem anderen NautiLink-Konto verbunden. Es ist nicht mehr mit Ihren Booten verknüpft: "+liste+".\nUm einen Törn zu starten, verknüpfen Sie in der Web-App unter „Boote“ ein Telefon mit Ihrem Boot oder melden Sie sich in der App an.\n\nNautiLink — Beta-Version\n"))
	return nil
}

func (a *app) appareils(ctx context.Context, utilisateur string) ([]appareilJSON, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT id, plateforme, nom, jeton_push, version_application,
		CASE WHEN application = 'nautilink' THEN '' ELSE application END, operateur FROM appareils
		WHERE utilisateur_id = $1 ORDER BY mis_a_jour_le DESC`, utilisateur)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (appareilJSON, error) {
		var ap appareilJSON
		err := l.Scan(&ap.ID, &ap.Plateforme, &ap.Nom, &ap.JetonPush, &ap.VersionApplication, &ap.Application, &ap.Operateur)
		return ap, err
	})
}

// ------------------------------------------------------------------ bateaux

// bateaux : bateaux de NautiLink ; ceux de Fil de Route n'apparaissent pas
// dans une application NautiLink déjà installée (RG-APP-05, RG-APP-08).
func (a *app) bateaux(ctx context.Context, utilisateur string) ([]bateauJSON, error) {
	return a.bateauxDe(ctx, utilisateur, appNautiLink)
}

// bateauxDe : bateaux de l'application donnée ; « tous » pour l'export du compte.
func (a *app) bateauxDe(ctx context.Context, utilisateur, application string) ([]bateauJSON, error) {
	ordre := "cree_le"
	if application == appFilDeRoute { // types de sortie : le dernier créé ou utilisé d'abord (RG-TYP-03 de Fil de Route)
		ordre = "greatest(cree_le, (SELECT max(n.debut) FROM navigations n WHERE n.bateau_id = bateaux.id)) DESC, cree_le"
	}
	lignes, err := a.b.pool.Query(ctx, "SELECT "+colonnesBateau+
		" FROM bateaux WHERE proprietaire_id = $1 AND ($2 = 'tous' OR application = $2) ORDER BY "+ordre, utilisateur, application)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (bateauJSON, error) { return lireBateau(l) })
}

// bateauVisible : fiche visible du propriétaire et des amis du
// propriétaire (RG-PAR-08) ; sinon introuvable.
func (a *app) bateauVisible(ctx context.Context, utilisateur, id string) (bateauJSON, error) {
	if !estUUID(id) {
		return bateauJSON{}, errIntrouvable()
	}
	b, err := lireBateau(a.b.pool.QueryRow(ctx, "SELECT "+colonnesBateau+" FROM bateaux WHERE id = $1", id))
	if err != nil {
		return b, err
	}
	if b.ProprietaireID != utilisateur && !a.suitLeNavigateur(ctx, utilisateur, b.ProprietaireID) {
		return b, errIntrouvable()
	}
	return b, nil
}

// bateauDuProprietaire : fiche modifiable par son seul propriétaire (RG-CPT-04).
func (a *app) bateauDuProprietaire(ctx context.Context, utilisateur, id string) (bateauJSON, error) {
	b, err := a.bateauVisible(ctx, utilisateur, id)
	if err == nil && b.ProprietaireID != utilisateur {
		err = errInterdit("pas_proprietaire", "Seul le propriétaire du bateau peut le modifier.")
	}
	return b, err
}

// nombreNavigations : navigations du bateau, en cours ou terminées (corbeille
// comprise), et nombre de celles en cours.
func (a *app) nombreNavigations(ctx context.Context, bateau string) (total, enCours int, err error) {
	err = a.b.pool.QueryRow(ctx, "SELECT count(*), count(*) FILTER (WHERE fin_enregistree IS NULL) FROM navigations WHERE bateau_id = $1",
		bateau).Scan(&total, &enCours)
	return
}

// supprimerBateau : suppression définitive d'un bateau par son propriétaire
// (RG-BAT-05, D-295). Si le bateau a des navigations, elles sont supprimées
// avec lui (journaux, positions, fichiers, alertes SOS : ON DELETE CASCADE),
// mais seulement avec la confirmation avecNavigations ; sans elle, le serveur
// répond confirmation_requise. Une navigation en cours bloque la suppression.
func (a *app) supprimerBateau(ctx context.Context, utilisateur, id string, avecNavigations bool) error {
	if _, err := a.bateauDuProprietaire(ctx, utilisateur, id); err != nil {
		return err
	}
	total, enCours, err := a.nombreNavigations(ctx, id)
	if err != nil {
		return err
	}
	if enCours > 0 {
		return &erreurAPI{http.StatusConflict, "navigation_en_cours", "Une navigation est en cours sur ce bateau : terminez-la avant de le supprimer.", 0}
	}
	if b, _ := a.bateauDuProprietaire(ctx, utilisateur, id); total > 0 && b.Application == appFilDeRoute {
		return &erreurAPI{http.StatusConflict, "type_utilise", "Ce type a des sorties : retirez-le (masque) sans le supprimer.", 0}
	}
	if total > 0 && !avecNavigations {
		return &erreurAPI{http.StatusConflict, "confirmation_requise",
			fmt.Sprintf("Ce bateau a %d navigation(s) : confirmez pour les supprimer avec lui.", total), 0}
	}
	_, err = a.b.pool.Exec(ctx, "DELETE FROM bateaux WHERE id = $1 AND proprietaire_id = $2", id, utilisateur)
	return err
}

// peutDemarrer : seul le propriétaire d'un bateau démarre une navigation avec
// ce bateau (RG-CPT-05) ; servira au démarrage des navigations (TODO-4.5).
func (a *app) peutDemarrer(ctx context.Context, utilisateur, bateau string) (bool, error) {
	if !estUUID(bateau) {
		return false, nil
	}
	var ok bool
	err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM bateaux WHERE id = $1 AND proprietaire_id = $2)",
		bateau, utilisateur).Scan(&ok)
	return ok, err
}

// appliquerFiche : champs de la fiche (RG-BAT-01) présents dans c ; à la
// création, nom et type sont obligatoires.
func appliquerFiche(b *bateauJSON, c champs, creation bool) error {
	textes := map[string]*string{"nom": &b.Nom, "type": &b.Type, "immatriculation": &b.Immatriculation,
		"portAttache": &b.PortAttache, "moteur": &b.Moteur, "autonomie": &b.Autonomie}
	for nom, v := range textes {
		if c.a(nom) {
			var t *string
			if err := c.lire(nom, &t); err != nil {
				return err
			}
			*v = ""
			if t != nil {
				*v = strings.TrimSpace(*t)
			}
			if len([]rune(*v)) > 200 || strings.ContainsAny(*v, "\r\n") {
				return errInvalide("Champ « " + nom + " » trop long.")
			}
		}
	}
	// longueurMetres : ancien champ (avant D-245), converti en pieds ;
	// longueurPieds l'emporte s'il est aussi envoyé.
	nombres := map[string]**float64{"longueurPieds": &b.LongueurPieds, "largeurMetres": &b.LargeurMetres,
		"longueurMetres": &b.LongueurMetres, "capaciteCarburantLitres": &b.CapaciteCarburantLitres,
		"vitesseNoeuds": &b.VitesseNoeuds, "tirantEauMetres": &b.TirantEauMetres}
	for nom, v := range nombres {
		if c.a(nom) {
			var n *float64
			if err := c.lire(nom, &n); err != nil {
				return err
			}
			if n != nil && (*n < 0 || *n > 100000 || math.IsNaN(*n)) {
				return errInvalide("Champ « " + nom + " » invalide.")
			}
			*v = n
		}
	}
	if c.a("voiles") {
		var v []string
		if err := c.lire("voiles", &v); err != nil {
			return err
		}
		var err error
		if b.Voiles, err = normaliserVoiles(v); err != nil {
			return err
		}
	}
	if b.Voiles == nil {
		b.Voiles = []string{}
	}
	if c.a("longueurMetres") && !c.a("longueurPieds") {
		b.LongueurPieds = nil
		if b.LongueurMetres != nil {
			p := math.Round(*b.LongueurMetres/metresParPied*100) / 100
			b.LongueurPieds = &p
		}
	}
	b.longueurEnMetres()
	if b.Nom == "" && (creation || c.a("nom")) {
		return errInvalide("Indiquez le nom du bateau.")
	}
	if b.Application == appFilDeRoute { // type de sortie, sans fiche (API commune, A2)
		if len([]rune(strings.TrimSpace(b.Nom))) > 20 {
			return errInvalide("Nom du type trop long : 20 caractères au plus.")
		}
		b.Nom, b.Type = strings.Join(strings.Fields(b.Nom), " "), "sortie"
		if c.a("masque") {
			if err := c.lire("masque", &b.Masque); err != nil {
				return err
			}
		}
		return nil
	}
	if b.Type != "voilier" && b.Type != "moteur" {
		return errInvalide("Type de bateau invalide : voilier ou moteur.")
	}
	return nil
}

// cleType : nom d'un type de sortie comparé sans majuscules, accents ni
// espaces en trop (RG-TYP-02 de Fil de Route).
func cleType(nom string) string {
	r := strings.NewReplacer("à", "a", "â", "a", "ä", "a", "á", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e",
		"î", "i", "ï", "i", "í", "i", "ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u", "ÿ", "y", "ñ", "n")
	return r.Replace(strings.Join(strings.Fields(strings.ToLower(nom)), " "))
}

// typeExistant : type de sortie du compte de même nom (RG-TYP-02 de Fil de
// Route) ; s'il était retiré, il revient.
func (a *app) typeExistant(ctx context.Context, utilisateur, nom string) (bateauJSON, bool, error) {
	types, err := a.bateauxDe(ctx, utilisateur, appFilDeRoute)
	if err != nil {
		return bateauJSON{}, false, err
	}
	for _, t := range types {
		if cleType(t.Nom) == cleType(nom) {
			if t.Masque {
				t, err = lireBateau(a.b.pool.QueryRow(ctx, "UPDATE bateaux SET masque = false, modifie_le = now() WHERE id = $1 RETURNING "+
					colonnesBateau, t.ID))
			}
			return t, true, err
		}
	}
	return bateauJSON{}, false, nil
}

func (a *app) enregistrerFiche(ctx context.Context, b bateauJSON, creation bool) (bateauJSON, error) {
	var requete string
	if creation {
		requete = `INSERT INTO bateaux (proprietaire_id, nom, type, longueur_pieds, immatriculation, port_attache, moteur,
			autonomie, capacite_carburant_litres, vitesse_noeuds, tirant_eau_metres, largeur_metres, voiles, application)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING ` + colonnesBateau
	} else {
		requete = `UPDATE bateaux SET nom = $2, type = $3, longueur_pieds = $4, immatriculation = $5, port_attache = $6,
			moteur = $7, autonomie = $8, capacite_carburant_litres = $9, vitesse_noeuds = $10, tirant_eau_metres = $11,
			largeur_metres = $12, voiles = $13, masque = $15, modifie_le = now() WHERE id = $14 AND proprietaire_id = $1 RETURNING ` + colonnesBateau
	}
	args := []any{b.ProprietaireID, b.Nom, b.Type, b.LongueurPieds, b.Immatriculation, b.PortAttache, b.Moteur,
		b.Autonomie, b.CapaciteCarburantLitres, b.VitesseNoeuds, b.TirantEauMetres, b.LargeurMetres, b.Voiles}
	if creation {
		args = append(args, enBase(b.Application))
	} else {
		args = append(args, b.ID, b.Masque)
	}
	return lireBateau(a.b.pool.QueryRow(ctx, requete, args...))
}

func (a *app) creerBateau(ctx context.Context, utilisateur string, c champs) (bateauJSON, error) {
	b := bateauJSON{ProprietaireID: utilisateur}
	var err error
	if b.Application, err = lireApplication(c); err != nil {
		return b, err
	}
	if err := appliquerFiche(&b, c, true); err != nil {
		return b, err
	}
	if b.Application == appFilDeRoute {
		if t, existe, err := a.typeExistant(ctx, utilisateur, b.Nom); err != nil || existe {
			return t, err
		}
		b.Masque = false
	}
	return a.enregistrerFiche(ctx, b, true)
}

// modifierBateau : seuls les champs présents changent (RG-COM-04).
func (a *app) modifierBateau(ctx context.Context, utilisateur, id string, c champs) (bateauJSON, error) {
	b, err := a.bateauDuProprietaire(ctx, utilisateur, id)
	if err != nil {
		return b, err
	}
	if err := appliquerFiche(&b, c, false); err != nil {
		return b, err
	}
	return a.enregistrerFiche(ctx, b, false)
}

func (a *app) enregistrerPhotoBateau(ctx context.Context, utilisateur, id string, photo io.Reader) error {
	if _, err := a.bateauDuProprietaire(ctx, utilisateur, id); err != nil {
		return err
	}
	donnees, err := io.ReadAll(io.LimitReader(photo, taillePhotoBateauMax+1))
	if err != nil {
		return errInvalide("Photo illisible.")
	}
	if len(donnees) > taillePhotoBateauMax {
		return &erreurAPI{http.StatusRequestEntityTooLarge, "invalide", "Photo trop grosse (5 Mo au plus).", 0}
	}
	if !bytes.HasPrefix(donnees, []byte{0xFF, 0xD8, 0xFF}) {
		return errInvalide("La photo doit être au format JPEG.")
	}
	_, err = a.b.pool.Exec(ctx, "UPDATE bateaux SET photo = $2, modifie_le = now() WHERE id = $1", id, donnees)
	return err
}

// associerTelephone : un bateau a au plus un téléphone associé ; associer un
// autre téléphone remplace l'association précédente ; le téléphone doit être
// enregistré par le propriétaire (RG-BAT-02).
func (a *app) associerTelephone(ctx context.Context, utilisateur, id, appareil string) (bateauJSON, error) {
	if _, err := a.bateauDuProprietaire(ctx, utilisateur, id); err != nil {
		return bateauJSON{}, err
	}
	var ok bool
	if estUUID(appareil) {
		if err := a.b.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM appareils WHERE id = $1 AND utilisateur_id = $2)",
			appareil, utilisateur).Scan(&ok); err != nil {
			return bateauJSON{}, err
		}
	}
	if !ok {
		return bateauJSON{}, errInterdit("interdit", "Ce téléphone n'est pas enregistré sur votre compte.")
	}
	return lireBateau(a.b.pool.QueryRow(ctx, `UPDATE bateaux SET appareil_associe_id = $2, modifie_le = now()
		WHERE id = $1 RETURNING `+colonnesBateau, id, appareil))
}

// ------------------------------------------------------------------ routes de l'API

func (a *app) routesBateaux(mux *http.ServeMux, v string) {
	mux.HandleFunc("PUT "+v+"/appareils/{appareilId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		ap, err := a.enregistrerAppareil(r.Context(), s, r.PathValue("appareilId"), c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, ap)
		return nil
	}))

	mux.HandleFunc("GET "+v+"/bateaux", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		app, err := normaliserApplication(r.URL.Query().Get("application"))
		if err != nil {
			return err
		}
		l, err := a.bateauxDe(r.Context(), s.utilisateur, enBase(app))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, l)
		return nil
	}))
	mux.HandleFunc("POST "+v+"/bateaux", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		b, err := a.creerBateau(r.Context(), s.utilisateur, c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusCreated, b)
		return nil
	}))
	mux.HandleFunc("GET "+v+"/bateaux/{bateauId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		b, err := a.bateauVisible(r.Context(), s.utilisateur, r.PathValue("bateauId"))
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, b)
		return nil
	}))
	mux.HandleFunc("PATCH "+v+"/bateaux/{bateauId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c champs
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		b, err := a.modifierBateau(r.Context(), s.utilisateur, r.PathValue("bateauId"), c)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, b)
		return nil
	}))
	mux.HandleFunc("DELETE "+v+"/bateaux/{bateauId}", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if err := a.supprimerBateau(r.Context(), s.utilisateur, r.PathValue("bateauId"), r.URL.Query().Get("avecNavigations") == "true"); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("PUT "+v+"/bateaux/{bateauId}/photo", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "image/jpeg") {
			return &erreurAPI{http.StatusUnsupportedMediaType, "invalide", "La photo doit être au format JPEG.", 0}
		}
		if err := a.enregistrerPhotoBateau(r.Context(), s.utilisateur, r.PathValue("bateauId"), r.Body); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("GET "+v+"/bateaux/{bateauId}/photo", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		if _, err := a.bateauVisible(r.Context(), s.utilisateur, r.PathValue("bateauId")); err != nil {
			return err
		}
		return a.ecrirePhotoBateau(w, r, r.PathValue("bateauId"))
	}))
	mux.HandleFunc("PUT "+v+"/bateaux/{bateauId}/telephone", a.api(true, func(w http.ResponseWriter, r *http.Request, s *session) error {
		var c struct{ AppareilID string }
		if err := lireJSON(r, &c); err != nil {
			return err
		}
		b, err := a.associerTelephone(r.Context(), s.utilisateur, r.PathValue("bateauId"), c.AppareilID)
		if err != nil {
			return err
		}
		ecrireJSON(w, http.StatusOK, b)
		return nil
	}))
}

// ecrirePhotoBateau : photo du bateau, droit de la voir déjà vérifié.
func (a *app) ecrirePhotoBateau(w http.ResponseWriter, r *http.Request, bateau string) error {
	var photo []byte
	var modifie time.Time
	if err := a.b.pool.QueryRow(r.Context(), "SELECT photo, modifie_le FROM bateaux WHERE id = $1 AND photo IS NOT NULL",
		bateau).Scan(&photo, &modifie); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("Content-Length", strconv.Itoa(len(photo)))
	w.Header().Set("Last-Modified", modifie.UTC().Format(http.TimeFormat))
	_, _ = w.Write(photo)
	return nil
}
