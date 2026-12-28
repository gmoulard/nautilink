package main

import (
	"os"
	"strconv"
	"strings"
)

// config : réglages lus dans les variables d'environnement, posées par le
// fichier compose.yaml (aucun secret dans le dépôt).
type config struct {
	Adresse       string // NAUTILINK_ADRESSE, ex. ":8080"
	Chemin        string // NAUTILINK_CHEMIN, ex. "/nautilink" (vide : racine)
	CheminAdmin   string // NAUTILINK_CHEMIN_ADMIN ; vide : voir cheminAdmin()
	BaseDeDonnees string // NAUTILINK_BASE, URL PostgreSQL (vide : pas de base)
	SMTPHote      string // NAUTILINK_SMTP_HOTE, relais d'e-mails de pi-appliance
	SMTPPort      string // NAUTILINK_SMTP_PORT, 25 par défaut
	// SMTPUtilisateur, SMTPMotDePasse : NAUTILINK_SMTP_UTILISATEUR et
	// NAUTILINK_SMTP_MOT_DE_PASSE, serveur d'une messagerie (D-205) ; vides :
	// relais sans mot de passe. Le réglage de l'espace administrateur
	// (RG-ADM-11) l'emporte sur ces variables.
	SMTPUtilisateur string
	SMTPMotDePasse  string
	Expediteur      string // NAUTILINK_EXPEDITEUR, adresse de l'expéditeur
	// AdressePublique : NAUTILINK_ADRESSE_PUBLIQUE, adresse vue des
	// utilisateurs, chemin compris (https://app.nautilink.org/nautilink, D-237),
	// pour les liens des e-mails ; vide : déduite de la requête.
	AdressePublique string
	// Identifiants clients OAuth (NAUTILINK_GOOGLE_CLIENTS,
	// NAUTILINK_APPLE_CLIENTS, séparés par des virgules) : vides, la
	// connexion par Google ou par Apple est désactivée.
	GoogleClients []string
	AppleClients  []string

	// Connexion par Google et par Apple sur l'Application web (TODO-6.22) :
	// identifiant client et secret OAuth « Application Web » de Google ;
	// « Services ID » d'Apple, identifiant d'équipe, identifiant et fichier
	// .p8 de la clé « Sign in with Apple ».
	GoogleWebClient, GoogleWebSecret        string
	AppleWebClient, AppleEquipe, AppleCleID string
	AppleCle                                string
	// Admins : NAUTILINK_ADMINS, adresses e-mail des administrateurs,
	// séparées par des virgules (RG-ADM-07) ; vide : espace
	// administrateur fermé.
	Admins []string
	// CopieForum : NAUTILINK_COPIE_FORUM, adresse qui reçoit une copie de
	// chaque message du forum (RG-WEB-18, D-317) ; « - » : aucune copie.
	CopieForum string
	// Nominatim : NAUTILINK_NOMINATIM, adresse du service de géocodage
	// inverse (D-96), ex. https://nominatim.openstreetmap.org ; vide : pas de
	// nom de lieu, les coordonnées en tiennent lieu (RG-NAV-16, RG-JRN-10).
	Nominatim string
	// Overpass : NAUTILINK_OVERPASS, service des côtes de la route à la
	// voile (RG-NAV-89) ; « non » : pas de route en ligne.
	Overpass string
	// MeteoFrance : NAUTILINK_METEOFRANCE, identifiant d'application OAuth2
	// de Météo-France encodé pour « Authorization: Basic » (RG-NAV-38,
	// D-172), jamais écrit dans le dépôt ; vide : pas de météo relevée.
	MeteoFrance string
	// Température de l'eau (RG-NAV-83) ; vide : service éteint. HTMNET :
	// NAUTILINK_HTMNET, demande tabledap JSON complète ; Open-Meteo Marine :
	// NAUTILINK_OPENMETEO. Seuils d'HTMNET non décidés (Q-28dec26-08:47-884).
	HTMNET, OpenMeteo                 string
	HTMNETDistanceKm, HTMNETAgeHeures float64
	// Couverture : NAUTILINK_COUVERTURE, dossier des grilles et des dalles de
	// couverture de l'Arcep préparées par le service « couverture » (RG-NAV-58,
	// D-381) ; vide : « pas de carte » partout.
	Couverture string
	// MiseAJour : NAUTILINK_MISE_A_JOUR, adresse de l'API du service de mise
	// à jour (Watchtower, D-292), ex. http://mise-a-jour:8080/v1/update ;
	// vide : pas de mise à jour automatique. MiseAJourJeton :
	// NAUTILINK_MISE_A_JOUR_JETON, son jeton.
	MiseAJour      string
	MiseAJourJeton string
	// CleSecrets : NAUTILINK_CLE_SECRETS, clé AES-256 en base64 des secrets
	// gardés en base (D-437) ; vide : en clair.
	CleSecrets string

	// Achats intégrés (RG-ECO-11, TODO-5.8, TODO-10.6) ; vides : achat refusé
	// avec le code achat_non_configure.
	Produit          string // NAUTILINK_PRODUIT, identifiant de l'achat unique de 10 ans
	GooglePlayCompte string // NAUTILINK_GOOGLE_PLAY_COMPTE, fichier JSON du compte de service
	GooglePlayPaquet string // NAUTILINK_GOOGLE_PLAY_PAQUET, nom du paquet Android
	AppStoreCle      string // NAUTILINK_APP_STORE_CLE, fichier .p8 de l'App Store Server API
	AppStoreCleID    string // NAUTILINK_APP_STORE_CLE_ID
	AppStoreEmetteur string // NAUTILINK_APP_STORE_EMETTEUR, « Issuer ID »
	AppleBundle      string // NAUTILINK_APPLE_BUNDLE, identifiant de l'application iPhone
	// Roadlink (A8) : produit payant, paquet Android et identifiant iPhone.
	RoadlinkProduit string // NAUTILINK_ROADLINK_PRODUIT
	RoadlinkPaquet  string // NAUTILINK_ROADLINK_GOOGLE_PLAY_PAQUET
	RoadlinkBundle  string // NAUTILINK_ROADLINK_APPLE_BUNDLE
	AppStoreSandbox bool   // NAUTILINK_APP_STORE_SANDBOX=1 : achats d'essai

	// Paiement Web par Stripe (RG-ECO-11, TODO-6.7) ; vides : achat refusé
	// (achat_non_configure), avis de Stripe refusés.
	StripeCle          string // NAUTILINK_STRIPE_CLE, clé secrète de l'API Stripe
	StripeSecretRappel string // NAUTILINK_STRIPE_SECRET_RAPPEL, secret de signature des avis

	// Notifications push (RG-IOS-06, RG-AND-08, D-86) ; vides : pas de push.
	FCMCompte string // NAUTILINK_FCM_COMPTE, fichier JSON du compte de service Firebase
	APNsCle   string // NAUTILINK_APNS_CLE, fichier .p8 d'APNs
	// VapidPrivee : NAUTILINK_VAPID_PRIVEE, clé privée VAPID (P-256, 32
	// octets en base64url) des notifications Web Push ; VapidSujet :
	// NAUTILINK_VAPID_SUJET, « mailto: » de contact (TODO-6.81).
	VapidPrivee, VapidSujet string
	APNsCleID               string // NAUTILINK_APNS_CLE_ID
	APNsEquipe              string // NAUTILINK_APNS_EQUIPE, « Team ID »
	APNsSandbox             bool   // NAUTILINK_APNS_SANDBOX=1 : applications d'essai

	// SMS envoyés par le serveur par l'API d'Octopush (RG-SMS-11, D-313) ;
	// identifiant ou clé vides : aucun SMS du serveur (statut
	// « non_configure »).
	OctopushLogin       string // NAUTILINK_OCTOPUSH_LOGIN, adresse e-mail du compte (en-tête api-login)
	OctopushCle         string // NAUTILINK_OCTOPUSH_CLE, clé de l'API (en-tête api-key)
	OctopushExpediteur  string // NAUTILINK_OCTOPUSH_EXPEDITEUR, 3 à 11 lettres ou chiffres ; « NautiLink » par défaut
	OctopushAdresse     string // NAUTILINK_OCTOPUSH_ADRESSE, adresse de l'API (essais) ; https://api.octopush.com/v1/public par défaut
	OctopushSimulation  bool   // NAUTILINK_OCTOPUSH_SIMULATION=1 : simulation_mode, rien n'est envoyé ni facturé
	OctopushJetonRappel string // NAUTILINK_OCTOPUSH_JETON, secret de l'adresse des accusés de réception ; vide : accusés refusés
}

