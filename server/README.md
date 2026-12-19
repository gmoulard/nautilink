# Serveur NautiLink

Serveur central de NautiLink : API, Application web et espace administrateur, en Go, hébergé pendant la bêta sur un Raspberry Pi sous pi-appliance ([D-62](../docs/07-decisions.md#d-62)), puis, après la bascule, sur une machine Oracle Cloud « Always Free » installée par [`compose.oracle.yaml`](compose.oracle.yaml) et [`Caddyfile.oracle`](Caddyfile.oracle) ([D-362](../docs/07-decisions.md#d-362), [architecture § 3.2](../docs/08-architecture.md#32-hébergeur)). L'API suit [`docs/api/openapi.yaml`](../docs/api/openapi.yaml).

Réalisé :

- comptes (TODO-4.1) : création par e-mail avec acceptation de l'avertissement bêta, vérification de l'adresse par e-mail, connexion, mot de passe oublié (lien d'une heure, toutes les sessions fermées, RG-CPT-10), sessions (90 jours sans usage sur mobile, 1 heure sur le Web avec la case « Rester connecté », RG-CPT-08), profil ; Google et Apple prêts (rattachement à un compte existant si l'adresse est garantie vérifiée, RG-CPT-11), désactivés sans identifiants clients ;
- bateaux (TODO-4.2) : téléphones des utilisateurs, fiches des bateaux, photo, téléphone associé ;
- contacts, invitations et accès des amis (TODO-4.3) ;
- paramètres généraux synchronisés (TODO-4.4) ;
- Application web (pages servies par le serveur, en français et en anglais : langue du navigateur Internet, puis celle du compte, catalogue `langue_textes.go`, `langue.go`, D-231 ; sans JavaScript sauf la mise à jour en direct de la page d'une navigation) : inscription, connexion (case « Rester connecté », 1 heure sans usage, RG-CPT-08), déconnexion, « Log de nav » (TODO-6.1), « Mon compte », « Bateaux », « Mes amis », « Paramètres », « Offre et abonnement » avec paiement Stripe (TODO-6.7), « Alertes SOS », « Corbeille », « Forum », « Couverture réseau », « Assistance » (TODO-6.5), page d'invitation, espace administrateur à sa propre adresse (`/nautilink-admin/`), sans menu « Administration » (TODO-6.9, RG-WEB-03, D-404), conduite d'une navigation en cours (position, note, photo, note vocale, fin) et « SOS - Mayday » par Internet (TODO-6.8, RG-WEB-01, RG-WEB-02) ;
- espace administrateur (TODO-7.1, en cours) : `<chemin>-admin/` (`/nautilink-admin/`, D-312), session distincte (1 heure sans usage, case « Rester connecté »), utilisateurs, contacts, bateaux et rattachement, annonces en bandeau, statistiques, supervision, journal de chaque action gardé une semaine ; administrateurs désignés par `NAUTILINK_ADMINS` (RG-ADM-07).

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
| `NAUTILINK_CHEMIN` | Chemin sous lequel tout est servi (`/nautilink` sur pi-appliance) | racine |
| `NAUTILINK_CHEMIN_ADMIN` | Chemin de l'espace administrateur (D-312) | `<chemin>-admin`, `/admin` à la racine |
| `NAUTILINK_ADRESSE_PUBLIQUE` | Adresse vue des utilisateurs, chemin compris, pour les liens des e-mails et les retours de Google, d'Apple et du paiement (`https://app.nautilink.org/nautilink`, D-204) | obligatoire : démarrage refusé sans elle (TODO-4.83) |
| `NAUTILINK_BASE` | URL PostgreSQL (`postgres://…`, `pool_max_conns` pour le nombre de connexions, 10 par défaut, D-456) ; vide : pas de base. Service `base` de `compose.oracle.yaml` (D-130, D-427) | vide |
| `NAUTILINK_SMTP_HOTE`, `NAUTILINK_SMTP_PORT` | Serveur d'envoi des e-mails. Sur le Pi : `${PI_SMTP_HOST}`, `${PI_SMTP_PORT}`, par défaut le relais de pi-appliance (`pi-appliance-mail`, 2525, sans mot de passe). Le serveur d'envoi réglé dans l'espace administrateur (« Réglages », RG-ADM-11, D-205) l'emporte sur ces variables | vide, `25` |
| `NAUTILINK_SMTP_UTILISATEUR`, `NAUTILINK_SMTP_MOT_DE_PASSE` | Boîte e-mail du serveur d'envoi (par exemple OVH : `ssl0.ovh.net`, port 465) ; port 465 : TLS, autre port : STARTTLS ; mot de passe jamais envoyé en clair. Plutôt à régler dans l'espace administrateur, gardé après une réinstallation | vides (relais sans mot de passe) |
| `NAUTILINK_EXPEDITEUR` | Adresse de l'expéditeur | `nautilink@moulard.org` |
| `NAUTILINK_GOOGLE_CLIENTS` | Identifiants clients OAuth Google acceptés (Web, Android, iPhone), séparés par des virgules ; vide : connexion Google désactivée | vide |
| `NAUTILINK_COPIE_FORUM` | Adresse qui reçoit une copie de chaque message du forum de l'Application web (RG-WEB-18) ; `-` : aucune copie | `nautilink.admin@gmail.com` |
| `NAUTILINK_ADMINS` | Adresses e-mail des administrateurs, séparées par des virgules, liste blanche de l'espace administrateur (RG-ADM-07), complétée par les adresses ajoutées dans « Réglages », gardées en base (RG-ADM-18, D-376) ; par e-mail et mot de passe, le compte doit exister et son adresse être confirmée ; par « Continuer avec Google », l'adresse doit être garantie par Google, et le compte est créé s'il n'existe pas (D-375) ; vide : espace administrateur fermé | vide |
| `NAUTILINK_APPLE_CLIENTS` | Identifiants clients Apple acceptés (identifiant de l'application, Services ID), séparés par des virgules ; vide : connexion Apple désactivée | vide |
| `NAUTILINK_GOOGLE_WEB_CLIENT`, `NAUTILINK_GOOGLE_WEB_SECRET` | « Continuer avec Google » sur l'Application web (TODO-6.22) : identifiant client et secret d'un client OAuth « Application Web » de Google (voir « Connexion par Google et par Apple sur l'Application web ») ; le secret dans `.env` seulement, jamais dans le dépôt ; l'un des deux vide : bouton absent | vide |
| `NAUTILINK_APPLE_WEB_CLIENT`, `NAUTILINK_APPLE_EQUIPE`, `NAUTILINK_APPLE_CLE_ID`, `NAUTILINK_APPLE_CLE` | « Continuer avec Apple » sur l'Application web (TODO-6.22) : « Services ID » d'Apple, identifiant de l'équipe (Team ID), identifiant de la clé « Sign in with Apple » et chemin de son fichier `.p8` dans le conteneur ; l'un des quatre vide : bouton absent | vide |
| `NAUTILINK_NOMINATIM` | Service de géocodage inverse pour les noms de lieux (D-96), une requête par seconde au plus, avec cache. Sur le Pi : `https://nominatim.openstreetmap.org` ; vide : coordonnées à la place des noms | vide |
| `NAUTILINK_METEOFRANCE` | Identifiant d'application OAuth2 de Météo-France, encodé pour l'en-tête `Authorization: Basic` tel que le portail le donne (RG-NAV-38, D-172) : météo du départ et de l'arrivée de chaque navigation et vent de chaque position automatique (RG-NAV-55) (AROME, ARPEGE hors de sa zone, MFWAM ; réponses gardées en cache dans la base, D-374 ; souscriptions « Modèle AROME », « Modèle ARPEGE » et « Package Modèles de vague et surcote », D-181). Posé par la console de pi-appliance ou dans `.env`, jamais dans le dépôt ; vide : pas de météo relevée, sans erreur. Un code posé dans l'espace administrateur (« Réglages », RG-ADM-08, gardé dans la base) l'emporte sur cette variable. |
| `NAUTILINK_PRODUIT` | Identifiant de l'achat unique de 10 ans, le même sur Google Play et l'App Store (RG-ECO-06) | `nautilink_abonnement_10_ans` |
| `NAUTILINK_GOOGLE_PLAY_COMPTE` | Fichier JSON du compte de service Google qui a accès à la Google Play Developer API ; vide : achat Google Play refusé (`achat_non_configure`) | vide |
| `NAUTILINK_GOOGLE_PLAY_PAQUET` | Nom du paquet Android | `fr.nautilink.nautilink` |
| `NAUTILINK_APP_STORE_CLE`, `NAUTILINK_APP_STORE_CLE_ID`, `NAUTILINK_APP_STORE_EMETTEUR` | Clé `.p8`, identifiant de la clé et « Issuer ID » de l'App Store Server API ; vides : achat App Store refusé | vides |
| `NAUTILINK_APPLE_BUNDLE` | Identifiant de l'application iPhone (achats et notifications) | `org.moulard.nautilink` (D-194 ; Android garde `fr.nautilink.nautilink`) |
| `NAUTILINK_APP_STORE_SANDBOX` | `1` : achats d'essai (environnement « sandbox ») | vide |
| `NAUTILINK_STRIPE_CLE` | Clé secrète de l'API Stripe (`sk_test_…` en essai, `sk_live_…` en production), dans `.env` du Pi, jamais dans le dépôt ; vide : paiement Web refusé (`achat_non_configure`) | vide |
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

### Consulter la base sur le Pi (pgAdmin, psql)

Par tunnel SSH (D-270) ou par le VPN WireGuard de pi-appliance (D-271), jamais directement par internet : le service `base` de [`compose.yaml`](compose.yaml) publie le port 5432 sur `127.0.0.1` du Pi et, si `NAUTILINK_BASE_ADRESSE_VPN` est posée dans `.env`, sur cette adresse du Pi dans le réseau de la maison.

1. `NAUTILINK_BASE_MOT_DE_PASSE` et `NAUTILINK_MISE_A_JOUR_JETON` sont obligatoires dans le `.env` de `compose.oracle.yaml` : sans elles, `docker compose` refuse de démarrer (TODO-3.38). Une seule fois, pour une base créée avec l'ancien mot de passe par défaut : poser `NAUTILINK_BASE_MOT_DE_PASSE` (lettres et chiffres) dans le `.env` du service, puis, le volume existant déjà, `docker compose exec base psql -U nautilink -c "ALTER USER nautilink PASSWORD '<nouveau>'"` et `docker compose up -d`.
1. `NAUTILINK_CLE_SECRETS` (D-437) : clé AES-256 (32 octets en base64, `openssl rand -base64 32`) des secrets gardés chiffrés en base (jetons du lien public et des invitations, réglages SMTP, Octopush et Météo-France). Au démarrage, les valeurs encore en clair sont chiffrées ; les liens restent valables. À garder hors de la machine (sans elle, ces secrets sont illisibles) ; sans la variable, ils restent en clair.
2. Accès SSH au Pi par clé, depuis la machine qui porte pgAdmin (sur internet : port SSH renvoyé par la box vers le Pi, mots de passe SSH désactivés).
3. Dans pgAdmin, « Register > Server » : onglet « Connection », hôte `127.0.0.1`, port `5432`, base `nautilink`, utilisateur `nautilink` et le mot de passe de l'étape 1 ; onglet « SSH Tunnel », hôte `vdl.moulard.org`, port SSH, utilisateur SSH du Pi, « Identity file » (clé privée).

Par le VPN (D-271), au lieu des étapes 2 et 3 :

1. Sur le Pi de NautiLink, installer le service « VPN WireGuard » du Marketplace de pi-appliance (port 51820 en UDP renvoyé par la box), et y ajouter un appareil pour le Pi qui porte pgAdmin (fiche du service, « Appareils ») ; garder sa configuration.
2. Poser dans le `.env` de NautiLink `NAUTILINK_BASE_ADRESSE_VPN=<adresse du Pi dans le réseau de la maison>` (par exemple `192.168.1.20` ; une adresse fixe, réservée dans la box), puis redémarrer le service.
3. Dans pgAdmin, relié au VPN par cette configuration : hôte `<adresse du Pi>`, port `5432`, base `nautilink`, utilisateur `nautilink`, sans tunnel SSH.

Sans pgAdmin : `ssh -L 5432:127.0.0.1:5432 <utilisateur>@vdl.moulard.org`, puis `psql -h 127.0.0.1 -U nautilink nautilink` sur la machine locale ; ou, sur le Pi, `docker compose exec base psql -U nautilink nautilink`.

## Adresses

| Adresse | Contenu |
|---------|---------|
| `<chemin>/` | Accueil de l'Application web ; une fois connecté, tableau de bord (TODO-6.1) : navigations en cours, historique filtrable (`?role=navigateur` ou `ami`, `?curseur=` pour les plus anciennes), aperçu |
| `<chemin>/inscription`, `<chemin>/connexion`, `<chemin>/deconnexion` | Création de compte, connexion, déconnexion |
| `<chemin>/verification?jeton=…` | Lien de vérification de l'adresse e-mail |
| `<chemin>/mot-de-passe-oublie`, `<chemin>/mot-de-passe?jeton=…` | « Mot de passe oublié ? » et lien reçu par e-mail pour choisir un nouveau mot de passe |
| `<chemin>/compte` | « Mon compte » : nom, téléphone, langue, e-mails et notifications |
| `<chemin>/bateaux`, `<chemin>/bateaux/<id>` | Bateaux : liste, ajout, fiche, photo, téléphone associé |
| `<chemin>/contacts`, `<chemin>/contacts/<id>` | Contacts, lien d'invitation, mes amis, navigateurs suivis |
| `<chemin>/parametres` | Paramètres généraux : SMS envoyés aux amis |
| `<chemin>/invitation?jeton=…` | Lien d'invitation : connexion ou création d'un compte, puis acceptation |
| `<chemin>/navigations/<id>` | Page d'une navigation (TODO-6.2) : informations, carte, alertes SOS, journal, bateau, amis ; `…/direct` : partie relue toutes les 30 secondes pendant la navigation ; `…/amis/<id>/retrait`, `…/suppression` (navigateur) |
| `<chemin>/navigations/<id>/modification`, `…/evenements/<id>`, `…/evenements/<id>/suppression`, `…/ajouts` | Formulaires du navigateur (TODO-6.3) : nom, destination, bateau, heures ; texte et suppression des notes, photos, notes vocales et ajouts ; ajout complémentaire (texte, photo, note vocale) |
| `<chemin>/navigations/<id>/pdf` | Export PDF de la navigation, pour le navigateur et ses amis (TODO-6.4) |
| `<chemin>/navigations/<id>/csv`, `<chemin>/navigations/<id>/yaml` | Exports CSV (une ligne par événement) et YAML (fiche et journal), mêmes droits que le PDF (TODO-6.15) |
| `<chemin>/corbeille` | Corbeille : navigations supprimées, « Restaurer » (TODO-4.8) |
| `<chemin>/api/v1/…` | API ([`openapi.yaml`](../docs/api/openapi.yaml)) |
| `<chemin>-admin/` | Espace administrateur (D-312 ; `<chemin>/admin/…` y renvoie ; API d'administration sous `<chemin>-admin/api/v1/admin/`) : `connexion`, `utilisateurs`, `bateaux`, `annonces`, `journal` (TODO-7.1) |
| `<chemin>/api/sante` | État en JSON : `etat`, `version`, `build`, `commit`, `base` (`ok`, `absente`, `erreur`) ; lisible depuis une autre page (`Access-Control-Allow-Origin: *`), pour l'onglet « Versions » de la documentation technique |
| `/` | Renvoi vers `<chemin>/` |

## Sécurité

Mots de passe hachés par argon2id ; jetons tirés au hasard, seule leur empreinte est gardée ; protection contre les essais répétés ; cookie de session `HttpOnly`, `Secure`, `SameSite=Lax` et refus des formulaires venus d'un autre site ; en-têtes de sécurité (CSP sans script). Détail : [08-architecture.md §4](../docs/08-architecture.md#4-api-et-synchronisation).

## Commandes

- `nautilink-server sante` : vérifie le serveur local (healthcheck de l'image, qui n'a pas de shell) ;
- `nautilink-server mail-essai <adresse>` : envoie un e-mail d'essai par le relais (sur le Pi : `docker exec <conteneur> /nautilink-server mail-essai …`) ;
- `nautilink-server version` : version, build et commit, par exemple `0.0.1 (build 12, commit 93b0f97)`.

## E-mails qui ne partent pas

Chaque e-mail est inscrit dans les journaux du serveur (TODO-4.22) : `e-mail « <sujet> » (@<domaine>) remis au relais`, ou `… non envoyé : <réponse du relais>`. L'e-mail n'est pas renvoyé ensuite, sauf l'alerte SOS (RG-SOS-18). Sur le Pi, dans le dossier du service :

```bash
docker compose logs --since 24h nautilink | grep -E "e-mail «"      # chaque envoi et son résultat
docker compose exec nautilink /nautilink-server mail-essai <votre adresse>   # essai direct par le relais
docker compose config | grep -E "NAUTILINK_SMTP|PI_SMTP|NAUTILINK_EXPEDITEUR|pi-appliance-mail"
sudo journalctl -u pi-appliance --since today | grep "relais d'e-mails"   # côté console pi-appliance
```

| Message | Cause | Que faire |
|---------|-------|-----------|
| `serveur d'envoi des e-mails non réglé (NAUTILINK_SMTP_HOTE ou espace administrateur)` | variable vide et rien dans « Réglages » | régler le serveur d'envoi dans l'espace administrateur, ou relire `compose.yaml` et `.env` |
| `identification refusée : 535 …` | utilisateur ou mot de passe de la boîte e-mail faux | « Réglages » de l'espace administrateur : reposer le mot de passe |
| `dial tcp …: connect: connection refused` ou `i/o timeout` | relais injoignable : console arrêtée, `-mail-relay=false`, `extra_hosts` absent | case « Envoi d'e-mails » de la fiche du service, puis « Reconstruire » |
| `554 relais refuse : ouvrez l'envoi d'e-mails…` | case « Envoi d'e-mails » non cochée, ou conteneur absent du réseau `pi-appliance` | cocher la case ; `docker network inspect pi-appliance` doit lister le conteneur `nautilink` |
| `421 service temporairement indisponible` | la console ne lit pas le réseau `pi-appliance` | journal de la console |
| `451 … l'envoi des e-mails n'est pas réglé sur ce Pi` | envoi des e-mails de la console pas réglé | régler et essayer l'envoi dans la console |
| `451 … trop d'e-mails envoyés dans l'heure` | limite propre au service `nautilink` sur le relais de pi-appliance : 10 e-mails par minute (exception du 2026-12-02, hors de la limite de 60 par heure du Pi) ; avant cette version de pi-appliance, limite de 60 par heure pour tout le Pi, vite atteinte par la trace au navigateur (un e-mail par position, RG-NOT-06) | attendre une minute ; mettre à jour pi-appliance ; l'e-mail refusé est réessayé chaque minute pendant 24 heures ([RG-NOT-08](../docs/02-regles-metier.md#rg-not-08), [D-209](../docs/07-decisions.md#d-209), TODO-4.25) |
| `451 … ` autre | le SMTP de la console refuse (mot de passe, fournisseur) | journal de la console |
| `remis au relais` mais rien reçu | le relais l'a passé au SMTP de la console : courrier indésirable, ou refus du fournisseur | dossier « Indésirables » ; journal de la console |
| aucune ligne pour l'invitation | l'invitation n'a pas été demandée par e-mail (ami sans adresse, adresse du navigateur non confirmée, invitation par téléphone) | fiche de l'ami dans « Contacts » |

## Image et déploiement

L'image `ghcr.io/gmoulard/nautilink-serveur` (`arm64` et `amd64`) est construite par le workflow « webSite » (`.github/workflows/webSite.yml`) à chaque push sur `main` qui touche `server/`. Sur le Pi, NautiLink s'installe par « Docker Compose libre » avec [`compose.yaml`](compose.yaml), dont l'en-tête dit quoi cocher dans le panneau « Hébergement » de la console pi-appliance (envoi d'e-mails ; la case du chemin `/nautilink/` n'est plus nécessaire, `vdl.moulard.org/nautilink/` étant publié par les labels Traefik du fichier ; « Domaines renvoyés vers le service » laissé vide : `app.nautilink.org` est servi par les labels Traefik du fichier, D-204) ; la base PostgreSQL est le service `base` du même fichier, données dans le volume `nautilink-base`, sur le réseau interne `base-interne` partagé avec le serveur, port 5432 publié sur `127.0.0.1` du Pi seulement pour l'administration par tunnel SSH (D-270, voir « Consulter la base sur le Pi »), mot de passe « nautilink » par défaut remplaçable par `NAUTILINK_BASE_MOT_DE_PASSE` dans `.env` (D-130) ; administrateurs : `gmoulard@gmail.com` et `tomtomone247@gmail.com` par défaut, remplaçables par `NAUTILINK_ADMINS` dans `.env` (D-375). L'image porte la version de [`VERSION`](VERSION) (étiquettes `:<version>`, `:<version>-<build>`, `:<sha court>`, `:latest`, voir [docs/09-versions.md](../docs/09-versions.md)) ; `compose.yaml` pose l'étiquette `:latest`, téléchargée à chaque démarrage (`pull_policy: always`, D-173). Pour passer à une nouvelle version : changer `VERSION` et la matrice de compatibilité, puis pousser sur `main` ; sur le Pi, tant que « Mise à jour automatique » est activée dans « Réglages » de l'espace administrateur (RG-ADM-13, par défaut), le serveur demande toutes les 5 minutes au service « mise-a-jour » de `compose.yaml` (Watchtower en mode API, D-292 ; variables `NAUTILINK_MISE_A_JOUR` et `NAUTILINK_MISE_A_JOUR_JETON`) de télécharger la nouvelle image `:latest` et de recréer le seul service `nautilink` (la base n'est pas touchée) ; pour forcer tout de suite, `docker compose pull && docker compose up -d` ; les migrations de la base se font au démarrage. Le service « mise-a-jour » a besoin du socket Docker du Pi (`/var/run/docker.sock`). Le pied de page de chaque page donne la licence, le dépôt, la version, le build et le commit.
