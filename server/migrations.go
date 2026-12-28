package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// migrations : schéma de la base, appliqué au démarrage du serveur dans
// l'ordre, chacune une seule fois (table schema_migrations). Une migration
// publiée n'est jamais modifiée ni retirée : on en ajoute une à la fin, sans
// perte des données existantes (ajouts de tables, de colonnes, d'index).
var migrations = []string{
	// 1 — TODO-4.1 : comptes, identités Google et Apple, sessions, jetons envoyés par e-mail.
	`CREATE TABLE utilisateurs (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		email text NOT NULL UNIQUE,
		email_verifie_le timestamptz,
		mot_de_passe text NOT NULL DEFAULT '',
		nom text NOT NULL,
		telephone text,
		recevoir_sms boolean NOT NULL DEFAULT false,
		langue text NOT NULL DEFAULT 'fr',
		emails_debut boolean NOT NULL DEFAULT true,
		push_debut boolean NOT NULL DEFAULT true,
		push_fin boolean NOT NULL DEFAULT true,
		push_photo boolean NOT NULL DEFAULT true,
		push_position_en_retard boolean NOT NULL DEFAULT true,
		avertissement_version text NOT NULL,
		avertissement_accepte_le timestamptz NOT NULL,
		cree_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE TABLE identites_externes (
		fournisseur text NOT NULL,
		sujet text NOT NULL,
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		cree_le timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (fournisseur, sujet)
	);
	CREATE TABLE sessions (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		jeton_acces bytea NOT NULL UNIQUE,
		jeton_renouvellement bytea UNIQUE,
		support text NOT NULL,
		appareil_id uuid,
		creee_le timestamptz NOT NULL DEFAULT now(),
		derniere_utilisation timestamptz NOT NULL DEFAULT now()
	);
	CREATE INDEX sessions_utilisateur ON sessions (utilisateur_id);
	CREATE TABLE jetons_email (
		jeton bytea PRIMARY KEY,
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		objet text NOT NULL,
		email text NOT NULL,
		expire_le timestamptz NOT NULL,
		utilise_le timestamptz
	);`,

	// 2 — TODO-4.2 : téléphones des utilisateurs, bateaux et leur fiche, téléphone associé.
	`CREATE TABLE appareils (
		id uuid PRIMARY KEY,
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		plateforme text NOT NULL,
		nom text NOT NULL DEFAULT '',
		jeton_push text,
		version_application text NOT NULL DEFAULT '',
		mis_a_jour_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE INDEX appareils_utilisateur ON appareils (utilisateur_id);
	CREATE TABLE bateaux (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		proprietaire_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		nom text NOT NULL,
		type text NOT NULL,
		longueur_metres double precision,
		immatriculation text NOT NULL DEFAULT '',
		port_attache text NOT NULL DEFAULT '',
		moteur text NOT NULL DEFAULT '',
		autonomie text NOT NULL DEFAULT '',
		capacite_carburant_litres double precision,
		vitesse_noeuds double precision,
		tirant_eau_metres double precision,
		photo bytea,
		appareil_associe_id uuid REFERENCES appareils ON DELETE SET NULL,
		cree_le timestamptz NOT NULL DEFAULT now(),
		modifie_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE INDEX bateaux_proprietaire ON bateaux (proprietaire_id);`,

	// 3 — TODO-4.3 : contacts (suppressions gardées pour la synchronisation),
	// invitations, accès des suiveurs. « modification » : rang de la dernière
	// modification, curseur « depuis » de la synchronisation (RG-CTC-03).
	`CREATE SEQUENCE modifications;
	CREATE TABLE contacts (
		id uuid PRIMARY KEY,
		navigateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		nom text NOT NULL,
		telephone text,
		email text,
		suiveur boolean NOT NULL,
		contact_sos boolean NOT NULL,
		perimetre text,
		navigation_id uuid,
		utilisateur_id uuid REFERENCES utilisateurs ON DELETE SET NULL,
		version integer NOT NULL DEFAULT 1,
		modification bigint NOT NULL DEFAULT nextval('modifications'),
		modifie_le timestamptz NOT NULL DEFAULT now(),
		supprime_le timestamptz
	);
	CREATE INDEX contacts_navigateur ON contacts (navigateur_id, modification);
	CREATE TABLE invitations (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		navigateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		contact_id uuid REFERENCES contacts ON DELETE SET NULL,
		canal text NOT NULL,
		email text,
		telephone text,
		perimetre text NOT NULL,
		navigation_id uuid,
		jeton text NOT NULL UNIQUE,
		etat text NOT NULL DEFAULT 'envoyee',
		creee_le timestamptz NOT NULL DEFAULT now(),
		acceptee_le timestamptz,
		acceptee_par uuid REFERENCES utilisateurs ON DELETE SET NULL
	);
	CREATE INDEX invitations_contact ON invitations (contact_id);
	CREATE TABLE acces (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		navigateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		suiveur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		perimetre text NOT NULL,
		navigation_id uuid,
		contact_id uuid REFERENCES contacts ON DELETE SET NULL,
		accorde_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE UNIQUE INDEX acces_unique ON acces (navigateur_id, suiveur_id,
		coalesce(navigation_id, '00000000-0000-0000-0000-000000000000'));
	CREATE INDEX acces_suiveur ON acces (suiveur_id);`,

	// 4 — TODO-4.4 : paramètres généraux ; null : jamais réglé (D-109).
	`CREATE TABLE parametres (
		utilisateur_id uuid PRIMARY KEY REFERENCES utilisateurs ON DELETE CASCADE,
		sms_actifs boolean,
		sms_debut boolean,
		sms_positions_automatiques boolean,
		sms_positions_manuelles boolean,
		sms_notes boolean,
		sms_photos boolean,
		sms_notes_vocales boolean,
		sms_fin boolean,
		photo_en_mms boolean,
		frequence_par_defaut integer,
		version integer NOT NULL DEFAULT 0,
		modifie_le timestamptz NOT NULL DEFAULT now()
	);`,

	// 5 — TODO-7.1 : espace administrateur : sessions distinctes (RG-ADM-01),
	// journal des actions gardé une semaine (RG-ADM-03, RG-DON-02, D-202), annonces en
	// bandeau et leur fermeture par l'utilisateur (RG-ADM-06).
	`CREATE TABLE sessions_admin (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		jeton bytea NOT NULL UNIQUE,
		creee_le timestamptz NOT NULL DEFAULT now(),
		derniere_utilisation timestamptz NOT NULL DEFAULT now()
	);
	CREATE TABLE journal_admin (
		id bigserial PRIMARY KEY,
		le timestamptz NOT NULL DEFAULT now(),
		admin_id uuid,
		admin_email text NOT NULL,
		action text NOT NULL,
		ressource text NOT NULL,
		cible text NOT NULL DEFAULT '',
		details jsonb
	);
	CREATE INDEX journal_admin_le ON journal_admin (le);
	CREATE TABLE annonces (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		texte text NOT NULL,
		fin_le timestamptz,
		creee_par text NOT NULL,
		creee_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE TABLE annonces_fermees (
		annonce_id uuid NOT NULL REFERENCES annonces ON DELETE CASCADE,
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		fermee_le timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (annonce_id, utilisateur_id)
	);`,

	// 6 — LOT-9 (TODO-4.5 à TODO-4.8) : navigations (heures enregistrées par
	// le téléphone et heures affichées, clôture automatique, corbeille),
	// journal de bord, fichiers, retraits d'une seule navigation, cache des
	// noms de lieux, abonnements, alertes SOS et statuts de leurs SMS.
	// Une navigation est en cours tant que fin_enregistree est vide.
	`CREATE TABLE navigations (
		id uuid PRIMARY KEY,
		navigateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		bateau_id uuid NOT NULL REFERENCES bateaux ON DELETE CASCADE,
		appareil_id uuid NOT NULL,
		nom text NOT NULL,
		destination jsonb,
		frequence_minutes integer NOT NULL,
		parametres jsonb,
		personnes_a_bord integer NOT NULL,
		personnes_alertees uuid[],
		debut_enregistre timestamptz NOT NULL,
		fin_enregistree timestamptz,
		debut timestamptz NOT NULL,
		fin timestamptz,
		meteo_depart jsonb,
		meteo_arrivee jsonb,
		epuise_le timestamptz,
		cloture_automatique_le timestamptz,
		supprimee_le timestamptz,
		empreinte bytea NOT NULL,
		version integer NOT NULL DEFAULT 1,
		creee_le timestamptz NOT NULL DEFAULT now(),
		modifiee_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE INDEX navigations_navigateur ON navigations (navigateur_id, debut_enregistre);
	CREATE UNIQUE INDEX navigations_bateau_en_cours ON navigations (bateau_id) WHERE fin_enregistree IS NULL;
	CREATE UNIQUE INDEX navigations_appareil_en_cours ON navigations (appareil_id) WHERE fin_enregistree IS NULL;
	CREATE TABLE evenements (
		id uuid PRIMARY KEY,
		navigation_id uuid NOT NULL REFERENCES navigations ON DELETE CASCADE,
		type text NOT NULL,
		heure_acquisition timestamptz NOT NULL,
		numero_ordre integer,
		latitude double precision,
		longitude double precision,
		precision_metres double precision,
		heure_position timestamptz,
		gps_disponible boolean,
		lieu text,
		lieu_cherche boolean NOT NULL DEFAULT false,
		texte text,
		fichier_type text,
		fichier_taille integer,
		fichier_duree integer,
		origine text,
		alerte_sos_id uuid,
		empreinte bytea NOT NULL,
		recu_le timestamptz NOT NULL DEFAULT now(),
		modification bigint NOT NULL DEFAULT nextval('modifications'),
		supprime_le timestamptz
	);
	CREATE INDEX evenements_navigation ON evenements (navigation_id, heure_acquisition);
	CREATE INDEX evenements_modification ON evenements (navigation_id, modification);
	CREATE INDEX evenements_lieu ON evenements (id) WHERE latitude IS NOT NULL AND NOT lieu_cherche;
	CREATE TABLE fichiers (
		evenement_id uuid PRIMARY KEY REFERENCES evenements ON DELETE CASCADE,
		type_media text NOT NULL,
		contenu bytea NOT NULL,
		recu_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE TABLE retraits_navigation (
		navigation_id uuid NOT NULL REFERENCES navigations ON DELETE CASCADE,
		suiveur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		retire_le timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (navigation_id, suiveur_id)
	);
	CREATE TABLE lieux (
		latitude integer NOT NULL,
		longitude integer NOT NULL,
		nom text,
		cherche_le timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (latitude, longitude)
	);
	CREATE TABLE abonnements (
		utilisateur_id uuid PRIMARY KEY REFERENCES utilisateurs ON DELETE CASCADE,
		canal text NOT NULL,
		debut timestamptz NOT NULL,
		fin timestamptz NOT NULL,
		reference text NOT NULL DEFAULT ''
	);
	CREATE TABLE alertes_sos (
		id uuid PRIMARY KEY,
		navigateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		bateau_id uuid NOT NULL REFERENCES bateaux ON DELETE CASCADE,
		navigation_id uuid REFERENCES navigations ON DELETE SET NULL,
		appareil_id uuid,
		heure_declenchement timestamptz NOT NULL,
		latitude double precision,
		longitude double precision,
		precision_metres double precision,
		heure_position timestamptz,
		nature_position text NOT NULL,
		probleme text,
		personnes_a_bord integer,
		emails_envoyes_a text[] NOT NULL DEFAULT '{}',
		empreinte bytea NOT NULL,
		recue_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE INDEX alertes_sos_bateau ON alertes_sos (bateau_id, heure_declenchement);
	CREATE TABLE statuts_sms (
		alerte_id uuid NOT NULL REFERENCES alertes_sos ON DELETE CASCADE,
		telephone text NOT NULL,
		rang integer NOT NULL,
		contact_id uuid,
		statut text NOT NULL,
		essais integer NOT NULL DEFAULT 0,
		mis_a_jour_le timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (alerte_id, telephone, rang)
	);`,

	// 7 — RG-SOS-21, D-122 : date de création des contacts, pour prévenir
	// d'un SOS un contact SOS ajouté après le démarrage de la navigation.
	// Contacts déjà enregistrés : au plus tôt la date de leur dernière
	// modification et le démarrage de la première navigation de leur
	// navigateur, pour qu'ils restent traités comme avant (une personne
	// décochée au démarrage n'est pas prévenue pour autant).
	`ALTER TABLE contacts ADD COLUMN creee_le timestamptz;
	UPDATE contacts c SET creee_le = least(c.modifie_le,
		(SELECT min(n.creee_le) FROM navigations n WHERE n.navigateur_id = c.navigateur_id));
	ALTER TABLE contacts ALTER COLUMN creee_le SET DEFAULT now(), ALTER COLUMN creee_le SET NOT NULL;`,
	// 8 — notifications push : position en retard notifiée une seule fois
	// jusqu'à la position suivante (RG-IOS-06, D-84).
	`ALTER TABLE navigations ADD COLUMN retard_push_le timestamptz;`,
	// 9 — RG-PRM-07, D-146 : décalage horaire du téléphone, en minutes, pour
	// l'heure locale des messages envoyés ; nul avant cette migration.
	`ALTER TABLE navigations ADD COLUMN decalage_minutes integer;
	ALTER TABLE alertes_sos ADD COLUMN decalage_minutes integer;`,
	// 10 — RG-JRN-11, D-154 : type de SMS « Incidents - avaries » ; null :
	// jamais réglé, comme les autres types (valeurs d'un nouveau compte :
	// RG-PRM-06, TODO-4.9).
	`ALTER TABLE parametres ADD COLUMN sms_incidents boolean;`,
	// 11 — D-160 : « Rester connecté » sur l'Application web et l'espace
	// administrateur : cookie persistant si coché, de session sinon. Sessions
	// déjà ouvertes : persistantes, comme avant.
	`ALTER TABLE sessions ADD COLUMN persistante boolean NOT NULL DEFAULT true;
	ALTER TABLE sessions_admin ADD COLUMN persistante boolean NOT NULL DEFAULT true;`,
	// 12 — RG-NAV-36, D-164 : chef de bord saisi ; null : le navigateur.
	`ALTER TABLE navigations ADD COLUMN chef_de_bord text;`,
	// 13 — RG-WEB-06, D-163 : navigation démarrée sur l'Application web, sans
	// téléphone, jusqu'au premier envoi du téléphone associé du bateau.
	`ALTER TABLE navigations ALTER COLUMN appareil_id DROP NOT NULL;`,
	// 14 — RG-ADM-08, D-174 : réglages du serveur posés dans l'espace
	// administrateur (code d'accès à Météo-France) ; jamais rendus par l'API.
	`CREATE TABLE reglages (
		cle text PRIMARY KEY,
		valeur text NOT NULL,
		modifie_le timestamptz NOT NULL DEFAULT now(),
		modifie_par text NOT NULL
	);`,
	// 15 — RG-NAV-39, D-177 : téléphones du compte qui ont rejoint une
	// navigation démarrée par un autre téléphone.
	`CREATE TABLE navigations_rejointes (
		navigation_id uuid NOT NULL REFERENCES navigations ON DELETE CASCADE,
		appareil_id uuid NOT NULL REFERENCES appareils ON DELETE CASCADE,
		rejointe_le timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (navigation_id, appareil_id)
	);
	CREATE INDEX navigations_rejointes_appareil ON navigations_rejointes (appareil_id);`,
	// 16 — D-187, D-188 : que des amis, jusque dans la base. Colonnes
	// renommées, sans perte de données : « invite » (ami invité, accès non
	// retiré), « avec_telephone » (ancienne case qui ne sert plus, remplie
	// par « a un numéro »), « ami_id » des accès et des retraits.
	`ALTER TABLE contacts RENAME COLUMN suiveur TO invite;
	ALTER TABLE contacts RENAME COLUMN contact_sos TO avec_telephone;
	ALTER TABLE acces RENAME COLUMN suiveur_id TO ami_id;
	ALTER TABLE acces RENAME CONSTRAINT acces_suiveur_id_fkey TO acces_ami_id_fkey;
	ALTER INDEX acces_suiveur RENAME TO acces_ami;
	ALTER TABLE retraits_navigation RENAME COLUMN suiveur_id TO ami_id;
	ALTER TABLE retraits_navigation RENAME CONSTRAINT retraits_navigation_suiveur_id_fkey TO retraits_navigation_ami_id_fkey;`,
	// 17 — RG-CTC-06, D-197 : une adresse e-mail désigne une seule personne,
	// sans tenir compte des majuscules (les adresses sont déjà enregistrées
	// en minuscules, normaliserEmail).
	`CREATE UNIQUE INDEX utilisateurs_email_minuscules ON utilisateurs (lower(email));`,
	// 18 — RG-PAR-05, D-197 : une invitation non acceptée expire au bout d'un
	// mois. Invitations déjà en attente : un mois à partir de la migration
	// (valeur par défaut calculée une fois pour les lignes existantes).
	`ALTER TABLE invitations ADD COLUMN expire_le timestamptz NOT NULL DEFAULT now() + interval '1 month';`,
	// 19 — RG-NAV-40, D-197 : numéro de chaque navigation pour son bateau
	// (1, 2, 3… dans l'ordre de démarrage). Navigations existantes, corbeille
	// comprise : numérotées dans l'ordre de leur début enregistré. Le
	// compteur du bateau garde le dernier numéro donné, pour ne jamais
	// réutiliser celui d'une navigation supprimée.
	`ALTER TABLE navigations ADD COLUMN numero integer;
	UPDATE navigations n SET numero = r.rang FROM (
		SELECT id, row_number() OVER (PARTITION BY bateau_id ORDER BY debut_enregistre, id) AS rang FROM navigations) r
	WHERE n.id = r.id;
	ALTER TABLE navigations ALTER COLUMN numero SET NOT NULL;
	ALTER TABLE bateaux ADD COLUMN navigations_numerotees integer NOT NULL DEFAULT 0;
	UPDATE bateaux b SET navigations_numerotees = coalesce((SELECT max(numero) FROM navigations WHERE bateau_id = b.id), 0);`,
	// 20 : consommation du système relevée toutes les 5 minutes et gardée
	// 30 jours, pour l'espace administrateur (TODO-7.4, RG-ADM-10) ; en %,
	// processeur absent au premier relevé après un démarrage.
	`CREATE TABLE mesures_systeme (
		le timestamptz PRIMARY KEY DEFAULT now(),
		processeur real,
		memoire real,
		disque real
	);`,
	// 21 : fond d'écran personnel du compte (TODO-4.21, RG-PRM-08).
	`CREATE TABLE fonds_ecran (
		utilisateur_id uuid PRIMARY KEY REFERENCES utilisateurs ON DELETE CASCADE,
		contenu bytea NOT NULL,
		type text NOT NULL,
		modifie_le timestamptz NOT NULL DEFAULT now()
	);`,
	// 22 — RG-PAR-14, D-207 : ami dont le navigateur a retiré les accès
	// (RG-PAR-06, retrait global ou suppression de l'ami) : une invitation
	// qu'il fait accepter ensuite au navigateur ne les lui redonne pas.
	// Amis existants : accès déjà accordés par une invitation acceptée et
	// retirés depuis.
	`ALTER TABLE contacts ADD COLUMN acces_retire boolean NOT NULL DEFAULT false;
	UPDATE contacts c SET acces_retire = true
	WHERE (NOT c.invite OR c.supprime_le IS NOT NULL) AND c.utilisateur_id IS NOT NULL
		AND EXISTS (SELECT 1 FROM invitations i WHERE i.contact_id = c.id AND i.etat = 'acceptee')
		AND NOT EXISTS (SELECT 1 FROM acces a WHERE a.navigateur_id = c.navigateur_id AND a.ami_id = c.utilisateur_id);`,
	// 23 — RG-NOT-08, D-209 : file des e-mails à envoyer, réessayés chaque
	// minute pendant 24 heures ; invitation dont l'e-mail est parti
	// (invitations par e-mail passées : réputées parties).
	`CREATE TABLE emails_a_envoyer (
		id bigserial PRIMARY KEY,
		destinataire text NOT NULL,
		sujet text NOT NULL,
		texte text NOT NULL,
		invitation_id uuid REFERENCES invitations ON DELETE CASCADE,
		cree_le timestamptz NOT NULL,
		essai_le timestamptz,
		essais integer NOT NULL DEFAULT 0,
		erreur text
	);
	ALTER TABLE invitations ADD COLUMN email_parti_le timestamptz;
	UPDATE invitations SET email_parti_le = creee_le WHERE canal = 'email';`,
	// 24 — RG-NAV-25, D-210 : cases « Alerte seulement », « E-mail » et
	// « SMS » de chaque ami au démarrage ; nulles pour les navigations
	// d'avant : « Alerte seulement » réputée cochée.
	`ALTER TABLE navigations ADD COLUMN cases_amis jsonb;`,
	// 25 — RG-NAV-03, RG-NAV-42, D-217 : un bateau peut avoir deux
	// navigations en cours quand l'une y est rattachée par « Paramètres
	// navigation » ; le démarrage le vérifie lui-même.
	`DROP INDEX navigations_bateau_en_cours;`,
	// 26 — RG-WEB-05, D-212 : position choisie sur la carte de
	// l'Application web, marquée dans le journal et l'alerte SOS.
	`ALTER TABLE evenements ADD COLUMN position_choisie boolean NOT NULL DEFAULT false;
	ALTER TABLE alertes_sos ADD COLUMN position_choisie boolean NOT NULL DEFAULT false;`,
	// 27 — RG-ADM-12, RG-DON-02, D-213 : dernière connexion, dernière
	// activité, hits par compte et par jour (un an), actions métier de
	// chaque compte (30 jours).
	`ALTER TABLE utilisateurs ADD COLUMN derniere_connexion timestamptz, ADD COLUMN derniere_activite timestamptz;
	CREATE TABLE hits_jour (
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		jour date NOT NULL,
		nombre integer NOT NULL,
		PRIMARY KEY (utilisateur_id, jour)
	);
	CREATE INDEX hits_jour_jour ON hits_jour (jour);
	CREATE TABLE actions_compte (
		id bigserial PRIMARY KEY,
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		le timestamptz NOT NULL DEFAULT now(),
		action text NOT NULL,
		support text NOT NULL,
		session_id uuid
	);
	CREATE INDEX actions_compte_utilisateur ON actions_compte (utilisateur_id, le DESC);
	CREATE INDEX actions_compte_le ON actions_compte (le);
	CREATE INDEX actions_compte_session ON actions_compte (session_id) WHERE support = 'mobile';`,
	// 28 — RG-NOT-10, D-224 : version HTML de chaque e-mail de la file
	// (présentation commune) ; nulle : HTML fabriqué depuis le texte.
	`ALTER TABLE emails_a_envoyer ADD COLUMN html text;`,
	// 29 — RG-PAR-15, D-233 : lien public d'une navigation (jeton secret,
	// nul : pas de lien) et réglage du compte « Lien public pour mes
	// nouvelles navigations », coché par défaut ; les navigations déjà là
	// reçoivent leur lien.
	`ALTER TABLE utilisateurs ADD COLUMN lien_public boolean NOT NULL DEFAULT true;
	ALTER TABLE navigations ADD COLUMN jeton_public text UNIQUE;
	UPDATE navigations SET jeton_public = replace(gen_random_uuid()::text || gen_random_uuid()::text, '-', '');`,
	// 30 — RG-BAT-01, D-245 : longueur du bateau en pieds (les longueurs en
	// mètres déjà saisies sont converties ; longueur_metres n'est plus lue
	// ni écrite) et largeur en mètres.
	`ALTER TABLE bateaux ADD COLUMN longueur_pieds double precision, ADD COLUMN largeur_metres double precision;
	UPDATE bateaux SET longueur_pieds = round((longueur_metres / 0.3048)::numeric, 2)::double precision
		WHERE longueur_metres IS NOT NULL;`,
	// 31 — D-256 : par défaut, les amis partagent les navigations. Amis
	// déjà rattachés à un compte (adresse confirmée), invités, sans
	// invitation annulée ni accès retirés (comptes supprimés puis recréés…) :
	// accès avec le périmètre de leur fiche (sqlPartageDesAmis, recopiée
	// pour rester figée) ; leurs invitations en attente acceptées.
	`WITH donnes AS (
		INSERT INTO acces (navigateur_id, ami_id, perimetre, navigation_id, contact_id)
		SELECT c.navigateur_id, c.utilisateur_id, coalesce(c.perimetre, 'navigateur'),
			CASE WHEN c.perimetre = 'navigation' THEN c.navigation_id END, c.id FROM contacts c
		WHERE c.utilisateur_id IS NOT NULL AND c.utilisateur_id <> c.navigateur_id AND c.invite AND NOT c.acces_retire
			AND c.supprime_le IS NULL AND (c.perimetre IS DISTINCT FROM 'navigation' OR c.navigation_id IS NOT NULL)
			AND EXISTS (SELECT 1 FROM utilisateurs u WHERE u.id = c.utilisateur_id AND u.email_verifie_le IS NOT NULL)
			AND coalesce((SELECT i.etat FROM invitations i WHERE i.contact_id = c.id ORDER BY i.creee_le DESC LIMIT 1), '') <> 'annulee'
		ON CONFLICT DO NOTHING RETURNING contact_id)
	UPDATE invitations i SET etat = 'acceptee', acceptee_le = now(), acceptee_par = c.utilisateur_id
	FROM contacts c WHERE i.contact_id = c.id AND i.etat = 'envoyee' AND c.id IN (SELECT contact_id FROM donnes);`,
	// 32 — RG-CPT-18 à RG-CPT-25, D-265 : compte par défaut, sans e-mail ni
	// mot de passe (adresse vide ''), libellé anonyme_<6 chiffres>, compteurs
	// d'envois du jour, avis de purge déjà envoyés.
	`ALTER TABLE utilisateurs DROP CONSTRAINT utilisateurs_email_key;
	DROP INDEX utilisateurs_email_minuscules;
	CREATE UNIQUE INDEX utilisateurs_email_minuscules ON utilisateurs (lower(email)) WHERE email <> '';
	ALTER TABLE utilisateurs ADD COLUMN par_defaut boolean NOT NULL DEFAULT false,
		ADD COLUMN libelle text UNIQUE, ADD COLUMN avis_purge integer NOT NULL DEFAULT 0;
	CREATE TABLE envois_par_defaut (
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		jour date NOT NULL,
		emails integer NOT NULL DEFAULT 0,
		sos integer NOT NULL DEFAULT 0,
		PRIMARY KEY (utilisateur_id, jour)
	);
	ALTER TABLE alertes_sos ADD COLUMN limite_par_defaut text NOT NULL DEFAULT '';`,
	// 33 — RG-PRM-06, D-304 : SMS de position à la main, de note, de photo et
	// de note vocale décochés aussi pour les comptes existants, à la demande
	// de l'utilisateur ; chacun peut les recocher.
	`UPDATE parametres SET sms_positions_manuelles = false, sms_notes = false, sms_photos = false,
		sms_notes_vocales = false, version = version + 1, modifie_le = now();`,
	// 34 — D-305 : un ami invité, rattaché à un compte existant, suit
	// d'office les navigations. Amis invités depuis la migration 31 qui
	// attendaient l'acceptation : même requête, recopiée pour rester figée.
	`WITH donnes AS (
		INSERT INTO acces (navigateur_id, ami_id, perimetre, navigation_id, contact_id)
		SELECT c.navigateur_id, c.utilisateur_id, coalesce(c.perimetre, 'navigateur'),
			CASE WHEN c.perimetre = 'navigation' THEN c.navigation_id END, c.id FROM contacts c
		WHERE c.utilisateur_id IS NOT NULL AND c.utilisateur_id <> c.navigateur_id AND c.invite AND NOT c.acces_retire
			AND c.supprime_le IS NULL AND (c.perimetre IS DISTINCT FROM 'navigation' OR c.navigation_id IS NOT NULL)
			AND EXISTS (SELECT 1 FROM utilisateurs u WHERE u.id = c.utilisateur_id AND u.email_verifie_le IS NOT NULL)
			AND coalesce((SELECT i.etat FROM invitations i WHERE i.contact_id = c.id ORDER BY i.creee_le DESC LIMIT 1), '') <> 'annulee'
		ON CONFLICT DO NOTHING RETURNING contact_id)
	UPDATE invitations i SET etat = 'acceptee', acceptee_le = now(), acceptee_par = c.utilisateur_id
	FROM contacts c WHERE i.contact_id = c.id AND i.etat = 'envoyee' AND c.id IN (SELECT contact_id FROM donnes);`,
	// 35 — RG-NAV-05, D-310 : 1 minute retirée des fréquences ; réglages et
	// navigations en cours à 1 minute passent à 15 minutes.
	`UPDATE parametres SET frequence_par_defaut = 15, version = version + 1, modifie_le = now() WHERE frequence_par_defaut = 1;
	UPDATE navigations SET frequence_minutes = 15, version = version + 1, modifiee_le = now()
		WHERE frequence_minutes = 1 AND fin_enregistree IS NULL;`,
	// 36 — RG-SMS-11 à RG-SMS-14, D-313 : SMS envoyés par le serveur
	// (Octopush) quand le téléphone ne les a pas envoyés. Navigations et
	// alertes déjà reçues : traitées, rien n'est envoyé pour elles.
	`ALTER TABLE navigations ADD COLUMN declare_sms boolean NOT NULL DEFAULT false,
		ADD COLUMN fin_recue_le timestamptz,
		ADD COLUMN sms_debut_traite_le timestamptz, ADD COLUMN sms_fin_traite_le timestamptz;
	UPDATE navigations SET sms_debut_traite_le = now(), sms_fin_traite_le = now();
	ALTER TABLE alertes_sos ADD COLUMN declare_sms boolean NOT NULL DEFAULT false,
		ADD COLUMN sms_serveur_traite_le timestamptz;
	UPDATE alertes_sos SET sms_serveur_traite_le = now();
	CREATE TABLE sms_declares (
		navigation_id uuid NOT NULL REFERENCES navigations ON DELETE CASCADE,
		type text NOT NULL,
		telephone text NOT NULL,
		statut text NOT NULL,
		mis_a_jour_le timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (navigation_id, type, telephone)
	);
	CREATE TABLE sms_serveur (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		cle text NOT NULL UNIQUE,
		navigateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		navigation_id uuid REFERENCES navigations ON DELETE SET NULL,
		alerte_id uuid REFERENCES alertes_sos ON DELETE SET NULL,
		type text NOT NULL,
		telephone text NOT NULL,
		contact_id uuid,
		nom text NOT NULL DEFAULT '',
		texte text NOT NULL,
		statut text NOT NULL DEFAULT 'a_envoyer',
		essais integer NOT NULL DEFAULT 0,
		ticket text,
		cout double precision,
		erreur text NOT NULL DEFAULT '',
		livraison text NOT NULL DEFAULT '',
		livre_le timestamptz,
		cree_le timestamptz NOT NULL DEFAULT now(),
		envoye_le timestamptz
	);
	CREATE INDEX sms_serveur_a_envoyer ON sms_serveur (cree_le) WHERE statut = 'a_envoyer';
	CREATE INDEX sms_serveur_navigation ON sms_serveur (navigation_id);
	CREATE INDEX sms_serveur_date ON sms_serveur (cree_le DESC);`,
	// 37 — RG-ADM-09, D-316 : adresses en copie (Cc) d'un e-mail de la file
	// (e-mail de l'abonnement offert, en copie aux administrateurs).
	`ALTER TABLE emails_a_envoyer ADD COLUMN copie text[] NOT NULL DEFAULT '{}';`,
	// 38 — RG-WEB-17 à RG-WEB-19, D-317 : mini forum de l'Application web.
	// Un sujet a un titre ; son premier message et les réponses sont dans
	// forum_messages. Masquage par un administrateur (masque_le) ; adresse IP
	// gardée pour la limite de 10 messages par heure ; type « retour »
	// (retour d'expérience) ; note de l'application, une par compte.
	// Les sujets et messages restent à la suppression du compte (auteur vide).
	`CREATE TABLE forum_sujets (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		auteur_id uuid REFERENCES utilisateurs ON DELETE SET NULL,
		titre text NOT NULL,
		genre text NOT NULL DEFAULT 'discussion' CHECK (genre IN ('discussion', 'retour')),
		cree_le timestamptz NOT NULL,
		actif_le timestamptz NOT NULL,
		masque_le timestamptz
	);
	CREATE TABLE forum_messages (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		sujet_id uuid NOT NULL REFERENCES forum_sujets ON DELETE CASCADE,
		auteur_id uuid REFERENCES utilisateurs ON DELETE SET NULL,
		texte text NOT NULL,
		ip text NOT NULL DEFAULT '',
		cree_le timestamptz NOT NULL,
		masque_le timestamptz
	);
	CREATE INDEX forum_sujets_actif ON forum_sujets (actif_le DESC);
	CREATE INDEX forum_messages_sujet ON forum_messages (sujet_id, cree_le);
	CREATE INDEX forum_messages_auteur ON forum_messages (auteur_id, cree_le);
	CREATE INDEX forum_messages_ip ON forum_messages (ip, cree_le);
	CREATE TABLE forum_notes (
		utilisateur_id uuid PRIMARY KEY REFERENCES utilisateurs ON DELETE CASCADE,
		note smallint NOT NULL CHECK (note BETWEEN 1 AND 5),
		modifiee_le timestamptz NOT NULL
	);`,
	// 39 — RG-WEB-21, D-317 : photos des messages du forum (4 au plus par
	// message), réenregistrées en JPEG sans métadonnées.
	`CREATE TABLE forum_photos (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		message_id uuid NOT NULL REFERENCES forum_messages ON DELETE CASCADE,
		rang smallint NOT NULL,
		contenu bytea NOT NULL
	);
	CREATE INDEX forum_photos_message ON forum_photos (message_id, rang);`,
	// 40 — RG-NAV-45, D-338 : sites météo communs à tous les navigateurs.
	// choix : navigateurs qui ont choisi le site, gardé quand un compte est
	// supprimé ; adresse_secours : page ouverte quand une variable de
	// l'adresse est sans valeur (sinon l'accueil du site).
	`CREATE TABLE sites_meteo (
		id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		nom text NOT NULL,
		adresse text NOT NULL UNIQUE,
		adresse_secours text,
		choix integer NOT NULL DEFAULT 0,
		createur_id uuid REFERENCES utilisateurs ON DELETE SET NULL,
		cree_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE TABLE sites_meteo_choix (
		site_id uuid NOT NULL REFERENCES sites_meteo ON DELETE CASCADE,
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		PRIMARY KEY (site_id, utilisateur_id)
	);
	CREATE INDEX sites_meteo_choix_utilisateur ON sites_meteo_choix (utilisateur_id);
	INSERT INTO sites_meteo (nom, adresse, adresse_secours) VALUES
		('Météo-France', 'https://meteofrance.com/recherche/{commune}', 'https://meteofrance.com/meteo-marine');`,
	// 41 — RG-NAV-45, D-341 : 20 sites météo proposés, que le serveur vérifie
	// puis inscrit dans la liste commune (proposerSitesMeteo) ; un site
	// inscrit quitte cette table : supprimé ensuite, il ne revient pas.
	`CREATE TABLE sites_meteo_proposes (
		adresse text PRIMARY KEY,
		nom text NOT NULL,
		essais integer NOT NULL DEFAULT 0,
		essai_le timestamptz,
		raison text
	);
	INSERT INTO sites_meteo_proposes (nom, adresse) VALUES
		('Windguru', 'https://www.windguru.cz/map/?lat={latitude}&lon={longitude}&zoom=9'),
		('Windfinder', 'https://www.windfinder.com/#9/{latitude}/{longitude}'),
		('Ventusky', 'https://www.ventusky.com/?p={latitude};{longitude};9&l=wind-10m'),
		('meteoblue', 'https://www.meteoblue.com/fr/meteo/semaine/{latitude}N{longitude}E'),
		('Yr', 'https://www.yr.no/en/forecast/daily-table/{latitude},{longitude}'),
		('Buoyweather', 'https://www.buoyweather.com/#7/{latitude}/{longitude}/SWELL'),
		('Météo Consult Marine', 'https://marine.meteoconsult.fr/'),
		('Met Office (Royaume-Uni)', 'https://weather.metoffice.gov.uk/specialist-forecasts/coast-and-sea/shipping-forecast'),
		('AEMET (Espagne)', 'https://www.aemet.es/es/eltiempo/prediccion/maritima'),
		('LaMMA (Italie)', 'https://www.lamma.toscana.it/mare/modelli/vento-e-mare'),
		('DHMZ (Croatie)', 'https://meteo.hr/prognoze_e.php?section=prognoze_specp&param=pomorci'),
		('Poseidon (Grèce)', 'https://poseidon.hcmr.gr/map?model=meteo&param=custom'),
		('Météo Consult Antilles', 'https://marine.meteoconsult.fr/meteo-marine/navigation-antilles-19/previsions-meteo-large'),
		('NHC Marine (NOAA)', 'https://www.nhc.noaa.gov/marine/'),
		('stormCARIB (cyclones)', 'https://stormcarib.com/'),
		('Mike''s Weather Page (cyclones)', 'https://spaghettimodels.com/default.htm'),
		('Marine Weather Center (Chris Parker)', 'https://mwxc.com/'),
		('NOAA OPC Atlantique', 'https://ocean.weather.gov/Atl_tab.php'),
		('PassageWeather', 'https://www.passageweather.com/'),
		('PredictWind', 'https://www.predictwind.com/');`,
	// 42 — RG-NAV-05, RG-NOT-09, D-342, D-343 : une position automatique
	// toutes les 5 minutes pour tous. Navigations en cours : 5 minutes pour
	// l'Application web, 30 au plus pour un téléphone, dont l'application
	// n'est peut-être pas à jour (frequenceAdmise). retard_leve_le : fin de
	// la dernière alerte de retard annoncée ; les alertes d'avant, suivies
	// d'une position ou d'une fin, sont tenues pour levées, sans message.
	`UPDATE parametres SET frequence_par_defaut = 5, version = version + 1, modifie_le = now()
		WHERE frequence_par_defaut IS NOT NULL AND frequence_par_defaut <> 5;
	UPDATE navigations SET frequence_minutes = CASE WHEN appareil_id IS NULL THEN 5 ELSE 30 END, version = version + 1, modifiee_le = now()
		WHERE fin_enregistree IS NULL AND frequence_minutes > CASE WHEN appareil_id IS NULL THEN 5 ELSE 30 END;
	ALTER TABLE navigations ADD COLUMN retard_leve_le timestamptz;
	UPDATE navigations n SET retard_leve_le = now() WHERE retard_push_le IS NOT NULL AND (fin_enregistree IS NOT NULL
		OR EXISTS (SELECT 1 FROM evenements e WHERE e.navigation_id = n.id AND e.latitude IS NOT NULL AND e.recu_le > n.retard_push_le));`,
	// 43 — RG-NAV-45, D-346 : site ouvert par « Météo », choisi dans
	// « Paramètres » (null : le site par défaut, la météo marine de
	// Météo-France) ; MétéoSuisse proposé, vérifié comme les sites de D-341.
	`ALTER TABLE sites_meteo ADD COLUMN par_defaut boolean NOT NULL DEFAULT false;
	INSERT INTO sites_meteo (nom, adresse, par_defaut) VALUES
		('Météo-France Marine', 'https://meteofrance.com/meteo-marine', true)
		ON CONFLICT (adresse) DO UPDATE SET par_defaut = true;
	ALTER TABLE parametres ADD COLUMN site_meteo_id uuid REFERENCES sites_meteo ON DELETE SET NULL;
	INSERT INTO sites_meteo_proposes (nom, adresse) VALUES
		('MétéoSuisse', 'https://www.meteosuisse.admin.ch/') ON CONFLICT DO NOTHING;`,

	// 44 — RG-ECO-05, D-39, TODO-4.46 : avis au navigateur envoyés une
	// seule fois par navigation, à l'épuisement du quota (avis_epuise_le) et
	// 1 heure avant la clôture automatique (avis_cloture_le).
	`ALTER TABLE navigations ADD COLUMN avis_epuise_le timestamptz, ADD COLUMN avis_cloture_le timestamptz;`,

	// 45 — RG-NOT-09, D-343, D-348 : adresses et téléphones prévenus par
	// l'alerte de retard en cours, seuls à recevoir sa fin (null : alerte
	// d'avant cette version ; les SMS partis sont déjà dans sms_serveur). La
	// clôture automatique donne désormais la fin d'alerte : pas pour celles
	// d'avant cette version, message trop tardif.
	`ALTER TABLE navigations ADD COLUMN retard_destinataires jsonb;
	UPDATE navigations SET retard_leve_le = retard_push_le WHERE retard_push_le IS NOT NULL
		AND cloture_automatique_le IS NOT NULL AND (retard_leve_le IS NULL OR retard_leve_le < retard_push_le);`,

	// 46 — RG-ECO-13, RG-ECO-14, D-367 : photos et notes vocales effacées
	// quand le disque se remplit ; celles d'avant cette version sont gardées.
	// Plus de quota : clôtures annoncées annulées.
	`ALTER TABLE fichiers ADD COLUMN a_garder boolean NOT NULL DEFAULT true;
	ALTER TABLE fichiers ALTER COLUMN a_garder SET DEFAULT false;
	ALTER TABLE evenements ADD COLUMN fichier_efface_le timestamptz;
	UPDATE navigations SET epuise_le = NULL, avis_epuise_le = NULL, avis_cloture_le = NULL
		WHERE fin_enregistree IS NULL AND epuise_le IS NOT NULL;`,

	// 47 — RG-NAV-38, D-374 : cache des réponses de Météo-France (morceau
	// de grille WCS, message GRIB2 de MFWAM) ; contenu nul : calcul pas
	// encore publié, pas redemandé avant 10 minutes ; effacé après 7 jours.
	`CREATE TABLE cache_meteo (
		modele text NOT NULL,
		donnee text NOT NULL,
		calcul timestamptz NOT NULL,
		heure timestamptz NOT NULL,
		morceau text NOT NULL,
		contenu bytea,
		demande_le timestamptz NOT NULL,
		PRIMARY KEY (modele, donnee, calcul, heure, morceau)
	);
	CREATE INDEX cache_meteo_demande ON cache_meteo (demande_le);`,

	// 48 — RG-NAV-55, D-373 : vent de Météo-France gardé avec chaque
	// position automatique ; vent_cherche_le : relevé fait ou abandonné
	// (Météo-France ne donne pas cette heure, ou ne répond pas depuis 1
	// heure). Positions d'avant cette version : vent cherché ensuite.
	`ALTER TABLE evenements ADD COLUMN vent jsonb;
	ALTER TABLE evenements ADD COLUMN vent_cherche_le timestamptz;
	CREATE INDEX evenements_sans_vent ON evenements (recu_le)
		WHERE type = 'position_automatique' AND vent_cherche_le IS NULL AND latitude IS NOT NULL;`,

	// 49 — RG-NAV-51, D-371 : vitesse (m/s) et route (degrés) données par le
	// GPS avec une position automatique ; nulles pour les positions d'avant
	// cette version (vitesse et route sur le fond calculées pour la polaire).
	`ALTER TABLE evenements ADD COLUMN vitesse_ms double precision;
	ALTER TABLE evenements ADD COLUMN route_degres double precision;`,

	// 50 — RG-NAV-57, D-377 : heure du dernier relevé de la météo du
	// journal de bord d'une navigation en cours (toutes les 5 minutes).
	`ALTER TABLE navigations ADD COLUMN meteo_journal_le timestamptz;`,

	// 51 — RG-NAV-05, RG-NAV-51 à RG-NAV-54, RG-BAT-01, RG-PRM-12, D-371,
	// D-372 : polaire des vitesses. Vitesse et route du GPS de chaque
	// position ; état « Moteur », « Voilure » ou « Vent » des événements
	// « parametres » ; voiles de la fiche bateau ; fréquence des positions
	// automatiques en secondes (null : celle en minutes). La route existe
	// déjà (migration 49) ; la vitesse en m/s des versions 0.2.122 à 0.2.125
	// est reprise en nœuds. Vent de Météo-France : celui de chaque position
	// (migration 48, RG-NAV-55).
	`ALTER TABLE evenements ADD COLUMN vitesse_noeuds double precision, ADD COLUMN IF NOT EXISTS route_degres double precision, ADD COLUMN etat jsonb;
	UPDATE evenements SET vitesse_noeuds = vitesse_ms * 3600 / 1852 WHERE vitesse_ms IS NOT NULL;
	ALTER TABLE bateaux ADD COLUMN voiles jsonb NOT NULL DEFAULT '[]';
	ALTER TABLE navigations ADD COLUMN frequence_secondes integer;
	ALTER TABLE parametres ADD COLUMN frequence_secondes_defaut integer;`,

	// 52 — RG-NAV-61, RG-NAV-62, D-383 : fichiers météo GRIB2 importés,
	// rangés avec le bateau ; l'identifiant vient du téléphone pour qu'un
	// envoi repris ne fasse pas de doublon.
	`CREATE TABLE fichiers_meteo (
		id uuid PRIMARY KEY,
		bateau_id uuid NOT NULL REFERENCES bateaux(id) ON DELETE CASCADE,
		nom text NOT NULL,
		contenu bytea NOT NULL,
		taille integer NOT NULL,
		reference timestamptz,
		debut timestamptz NOT NULL,
		fin timestamptz NOT NULL,
		lat_min double precision NOT NULL,
		lat_max double precision NOT NULL,
		lon_min double precision NOT NULL,
		lon_max double precision NOT NULL,
		importe_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE INDEX fichiers_meteo_bateau ON fichiers_meteo (bateau_id, fin);`,

	// 53 — application qui a créé le bateau, la navigation ou l'appareil
	// (Fil de Route, API commune) : « nautilink » pour tout ce qui existe.
	`ALTER TABLE bateaux ADD COLUMN application text NOT NULL DEFAULT 'nautilink';
	ALTER TABLE navigations ADD COLUMN application text NOT NULL DEFAULT 'nautilink';
	ALTER TABLE appareils ADD COLUMN application text NOT NULL DEFAULT 'nautilink';`,
	// 54 — type de sortie de Fil de Route retiré sans perdre ses sorties
	// (RG-TYP-06 de Fil de Route) : masqué, jamais supprimé.
	`ALTER TABLE bateaux ADD COLUMN masque boolean NOT NULL DEFAULT false;`,
	// 55 — altitude des positions (Fil de Route, ajout A9, TODO-4.7) ;
	// nulle pour NautiLink et pour un GPS qui ne la donne pas.
	`ALTER TABLE evenements ADD COLUMN altitude_metres double precision;`,
	// 56 — notification « Tout va bien » des sorties de Fil de Route
	// (ajout A3, RG-SOR-05 de Fil de Route), désactivable par l'ami.
	`ALTER TABLE utilisateurs ADD COLUMN push_tout_va_bien boolean NOT NULL DEFAULT true;`,
	// 57 — MMS interdits par le serveur (D-388) : photo jointe en MMS
	// décochée pour tous les comptes.
	`UPDATE parametres SET photo_en_mms = false WHERE photo_en_mms IS DISTINCT FROM false;`,
	// 58 — opérateur du téléphone (MCC+MNC), pour la couverture du réseau
	// mobile des alertes (RG-PRM-10, D-379) ; vide : inconnu.
	`ALTER TABLE appareils ADD COLUMN operateur text NOT NULL DEFAULT '';`,
	// 59 — carte des trous de réseau vécus (RG-NAV-60, RG-DON-04, RG-PRM-11,
	// D-382) : réglage du compte (activé par défaut) et cases de 100 m
	// marquées, sans heure ni identifiant.
	`ALTER TABLE utilisateurs ADD COLUMN trous_reseau boolean NOT NULL DEFAULT true;
	CREATE TABLE trous_reseau (
		ligne integer NOT NULL,
		colonne integer NOT NULL,
		navigations integer NOT NULL,
		comptes integer NOT NULL,
		PRIMARY KEY (ligne, colonne)
	);`,
	// 60 — fréquence par défaut des positions : 5 minutes pour tous, plus de
	// choix dans « Paramètres » (RG-PRM-12, D-409).
	`UPDATE parametres SET frequence_secondes_defaut = NULL, version = version + 1, modifie_le = now()
		WHERE frequence_secondes_defaut IS NOT NULL;`,
	// 61 — SMS du serveur pour chaque type que l'iPhone envoie (RG-SMS-11,
	// RG-SMS-12, D-411) : événement traité par la tâche des SMS (les
	// anciens le sont d'office) ; déclaration du téléphone par événement.
	`ALTER TABLE evenements ADD COLUMN sms_traite_le timestamptz;
	UPDATE evenements SET sms_traite_le = now();
	CREATE INDEX evenements_sms_a_traiter ON evenements (recu_le) WHERE sms_traite_le IS NULL
		AND type IN ('position_manuelle', 'note', 'photo', 'note_vocale', 'incident');
	ALTER TABLE sms_declares ADD COLUMN evenement_id text NOT NULL DEFAULT '';
	ALTER TABLE sms_declares DROP CONSTRAINT sms_declares_pkey;
	ALTER TABLE sms_declares ADD PRIMARY KEY (navigation_id, type, evenement_id, telephone);`,
	// 62 — abonnements Web Push des navigateurs Internet (RG-IOS-06,
	// D-414, TODO-6.81).
	`CREATE TABLE abonnements_web_push (
		endpoint text PRIMARY KEY,
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		p256dh text NOT NULL,
		auth text NOT NULL,
		cree_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE INDEX abonnements_web_push_utilisateur ON abonnements_web_push (utilisateur_id);`,

	// 63 — RG-NAV-29, D-424 : dalles du fond de carte des PDF gardées en
	// base (règles d'usage d'OpenStreetMap) ; contenu nul : dalle absente
	// (404) ; effacées après 30 jours sans usage.
	`CREATE TABLE dalles_carte (
		adresse text PRIMARY KEY,
		contenu bytea,
		etag text NOT NULL DEFAULT '',
		modifiee text NOT NULL DEFAULT '',
		expire timestamptz NOT NULL,
		le timestamptz NOT NULL
	);
	CREATE INDEX dalles_carte_le ON dalles_carte (le);`,
	// 64 : un achat n'ouvre qu'un abonnement (TODO-4.79) ; doublons
	// éventuels gardés, marqués, avant l'index unique.
	`UPDATE abonnements a SET reference = a.reference || '#doublon-' || a.utilisateur_id
		WHERE a.reference <> '' AND EXISTS (SELECT 1 FROM abonnements b
			WHERE b.reference = a.reference AND b.utilisateur_id < a.utilisateur_id);
	CREATE UNIQUE INDEX abonnements_reference ON abonnements (reference) WHERE reference <> '';`,
	// 65 — D-428 : import des fichiers météo GRIB2 supprimé ; fichiers
	// importés effacés.
	`DROP TABLE IF EXISTS fichiers_meteo;`,
	// 66 — RG-BAT-04, D-429 : empreinte (SHA-256) du secret tiré par le
	// téléphone, exigée pour qu'un autre compte le reprenne.
	`ALTER TABLE appareils ADD COLUMN secret_empreinte text;`,
	// 67 — RG-PAR-16, D-434 : invitations par e-mail comptées par jour pour
	// tout compte (la table compte aussi les e-mails des autres comptes).
	`ALTER TABLE envois_par_defaut ADD COLUMN invitations integer NOT NULL DEFAULT 0;`,
	// 68 — RG-NAV-45, D-435 : site ajouté par un navigateur, à relire par un
	// administrateur avant d'entrer dans la liste ; les sites déjà là restent.
	`ALTER TABLE sites_meteo ADD COLUMN a_relire boolean NOT NULL DEFAULT false;`,
	// 69 — D-437 : jetons des invitations et du lien public cherchés par leur
	// empreinte SHA-256, la colonne du jeton pouvant être chiffrée.
	`ALTER TABLE invitations ADD COLUMN jeton_empreinte bytea;
	UPDATE invitations SET jeton_empreinte = sha256(convert_to(jeton, 'UTF8'));
	CREATE UNIQUE INDEX invitations_jeton_empreinte ON invitations (jeton_empreinte);
	ALTER TABLE navigations ADD COLUMN jeton_public_empreinte bytea;
	UPDATE navigations SET jeton_public_empreinte = sha256(convert_to(jeton_public, 'UTF8')) WHERE jeton_public IS NOT NULL;
	CREATE UNIQUE INDEX navigations_jeton_public_empreinte ON navigations (jeton_public_empreinte);`,
	// 70 — RG-NOT-12, D-440 : adresses désabonnées par le lien signé des
	// e-mails, clé de signature de ces liens, lien gardé avec l'e-mail en
	// file (en-tête List-Unsubscribe).
	`CREATE TABLE emails_desabonnes (email text PRIMARY KEY, desabonne_le timestamptz NOT NULL DEFAULT now());
	CREATE TABLE cle_desabonnement (id integer PRIMARY KEY CHECK (id = 1), cle bytea NOT NULL);
	ALTER TABLE emails_a_envoyer ADD COLUMN desabonnement text;`,
	// 71 — sorties de Roadlink (API commune, A4) : délai sans position
	// choisi au départ, en minutes (nul : une heure, RG-NOT-09) ; veille
	// coupée : pas d'alerte de retard.
	`ALTER TABLE navigations ADD COLUMN delai_sans_point_minutes integer;
	ALTER TABLE navigations ADD COLUMN veille boolean NOT NULL DEFAULT true;`,
	// 72 — veille de Roadlink (RG-VEI-02, RG-VEI-03) : l'alerte en cours est
	// celle du téléphone qui ne reçoit pas de réponse à « Tout va bien ? »
	// (et non un retard de positions).
	`ALTER TABLE navigations ADD COLUMN retard_sans_reponse boolean NOT NULL DEFAULT false;`,
	// 73 — Roadlink, RG-GRP-01 à RG-GRP-03 : participants de comptes différents
	// et auteur de chaque ligne (null : le navigateur). Les lignes d'un compte
	// supprimé sont retirées avec lui.
	`CREATE TABLE navigation_participants (
		navigation_id uuid NOT NULL REFERENCES navigations ON DELETE CASCADE,
		utilisateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		ajoute_le timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (navigation_id, utilisateur_id)
	);
	CREATE INDEX navigation_participants_utilisateur ON navigation_participants (utilisateur_id);
	ALTER TABLE evenements ADD COLUMN auteur_id uuid REFERENCES utilisateurs ON DELETE CASCADE;`,
	// 74 — API commune (lot 23) : température à 2 m et pluie de l'heure à
	// chaque position d'une sortie de Roadlink, relevées comme le vent.
	`ALTER TABLE evenements ADD COLUMN meteo_terre jsonb;
	ALTER TABLE evenements ADD COLUMN meteo_terre_cherche_le timestamptz;`,
	// 75 — API commune (lot 23) : réglages de « Mes sorties » de Roadlink,
	// facultatifs (null : jamais réglé).
	`ALTER TABLE parametres ADD COLUMN sms_tout_va_bien boolean;
	ALTER TABLE parametres ADD COLUMN lien_par_aventure boolean;
	ALTER TABLE parametres ADD COLUMN rappel_arret boolean;
	ALTER TABLE parametres ADD COLUMN veille boolean;
	ALTER TABLE parametres ADD COLUMN delai_en_pause_minutes integer;
	ALTER TABLE parametres ADD COLUMN duree_tout_va_bien_heures integer;`,
	// 76 — case « Mignon » (RG-NAV-77) ; null : jamais réglée, cochée.
	`ALTER TABLE parametres ADD COLUMN mignon boolean;`,

	// 77 — RG-SOS-25 : alerte SOS reçue avant le démarrage de sa navigation.
	`ALTER TABLE alertes_sos ADD COLUMN navigation_attendue uuid;
	CREATE INDEX alertes_sos_attendue ON alertes_sos (navigation_attendue) WHERE navigation_attendue IS NOT NULL;`,
	// 78 — RG-ADM-19 : navigations supprimées par l'administrateur ; le
	// téléphone qui en envoie encore les positions est prévenu et s'arrête.
	`CREATE TABLE navigations_supprimees (
		id uuid PRIMARY KEY,
		navigateur_id uuid NOT NULL REFERENCES utilisateurs ON DELETE CASCADE,
		supprimee_le timestamptz NOT NULL DEFAULT now()
	);
	CREATE INDEX navigations_supprimees_navigateur ON navigations_supprimees (navigateur_id);`,
	// 79 — RG-NAV-85 à RG-NAV-87 : « Est-ce une navigation longue ? » :
	// prochaine question (nul : 8 heures après le début), question posée et
	// restée sans réponse, rappel envoyé.
	`ALTER TABLE navigations ADD COLUMN longue_prochaine_le timestamptz;
	ALTER TABLE navigations ADD COLUMN longue_question_le timestamptz;
	ALTER TABLE navigations ADD COLUMN longue_rappel_le timestamptz;`,
	// 80 — fréquence des positions fixée à 5 minutes (RG-NAV-05) : les
	// navigations en cours quittent leur ancienne fréquence.
	`UPDATE navigations SET frequence_secondes = 300, frequence_minutes = 5 WHERE fin IS NULL;`,

	// 81 — RG-NAV-89 : cache des côtes d'OpenStreetMap (cellules de 0,25°,
	// segments compressés), redemandées après 30 jours.
	`CREATE TABLE cache_cotes (
		cellule text PRIMARY KEY,
		contenu bytea NOT NULL,
		demande_le timestamptz NOT NULL
	);`,
	// Plusieurs comptes par téléphone (RG-BAT-08) : une fiche par couple
	// téléphone (ou abonnement Web Push) et compte ; connecte_le : ordre des
	// connexions ; quitte : compte déconnecté ; desactive : notifications du
	// navigateur Internet désactivées pour ce compte ; les fiches existantes
	// sont gardées. secret_empreinte,
	// sans usage, reste en base.
	`ALTER TABLE bateaux DROP CONSTRAINT IF EXISTS bateaux_appareil_associe_id_fkey;
	ALTER TABLE navigations_rejointes DROP CONSTRAINT IF EXISTS navigations_rejointes_appareil_id_fkey;
	ALTER TABLE appareils DROP CONSTRAINT appareils_pkey;
	ALTER TABLE appareils ADD PRIMARY KEY (id, utilisateur_id);
	ALTER TABLE appareils ADD COLUMN connecte_le timestamptz NOT NULL DEFAULT now();
	ALTER TABLE appareils ADD COLUMN quitte boolean NOT NULL DEFAULT false;
	UPDATE appareils SET connecte_le = mis_a_jour_le;
	ALTER TABLE abonnements_web_push DROP CONSTRAINT abonnements_web_push_pkey;
	ALTER TABLE abonnements_web_push ADD PRIMARY KEY (endpoint, utilisateur_id);
	ALTER TABLE abonnements_web_push ADD COLUMN connecte_le timestamptz NOT NULL DEFAULT now();
	ALTER TABLE abonnements_web_push ADD COLUMN quitte boolean NOT NULL DEFAULT false;
	ALTER TABLE abonnements_web_push ADD COLUMN desactive boolean NOT NULL DEFAULT false;
	UPDATE abonnements_web_push SET connecte_le = cree_le;
	ALTER TABLE sessions ADD COLUMN abonnement_web text;`,
}

// cleVerrou : verrou consultatif PostgreSQL qui empêche deux serveurs de
// migrer la même base en même temps.
const cleVerrou = 7_406_001

func migrer(ctx context.Context, pool *pgxpool.Pool) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", cleVerrou); err != nil {
		return err
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", cleVerrou)
	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version integer PRIMARY KEY, appliquee_le timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	var faite int
	if err := conn.QueryRow(ctx, "SELECT coalesce(max(version), 0) FROM schema_migrations").Scan(&faite); err != nil {
		return err
	}
	for i := faite; i < len(migrations); i++ {
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, migrations[i]); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("migration %d : %w", i+1, err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", i+1); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}