func configDepuisEnv() config {
	return config{
		Adresse:         env("NAUTILINK_ADRESSE", ":8080"),
		Chemin:          normaliserChemin(os.Getenv("NAUTILINK_CHEMIN")),
		CheminAdmin:     normaliserChemin(os.Getenv("NAUTILINK_CHEMIN_ADMIN")),
		BaseDeDonnees:   os.Getenv("NAUTILINK_BASE"),
		SMTPHote:        os.Getenv("NAUTILINK_SMTP_HOTE"),
		SMTPPort:        env("NAUTILINK_SMTP_PORT", "25"),
		SMTPUtilisateur: os.Getenv("NAUTILINK_SMTP_UTILISATEUR"),
		SMTPMotDePasse:  os.Getenv("NAUTILINK_SMTP_MOT_DE_PASSE"),
		Expediteur:      env("NAUTILINK_EXPEDITEUR", "nautilink@moulard.org"),

		AdressePublique: strings.TrimRight(strings.TrimSpace(os.Getenv("NAUTILINK_ADRESSE_PUBLIQUE")), "/"),
		GoogleClients:   liste(os.Getenv("NAUTILINK_GOOGLE_CLIENTS")),
		AppleClients:    liste(os.Getenv("NAUTILINK_APPLE_CLIENTS")),
		GoogleWebClient: strings.TrimSpace(os.Getenv("NAUTILINK_GOOGLE_WEB_CLIENT")),
		GoogleWebSecret: strings.TrimSpace(os.Getenv("NAUTILINK_GOOGLE_WEB_SECRET")),
		AppleWebClient:  strings.TrimSpace(os.Getenv("NAUTILINK_APPLE_WEB_CLIENT")),
		AppleEquipe:     strings.TrimSpace(os.Getenv("NAUTILINK_APPLE_EQUIPE")),
		AppleCleID:      strings.TrimSpace(os.Getenv("NAUTILINK_APPLE_CLE_ID")),
		AppleCle:        strings.TrimSpace(os.Getenv("NAUTILINK_APPLE_CLE")),
		Admins:          liste(strings.ToLower(os.Getenv("NAUTILINK_ADMINS"))),
		CopieForum:      env("NAUTILINK_COPIE_FORUM", "nautilink.admin@gmail.com"),
		Nominatim:       strings.TrimRight(strings.TrimSpace(os.Getenv("NAUTILINK_NOMINATIM")), "/"),
		Overpass:        env("NAUTILINK_OVERPASS", "https://overpass-api.de/api/interpreter"),
		MeteoFrance:     strings.TrimSpace(os.Getenv("NAUTILINK_METEOFRANCE")),
		HTMNET:          strings.TrimSpace(os.Getenv("NAUTILINK_HTMNET")),
		OpenMeteo:       strings.TrimSpace(os.Getenv("NAUTILINK_OPENMETEO")),

		HTMNETDistanceKm: nombrePositif(os.Getenv("NAUTILINK_HTMNET_DISTANCE_KM"), 5),
		HTMNETAgeHeures:  nombrePositif(os.Getenv("NAUTILINK_HTMNET_AGE_HEURES"), 3),
		Couverture:       strings.TrimSpace(os.Getenv("NAUTILINK_COUVERTURE")),
		MiseAJour:        strings.TrimSpace(os.Getenv("NAUTILINK_MISE_A_JOUR")),
		MiseAJourJeton:   os.Getenv("NAUTILINK_MISE_A_JOUR_JETON"),
		CleSecrets:       os.Getenv("NAUTILINK_CLE_SECRETS"),

		Produit:            env("NAUTILINK_PRODUIT", "nautilink_abonnement_10_ans"),
		GooglePlayCompte:   os.Getenv("NAUTILINK_GOOGLE_PLAY_COMPTE"),
		GooglePlayPaquet:   env("NAUTILINK_GOOGLE_PLAY_PAQUET", "fr.nautilink.nautilink"),
		AppStoreCle:        os.Getenv("NAUTILINK_APP_STORE_CLE"),
		AppStoreCleID:      os.Getenv("NAUTILINK_APP_STORE_CLE_ID"),
		AppStoreEmetteur:   os.Getenv("NAUTILINK_APP_STORE_EMETTEUR"),
		AppleBundle:        env("NAUTILINK_APPLE_BUNDLE", "org.moulard.nautilink"),
		RoadlinkProduit:    env("NAUTILINK_ROADLINK_PRODUIT", "roadlink_abonnement_10_ans"),
		RoadlinkPaquet:     env("NAUTILINK_ROADLINK_GOOGLE_PLAY_PAQUET", "org.moulard.roadlink"),
		RoadlinkBundle:     env("NAUTILINK_ROADLINK_APPLE_BUNDLE", "org.moulard.roadlink"),
		AppStoreSandbox:    os.Getenv("NAUTILINK_APP_STORE_SANDBOX") == "1",
		StripeCle:          os.Getenv("NAUTILINK_STRIPE_CLE"),
		StripeSecretRappel: os.Getenv("NAUTILINK_STRIPE_SECRET_RAPPEL"),
		FCMCompte:          os.Getenv("NAUTILINK_FCM_COMPTE"),
		APNsCle:            os.Getenv("NAUTILINK_APNS_CLE"),
		APNsCleID:          os.Getenv("NAUTILINK_APNS_CLE_ID"),
		APNsEquipe:         os.Getenv("NAUTILINK_APNS_EQUIPE"),
		APNsSandbox:        os.Getenv("NAUTILINK_APNS_SANDBOX") == "1",
		VapidPrivee:        os.Getenv("NAUTILINK_VAPID_PRIVEE"),
		VapidSujet:         os.Getenv("NAUTILINK_VAPID_SUJET"),

		OctopushLogin:       strings.TrimSpace(os.Getenv("NAUTILINK_OCTOPUSH_LOGIN")),
		OctopushCle:         strings.TrimSpace(os.Getenv("NAUTILINK_OCTOPUSH_CLE")),
		OctopushExpediteur:  env("NAUTILINK_OCTOPUSH_EXPEDITEUR", "NautiLink"),
		OctopushAdresse:     strings.TrimRight(env("NAUTILINK_OCTOPUSH_ADRESSE", "https://api.octopush.com/v1/public"), "/"),
		OctopushSimulation:  os.Getenv("NAUTILINK_OCTOPUSH_SIMULATION") == "1",
		OctopushJetonRappel: strings.TrimSpace(os.Getenv("NAUTILINK_OCTOPUSH_JETON")),
	}
}

