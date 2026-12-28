# NautiLink — Architecture technique

Ce document décrit comment les pièces techniques de NautiLink s'assemblent : applications, serveur, base de données, fichiers, e-mails, notifications push et SMS. La vue fonctionnelle (qui parle à qui, deux circuits indépendants, stockage local sur le téléphone) est au [§4 du cahier des charges](01-cahier-des-charges.md#4-architecture-générale) ; elle n'est pas recopiée ici. Les règles citées (`RG-…`) font foi ([02-regles-metier.md](02-regles-metier.md)).

- **Décidé** : chaque point porte la décision qui le fonde (`D-nn`, [07-decisions.md](07-decisions.md)).
- **Proposition validée** : choix proposé puis validé par l'utilisateur le 2026-11-25 ([D-96](07-decisions.md#d-96)).

Mise à jour : 2026-12-16 (TODO-3.32).

## 1. Schéma

Tous les traits du schéma sont décidés (hébergement de la bêta).

```mermaid
flowchart LR
  subgraph TEL[Téléphones]
    A[Application Flutter<br/>Android<br/>stockage local]
    I[Application Flutter<br/>iPhone<br/>stockage local]
  end
  W[Navigateur Internet<br/>Application web,<br/>espace administrateur]
  subgraph PI[Raspberry Pi sous pi-appliance - bêta]
    T[Traefik<br/>HTTPS]
    S[Serveur NautiLink<br/>Go, image Docker]
    P[(PostgreSQL du service<br/>données, photos,<br/>notes vocales)]
    R[Relais d'e-mails<br/>de pi-appliance]
  end
  A -- API HTTPS --> T
  I -- API HTTPS --> T
  W -- HTTPS --> T
  T --> S
  S --> P
  S -- SMTP --> R
  R -- e-mail --> E[Amis avec e-mail, invités,<br/>copie au navigateur]
  S --> APN[Service push d'Apple<br/>APNs]
  APN -- notification push --> I
  S --> FCM[Firebase Cloud<br/>Messaging]
  FCM -- notification push --> A
  A -- SMS par la SIM --> D[Amis avec téléphone,<br/>copie au navigateur]
  I -- SMS préremplis --> D
  S -- "SMS non envoyés par le téléphone" --> O[Octopush]
  O -- SMS --> D
```

## 2. Ce qui est décidé

