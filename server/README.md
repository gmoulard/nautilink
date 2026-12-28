# Serveur NautiLink

Serveur central de NautiLink : API, Application web et espace administrateur, en Go, hébergé d'abord sur un Raspberry Pi sous pi-appliance ([D-62](../docs/07-decisions.md#d-62)), plus utilisé ([D-427](../docs/07-decisions.md#d-427)), et maintenant sur une machine Oracle Cloud « Always Free » installée par [`compose.oracle.yaml`](compose.oracle.yaml) et [`Caddyfile.oracle`](Caddyfile.oracle) ([D-362](../docs/07-decisions.md#d-362), [architecture § 3.2](../docs/08-architecture.md#32-hébergeur)). L'API suit [`docs/api/openapi.yaml`](../docs/api/openapi.yaml).

Réalisé :

- comptes (TODO-4.1) : création par e-mail avec acceptation de l'avertissement bêta, vérification de l'adresse par e-mail, connexion, mot de passe oublié (lien d'une heure, toutes les sessions fermées, RG-CPT-10), sessions (90 jours sans usage sur mobile, 1 heure sur le Web avec la case « Rester connecté », RG-CPT-08), profil ; Google et Apple prêts (rattachement à un compte existant si l'adresse est garantie vérifiée, RG-CPT-11), désactivés sans identifiants clients ;
- bateaux (TODO-4.2) : téléphones des utilisateurs, fiches des bateaux, photo ;
- contacts, invitations et accès des amis (TODO-4.3) ;
- paramètres généraux synchronisés (TODO-4.4) ;
- Application web (pages servies par le serveur, en français et en anglais : langue du navigateur Internet, puis celle du compte, catalogue `langue_textes.go`, `langue.go`, D-231 ; sans JavaScript sauf la mise à jour en direct de la page d'une navigation) : inscription, connexion (case « Rester connecté », 1 heure sans usage, RG-CPT-08), déconnexion, « Log de nav » (TODO-6.1), « Mon compte », « Bateaux », « Mes amis », « Paramètres », « Offre et abonnement » avec paiement Stripe (TODO-6.7), « Alertes SOS », « Corbeille », « Forum », « Couverture réseau », « Assistance » (TODO-6.5), page d'invitation, espace administrateur à sa propre adresse (`/nautilink-admin/`), sans menu « Administration » (TODO-6.9, RG-WEB-03, D-404), conduite d'une navigation en cours (position, note, photo, note vocale, fin) et « SOS - Mayday » par Internet (TODO-6.8, RG-WEB-01, RG-WEB-02) ;
- espace administrateur (TODO-7.1, en cours) : `<chemin>-admin/` (`/nautilink-admin/`, D-312), session distincte (1 heure sans usage, case « Rester connecté »), utilisateurs, contacts, bateaux et rattachement, navigations, journaux de bord, positions, alertes SOS et corbeille (RG-ADM-19), annonces en bandeau, statistiques, supervision, journal de chaque action gardé une semaine ; administrateurs désignés par `NAUTILINK_ADMINS` (RG-ADM-07).

## Lancer en local

```bash
cd server
go vet ./... && go test ./...
NAUTILINK_CHEMIN=/nautilink go run .
# http://localhost:8080/nautilink/  et  http://localhost:8080/nautilink/api/sante
```

Sans base (`NAUTILINK_BASE` vide), seules la page d'accueil et le point de santé répondent ; le reste dit « service momentanément indisponible ». Avec la base de l'environnement de test :

```bash
GARDER=1 ./essai-test.sh   # PostgreSQL sur 127.0.0.1:5432, Mailpit sur http://127.0.0.1:8025
NAUTILINK_CHEMIN=/nautilink NAUTILINK_ADRESSE=:8081 \
  NAUTILINK_BASE='postgres://nautilink:essai@127.0.0.1:5432/nautilink?sslmode=disable' \
  NAUTILINK_SMTP_HOTE=127.0.0.1 NAUTILINK_SMTP_PORT=1025 go run .
```

## Côtes de la route à la voile

`NAUTILINK_OVERPASS` : service Overpass qui donne les côtes d'OpenStreetMap (RG-NAV-89) ; par défaut `https://overpass-api.de/api/interpreter`, « non » : pas de route en ligne. Le serveur doit pouvoir joindre cet hôte. Le vent demande le code d'accès Météo-France.

## Grilles de couverture

`NAUTILINK_COUVERTURE` : dossier des grilles (`<dossier>/courant/` s'il existe, sinon le dossier). Relu chaque minute, sans redémarrage, quand la version ou `trimestre.txt` change ; des grilles abîmées laissent les anciennes en service (ligne « relecture refusée » du journal). Voir `outils/couverture-mensuel.sh`.

## Essais

- `go test ./...` : essais sans base, toujours joués.
- Essais avec PostgreSQL : poser `NAUTILINK_BASE_TEST` sur une base **jetable** (elle est vidée à chaque essai), par exemple `NAUTILINK_BASE_TEST='postgres://nautilink:essai@127.0.0.1:5432/nautilink?sslmode=disable' go test ./...` avec l'environnement de test lancé. Sans cette variable, ils sont sautés. Le workflow « webSite » les joue avec un service PostgreSQL.
- `./essai-test.sh` : déploiement de test complet (ci-dessous).

## Connexion par Google et par Apple sur l'Application web

« Continuer avec Google » et « Continuer avec Apple » (RG-CPT-02, TODO-6.22) suivent OpenID Connect (code d'autorisation) : le navigateur Internet part chez le fournisseur, qui revient sur `<adresse publique>/connexion/google/retour` ou `<adresse publique>/connexion/apple/retour` ; le serveur échange le code contre le jeton d'identité et le vérifie comme celui de l'application mobile (RG-CPT-11). Un premier compte accepte l'avertissement bêta sur une page à part (RG-CPT-06). Les connexions en attente de cette acceptation sont gardées en mémoire 10 minutes : un redémarrage du serveur les perd (recommencer).

À créer par le propriétaire des comptes (rien de cela n'entre dans le dépôt) :

- **Google** : dans la console Google Cloud (« API et services », « Identifiants »), un « ID client OAuth » de type « Application Web », avec l'URI de redirection autorisée `https://app.nautilink.org/nautilink/connexion/google/retour` (adresse publique du serveur suivie de `/connexion/google/retour` ; garder aussi l'ancienne, `https://vdl.moulard.org/nautilink/connexion/google/retour`, D-204) ; écran de consentement OAuth avec les champs d'application `openid`, `email`, `profile`. Poser l'identifiant dans `NAUTILINK_GOOGLE_WEB_CLIENT` et le secret dans `NAUTILINK_GOOGLE_WEB_SECRET` (`.env`).
- **Apple** : dans « Certificates, Identifiers & Profiles » du compte Apple Developer, un « Services ID » (par exemple `org.moulard.nautilink.web`) avec « Sign in with Apple » activé, rattaché à l'identifiant de l'application `org.moulard.nautilink`, domaines `app.nautilink.org` et `vdl.moulard.org`, adresses de retour `https://app.nautilink.org/nautilink/connexion/apple/retour` et `https://vdl.moulard.org/nautilink/connexion/apple/retour`, plus `https://app.nautilink.org/nautilink/connexion/apple/android` pour l'application Android (D-263 : le serveur renvoie la réponse d'Apple à l'application) et `https://app.nautilink.org/nautilink/connexion/apple/android/roadlink` pour celle de Roadlink (D-423) (D-204) ; une clé (« Keys ») avec « Sign in with Apple », dont le fichier `.p8` ne se télécharge qu'une fois. Poser le Services ID dans `NAUTILINK_APPLE_WEB_CLIENT`, le Team ID dans `NAUTILINK_APPLE_EQUIPE`, l'identifiant de la clé dans `NAUTILINK_APPLE_CLE_ID`, et le chemin du fichier `.p8` monté dans le conteneur (en lecture seule, hors du dépôt) dans `NAUTILINK_APPLE_CLE`. Sur la machine Oracle, `compose.oracle.yaml` monte le dossier `secrets/` (à côté du fichier, hors du dépôt) sur `/run/secrets` en lecture seule : y poser `apple.p8` (`sudo chown 65532:65532 secrets/apple.p8 && sudo chmod 400 secrets/apple.p8`, l'utilisateur du conteneur étant `nonroot`) et régler `NAUTILINK_APPLE_CLE=/run/secrets/apple.p8` dans `.env`. Apple n'accepte que des adresses `https` sur un vrai domaine.

Le serveur accepte aussi ces identifiants clients Web dans les jetons d'identité (avec `NAUTILINK_GOOGLE_CLIENTS` et `NAUTILINK_APPLE_CLIENTS`).

## Environnement de test

```bash
cd server
./essai-test.sh          # construit, lance, vérifie santé, e-mail, création de compte, arrête
GARDER=1 ./essai-test.sh # garde l'environnement lancé
```

[`compose.test.yaml`](compose.test.yaml) : image construite depuis ce dossier, PostgreSQL jetable, e-mails capturés par Mailpit. Les trois environnements : [08-architecture.md §6](../docs/08-architecture.md#6-environnements).

## Réglages (variables d'environnement)

| Variable | Rôle | Par défaut |
|----------|------|------------|
| `NAUTILINK_ADRESSE` | Adresse d'écoute | `:8080` |
| `NAUTILINK_CHEMIN` | Chemin sous lequel tout est servi (`/nautilink` sur la machine Oracle) | racine |
| `NAUTILINK_CHEMIN_ADMIN` | Chemin de l'espace administrateur (D-312) | `<chemin>-admin`, `/admin` à la racine |
| `NAUTILINK_ADRESSE_PUBLIQUE` | Adresse vue des utilisateurs, chemin compris, pour les liens des e-mails et les retours de Google, d'Apple et du paiement (`https://app.nautilink.org/nautilink`, D-204) | obligatoire : démarrage refusé sans elle (TODO-4.83) |
| `NAUTILINK_BASE` | URL PostgreSQL (`postgres://…`) ; vide : pas de base. Service `base` de `compose.oracle.yaml` (D-130, D-427) | vide |
| `NAUTILINK_SMTP_HOTE`, `NAUTILINK_SMTP_PORT` | Serveur d'envoi des e-mails (`compose.oracle.yaml` : port 587 par défaut). Le serveur d'envoi réglé dans l'espace administrateur (« Réglages », RG-ADM-11, D-205) l'emporte sur ces variables | vide, `25` |
| `NAUTILINK_SMTP_UTILISATEUR`, `NAUTILINK_SMTP_MOT_DE_PASSE` | Boîte e-mail du serveur d'envoi (par exemple OVH : `ssl0.ovh.net`, port 465) ; port 465 : TLS, autre port : STARTTLS ; mot de passe jamais envoyé en clair. Plutôt à régler dans l'espace administrateur, gardé après une réinstallation | vides (relais sans mot de passe) |
| `NAUTILINK_EXPEDITEUR` | Adresse de l'expéditeur | `nautilink@moulard.org` |
| `NAUTILINK_GOOGLE_CLIENTS` | Identifiants clients OAuth Google acceptés (Web, Android, iPhone), séparés par des virgules ; vide : connexion Google désactivée | vide |
| `NAUTILINK_COPIE_FORUM` | Adresse qui reçoit une copie de chaque message du forum de l'Application web (RG-WEB-18) ; `-` : aucune copie | `nautilink.admin@gmail.com` |
| `NAUTILINK_ADMINS` | Adresses e-mail des administrateurs, séparées par des virgules, liste blanche de l'espace administrateur (RG-ADM-07), complétée par les adresses ajoutées dans « Réglages », gardées en base (RG-ADM-18, D-376) ; par e-mail et mot de passe, le compte doit exister et son adresse être confirmée ; par « Continuer avec Google », l'adresse doit être garantie par Google, et le compte est créé s'il n'existe pas (D-375) ; vide : espace administrateur fermé | vide |
| `NAUTILINK_APPLE_CLIENTS` | Identifiants clients Apple acceptés (identifiant de l'application, Services ID), séparés par des virgules ; vide : connexion Apple désactivée | vide |
| `NAUTILINK_GOOGLE_WEB_CLIENT`, `NAUTILINK_GOOGLE_WEB_SECRET` | « Continuer avec Google » sur l'Application web (TODO-6.22) : identifiant client et secret d'un client OAuth « Application Web » de Google (voir « Connexion par Google et par Apple sur l'Application web ») ; le secret dans `.env` seulement, jamais dans le dépôt ; l'un des deux vide : bouton absent | vide |
| `NAUTILINK_APPLE_WEB_CLIENT`, `NAUTILINK_APPLE_EQUIPE`, `NAUTILINK_APPLE_CLE_ID`, `NAUTILINK_APPLE_CLE` | « Continuer avec Apple » sur l'Application web (TODO-6.22) : « Services ID » d'Apple, identifiant de l'équipe (Team ID), identifiant de la clé « Sign in with Apple » et chemin de son fichier `.p8` dans le conteneur ; l'un des quatre vide : bouton absent | vide |
| `NAUTILINK_NOMINATIM` | Service de géocodage inverse pour les noms de lieux (D-96), une requête par seconde au plus, avec cache. Sur la machine Oracle : `https://nominatim.openstreetmap.org` ; vide : coordonnées à la place des noms | vide |
| `NAUTILINK_METEOFRANCE` | Identifiant d'application OAuth2 de Météo-France, encodé pour l'en-tête `Authorization: Basic` tel que le portail le donne (RG-NAV-38, D-172) : météo du départ et de l'arrivée de chaque navigation et vent de chaque position automatique (RG-NAV-55) (AROME, ARPEGE hors de sa zone, MFWAM ; réponses gardées en cache dans la base, D-374 ; souscriptions « Modèle AROME », « Modèle ARPEGE » et « Package Modèles de vague et surcote », D-181). Posé dans `.env`, jamais dans le dépôt ; vide : pas de météo relevée, sans erreur. Un code posé dans l'espace administrateur (« Réglages », RG-ADM-08, gardé dans la base) l'emporte sur cette variable. |
| `NAUTILINK_HTMNET` | Température de l'eau mesurée (RG-NAV-83) : demande tabledap complète, en JSON, à un ERDDAP, avec les colonnes `time`, `latitude`, `longitude` et une température en °C. La demande se limite aux dernières heures (`time%3E=now-6hours`) : au-delà de 2 Mo, la réponse est refusée. Jeu de données et format réels d'HTMNET non vérifiés. Vide : pas de mesure HTMNET. |
| `NAUTILINK_HTMNET_DISTANCE_KM`, `NAUTILINK_HTMNET_AGE_HEURES` | Distance et ancienneté au-delà desquelles une mesure HTMNET n'est plus retenue : 5 km et 3 heures par défaut (hypothèses, Q-28dec26-08:47-884). |
| `NAUTILINK_OPENMETEO` | Température de l'eau du modèle, quand HTMNET n'en donne pas : `https://marine-api.open-meteo.com/v1/marine` (gratuit pour le seul usage non commercial ; licence à décider avant de la poser en production, Q-28dec26-08:47-121). La position, arrondie à 0,05°, lui est envoyée : la citer d'abord dans la politique de confidentialité du site. Une clé se met dans l'adresse (`?apikey=…`). Vide : pas d'Open-Meteo. |
| `NAUTILINK_PRODUIT` | Identifiant de l'achat unique de 10 ans, le même sur Google Play et l'App Store (RG-ECO-06) | `nautilink_abonnement_10_ans` |
| `NAUTILINK_GOOGLE_PLAY_COMPTE` | Fichier JSON du compte de service Google qui a accès à la Google Play Developer API ; vide : achat Google Play refusé (`achat_non_configure`) | vide |
| `NAUTILINK_GOOGLE_PLAY_PAQUET` | Nom du paquet Android | `fr.nautilink.nautilink` |
| `NAUTILINK_APP_STORE_CLE`, `NAUTILINK_APP_STORE_CLE_ID`, `NAUTILINK_APP_STORE_EMETTEUR` | Clé `.p8`, identifiant de la clé et « Issuer ID » de l'App Store Server API ; vides : achat App Store refusé | vides |
| `NAUTILINK_APPLE_BUNDLE` | Identifiant de l'application iPhone (achats et notifications) | `org.moulard.nautilink` (D-194 ; Android garde `fr.nautilink.nautilink`) |
| `NAUTILINK_APP_STORE_SANDBOX` | `1` : achats d'essai (environnement « sandbox ») | vide |
| `NAUTILINK_STRIPE_CLE` | Clé secrète de l'API Stripe (`sk_test_…` en essai, `sk_live_…` en production), dans `.env` de la machine Oracle, jamais dans le dépôt ; vide : paiement Web refusé (`achat_non_configure`) | vide |
| `NAUTILINK_STRIPE_SECRET_RAPPEL` | Secret de signature des avis Stripe (`whsec_…`), pour `POST <chemin>/api/v1/rappels/stripe` (événements `checkout.session.completed` et `checkout.session.async_payment_succeeded`) ; vide : avis refusés, l'abonnement s'ouvre alors au retour de la page de paiement | vide |
| `NAUTILINK_OCTOPUSH_LOGIN`, `NAUTILINK_OCTOPUSH_CLE` | Identifiant (adresse e-mail) et clé de l'API d'Octopush, dans `.env` ; vides : aucun SMS du serveur (RG-SMS-11, D-313, [étude](../docs/etudes/sms-serveur.md)) | vides |
| `NAUTILINK_OCTOPUSH_EXPEDITEUR` | Expéditeur des SMS du serveur, 3 à 11 lettres ou chiffres | `NautiLink` |
| `NAUTILINK_OCTOPUSH_SIMULATION` | `1` : mode simulation d'Octopush, rien n'est envoyé ni facturé | vide |
| `NAUTILINK_OCTOPUSH_JETON` | Secret de l'adresse des accusés de réception (`<chemin>/api/v1/octopush/livraison/<jeton>`, à régler dans « Callbacks » d'Octopush) ; vide : accusés refusés | vide |
| `NAUTILINK_OCTOPUSH_ADRESSE` | Adresse de l'API d'Octopush (essais) | `https://api.octopush.com/v1/public` |
| `NAUTILINK_FCM_COMPTE` | Fichier JSON du compte de service Firebase (notifications push Android, RG-AND-08) ; vide : pas de push Android | vide |
| `NAUTILINK_VAPID_PRIVEE`, `NAUTILINK_VAPID_SUJET` | Clé privée VAPID (P-256, 32 octets en base64url, par exemple la clé privée de `npx web-push generate-vapid-keys`) et contact `mailto:` des notifications Web Push de l'Application web (TODO-6.81, RG-IOS-06) ; clé vide : pas de notification du navigateur Internet, bouton non proposé ; changer la clé oblige chaque navigateur à se réabonner | vides ; sujet : `mailto:contact@nautilink.org` |
| `NAUTILINK_APNS_CLE`, `NAUTILINK_APNS_CLE_ID`, `NAUTILINK_APNS_EQUIPE` | Clé `.p8` d'APNs, identifiant de la clé, « Team ID » (notifications push iPhone, RG-IOS-06) ; vides : pas de push iPhone | vides |
| `NAUTILINK_APNS_SANDBOX` | `1` : applications d'essai (APNs « sandbox ») | vide |

Sur la machine Oracle, les fichiers des clés (`.p8` d'Apple, comptes de service Firebase et Google Play) vont dans `secrets/` à côté de `compose.oracle.yaml`, monté en lecture seule sur `/run/secrets` ; noms et variables : commentaire du service `nautilink` de [`compose.oracle.yaml`](compose.oracle.yaml).

## Base de données

Le schéma est créé puis mis à jour au démarrage ([`migrations.go`](migrations.go)) : migrations numérotées, appliquées une seule fois chacune (table `schema_migrations`), sous un verrou PostgreSQL ; une migration publiée n'est jamais modifiée, on en ajoute une à la fin, sans perte de données. Si la base n'est pas joignable au démarrage, le serveur réessaie toutes les 5 secondes ; le point de santé dit `"base":"erreur"` tant que le schéma n'est pas à jour.

### Sauvegarde

Chaque nuit, sur un autre Pi, sans chiffrement et avec une restauration d'essai : [`compose.sauvegarde.yaml`](compose.sauvegarde.yaml) (D-352) ; installation et remise en service : [guide](../docs/etudes/restauration-base.md).

### Consulter la base (pgAdmin, psql)

Par tunnel SSH seulement (D-270), jamais directement par internet : le service `base` de [`compose.oracle.yaml`](compose.oracle.yaml) publie le port 5432 sur `127.0.0.1` de la machine Oracle (pas de VPN WireGuard depuis l'abandon du Pi, D-427).

1. Mot de passe de la base : `NAUTILINK_BASE_MOT_DE_PASSE` du `.env` de la machine Oracle (obligatoire, voir « Réglages »).
2. Accès SSH à la machine Oracle par clé (utilisateur `ubuntu`), depuis la machine qui porte pgAdmin.
3. Dans pgAdmin, « Register > Server » : onglet « Connection », hôte `127.0.0.1`, port `5432`, base `nautilink`, utilisateur `nautilink` et le mot de passe de l'étape 1 ; onglet « SSH Tunnel », hôte `app.nautilink.org`, port 22, utilisateur `ubuntu`, « Identity file » (clé privée).

Sans pgAdmin : `ssh -L 5432:127.0.0.1:5432 ubuntu@app.nautilink.org`, puis `psql -h 127.0.0.1 -U nautilink nautilink` sur la machine locale ; ou, sur la machine Oracle, dans `~/nautilink` : `docker compose -f compose.oracle.yaml exec base psql -U nautilink nautilink`.

## Adresses

| Adresse | Contenu |
|---------|---------|
| `<chemin>/` | Accueil de l'Application web ; une fois connecté, tableau de bord (TODO-6.1) : navigations en cours, historique filtrable (`?role=navigateur` ou `ami`, `?curseur=` pour les plus anciennes), aperçu |
| `<chemin>/inscription`, `<chemin>/connexion`, `<chemin>/deconnexion` | Création de compte, connexion, déconnexion |
| `<chemin>/verification?jeton=…` | Lien de vérification de l'adresse e-mail |
| `<chemin>/mot-de-passe-oublie`, `<chemin>/mot-de-passe?jeton=…` | « Mot de passe oublié ? » et lien reçu par e-mail pour choisir un nouveau mot de passe |
| `<chemin>/compte` | « Mon compte » : nom, téléphone, langue, e-mails et notifications |
| `<chemin>/bateaux`, `<chemin>/bateaux/<id>` | Bateaux : liste, ajout, fiche, photo |
| `<chemin>/contacts`, `<chemin>/contacts/<id>` | Contacts, lien d'invitation, mes amis, navigateurs suivis |
| `<chemin>/parametres` | Paramètres généraux : SMS envoyés aux amis |
| `<chemin>/invitation?jeton=…` | Lien d'invitation : connexion ou création d'un compte, puis acceptation |
| `<chemin>/navigations/<id>` | Page d'une navigation (TODO-6.2) : informations, carte, alertes SOS, journal, bateau, amis ; `…/direct` : partie relue toutes les 30 secondes pendant la navigation ; `…/amis/<id>/retrait`, `…/suppression` (navigateur) |
| `<chemin>/navigations/<id>/modification`, `…/evenements/<id>`, `…/evenements/<id>/suppression`, `…/ajouts` | Formulaires du navigateur (TODO-6.3) : nom, destination, bateau, heures ; texte et suppression des notes, photos, notes vocales et ajouts ; ajout complémentaire (texte, photo, note vocale) |
| `<chemin>/navigations/<id>/pdf` | Export PDF de la navigation, pour le navigateur et ses amis (TODO-6.4) |
| `<chemin>/navigations/<id>/csv`, `<chemin>/navigations/<id>/yaml` | Exports CSV (une ligne par événement) et YAML (fiche et journal), mêmes droits que le PDF (TODO-6.15) |
| `<chemin>/corbeille` | Corbeille : navigations supprimées, « Restaurer » (TODO-4.8) |
| `<chemin>/api/v1/…` | API ([`openapi.yaml`](../docs/api/openapi.yaml)) |
| `<chemin>-admin/` | Espace administrateur (D-312 ; `<chemin>/admin/…` y renvoie ; API d'administration sous `<chemin>-admin/api/v1/admin/`) : `connexion`, `utilisateurs`, `navigations`, `bateaux`, `annonces`, `journal` (TODO-7.1) |
| `<chemin>/api/sante` | État en JSON : `etat`, `version`, `build`, `commit`, `base` (`ok`, `absente`, `erreur`) ; lisible depuis une autre page (`Access-Control-Allow-Origin: *`), pour l'onglet « Versions » de la documentation technique |
| `/` | Renvoi vers `<chemin>/` |

## Sécurité

Mots de passe hachés par argon2id ; jetons tirés au hasard, seule leur empreinte est gardée ; protection contre les essais répétés ; cookie de session `HttpOnly`, `Secure`, `SameSite=Lax` et refus des formulaires venus d'un autre site ; en-têtes de sécurité (CSP sans script). Détail : [08-architecture.md §4](../docs/08-architecture.md#4-api-et-synchronisation).

## Commandes

- `nautilink-server sante` : vérifie le serveur local (healthcheck de l'image, qui n'a pas de shell) ;
- `nautilink-server mail-essai <adresse>` : envoie un e-mail d'essai par le serveur d'envoi (sur la machine Oracle : `docker compose -f compose.oracle.yaml exec nautilink /nautilink-server mail-essai …`) ;
- `nautilink-server version` : version, build et commit, par exemple `0.0.1 (build 12, commit 93b0f97)`.

## E-mails qui ne partent pas

Chaque e-mail est inscrit dans les journaux du serveur (TODO-4.22) : `e-mail « <sujet> » (@<domaine>) remis au relais`, ou `… non envoyé : <réponse du serveur d'envoi>`. L'e-mail n'est pas renvoyé ensuite, sauf l'alerte SOS (RG-SOS-18). Sur la machine Oracle, dans `~/nautilink` :

```bash
docker compose -f compose.oracle.yaml logs --since 24h nautilink | grep -E "e-mail «"      # chaque envoi et son résultat
docker compose -f compose.oracle.yaml exec nautilink /nautilink-server mail-essai <votre adresse>   # essai direct
docker compose -f compose.oracle.yaml config | grep -E "NAUTILINK_SMTP|NAUTILINK_EXPEDITEUR"
```

Le serveur d'envoi est celui des « Réglages » de l'espace administrateur (RG-ADM-11, D-205), sinon `NAUTILINK_SMTP_HOTE` et `NAUTILINK_SMTP_PORT` ; il n'y a plus de relais de pi-appliance (D-427).

| Message | Cause | Que faire |
|---------|-------|-----------|

| `serveur d'envoi des e-mails non réglé (NAUTILINK_SMTP_HOTE ou espace administrateur)` | variable vide et rien dans « Réglages » | régler le serveur d'envoi dans l'espace administrateur, ou relire `compose.yaml` et `.env` |
| `identification refusée : 535 …` | utilisateur ou mot de passe de la boîte e-mail faux | « Réglages » de l'espace administrateur : reposer le mot de passe |
| aucune ligne pour l'invitation | l'invitation n'a pas été demandée par e-mail (ami sans adresse, adresse du navigateur non confirmée, invitation par téléphone) | fiche de l'ami dans « Contacts » |
| `dial tcp …: connect: connection refused` ou `i/o timeout` | serveur d'envoi injoignable : hôte ou port faux, port sortant fermé par Oracle | « Réglages » de l'espace administrateur : hôte et port (465 ou 587) ; règles de sortie de la machine |
| `4xx …` ou `5xx …` autre | le serveur d'envoi refuse (limite d'envoi, expéditeur non autorisé) ; une réponse `4xx` est réessayée chaque minute pendant 24 heures ([RG-NOT-08](../docs/02-regles-metier.md#rg-not-08), [D-209](../docs/07-decisions.md#d-209)) | message du fournisseur ; adresse d'expédition `NAUTILINK_EXPEDITEUR` autorisée par la boîte e-mail |
| `remis au relais` mais rien reçu | accepté par le serveur d'envoi, puis classé ou refusé par le fournisseur du destinataire | dossier « Indésirables » ; enregistrements SPF et DKIM du domaine ([guide](../docs/etudes/domaine-nautilink.md)) |

## Image et déploiement

L'image `ghcr.io/gmoulard/nautilink-serveur` (`arm64` et `amd64`) est construite par le workflow « webSite » (`.github/workflows/webSite.yml`) à chaque push sur `main` qui touche `server/`. Sur la machine Oracle Cloud (Ampere A1, Ubuntu 24.04 ARM, [D-362](../docs/07-decisions.md#d-362)), NautiLink s'installe dans `~/nautilink` avec [`compose.oracle.yaml`](compose.oracle.yaml), [`Caddyfile.oracle`](Caddyfile.oracle) (HTTPS par Let's Encrypt, ancien nom `vdl.moulard.org` gardé, [D-427](../docs/07-decisions.md#d-427)) et un `.env` hors du dépôt : `docker compose -f compose.oracle.yaml up -d`, ports 80 et 443 ouverts dans la liste de sécurité Oracle et dans iptables ; la base PostgreSQL est le service `base` du même fichier, données dans un volume, sur le réseau interne `base-interne` partagé avec le serveur, port 5432 publié sur `127.0.0.1` seulement (voir « Consulter la base ») ; `NAUTILINK_BASE_MOT_DE_PASSE` et `NAUTILINK_MISE_A_JOUR_JETON` obligatoires ; administrateurs : `gmoulard@gmail.com` et `tomtomone247@gmail.com` par défaut, remplaçables par `NAUTILINK_ADMINS` dans `.env` (D-375) ; clés et comptes de service dans `secrets/` (en-tête de `compose.oracle.yaml`). L'image porte la version de [`VERSION`](VERSION) (étiquettes `:<version>`, `:<version>-<build>`, `:<sha court>`, `:latest`, voir [docs/09-versions.md](../docs/09-versions.md)) ; `compose.oracle.yaml` pose l'étiquette `:latest`, téléchargée à chaque démarrage (`pull_policy: always`, D-173). Pour passer à une nouvelle version : changer `VERSION` et la matrice de compatibilité, puis pousser sur `main` ; tant que « Mise à jour automatique » est activée dans « Réglages » de l'espace administrateur (RG-ADM-13, par défaut), le serveur demande toutes les 5 minutes au service « mise-a-jour » (Watchtower en mode API, D-292 ; variables `NAUTILINK_MISE_A_JOUR` et `NAUTILINK_MISE_A_JOUR_JETON`) de télécharger la nouvelle image `:latest` et de recréer le seul service `nautilink` (la base n'est pas touchée) ; pour forcer tout de suite, `docker compose -f compose.oracle.yaml pull && docker compose -f compose.oracle.yaml up -d` ; les migrations de la base se font au démarrage. Le service « mise-a-jour » a besoin du socket Docker de la machine (`/var/run/docker.sock`). Le pied de page de chaque page donne la licence, le dépôt, la version, le build et le commit.