func env(nom, defaut string) string {
	if v := os.Getenv(nom); v != "" {
		return v
	}
	return defaut
}

func liste(v string) []string {
	var l []string
	for _, e := range strings.Split(v, ",") {
		if e = strings.TrimSpace(e); e != "" {
			l = append(l, e)
		}
	}
	return l
}

// cheminAdmin : chemin de l'espace administrateur, séparé de celui de
// l'Application web (D-312) : « /nautilink-admin » pour « /nautilink »,
// « /admin » à la racine, sauf NAUTILINK_CHEMIN_ADMIN.
func (c config) cheminAdmin() string {
	switch {
	case c.CheminAdmin != "":
		return c.CheminAdmin
	case c.Chemin == "":
		return "/admin"
	}
	return c.Chemin + "-admin"
}

// normaliserChemin : "nautilink/", "/nautilink" → "/nautilink" ; "", "/" → "".
func normaliserChemin(c string) string {
	c = strings.Trim(strings.TrimSpace(c), "/")
	if c == "" {
		return ""
	}
	return "/" + c
}

// portDe : ":8080" ou "0.0.0.0:8080" → ":8080".
func portDe(adresse string) string {
	if i := strings.LastIndex(adresse, ":"); i >= 0 {
		return adresse[i:]
	}
	return ":" + adresse
}

// nombrePositif : valeur d'une variable, ou le défaut si elle est vide ou
// invalide.
func nombrePositif(v string, defaut float64) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || n <= 0 {
		return defaut
	}
	return n
}