| Pièce | Choix | Fondement |
|-------|-------|-----------|
| Applications mobiles | Flutter, un seul code pour Android et iPhone, dans `app/` : le prototype évolue en vraie application ; un mode « démonstration » choisi à la construction donnait la démonstration V0, plus publiée depuis [D-228](07-decisions.md#d-228). | [D-58](07-decisions.md#d-58), [D-127](07-decisions.md#d-127) |
| Application iPhone | Même code Flutter ; publiée sur l'App Store. | [D-60](07-decisions.md#d-60), [D-259](07-decisions.md#d-259) |
| Serveur | Serveur maison, pas de service tout fait ; écrit en Go ; un seul exemplaire qui porte l'API, l'Application web et l'espace administrateur sous un chemin réservé. Code dans [`server/`](../server/README.md). | [D-59](07-decisions.md#d-59), [D-62](07-decisions.md#d-62) |
| Hébergement pendant la bêta | Machine Oracle Cloud depuis la bascule ([D-362](07-decisions.md#d-362)) ; le Pi n'est plus utilisé et sa configuration (`compose.yaml`, relais) est retirée du dépôt ([D-427](07-decisions.md#d-427)). Avant : Raspberry Pi 4 de `vdl.moulard.org` sous pi-appliance, installé par « Docker Compose libre » ; Application web servie directement à `https://app.nautilink.org/nautilink/` par des labels Traefik de `server/compose.yaml` ([D-204](07-decisions.md#d-204)) et toujours à `https://vdl.moulard.org/nautilink/` ; API de l'application mobile sur `https://vdl.moulard.org/nautilink/api` ; liens des SMS et des e-mails toujours sur `https://app.nautilink.org/nautilink/…` ([D-237](07-decisions.md#d-237)) ; site de présentation sur GitHub Pages à `https://nautilink.org`. | [D-62](07-decisions.md#d-62), [D-203](07-decisions.md#d-203), [D-204](07-decisions.md#d-204), [D-237](07-decisions.md#d-237) |
| Hébergement après la bascule | Machine virtuelle Oracle Cloud « Always Free » (Ampere A1, 1 cœur, 6 Go, Ubuntu 24.04, Paris, 141.253.109.22), installée par [`compose.oracle.yaml`](../server/compose.oracle.yaml) ; Caddy sert `https://app.nautilink.org/nautilink/` (§3.2). | [D-362](07-decisions.md#d-362) |
| Base de données | PostgreSQL propre au service pendant la bêta : service `base` de [`compose.oracle.yaml`](../server/compose.oracle.yaml) (avant, `compose.yaml` du Pi), volume `nautilink-base`, sur un réseau interne partagé avec le serveur ; port 5432 publié sur `127.0.0.1` du Pi pour pgAdmin par tunnel SSH, et, si `NAUTILINK_BASE_ADRESSE_VPN` est posée, sur l'adresse du Pi dans le réseau de la maison pour pgAdmin par le VPN WireGuard de pi-appliance, jamais sur internet ; mot de passe « nautilink » par défaut, remplaçable dans le `.env` du service (à remplacer avant tout accès à distance). | [D-62](07-decisions.md#d-62), [D-130](07-decisions.md#d-130), [D-270](07-decisions.md#d-270), [D-271](07-decisions.md#d-271) |
| E-mails | Envoyés par le serveur (invitations, accès, SOS, début de navigation, copie au navigateur) par le serveur d'envoi réglé dans l'espace administrateur (boîte OVH `nautilink@nautilink.org`, [RG-ADM-11](02-regles-metier.md#rg-adm-11), [D-205](07-decisions.md#d-205)), sinon par le relais d'envoi de pi-appliance. | [D-62](07-decisions.md#d-62), [D-10](07-decisions.md#d-10), [D-14](07-decisions.md#d-14), [D-41](07-decisions.md#d-41), [D-55](07-decisions.md#d-55) |
| SMS (aucun MMS, D-388) | Envoyés par la carte SIM du téléphone : automatiquement sur Android avec la permission d'envoi de SMS, sinon préremplis (RG-SMS-03) ; sur iPhone, préremplis seulement (RG-IOS-02). Quand le téléphone ne l'a pas fait, le serveur envoie par Octopush le SOS, l'alerte de retard et sa fin, le début et la fin (RG-SMS-11 à RG-SMS-15, `server/sms_serveur.go`). | [D-158](07-decisions.md#d-158), [D-303](07-decisions.md#d-303), [D-313](07-decisions.md#d-313), RG-COM-01 |
| Notifications push | Envoyées par le serveur : APNs pour l'iPhone, Firebase Cloud Messaging pour Android. Pour l'ami, les mêmes sur iPhone et sur Android : SOS, début, fin, nouvelle photo, alerte de retard et sa fin (RG-NOT-09, qui remplace la « position en retard »). | [D-44](07-decisions.md#d-44), [D-86](07-decisions.md#d-86), [D-92](07-decisions.md#d-92), RG-IOS-06, RG-AND-08 |
| Stockage des photos et notes vocales | Dans PostgreSQL (§3.1). | [D-86](07-decisions.md#d-86) |
| Photos | 20 par navigation au plus, environ 1 Mo chacune, envoyées au serveur ; le SMS peut donner un lien vers la photo hébergée. | [D-40](07-decisions.md#d-40), [D-49](07-decisions.md#d-49), RG-JRN-08, RG-SMS-05 |
| Notes vocales | AAC `.m4a`, 1 minute au plus, enregistrement seul, conservé sur le serveur ; le SMS donne un lien d'écoute sur l'Application web. | [D-53](07-decisions.md#d-53), [D-71](07-decisions.md#d-71), RG-JRN-04, RG-SMS-06 |
| Conservation et sauvegarde | Sauvegarde quotidienne gardée 30 jours, sur un autre Raspberry Pi (§3.4) ; journaux techniques 1 an, d'administration une semaine ; export JSON et GPX. | [D-46](07-decisions.md#d-46), [D-86](07-decisions.md#d-86), [D-202](07-decisions.md#d-202), RG-DON-02 |
| Carte de l'Application web | Fond OpenStreetMap et balisage OpenSeaMap. | [D-79](07-decisions.md#d-79), RG-NAV-29 |
| Cartes de couverture du réseau mobile | Grilles de 100 m calculées chaque trimestre sur une autre machine, pilotée par la machine Oracle (`outils/couverture-mensuel.sh`, [D-22dec26-07:10-1](07-decisions.md#d-22dec26-07:10-1)), relues par le serveur sans redémarrage ([D-28dec26-11:54-154](07-decisions.md#d-28dec26-11:54-154)) ; dalles PNG dessinées à la demande ([D-22dec26-06:14-106](07-decisions.md#d-22dec26-06:14-106)) ; pas de PostGIS. | [D-381](07-decisions.md#d-381), [RG-NOT-11](02-regles-metier.md#rg-not-11), [RG-NAV-58](02-regles-metier.md#rg-nav-58), [étude](etudes/couverture-reseau.md#81-préparation-des-données) |

Risque accepté ([D-358](07-decisions.md#d-358)) jusqu'à la bascule vers Oracle ([D-362](07-decisions.md#d-362)) : une coupure du Pi ou de la box arrête tout le circuit Internet, e-mails SOS compris ; les SMS partent quand même depuis Android ([D-62](07-decisions.md#d-62), RG-COM-01).

## 3. Ce qui n'est pas entièrement décidé

Les propositions ont été validées ([D-96](07-decisions.md#d-96)) ; les derniers points ouverts ont été tranchés le 2026-12-16 ([D-352](07-decisions.md#d-352), [D-358](07-decisions.md#d-358)).

### 3.1 Stockage des photos et notes vocales

**Décidé** ([D-86](07-decisions.md#d-86)) : photos et notes vocales stockées dans PostgreSQL, comme les autres données ; elles sont donc couvertes par la même sauvegarde que la base (§3.4).

- Ordre de grandeur : au plus 20 Mo de photos par navigation (RG-JRN-08), et environ 0,5 Mo par minute de note vocale en AAC à 64 kbit/s ([étude](etudes/notes-vocales.md)).
- Liens envoyés par SMS (RG-SMS-05, RG-SMS-06) : lien public de la navigation quand le téléphone le connaît, qui ouvre la page sans compte (RG-PAR-15) ; sinon ils mènent à la connexion, puis à la photo ou à la note vocale dans la page de la navigation (RG-SMS-09, [D-101](07-decisions.md#d-101), [D-247](07-decisions.md#d-247)).

### 3.2 Hébergeur

**Décidé** ([D-362](07-decisions.md#d-362), qui remplace [D-358](07-decisions.md#d-358) et [D-62](07-decisions.md#d-62) sur ce point) : NautiLink passe du Raspberry Pi sous pi-appliance à une machine virtuelle Oracle Cloud « Always Free » (Ampere A1, 1 cœur, 6 Go, Ubuntu 24.04, région Paris, adresse fixe 141.253.109.22), à l'adresse `app.nautilink.org` ([D-203](07-decisions.md#d-203)). Le Pi reste la production jusqu'à la bascule (TODO-8.16).

- Installation : [`server/compose.oracle.yaml`](../server/compose.oracle.yaml) et [`server/Caddyfile.oracle`](../server/Caddyfile.oracle), dans `~/nautilink` de l'utilisateur `ubuntu` ; Caddy obtient le certificat Let's Encrypt quand le DNS mène à la machine ; ports 80 et 443 ouverts dans la liste de sécurité d'Oracle et dans `iptables`.
- Coût : nul tant que la machine reste dans l'offre « Always Free » ; compte en paiement à l'usage, pour ne pas être arrêté pour inactivité ; budget avec alerte au premier euro.
- Application mobile : une nouvelle version appelle `https://app.nautilink.org/nautilink/api` (TODO-8.17) ; en attendant, `vdl.moulard.org` mène lui aussi à Oracle, qui y sert `/nautilink/` et renvoie le reste sous `/nautilink/` ([D-364](07-decisions.md#d-364), [D-427](07-decisions.md#d-427)) ; plus de relais du Pi ([D-363](07-decisions.md#d-363), retiré par [D-427](07-decisions.md#d-427)).

### 3.3 Notifications push

**Décidé** ([D-86](07-decisions.md#d-86)) : le serveur Go envoie les notifications push par le service push d'Apple (APNs) pour l'iPhone, avec une clé du compte développeur Apple ([D-60](07-decisions.md#d-60)), et par Firebase Cloud Messaging (FCM), service de Google, pour Android.

- Notifications reçues par l'ami sur Android : les mêmes que sur iPhone (RG-AND-08, [D-92](07-decisions.md#d-92)).

### 3.4 Sauvegardes

**Décidé** ([D-86](07-decisions.md#d-86)) : sauvegarde chaque nuit, gardée 30 jours (RG-DON-02). La base n'étant plus le PostgreSQL partagé de pi-appliance mais celle du service ([D-130](07-decisions.md#d-130)), moyen ([D-352](07-decisions.md#d-352)) : le service « nautilink-sauvegarde » ([`compose.sauvegarde.yaml`](../server/compose.sauvegarde.yaml)), sur un autre Raspberry Pi, copie la base (photos et notes vocales comprises, §3.1) par le port 5432 du réseau de la maison ou du VPN ([D-271](07-decisions.md#d-271)), sans chiffrement, et restaure chaque copie pour la vérifier. Installation et remise en service : [restauration-base.md](etudes/restauration-base.md).

- Reste : installation sur l'autre Pi et première copie constatées (TODO-3.11) ; après la bascule, copie de la base de la machine Oracle (TODO-8.18, [D-362](07-decisions.md#d-362)).

### 3.5 E-mails après la bêta

Pas de relais d'hébergeur. Sur la machine Oracle ([D-362](07-decisions.md#d-362)), plus de relais de pi-appliance : les e-mails partent par la boîte OVH réglée dans l'espace administrateur ; Oracle bloque le port 25, pas les ports 465 et 587. Enregistrements SPF, DKIM et DMARC du domaine de l'expéditeur à garder en place, pour que les e-mails SOS n'arrivent pas en indésirables. Depuis [D-205](07-decisions.md#d-205), les e-mails peuvent partir d'une boîte OVH `nautilink@nautilink.org`, réglée dans l'espace administrateur (SPF d'OVH et DMARC posés, DKIM à activer chez OVH) ; sans ce réglage, l'expéditeur reste `nautilink@moulard.org` par le relais de pi-appliance ([D-203](07-decisions.md#d-203)).

### 3.6 Services externes appelés par le serveur

- Météo marine : API de Météo-France ([D-88](07-decisions.md#d-88)) ; accès, échec et conservation : [RG-NAV-38](02-regles-metier.md#rg-nav-38) ([D-172](07-decisions.md#d-172)) ; réponses gardées en cache par le serveur, en base, pour ne jamais redemander la même donnée ([D-374](07-decisions.md#d-374)) : table `cache_meteo` (migration 47, `server/meteo_cache.go`), clé modèle, donnée, calcul, heure de prévision et morceau de grille ; pour AROME et ARPEGE, le morceau demandé au service WCS est un carré aligné de 10 pas de grille (11 × 11 points : 0,1° pour AROME, 1° pour ARPEGE Europe, 2,5° pour ARPEGE Globe), borné au domaine du modèle, qui sert à tous les points qu'il couvre ; pour MFWAM, seul le message GRIB2 de la hauteur des vagues est gardé (le fichier entier fait plusieurs Mo), décodé une fois et gardé en mémoire ; calculs essayés du plus récent au plus ancien, un calcul pas encore publié étant marqué et pas redemandé avant 10 minutes ; entrées de plus de 7 jours effacées, 24 heures pour les vagues ([D-27dec26-21:31-254](07-decisions.md#d-27dec26-21:31-254)) ; nombre d'appels à Météo-France et de données lues dans le cache écrit dans le journal du serveur à chaque passage des tâches météo (ligne « Météo-France : … appels »). Vent de chaque position automatique ([RG-NAV-55](02-regles-metier.md#rg-nav-55), [D-373](07-decisions.md#d-373)) : tâche de fond chaque minute (`server/vent_positions.go`), composantes U et V du vent et rafales à 10 m des deux prévisions horaires qui entourent l'heure de la position, calculées au prorata du temps ; gardé dans les colonnes `vent` et `vent_cherche_le` des événements (migration 48), la position modifiée pour `depuis` ; positions les plus récemment reçues d'abord, puis celles des navigations enregistrées avant, 40 secondes de travail par passage au plus ; heure que Météo-France ne donne pas : position gardée sans vent ; Météo-France sans réponse : nouvel essai à chaque passage pendant 1 heure après la réception de la position, comme la météo du départ, puis position gardée sans vent.
- Température de l'eau : demandée par le serveur à HTMNET (ERDDAP) puis à Open-Meteo Marine, chacun éteint tant que son adresse n'est pas réglée ; réponses gardées en mémoire ([RG-NAV-83](02-regles-metier.md#rg-nav-83), [D-28dec26-08:47-216](07-decisions.md#d-28dec26-08:47-216)).
- Couche « Épaves et obstructions » du SHOM, pas encore réalisée : [D-354](07-decisions.md#d-354).
- Géocodage inverse (nom du lieu, RG-NAV-16, RG-JRN-10) : Nominatim (OpenStreetMap), appelé par le serveur avec un cache des noms, en respectant sa limite d'usage ([D-96](07-decisions.md#d-96)).
- Côtes de la route à la voile (RG-NAV-89, [D-27dec26-23:36-514](07-decisions.md#d-27dec26-23:36-514)) : service Overpass d'OpenStreetMap (`NAUTILINK_OVERPASS`, par défaut `https://overpass-api.de/api/interpreter`, « non » pour le couper), appelé par le serveur seul ; il reçoit le rectangle de cellules de 0,25° autour de la route, sans rien qui désigne le compte ; table `cache_cotes`, 30 jours, hors sauvegarde.

## 4. API et synchronisation

**Validé** ([D-115](07-decisions.md#d-115)). Description complète : [`api/openapi.yaml`](api/openapi.yaml) (OpenAPI 3.1) ; chaque opération cite les règles qu'elle sert (`x-regles`), les traitements faits par le serveur seul sont listés dans `x-traitements`, et les règles sans échange avec le serveur dans `x-regles-sans-serveur`. Chaque règle `RG-…` figure dans l'une de ces trois listes.

- **Un seul point d'entrée** : `https://vdl.moulard.org/nautilink/api`, chemins versionnés `/v1/…` ; point de santé : `/api/sante`.
- **Formats** : JSON en UTF-8, heures RFC 3339 avec décalage horaire, positions en degrés décimaux WGS 84, durées en minutes, distances en mètres ; photos en JPEG et notes vocales en AAC (`audio/mp4`), déposées à part (`PUT /v1/fichiers/{evenementId}`).
- **Identifiants tirés par le téléphone** pour ce qu'il crée (navigation, événement, alerte SOS, contact ajouté hors connexion) : tout envoi peut être rejoué sans doublon (§5).
- **Sessions** : jeton porteur pour les applications mobiles, cookie pour l'Application web, cookie distinct pour l'espace administrateur (RG-ADM-01) ; expiration après 90 jours sans usage sur mobile et sur l'Application web (D-412), jamais sur l'appareil qui mène une navigation en cours, et après 1 heure sans usage dans l'espace administrateur, avec cookie persistant (`Max-Age`) si « Rester connecté » est coché et cookie de session sinon (colonne `persistante` des tables `sessions` et `sessions_admin`) ; la déconnexion ne vide pas la file d'attente (RG-CPT-08, RG-ADM-07, [D-100](07-decisions.md#d-100), [D-160](07-decisions.md#d-160)). Sur le téléphone, les jetons d'accès et de renouvellement sont gardés dans les préférences de l'application, sans chiffrement matériel, et aussi dans le trousseau sur iPhone ; le jeton d'accès est présenté en `Authorization: Bearer`, `POST /v1/sessions/renouvellement` en donne une nouvelle paire (RG-CPT-12, [D-116](07-decisions.md#d-116)).
- **Comptes** (réalisé, TODO-4.1) : mots de passe hachés par argon2id (19 Mio, 2 passes : réglage minimal de l'OWASP, tenable sur le Pi) ; jetons de session, de renouvellement et des liens envoyés par e-mail tirés au hasard (256 bits), seule leur empreinte SHA-256 est gardée en base ; protection contre les essais répétés (3 mots de passe faux pour un compte en 15 minutes le bloquent 1 minute, RG-CPT-17 ; 20 par adresse IP en 15 minutes ; 10 créations de compte par adresse IP et par heure, 5 e-mails de vérification par compte et par heure) ; formulaires Web refusés s'ils viennent d'un autre site (cookie `SameSite=Lax` et contrôle de l'origine) ; connexion Google et Apple par vérification du jeton d'identité (OpenID Connect) avec les clés publiques du fournisseur, désactivée sans identifiant client configuré. Le schéma de la base est créé et mis à jour au démarrage du serveur (migrations numérotées, jamais modifiées une fois publiées).
- **Compte par défaut** (RG-CPT-18 à RG-CPT-25, [D-265](07-decisions.md#d-265)) : adresse vide (`''`) en base, index d'unicité de l'adresse limité aux adresses présentes ; `par_defaut` vrai jusqu'à la confirmation de l'adresse ajoutée par « Protéger mon compte » ; compteurs d'e-mails et de SOS du jour dans `envois_par_defaut` (jour civil, heure de Paris) ; décision de la limite SOS gardée sur l'alerte (`limite_par_defaut`), pour les relances ; purge horaire (`purgerComptesParDefaut`) ; défi anti-robot de l'Application web : champ piège et limite par adresse IP, sans service externe.
- **Synchronisation** :
  - téléphone → serveur : file d'attente (§5) ;
  - serveur → téléphone : contacts et paramètres généraux relus au lancement et après chaque modification quand Internet est disponible (RG-CTC-03, RG-PRM-02), avec un curseur `depuis` qui ne rend que les changements ; la dernière copie reçue sert hors connexion ;
  - serveur → Web : la page d'une navigation en cours relit le journal avec `depuis` à intervalles réguliers (de l'ordre de 30 secondes) ;
  - modifications concurrentes (même contact, mêmes paramètres ou même navigation changés sur deux supports) : la dernière modification reçue par le serveur l'emporte, champ par champ ; le client n'envoie que les champs qu'il a changés (`PATCH`), aucune modification n'est refusée pour ce motif, et l'application mobile affiche ensuite la version du serveur, sans message (RG-COM-04, [D-99](07-decisions.md#d-99)) ;
  - événements reçus après une clôture automatique : ceux acquis avant l'heure de clôture sont gardés, ceux d'après refusés (`navigation_cloturee`) ; un SOS acquis après la clôture devient un SOS depuis l'accueil (RG-ECO-12, [D-102](07-decisions.md#d-102)) ; après un arrêt sans réponse (RG-NAV-87), l'événement `navigation_longue` rouvre la navigation et l'application renvoie les éléments refusés ([D-27dec26-15:20-118](07-decisions.md#d-27dec26-15:20-118)) ; de même après une suppression par l'administrateur, tout événement étant alors refusé (RG-ADM-19, [D-27dec26-15:15-835](07-decisions.md#d-27dec26-15:15-835)) ;
  - annonces de l'administrateur : `GET /v1/annonces` rend celles à afficher en bandeau, `POST /v1/annonces/{annonceId}/fermeture` la ferme pour l'utilisateur (RG-ADM-06, [D-103](07-decisions.md#d-103)) ;
  - désinscriptions de l'ami : réglages du profil, valables pour tous les navigateurs suivis (RG-NOT-04, [D-104](07-decisions.md#d-104)).
- **Hors connexion** : comportement de chaque écran mobile, RG-COM-06 ([D-114](07-decisions.md#d-114)).

## 5. File d'attente et doublons

**Validé** ([D-110](07-decisions.md#d-110), RG-COM-05). Les règles : enregistrement sur le téléphone que le serveur soit joignable ou non (RG-GPS-03), envoi dès que possible dans l'ordre d'acquisition (RG-GPS-04), fin transmise avec son heure réelle (RG-NAV-14), SOS de l'iPhone envoyé au retour de la connexion (RG-IOS-03).

- **Enregistrer d'abord** : chaque envoi vers le serveur (démarrage, événement, fichier de photo ou de note vocale, fin, alerte SOS, statuts des SMS SOS) est écrit dans la base locale du téléphone (SQLite) avant toute tentative ; une fermeture forcée ou un redémarrage ne le perd pas (RG-NAV-12).
- **Identifiant unique par événement** : l'application tire un UUID (version 4) à la création de la navigation, de chaque événement et de chaque alerte SOS, et l'envoie avec lui. Le serveur garde cet identifiant comme clé unique (contrainte d'unicité de PostgreSQL) :
  - identifiant inconnu : enregistré (201) ;
  - identifiant déjà reçu, même contenu : rien n'est créé, réponse 200 ;
  - identifiant déjà reçu, contenu différent : refus 409 `evenement_different` (défaut de l'application, inscrit dans les journaux techniques).
  Un envoi dont la réponse s'est perdue pendant une coupure est donc renvoyé sans risque de doublon.
- **Ordre** : chaque élément porte un numéro d'ordre croissant attribué par le téléphone pour la navigation (`numeroOrdre`) et son heure d'acquisition. La file part dans l'ordre des numéros ; le démarrage d'une navigation part avant ses événements et la fin après eux. Le journal est affiché selon l'heure d'acquisition (RG-JRN-03), si bien qu'un élément arrivé en retard prend tout de même sa place.
- **Priorités** : une alerte SOS part avant tout le reste, sans attendre la file, même avant le démarrage de sa navigation (RG-SOS-25) ; puis les éléments légers (démarrage, positions, notes, fin) ; enfin les fichiers (photos, notes vocales), déposés à part pour qu'un gros fichier ne retarde jamais une position. Une photo ou une note vocale est visible sur le serveur dès son événement, son fichier suit.
- **Renvoi** : la file est relancée quand la connexion revient (changement de réseau signalé par le téléphone), à chaque nouvelle acquisition, à l'ouverture de l'application, et sinon après un délai croissant (30 secondes, 1, 2 et 5 minutes, puis toutes les 15 minutes). Après une coupure, elle part par lots (`POST /v1/synchronisation`, 200 éléments au plus) ; chaque élément a son propre résultat et un refus n'arrête pas les suivants.
- **Sortie de la file** : un élément quitte la file à la réponse 200 ou 201 seulement, ou 204 pour le dépôt d'un fichier et les statuts des SMS SOS ([D-134](07-decisions.md#d-134)). Un refus définitif (autre code 4xx) le met de côté, sans nouvel essai, et le signale dans les journaux techniques du serveur au prochain échange ; une erreur du serveur (5xx) ou l'absence de réponse le laisse dans la file. La file n'a pas de limite de durée.
- **« Dernier envoi »** (RG-NAV-10) : une position est reçue par le serveur à sa réponse 200 ou 201 ; tant qu'elle est dans la file, elle ne compte pas.
- **Essai** : scénario TS-GPS-07 ([scénarios](tests/scenarios-fonctionnels.md)), à jouer sur un vrai téléphone avec 2 heures de coupure une fois l'application et le serveur écrits (TODO-5.3).

## 6. Environnements

**Validé** ([D-115](07-decisions.md#d-115)) ; production de la bêta : [D-62](07-decisions.md#d-62).

| | Développement | Test | Production |
|---|---|---|---|
| Où | Poste du développeur | Tout poste avec Docker, et le workflow « webSite » de GitHub (tâche `essai`) | Raspberry Pi sous pi-appliance ([D-62](07-decisions.md#d-62), [D-358](07-decisions.md#d-358)) |
| Serveur | `go run .` dans `server/` | Image construite depuis `server/` ([`compose.test.yaml`](../server/compose.test.yaml)) | Image publiée `ghcr.io/gmoulard/nautilink-serveur`, installée par « Docker Compose libre » ([`compose.yaml`](../server/compose.yaml)) |
| Base | PostgreSQL de `compose.test.yaml`, joint sur `127.0.0.1:5432` | PostgreSQL vide et jetable (en mémoire), effacé à l'arrêt | Service `base` de `compose.yaml`, volume `nautilink-base`, sauvegarde chaque nuit (RG-DON-02, §3.4) |
| E-mails | Mailpit de `compose.test.yaml` (`http://127.0.0.1:8025`) | Mailpit : capturés, aucun e-mail réel | Relais de pi-appliance, ou boîte OVH réglée dans l'espace administrateur (§3.5) |
| Notifications push, paiements | Aucun envoi réel ; Stripe en mode test | Aucun envoi réel ; Stripe en mode test | APNs, FCM, Stripe, Google Play et App Store réels |
| SMS | Téléphone d'essai, vers des numéros de l'équipe | Téléphone d'essai, vers des numéros de l'équipe | Téléphones des navigateurs ; SMS du serveur par Octopush (RG-SMS-11) |
| Applications mobiles | Prototype de démonstration sans serveur (`app/`, [D-57](07-decisions.md#d-57)) ; plus tard, adresse du serveur de développement | Version de test pointée sur le serveur de test | Bêta : dernière construction de la vraie application publiée dans les Releases GitHub (APK, IPA, [D-145](07-decisions.md#d-145), [D-228](07-decisions.md#d-228)) ; puis versions publiées sur Google Play et l'App Store |
| Données | D'essai seulement | D'essai seulement, jamais copiées de la production | Réelles |
| Secrets | Aucun dans le dépôt | Mots de passe d'essai de `compose.test.yaml`, sans valeur | Posés dans le `.env` du service sur le Pi jamais dans le dépôt, sauf le mot de passe par défaut de la base, joignable par le seul serveur (D-130) |

**Déploiement de test reproductible** : `server/essai-test.sh` construit et lance l'environnement de test, vérifie le point de santé (état `ok`), envoie un e-mail d'essai et vérifie qu'il arrive dans Mailpit, puis arrête tout. Essayé le 2026-11-25 sous Docker, plusieurs fois de suite, avec succès (image faite d'un binaire construit hors de Docker, le réseau du poste d'essai empêchant `go mod download` dans la construction) ; la construction complète par le `Dockerfile` sera vérifiée par la tâche `essai` du workflow « webSite ».

## 7. Application web : carte, mise à jour en direct, PDF

Choix techniques de LOT-12 (TODO-6.1 à TODO-6.4), pris au plus simple dans le cadre ci-dessus (un seul binaire Go, image `arm64` distroless, aucun CDN ni bibliothèque JavaScript) ; à valider par l'utilisateur avec la [maquette Web](../site/designs/app.html) (TODO-3.3).

- **Carte** (RG-NAV-29) : calculée par le serveur (`server/carte.go`) et dessinée en SVG dans la page : dalles de 256 pixels d'OpenStreetMap (`tile.openstreetmap.org`) et de balisage d'OpenSeaMap (`tiles.openseamap.org/seamark`) en projection de Mercator, au plus grand zoom qui montre tout le tracé, avec le tracé, les positions (heure au survol), le départ, l'arrivée ou la dernière position, les notes, photos et notes vocales situées et les alertes SOS (RG-NAV-31). La carte est fixe (ni déplacement ni zoom). Les dalles sont chargées par le navigateur Internet de la personne, comme avec toute carte en ligne : la politique de sécurité du contenu (`server/routes.go`) n'autorise que ces deux serveurs, et la page leur envoie son origine seule (`Referrer-Policy: strict-origin-when-cross-origin`), comme le demandent les règles d'usage d'OpenStreetMap. L'aperçu du log de nav a le même fond et la même mention (D-180), dans la fenêtre ouverte au survol ou au toucher.
- **Mise à jour en direct** (§4) : pendant une navigation en cours, un petit script servi par le serveur (`server/web/static/navigation.js`, sans bibliothèque) relit toutes les 30 secondes la partie « en direct » de la page (`<chemin>/navigations/{id}/direct?depuis=<curseur du journal>&version=<version de la navigation>`) : réponse 204 si rien n'a changé, sinon le morceau de page à jour, rendu par le serveur. Sans JavaScript, la page reste lisible et se recharge à la main.
- **Lien public** ([RG-PAR-15](02-regles-metier.md#rg-par-15)) : `<chemin>/public/<jeton>` sert la même page sans session, avec ses parties `direct`, `fichiers/<evenementId>`, `bateau/photo`, `pdf`, `csv` et `yaml` (`server/public.go`) ; le jeton (256 bits) est gardé en clair dans `navigations.jeton_public`, car les e-mails le donnent ; en-tête `X-Robots-Tag: noindex, nofollow`.
- **Conduite depuis le navigateur Internet** (RG-WEB-05 à RG-WEB-07, D-163) : un second script (`server/web/static/conduite.js`, sans bibliothèque) demande la position à la géolocalisation du navigateur Internet juste avant l'envoi des formulaires de démarrage (`<chemin>/demarrer`), « Position », note, fin et SOS, et joint le décalage horaire du navigateur Internet ; refusée ou indisponible, le formulaire part sans position. Sur la page d'une navigation en cours non rattachée à un téléphone, il envoie toutes les 5 minutes (RG-NAV-05) une position automatique à `<chemin>/navigations/{id}/position` (réponse 204), tant que la page reste ouverte. Sans JavaScript, les envois partent sans position, heures en UTC. Une navigation démarrée sur le Web n'a pas de téléphone (`appareil_id` nul, migration 13) ; le premier envoi d'un téléphone du compte l'y rattache (RG-NAV-03).
- **Export PDF** (RG-NAV-19) : produit par le serveur sans bibliothèque (`server/pdf.go`, `server/web_pdf.go`), à `<chemin>/navigations/{id}/pdf` : pages A4, polices standard Helvetica (codage WinAnsi, accents français compris), photos JPEG du journal incluses telles quelles, liens actifs (annotations `/Link`). En tête, le logo NautiLink (`server/web/static/logo-nautilink.png`, posé sur du blanc et recodé en JPEG) ; en bas de chaque page, le pied de page des écrans et le numéro de la page (D-180). La carte a le fond OpenStreetMap et OpenSeaMap : le serveur télécharge lui-même les dalles de la carte (`server/dalles.go`, [D-424](07-decisions.md#d-424) : client identifié « NautiLink/<version> » ; dalles gardées en base, table `dalles_carte`, au moins 7 jours, redemandées sous condition une fois périmées, effacées après 30 jours sans usage ; un seul téléchargement d'une même dalle à la fois ; plafond par serveur de dalles de 60 téléchargements par minute et 2 000 par jour, 4 à la fois en tout ; pause après un refus, 429 ou 5xx : `Retry-After` ou 10 minutes, 403 ou 418 : 6 heures ; plafond atteint ou pause : copie gardée, même périmée, sinon fond uni), les assemble en une image JPEG sous le tracé, avec la mention et ses liens ; si aucune dalle ne vient (serveur de dalles injoignable), le fond reste uni et le PDF le dit. Le serveur doit donc pouvoir joindre `tile.openstreetmap.org` et `tiles.openseamap.org`. Une note vocale y est signalée, elle s'écoute sur l'Application web.
- **Exports CSV et YAML** (RG-WEB-09) : produits par le serveur sans bibliothèque (`server/web_exports.go`), à `<chemin>/navigations/{id}/csv` (UTF-8 avec marque d'ordre, point-virgule, `text/csv`) et `<chemin>/navigations/{id}/yaml` (`application/yaml`, textes entre guillemets échappés comme en JSON ; photos, notes vocales et photo du bateau en base64 sous `!!binary`, lues dans les tables `fichiers` et `bateaux`, D-335), mêmes droits que le PDF.
