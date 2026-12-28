# Publier NautiLink sur l'App Store et sur Google Play

Deux modes d'emploi pour l'utilisateur : la partie 1 pour l'iPhone (App Store, en cours), la partie 2 pour Android (Google Play, préparée, pas encore décidée).

## Sommaire

- [Partie 1 — App Store (iPhone)](#partie-1--app-store-iphone)
  - [1. Enregistrer l'identifiant de l'application](#1-enregistrer-lidentifiant-de-lapplication)
  - [2. Créer l'application dans App Store Connect](#2-créer-lapplication-dans-app-store-connect)
  - [3. Créer la clé d'API App Store Connect et relever le Team ID](#3-créer-la-clé-dapi-app-store-connect-et-relever-le-team-id)
  - [4. Poser les secrets dans GitHub](#4-poser-les-secrets-dans-github)
  - [5. Premier envoi](#5-premier-envoi)
  - [6. Fiche App Store](#6-fiche-app-store)
    - [6.1 Textes](#61-textes)
    - [6.2 Captures d'écran](#62-captures-décran)
    - [6.3 Confidentialité (« Confidentialité de l'app »)](#63-confidentialité--confidentialité-de-lapp-)
    - [6.4 Classement par âge](#64-classement-par-âge)
    - [6.5 Prix et disponibilité](#65-prix-et-disponibilité)
    - [6.6 Achat intégré](#66-achat-intégré)
    - [6.7 Informations pour la relecture d'Apple](#67-informations-pour-la-relecture-dapple)
    - [6.8 Compte pour la relecture d'Apple](#68-compte-pour-la-relecture-dapple)
  - [7. Soumettre à la relecture](#7-soumettre-à-la-relecture)
  - [8. Une fois l'application acceptée](#8-une-fois-lapplication-acceptée)
  - [9. Risques de refus connus](#9-risques-de-refus-connus)
  - [10. Questions à trancher avant la soumission](#10-questions-à-trancher-avant-la-soumission)
- [Partie 2 — Google Play (Android)](#partie-2--google-play-android)
  - [11. Ce qui est en place et ce qui manque](#11-ce-qui-est-en-place-et-ce-qui-manque)
  - [12. Créer le compte développeur Google Play](#12-créer-le-compte-développeur-google-play)
  - [13. Clé de signature et fichier AAB](#13-clé-de-signature-et-fichier-aab)
    - [13.1 Signature des applications par Google Play](#131-signature-des-applications-par-google-play)
    - [13.2 Construire l'AAB à la main](#132-construire-laab-à-la-main)
  - [14. Créer l'application dans la Play Console](#14-créer-lapplication-dans-la-play-console)
  - [15. Contenu de l'application (déclarations)](#15-contenu-de-lapplication-déclarations)
    - [15.1 Sécurité des données](#151-sécurité-des-données)
    - [15.2 Autorisation d'envoi de SMS](#152-autorisation-denvoi-de-sms)
  - [16. Fiche Play Store](#16-fiche-play-store)
  - [17. Achat intégré et compte de service du serveur](#17-achat-intégré-et-compte-de-service-du-serveur)
    - [17.1 Profil de paiement et produit](#171-profil-de-paiement-et-produit)
    - [17.2 Compte de service pour le serveur](#172-compte-de-service-pour-le-serveur)
  - [18. Essais et mise en production](#18-essais-et-mise-en-production)
    - [18.1 Test interne](#181-test-interne)
    - [18.2 Test fermé (compte personnel)](#182-test-fermé-compte-personnel)
    - [18.3 Production](#183-production)
    - [18.4 Envoi par GitHub](#184-envoi-par-github)
  - [19. Une fois l'application acceptée](#19-une-fois-lapplication-acceptée)
  - [20. Risques et questions à trancher avant Google Play](#20-risques-et-questions-à-trancher-avant-google-play)
  - [21. Sources (Google Play)](#21-sources-google-play)

# Partie 1 — App Store (iPhone)

Mode d'emploi pour l'utilisateur ([D-194](../07-decisions.md#d-194), TODO-10.9, TODO-10.7). Il suit l'ordre à respecter : chaque étape a besoin de la précédente. Compter une à deux heures pour la première fois, sans la relecture d'Apple (un à trois jours en général).

Ce qui est automatique : à chaque changement de `app/` poussé sur `main`, le workflow « AppIphoneIPA » (`.github/workflows/AppIphoneIPA.yml`, job « ios » sur macOS, après les essais Flutter) construit l'IPA non signée (toujours publiée dans la release GitHub de la construction, pour Sideloadly et AltStore, [D-228](../07-decisions.md#d-228)), puis, lancé à la main avec la case « envoyer_app_store » cochée et si les quatre secrets de l'étape 4 sont posés, une version signée pour l'App Store qu'il envoie à App Store Connect ; un push seul n'envoie rien à Apple ([D-365](../07-decisions.md#d-365)). Ce qui reste à la main : tout ce qui se passe dans les sites d'Apple (identifiant, application, clé, fiche, soumission), et la pose des secrets dans GitHub.

Rien de secret ne va dans le dépôt ni dans une conversation : la clé `.p8` n'est collée que dans le formulaire des secrets de GitHub.

Identifiants à reprendre tels quels :

| Quoi | Valeur |
|------|--------|
| Identifiant de l'application iPhone (« Bundle ID ») | `org.moulard.nautilink` (Android garde `fr.nautilink.nautilink`) |
| Nom de l'application | NautiLink |
| Achat intégré | `nautilink_abonnement_10_ans` (achat unique, 15 € pour 10 ans, [D-193](../07-decisions.md#d-193), RG-ECO-06) |
| Version | celle de `app/pubspec.yaml` (partie avant « + », par exemple `0.5.5`) |
| Numéro de build | numéro d'exécution du workflow (« run number »), qui augmente à chaque exécution |

## 1. Enregistrer l'identifiant de l'application

Site : [Certificates, Identifiers & Profiles](https://developer.apple.com/account/resources/identifiers/list), avec le compte Apple Developer.

1. « Identifiers », bouton « + », choisir « App IDs », « Continue », puis « App », « Continue ».
2. « Description » : `NautiLink`. « Bundle ID » : choisir « Explicit » et taper `org.moulard.nautilink`.
3. Dans « Capabilities », cocher :
   - **Push Notifications** : notifications de l'ami (RG-IOS-06) ;
   - **Sign In with Apple** : l'application propose « Se connecter avec Apple » (RG-CPT-02, paquet `sign_in_with_apple`) ; laisser « Enable as a primary App ID » ;
   - **In-App Purchase** est déjà actif pour toute application (case grisée) : rien à faire.

   Rien d'autre : pas d'App Groups, d'iCloud, de HealthKit, etc. Les deux droits utilisés sont aussi déclarés dans `app/ios/Runner/Runner.entitlements`.
4. « Continue », puis « Register ».
5. **Enregistrer votre iPhone** (« Devices », bouton « + ») : nom de l'iPhone et son identifiant (UDID). La signature automatique d'Apple passe par une signature de développement au moment de l'archive, qui demande au moins un appareil enregistré dans l'équipe ; sans lui, l'envoi échoue avec « Your team has no devices from which to generate a provisioning profile ». L'UDID se lit dans le Finder sur Mac (cliquer sous le nom de l'iPhone jusqu'à voir « UDID »), dans iTunes sur Windows (cliquer sur le numéro de série) ou dans Sideloadly, l'iPhone branché.

## 2. Créer l'application dans App Store Connect

Site : [App Store Connect](https://appstoreconnect.apple.com/), « Apps ».

1. Bouton « + », « Nouvelle app ».
2. Remplir :
   - **Plateformes** : iOS ;
   - **Nom** : `NautiLink` (le nom doit être libre sur l'App Store ; s'il est pris, voir l'[étude du nom](nom-nautilink.md)) ;
   - **Langue principale** : Français ;
   - **Identifiant de lot (Bundle ID)** : `org.moulard.nautilink` dans la liste (il y apparaît après l'étape 1) ;
   - **SKU** : une référence interne, jamais affichée, par exemple `nautilink-ios` ;
   - **Accès des utilisateurs** : « Accès complet ».
3. « Créer ».
4. Pour l'achat intégré, avant la fiche : « Accords, impôts et opérations bancaires » (menu « Entreprise ») : accepter l'**accord des apps payantes** et remplir les coordonnées bancaires et fiscales. Sans cet accord, l'achat intégré ne peut pas être vendu ni essayé en bac à sable (TODO-10.6).

## 3. Créer la clé d'API App Store Connect et relever le Team ID

Cette clé permet au workflow de signer et d'envoyer l'application sans votre mot de passe.

1. App Store Connect, « Utilisateurs et accès », onglet « Intégrations », « Clés de l'API App Store Connect », section « Clés d'équipe ». La première fois, il faut demander l'accès à l'API (« Demander l'accès »), accordé aussitôt au titulaire du compte.
2. « Générer une clé d'API » (ou « + ») :
   - **Nom** : `NautiLink GitHub` ;
   - **Accès** : **Admin**. La signature gérée par Apple (« cloud signing ») utilise un certificat de distribution géré dans le nuage, que seuls le titulaire du compte, les administrateurs et les personnes à qui cet accès a été donné peuvent utiliser ; une clé d'API ne peut pas recevoir cet accès à part. Avec une clé « App Manager », l'envoi seul marche, mais la signature échoue avec « Cloud signing permission error » (retours d'usage, Apple ne l'écrit pas en toutes lettres). C'est une question pour vous : voir § 10.
3. « Générer ». Sur la ligne de la clé, relever :
   - **ID de la clé** (« Key ID », 10 caractères, par exemple `ABC123DEFG`) ;
   - **ID de l'émetteur** (« Issuer ID », en haut de la liste, forme `69a6de70-…`).
4. « Télécharger » la clé : fichier `AuthKey_<Key ID>.p8`. **Apple ne le donne qu'une fois** : le garder dans un endroit sûr (gestionnaire de mots de passe). Perdu, il faut révoquer la clé et en créer une autre.
5. **Team ID** : [compte Apple Developer](https://developer.apple.com/account), « Membership details » (« Détails de l'adhésion »), ligne « Team ID » (10 caractères).

Cette clé n'est ni la clé APNs des notifications push (`NAUTILINK_APNS_*` du serveur, TODO-10.5) ni la clé de l'App Store Server API des achats (`NAUTILINK_APP_STORE_*` du serveur, onglet « Achats intégrés » des mêmes « Intégrations », TODO-10.6) : trois clés différentes.

## 4. Poser les secrets dans GitHub

Dépôt `gmoulard/NautiLink` sur GitHub : « Settings », « Secrets and variables », « Actions », bouton « New repository secret ». Un secret à la fois : « Name » exactement comme ci-dessous, « Secret » avec la valeur, puis « Add secret ».

| Name | Valeur |
|------|--------|
| `APPLE_TEAM_ID` | le Team ID (étape 3.5) |
| `APP_STORE_CONNECT_KEY_ID` | l'ID de la clé (étape 3.3) |
| `APP_STORE_CONNECT_ISSUER_ID` | l'ID de l'émetteur (étape 3.3) |
| `APP_STORE_CONNECT_KEY_P8` | **le contenu du fichier `.p8` en clair** : l'ouvrir avec un éditeur de texte (Bloc-notes, TextEdit), tout copier, lignes `-----BEGIN PRIVATE KEY-----` et `-----END PRIVATE KEY-----` comprises, et le coller tel quel. Le contenu encodé en base64 est aussi accepté. |

Le workflow écrit la clé dans `~/.appstoreconnect/private_keys/AuthKey_<Key ID>.p8` sur la machine de construction, le temps de l'étape, puis l'efface. Tant qu'un des quatre secrets manque, l'étape « App Store » s'affiche comme sautée (« Étape sautée : secrets absents : … ») sans faire échouer l'exécution.

## 5. Premier envoi

1. GitHub, onglet « Actions », workflow « AppIphoneIPA », « Run workflow » sur `main`, case « envoyer_app_store » cochée ([D-365](../07-decisions.md#d-365)).
2. Dans l'exécution, job « ios », étape « App Store (version signée envoyée à App Store Connect, D-194) » : elle se termine par « Version …, build … envoyée à App Store Connect ». Compter 10 à 20 minutes pour le job.
3. App Store Connect, « Apps », NautiLink, onglet « TestFlight » : le build apparaît « En traitement », puis prêt après **10 à 30 minutes** ; Apple envoie un e-mail. Pour l'essayer avant la soumission, l'ajouter à un groupe de testeurs internes (vous) et l'installer avec l'application TestFlight : c'est un essai privé, pas un TestFlight public ([D-194](../07-decisions.md#d-194)).

Un échec de cette étape ne bloque pas la release : l'IPA non signée est publiée quand même, et l'étape est marquée en échec dans le résumé de l'exécution. Messages courants :

| Message | Cause et remède |
|---------|-----------------|
| `Cloud signing permission error` | Clé sans le rôle « Admin » (§ 3). |
| `Your account has reached the maximum number of certificates` | Ancienne version du workflow (archive signée) : révoquer les certificats « Apple Development » dans « Certificates » ; ne devrait plus arriver. |
| `droit … absent de l'IPA signée` | L'export n'a pas repris les droits de la signature ad hoc : voir le journal de l'étape (liste des droits affichée). |
| `Your team has no devices from which to generate a provisioning profile` | Aucun iPhone enregistré (§ 1.5). |
| `No profiles for 'org.moulard.nautilink' were found` ou `doesn't support the Push Notifications capability` | Identifiant non enregistré ou sans les capacités du § 1.3. |
| `The bundle version must be higher than the previously uploaded version` | Build déjà envoyé avec ce numéro : relancer le workflow (nouveau numéro). |
| `Missing Compliance` dans TestFlight | Ne devrait plus arriver : `ITSAppUsesNonExemptEncryption` vaut « non » dans `app/ios/Runner/Info.plist` (chiffrement du système, HTTPS, seulement). |
| `Invalid Pre-Release Train` ou version refusée | La version de `app/pubspec.yaml` est déjà publiée sur l'App Store : changer de version. |

Jusqu'au 2026-12-06, le workflow signait l'archive, ce qui créait un certificat « Apple Development » à chaque exécution, jusqu'à la limite d'Apple (`Your account has reached the maximum number of certificates`, envoi bloqué). Depuis, l'archive est construite sans signature (signature ad hoc qui porte les droits de `Runner.entitlements`) et seul l'export signe, avec le certificat de distribution géré par Apple : plus de certificat créé à chaque envoi. L'étape vérifie ensuite que l'IPA est signée « Apple Distribution » et garde les droits `aps-environment` et `com.apple.developer.applesignin`. Les anciens certificats « Apple Development » créés par la clé peuvent être révoqués dans « Certificates ».

## 6. Fiche App Store

App Store Connect, NautiLink, onglet « Distribution », version « 1.0 Prepare for Submission » (renommer la version en celle de `pubspec.yaml`, par exemple `0.5.5`). Les textes proposés ci-dessous sont des propositions à relire.

**État le 2026-12-07** (application NautiLink, identifiant Apple 6840381632) : fiche complète, version 0.5.42 envoyée à la vérification d'Apple.

| Fait dans App Store Connect | Reste pour vous |
|-----------------------------|-----------------|
| Version renommée `0.5.42`, build 537 (0.5.42) joint ; 7 captures (§ 6.2) chargées par vous dans l'emplacement « iPhone avec Dynamic Island » | |
| Texte promotionnel, description, mots-clés, URL d'assistance et marketing (§ 6.1) ; copyright `2026 Moulard & Co` (choisi par vous) | |
| Remarques pour la vérification (texte du § 6.8) ; informations de connexion du compte de relecture et coordonnées, saisies par vous | |
| Sous-titre « Sécurité en mer et journal », catégorie principale « Navigation » ; droits relatifs au contenu « Oui » (cartes OpenStreetMap et OpenSeaMap sous licence libre) et classement par âge (§ 6.4 : « Position partagée » à oui, tout le reste à non) répondus par vous : **4+** dans 172 pays | |
| URL de la politique de confidentialité (§ 6.3) ; données collectées (les 10 types du tableau du § 6.3, « Fonctionnalité de l'app », liées à l'identité, sans suivi ; Firebase Messaging, Google Sign-In et Sign in with Apple compris) remplies puis publiées par vous | |
| Achat intégré `nautilink_abonnement_10_ans` créé (non consommable, « Abonnement 10 ans », 15,00 € avec la France comme pays de base, remarques pour la vérification) ; capture de l'écran d'achat (`7-quota-abonnement.jpg`) chargée par vous | |
| Application gratuite (0 €, France comme pays de base) ; application et achat intégré disponibles dans 174 pays, tous sauf la Chine continentale (choix du 2026-12-07 : évite les déclarations de « Conformité de l'app ») ; disponibilité sur Mac et Apple Vision Pro décochée (iPhone seulement, D-195) | |
| Version 0.5.42 (build 537) et achat « Abonnement 10 ans » placés ensemble dans une soumission (« Ajouter pour vérification » de chacun, même brouillon ; la nouvelle page ne joint plus l'achat depuis la version) ; **envoyés à la vérification d'Apple par vous le 2026-12-07**, état « En attente de vérification », publication automatique à l'acceptation | Suivre la réponse d'Apple (e-mail, « Centre de résolution » en cas de refus) ; à l'acceptation, § 8 |

Les déclarations (droits, âge, confidentialité) et les informations personnelles restent à remplir par vous : ce sont des attestations faites en votre nom.

### 6.1 Textes

- **Sous-titre** (30 caractères au plus) : proposition « Sécurité en mer et journal » (26).
- **Texte promotionnel** (facultatif, 170 caractères) : proposition « Gratuit, sans publicité, sans limite de temps : partagez votre position en mer avec vos proches, tenez votre journal de bord et déclenchez une alerte SOS. »
- **Description** (4 000 caractères au plus), proposition tirée du site : « NautiLink, le compagnon connecté du navigateur. Avant de partir, indiquez votre destination et les personnes à bord ; pendant la navigation, votre position est envoyée automatiquement à vos amis, même écran éteint ; ajoutez notes, photos et notes vocales au journal de bord ; en cas de problème, une alerte SOS prévient vos amis par e-mail et notification. Sur iPhone, tout passe par Internet : sans réseau, les envois sont gardés et partent au retour de la connexion. NautiLink est gratuit et sans publicité. L'utilisation n'est pas bridée : naviguez aussi longtemps et aussi souvent que vous voulez. Les photos et notes vocales sont gardées au moins 7 jours, puis aussi longtemps que la capacité du serveur le permet ; un abonnement facultatif de 15 € pour 10 ans les garde sans limite de durée et ajoute les SMS envoyés par le serveur. NautiLink ne remplace pas les moyens officiels de secours en mer (VHF canal 16, 196, balise de détresse). » La dernière phrase compte pour la relecture (§ 9). Les phrases sur la gratuité, la publicité et les photos viennent de [RG-ECO-16](../02-regles-metier.md#rg-eco-16) (demande du 2026-12-23) ; à saisir à la main dans la fiche (les workflows de soumission n'écrivent que les notes de version).
- **Mots-clés** (100 caractères au plus, séparés par des virgules, sans espace) : proposition `voile,bateau,plaisance,navigation,sécurité,mer,SOS,position,suivi,journal de bord,marin` (87).
- **URL d'assistance** (obligatoire) : `https://nautilink.org/` (le site, section FAQ).
- **URL marketing** (facultative) : la même.
- **Copyright** : `2026 Moulard & Co` (choisi le 2026-12-07).

### 6.2 Captures d'écran

1 à 10 captures par taille, en PNG ou JPEG, sans transparence :

| Appareil | Taille | Pixels (portrait) |
|----------|--------|-------------------|
| iPhone 6,9 pouces (iPhone 16 Pro Max, 15 Pro Max…) | obligatoire | 1320 × 2868 (ou 1290 × 2796) |
| iPhone 6,5 pouces (iPhone 11 Pro Max, XS Max…) | demandée si la 6,9 pouces manque ; reprise automatiquement sinon | 1284 × 2778 (ou 1242 × 2688) |

Constaté le 2026-12-07 : la nouvelle page de la fiche propose d'abord l'emplacement « iPhone avec Dynamic Island (écran moyen) », qui accepte 1179 × 2556, 1206 × 2622, 2556 × 1179 et 2622 × 1206 ; les autres tailles sont reprises automatiquement. **Captures prêtes** : 7 captures de 1206 × 2622 dans [`docs/assets/app-store/`](../assets/app-store/), dans l'ordre de la fiche, fabriquées par `generer-captures-iphone.py` à partir de celles de Google Play (même application Flutter, agrandies, bandes en haut et en bas de la couleur du bord). La capture du SOS est écartée : elle montre un clavier Android. Ce sont des captures d'Android : à remplacer par de vraies captures d'iPhone si Apple les refuse (règle 2.3.3). Le workflow « CapturesIPhone », lancé à la main, les prend sur un simulateur (`app-store/` dans l'artefact « captures-iphone », TODO-21dec26-12:15-274).

L'application ne vise que l'iPhone ([D-195](../07-decisions.md#d-195)) : `TARGETED_DEVICE_FAMILY = 1` dans `app/ios/Runner.xcodeproj/project.pbxproj` (toutes les configurations) et pas d'orientations iPad dans `Info.plist`. Pas de captures iPad à fournir ; Apple peut encore ouvrir l'application sur iPad en mode iPhone (agrandi), sans le demander à la fiche. Les captures se font sur un vrai iPhone 6,9 pouces ou dans le simulateur d'Xcode (Mac nécessaire).

### 6.3 Confidentialité (« Confidentialité de l'app »)

- **URL de la politique de confidentialité** : obligatoire : `https://nautilink.org/index.html#confidentialite` (section « Politique de confidentialité » du site, [D-195](../07-decisions.md#d-195) ; liens « Confidentialité » en pied de page de l'application et de l'Application web). Texte rédigé d'après la spécification, encore à faire relire par un juriste (RG-DON-03, TODO-8.3).
- **Données collectées** (« Commencer » puis cocher), proposition d'après [`02-regles-metier.md`](../02-regles-metier.md) et [`08-architecture.md`](../08-architecture.md). Pour toutes : « liées à l'identité de l'utilisateur » : oui ; « utilisées pour le suivi » (pistage publicitaire) : **non** ; finalité : « Fonctionnalités de l'app » seulement (pas de publicité, pas de statistiques d'usage, pas d'outil d'analyse ni de rapport de plantage).

| Catégorie Apple | Type | Pourquoi dans NautiLink |
|-----------------|------|-------------------------|
| Coordonnées | Nom, adresse e-mail, numéro de téléphone | Compte (RG-CPT-02) ; amis saisis par le navigateur, prévenus par e-mail ou SMS (aucun accès au carnet d'adresses de l'iPhone) |
| Localisation | Localisation précise | Positions de la navigation et du SOS (RG-IOS-08) |
| Contenu utilisateur | Photos ou vidéos | Photos du journal de bord et du bateau (RG-BAT-01) |
| Contenu utilisateur | Données audio | Notes vocales du journal |
| Contenu utilisateur | Autre contenu de l'utilisateur | Notes, destination, personnes à bord, fiche du bateau |
| Identifiants | Identifiant utilisateur | Compte du serveur |
| Identifiants | Identifiant de l'appareil | Identifiant du téléphone et jeton des notifications push (à garder si la question est posée ainsi) |
| Achats | Historique d'achat | Abonnement de 10 ans (RG-IOS-07) |

Pas de données de santé, financières (le paiement passe par Apple), de navigation web, d'historique de recherche, de contacts de l'appareil ni de données de diagnostic envoyées par l'application.

### 6.4 Classement par âge

Répondre « Aucun » ou « Non » à toutes les rubriques (violence, contenu sexuel, jeux d'argent, etc.). Sur les rubriques récentes : pas de navigation web libre (la seule page web affichée dans l'application est le mémo sécurité, embarqué), pas de messagerie publique ni de contenu partagé avec des inconnus (le journal n'est vu que des amis invités). Résultat attendu : **4+**.

### 6.5 Prix et disponibilité

- **Prix** : gratuit (0 €) ; l'abonnement s'achète dans l'application.
- **Disponibilité** : à choisir (par exemple France seule, ou tous les pays) : l'application est en français et en anglais.

### 6.6 Achat intégré

NautiLink, « Monétisation », « Achats intégrés », « + » :

- **Type** : **Non consommable**. Vérifié dans le code : l'application l'achète avec `buyNonConsumable` (`app/lib/reel/achats.dart`) ; il n'expire pas pour Apple, c'est le serveur qui compte les 10 ans (RG-ECO-06). Pas d'« abonnement auto-renouvelable ».
- **Nom de référence** : `Abonnement 10 ans`. **ID de produit** : `nautilink_abonnement_10_ans` (exactement, attendu par l'application et le serveur, `NAUTILINK_PRODUIT`).
- **Prix** : 15,00 € (choisir le prix de base en euros, Apple calcule les autres pays).
- **Localisation française** : nom affiché « Abonnement 10 ans », description « Photos gardées et SMS du serveur pendant 10 ans. » (D-367 ; l'ancien texte, « Navigations sans limite… », est à changer dans la console)
- **Informations pour la relecture** : une capture de l'écran d'achat dans l'application et une phrase d'explication.
- Le premier achat intégré se soumet **avec** la version : dans la page de la version, section « Achats intégrés et abonnements », l'ajouter avant de soumettre.

### 6.7 Informations pour la relecture d'Apple

- **Connexion requise** : oui, l'application demande un compte. Apple exige un compte qui fonctionne pendant toute la relecture, sur le serveur de production : le compte dédié du § 6.8 ([D-195](../07-decisions.md#d-195)).
- **Coordonnées** : nom, téléphone et e-mail pour qu'Apple puisse vous joindre.
- **Notes** : texte proposé au § 6.8.
- **Pièce jointe** (facultative) : une courte vidéo de l'iPhone qui démarre une navigation et continue écran éteint ; Apple la demande souvent pour la localisation en arrière-plan.

### 6.8 Compte pour la relecture d'Apple

Un compte dédié, créé par vous sur le serveur de production ([D-195](../07-decisions.md#d-195)). Personne d'autre ne le crée : ni le dépôt, ni un agent.

**Créer le compte**

1. Choisir une **adresse e-mail dédiée** que vous lisez (un alias de votre messagerie suffit), réservée à ce compte.
2. Sur l'Application web (`https://app.nautilink.org/`, « Créer un compte ») : nom, par exemple « Relecture Apple », cette adresse, un mot de passe long et unique, acceptation de l'avertissement bêta.
3. Ouvrir le lien reçu par e-mail pour **confirmer l'adresse** : sans confirmation, le compte ne peut ni démarrer une navigation ni inviter un ami (RG-CPT-09), et Apple ne pourrait pas essayer l'essentiel.
4. Garder le mot de passe **hors du dépôt et de toute conversation** : dans votre gestionnaire de mots de passe, puis seulement dans App Store Connect (ci-dessous).

**Contenu d'essai**

- **Un bateau** : « Bateaux », « Ajouter un bateau » (nom, type ; le reste est facultatif).
- **Une navigation terminée avec quelques positions** : connecté à ce compte sur un téléphone (Android, ou l'iPhone par TestFlight), « Démarrer navigation » avec ce bateau, envoyer deux ou trois positions (« Position ») et une note, puis « Terminer la navigation ». Sur le téléphone de cet essai. Une navigation courte garde du temps gratuit : vérifier dans « Offre et abonnement » qu'il en reste pour l'essai d'Apple.
- **Un ami** : un ami avec une autre adresse que vous lisez (« Contacts », « Ajouter un contact »), invité par e-mail. Il reçoit les e-mails des navigations et des SOS que fera Apple : choisir une adresse qui ne prévient personne d'autre que vous. Pas de numéro de téléphone (l'iPhone n'envoie pas de SMS, RG-IOS-02).

**Avant de soumettre** : se connecter une fois avec ce compte sur l'iPhone (build TestFlight) ; vérifier qu'aucune navigation n'est en cours sur ce compte.

**Dans App Store Connect** : page de la version, section « Informations pour la vérification de l'app », bloc « Informations de connexion » : cocher « Connexion requise », saisir l'adresse dans « Nom d'utilisateur » et le mot de passe dans « Mot de passe ». Les mettre à jour si le mot de passe change.

**Après la relecture** : garder le compte, il resservira à chaque nouvelle version. Si Apple l'a supprimé en essayant « Supprimer mon compte » (RG-CPT-14), le recréer de la même manière avant la soumission suivante.

**Notes pour la relecture** (champ « Notes »), proposition :

> NautiLink helps boaters share their trips with friends they invited themselves. Location permission is requested "While Using the App"; at the first trip started, after a one-sentence explanation, the app also asks for "Always": with it, the app monitors significant location changes only during a trip, so that iOS relaunches it if it was closed and a notification invites the user to reopen it (refusing "Always" blocks nothing). The "location" background mode is used only during a trip the user starts on screen ("Démarrer navigation") and stops with "Terminer la navigation": positions are sent to the user's friends while the screen is locked. The SOS alert notifies only the friends chosen by the user (e-mail and push notification); it is not an emergency service and does not alert rescue services. The app says so and points to the official means: VHF channel 16, 196 (French maritime rescue) and 112. To try it: sign in with the demo account, open "Démarrer navigation", choose the boat, then lock the screen. Account deletion: "Assistance" then "Supprimer mon compte" (immediate and permanent); please create your own account to try it, so that the demo account stays available. The app is in French (and English when the iPhone is set to English).

En français, pour mémoire : NautiLink aide les plaisanciers à partager leurs navigations avec des amis qu'ils ont eux-mêmes invités. Localisation « Pendant l'utilisation de l'app » ; au premier démarrage d'une navigation, après une phrase d'explication, l'application demande aussi « Toujours » : avec elle, elle suit les changements de position importants pendant une navigation seulement, pour qu'iOS la relance si elle a été fermée et qu'une notification invite à la rouvrir (refuser « Toujours » ne bloque rien). Le mode d'arrière-plan « location » ne sert que pendant une navigation démarrée à l'écran et s'arrête à « Terminer la navigation ». L'alerte SOS prévient seulement les amis choisis (e-mail et notification) : ce n'est pas un service d'urgence, elle ne prévient pas les secours ; l'application renvoie au canal 16 de la VHF, au 196 et au 112. « Supprimer mon compte » est dans « Assistance » ([D-54](../07-decisions.md#d-54), RG-IOS-08, RG-CPT-14).

## 7. Soumettre à la relecture

1. Dans la page de la version : section « Build », « Ajouter un build » et choisir le build reçu à l'étape 5.
2. Vérifier que l'achat intégré est joint (§ 6.6).
3. « Ajouter pour vérification », puis « Soumettre à la vérification ».
4. Choisir la publication : « Publier automatiquement cette version » ou « manuellement » après l'acceptation.
5. Réponse d'Apple en général en 1 à 3 jours, dans « Centre de résolution » en cas de refus : y répondre ou corriger puis renvoyer un build (relancer le workflow).

Les versions suivantes, par GitHub ([D-269](../07-decisions.md#d-269), [D-275](../07-decisions.md#d-275), [D-278](../07-decisions.md#d-278)) : changer la version dans `app/pubspec.yaml` (avec la ligne « Application mobile » du tableau « Versions » du `README.md`, d'où le workflow tire les nouveautés, sans autre fichier à écrire, [D-273](../07-decisions.md#d-273)) et pousser sur `main` ; lancer à la main « AppIphoneIPA » avec la case « envoyer_app_store » cochée : il construit et envoie le build ([D-365](../07-decisions.md#d-365)). Puis lancer à la main « AppStoreSoumission » (Actions → AppStoreSoumission → Run workflow, pas d'étiquette) : il prend le dernier build envoyé à App Store Connect (ou le numéro donné), attend qu'il soit traité par Apple, crée la version (celle du build) ou reprend celle en préparation ou refusée, y met les nouveautés et le build, choisit « Publier automatiquement cette version » et soumet. Il ne soumet rien, sans échec, si une version est encore en vérification chez Apple ou si la version du build est déjà publiée. Au lancement : dernier build ou numéro donné ; case « soumettre » décochée pour tout préparer et vérifier dans App Store Connect avant de soumettre soi-même. La clé d'API des secrets doit avoir le rôle « Admin » ou « App Manager » (Utilisateurs et accès → Intégrations) : la clé « Developer » envoie les builds mais ne peut pas soumettre.

À la main, comme avant : dans App Store Connect « + » à côté de « iOS App », nouvelle version, choisir le build et soumettre.

## 8. Une fois l'application acceptée

Fait le 2026-12-07 ([D-259](../07-decisions.md#d-259)) : adresse <https://apps.apple.com/app/nautilink/id6840381632> dans `site/app-store.txt`, liens sur le site et dans l'Application web.

1. Relever l'adresse de l'App Store : App Store Connect, NautiLink, « Distribution », lien « Voir sur l'App Store » ; forme `https://apps.apple.com/fr/app/nautilink/id1234567890` (les chiffres après `id` sont l'« Apple ID » de l'application, dans « Informations sur l'app »).
2. La donner pour mettre à jour le site (TODO-10.7) : elle s'écrit seule sur une ligne de `site/app-store.txt` (les lignes qui commencent par `#` sont des commentaires). Au prochain passage du workflow, les blocs « Télécharger dans l'App Store » de `site/index.html` (marqués `<!-- app-store:debut -->` et `<!-- app-store:fin -->`, dans « Install iPhone » et dans `#iphone`) sont montrés avec ce lien ; tant que le fichier ne donne pas d'adresse, ils sont retirés des pages publiées et rien ne change à l'écran. Une adresse qui ne commence pas par `https://apps.apple.com/` fait échouer la publication du site, pour éviter un lien faux.
3. Le lien est aujourd'hui un bouton texte « Télécharger dans l'App Store ». Pour le badge officiel « Télécharger dans l'App Store », le prendre sur le [site des outils marketing d'Apple](https://tools.applemarketingtools.com/) (badge français, noir), le copier tel quel dans `site/` (Apple interdit de le modifier) et l'utiliser comme image du lien.
4. Ensuite, à décider : garder ou retirer l'IPA non signée des Releases GitHub et la partie Sideloadly du `README.md` ([D-194](../07-decisions.md#d-194) : le lien de l'App Store la remplace ; [D-228](../07-decisions.md#d-228)).

## 9. Risques de refus connus

| Règle d'Apple | Risque pour NautiLink | Parade proposée |
|---------------|-----------------------|-----------------|
| 5.1.5 : les API de localisation ne doivent pas servir à des services d'urgence ([étude](localisation-arriere-plan-iphone.md#3-règles-de-lapp-store)) | Le SOS (RG-IOS-03) peut être lu comme un service d'urgence. | Présenter l'alerte comme envoyée à des proches choisis, pas aux secours ; renvoyer aux moyens officiels dans la description, les notes et l'application (mémo sécurité). Décision encore ouverte dans l'étude. |
| 2.5.4 : modes d'arrière-plan à leur seul usage | Mode `location` déclaré. | Notes du § 6.8, vidéo ; autorisation « Pendant l'utilisation » (D-54) ; « Toujours » est visé pour la reprise après un redémarrage ou une fermeture ([D-455](../07-decisions.md#d-455), [D-21dec26-12:33-725](../07-decisions.md#d-21dec26-12:33-725)) : déclaré dans les notes du § 6.8 (TODO-10.16, demande au premier « Démarrer navigation » réussi). |
| 5.1.1 (i) : politique de confidentialité | Section `#confidentialite` du site, liens dans l'application et l'Application web. | Fait (D-195) ; à faire relire par un juriste (TODO-8.3). |
| 5.1.1 (v) : suppression du compte | Une application qui permet de créer un compte doit permettre de le supprimer depuis l'application. | Fait ([D-195](../07-decisions.md#d-195), RG-CPT-14) : « Assistance » → « Supprimer mon compte », suppression immédiate et totale après le mot de passe (compte Google ou Apple : nouvelle connexion). |
| 2.1 : application complète, compte de démonstration | Connexion obligatoire. | Compte de relecture dédié (§ 6.8). |
| 2.2 : pas de version bêta, démonstration ou essai sur l'App Store | L'application et le site affichent un avertissement « version bêta » ([avertissement](../textes/avertissement-beta.md)). | À relire avant la soumission ; Apple réserve les bêtas à TestFlight. |
| 3.1.1 : achats numériques par l'achat intégré seulement | L'application ouvre la section « Tarifs » du site, qui peut mener au paiement Web (Stripe). | Vérifier que l'application iPhone ne renvoie pas vers un autre moyen de paiement que l'achat intégré. |
| 4.8 : connexion avec Apple quand une connexion tierce est proposée | Google est proposé. | Déjà fait : « Se connecter avec Apple » (RG-CPT-02) ; serveur : `NAUTILINK_APPLE_CLIENTS` doit contenir `org.moulard.nautilink`. |
| 2.3 : fiche exacte | Fonctions annoncées et non ouvertes (notifications push, achat). | Ne décrire que ce qui marche dans le build soumis. |

## 10. Questions à trancher avant la soumission

Non tranchées ici ([D-194](../07-decisions.md#d-194) ne les couvre pas) :

1. ~~iPad~~ : tranché, iPhone seulement ([D-195](../07-decisions.md#d-195), fait).
2. ~~Politique de confidentialité~~ : tranché, section `#confidentialite` du site ([D-195](../07-decisions.md#d-195), fait ; relecture par un juriste : TODO-8.3).
3. ~~Compte de démonstration~~ : tranché, compte dédié créé par l'utilisateur sur le serveur de production ([D-195](../07-decisions.md#d-195)) ; préparation au § 6.8.
4. Rôle de la clé d'API : « Admin » (signature gérée par Apple) ou une autre manière de signer (certificat et profil de distribution posés à la main en secrets, clé « App Manager ») ?
5. ~~Suppression du compte~~ : tranché, « Supprimer mon compte » dans l'application et l'Application web ([D-195](../07-decisions.md#d-195), RG-CPT-14, fait).
6. Présentation du SOS face à la règle 5.1.5 (question déjà posée par l'[étude](localisation-arriere-plan-iphone.md#6-questions-pour-lutilisateur-non-tranchées)) et mention « bêta » (règle 2.2).

---

# Partie 2 — Google Play (Android)

Mode d'emploi préparé pour TODO-8.4. **Rien n'est encore décidé pour Google Play** : pendant la bêta, il n'y a pas de publication sur Google Play ([D-145](../07-decisions.md#d-145)), et la publication dépend de la permission d'envoi de SMS ([Q-12](../06-questions-ouvertes.md#q-12), TODO-2.1) et de la politique de confidentialité (TODO-8.3). Les choix ouverts sont listés au § 20. Les textes proposés sont des propositions à relire. Règles de Google Play relues le 2026-11-29 (sources au § 21) ; les libellés de la Play Console peuvent changer.

Identifiants à reprendre tels quels :

| Quoi | Valeur |
|------|--------|
| Nom du paquet (« applicationId ») | `fr.nautilink.nautilink` (`app/android/app/build.gradle.kts` ; le serveur l'attend dans `NAUTILINK_GOOGLE_PLAY_PAQUET`) ; la démonstration V0 (`fr.nautilink.nautilink.demo`) ne va pas sur Google Play |
| Nom de l'application | NautiLink |
| Achat intégré | `nautilink_abonnement_10_ans` (achat unique, 15 € pour 10 ans, RG-ECO-06, `NAUTILINK_PRODUIT`) |
| Version (« versionName ») | celle de `app/pubspec.yaml` (partie avant « + », par exemple `0.5.7`) |
| Code de version (« versionCode ») | le numéro de build ; il doit augmenter à chaque envoi à Google Play |
| Version d'Android visée | API 36 (Android 16), valeur par défaut de Flutter 3.47.9 : c'est le minimum exigé par Google Play depuis le 31 août 2026 pour les nouvelles applications et les mises à jour |

## 11. Ce qui est en place et ce qui manque

En place :

- l'APK de production est signé par le workflow « AppAndroidAPK » avec une **clé fixe** (secrets `ANDROID_KEYSTORE_*`, voir `app/README.md`) ;
- l'achat unique est codé dans l'application (`app/lib/reel/achats.dart`) et vérifié par le serveur (`POST /v1/abonnement/google-play`, `server/achats.go`, TODO-5.8) ;
- la suppression du compte existe dans l'application et l'Application web (RG-CPT-14), exigée aussi par Google Play ;
- pas de localisation en arrière-plan (`ACCESS_BACKGROUND_LOCATION` absente du manifeste, D-51) : pas de déclaration à remplir pour elle ;
- état de la Play Console au 2026-12-06 : compte personnel `nautilink@nautilink.org`, application « NautiLink » (`fr.nautilink.nautilink`) créée en brouillon, une release de test interne créée (testeurs à choisir), et toutes les déclarations de « Contenu de l'application » enregistrées : règles de confidentialité, accès, annonces, classification, public cible, sécurité des données (tableau du § 15.1, « Autre contenu généré par l'utilisateur » rangé par Google dans « Activité dans les applis » ; photos et enregistrements audio facultatifs, le reste obligatoire), identifiant publicitaire (non), applis gouvernementales, fonctionnalités financières et santé (aucune). Elles partent à l'examen avec la première soumission (« Vue d'ensemble de la publication »).

Manque :

- **Google Play n'accepte que le format Android App Bundle (`.aab`)** pour une nouvelle application. Le workflow « AppAndroidAPK » le construit avec la clé fixe et le publie dans l'artefact « aab-google-play » de l'exécution (`nautilink<version>-<build>.aab`, hors de la release GitHub) : le télécharger (onglet « Actions », exécution, « Artifacts ») et l'importer à la main dans la Play Console. Le § 13.2 donne la construction à la main ; l'envoi à la Play Console se fait aussi par le workflow « GooglePlaySoumission » (§ 18.4, [D-274](../07-decisions.md#d-274)) ;
- le compte développeur, l'application dans la Play Console, ses déclarations, l'achat intégré et le compte de service du serveur (§ 12 à § 17).

Ordre à suivre : compte (§ 12), clé et AAB (§ 13), application (§ 14), déclarations (§ 15), fiche (§ 16), achat (§ 17), essais et production (§ 18). Compter une demi-journée pour la saisie, plus **au moins 14 jours d'essai fermé** pour un compte personnel (§ 18.2) et la relecture de Google (quelques heures à 7 jours, souvent plus pour un nouveau compte ou une déclaration SMS).

## 12. Créer le compte développeur Google Play

Site : [Play Console](https://play.google.com/console/signup), avec un compte Google.

1. Choisir le type de compte :
   - **Personnel** : pour une personne. Les comptes personnels créés après le 13 novembre 2023 doivent faire un **essai fermé avec au moins 12 testeurs inscrits sans interruption pendant 14 jours** avant de demander l'accès à la production (§ 18.2) ;
   - **Organisation** : pour une entreprise ou une association ; exempté de cet essai, mais demande un numéro D-U-N-S et des justificatifs de l'organisation.

   C'est une question pour vous (§ 20, question 1).
2. Payer les frais d'inscription, **25 $ une seule fois**.
3. Vérifier votre identité (nom légal, adresse, pièce d'identité) et vos coordonnées (e-mail et téléphone de contact). Google peut aussi demander de prouver l'accès à un vrai téléphone Android avec l'application Play Console. La vérification prend de quelques heures à quelques jours.
4. Renseigner l'**adresse e-mail de contact publique** (affichée sur la fiche) : par exemple celle de l'assistance NautiLink (D-138).

## 13. Clé de signature et fichier AAB

### 13.1 Signature des applications par Google Play

La signature des applications par Google Play (« Play App Signing ») est obligatoire avec les AAB : Google garde la **clé de signature de l'application**, qui signe ce que les téléphones installent, et vous signez vos envois avec une **clé d'importation**.

Point propre à NautiLink : les téléphones qui ont installé `nautilink.apk` depuis le site ont une application signée avec la clé fixe du workflow. Android n'accepte une mise à jour que si elle est signée avec la même clé. Donc :

- si Google crée une nouvelle clé de signature (choix par défaut), l'application de Google Play **ne pourra pas remplacer** celle des Releases GitHub (D-228) : il faudra la désinstaller (les données gardées sur le téléphone sont perdues, celles du serveur restent) ;
- pour garder la continuité, à la création de la première version, choisir **« Utiliser une autre clé de signature »** et envoyer la clé fixe actuelle à Google avec l'outil PEPK proposé par la Play Console (la page donne la commande et une clé de chiffrement). La clé fixe peut ensuite servir aussi de clé d'importation, ou une clé d'importation séparée peut être créée (`keytool`, comme dans `app/README.md`).

Le choix ne peut plus être changé une fois la première version envoyée : question pour vous (§ 20, question 2).

### 13.2 Construire l'AAB à la main

Sur un poste avec Flutter 3.47.9 et le SDK Android, à la racine du dépôt à jour (`main`), avec le fichier de la clé fixe et ses mots de passe (jamais dans le dépôt) :

```bash
cd app
export NAUTILINK_KEYSTORE=/chemin/vers/nautilink-production.jks
export NAUTILINK_KEYSTORE_PASSWORD='…'   # mot de passe du fichier
export NAUTILINK_KEY_ALIAS=nautilink
VERSION=$(sed -n 's/^version: *\([^+]*\).*/\1/p' pubspec.yaml)
BUILD=$(git rev-list --count HEAD)   # comme les workflows (D-217) ; dépôt cloné en entier
flutter build appbundle --release --build-number=$BUILD \
  --dart-define=NAUTILINK_MODE=reel \
  --dart-define=NAUTILINK_VERSION=$VERSION \
  --dart-define=NAUTILINK_BUILD=$BUILD \
  --dart-define=NAUTILINK_COMMIT=$(git rev-parse HEAD)
```

Fichier produit : `app/build/app/outputs/bundle/release/app-release.aab`. Sans la variable `NAUTILINK_KEYSTORE`, l'AAB est signé avec la clé de débogage et la Play Console le refuse. Ce sont les mêmes définitions que l'APK du workflow (`DEFINES` de `.github/workflows/AppAndroidAPK.yml`) ; `BUILD` est le build de l'APK du même commit, le nombre de commits de `main` (`git rev-list --count HEAD`, [D-217](../07-decisions.md#d-217)), qui ne fait que croître : un numéro déjà pris ne revient pas.

## 14. Créer l'application dans la Play Console

1. « Toutes les applications », « Créer une application ».
2. Remplir :
   - **Nom de l'application** : `NautiLink` ;
   - **Langue par défaut** : Français (France) ;
   - **Application ou jeu** : Application ;
   - **Gratuite ou payante** : **Gratuite** (l'abonnement s'achète dans l'application ; une application gratuite ne peut plus devenir payante, l'inverse est possible) ;
   - cocher les déclarations (règles du programme pour les développeurs, lois américaines sur l'exportation).
3. « Créer l'application ». Le tableau de bord liste les tâches « Configurer votre application » : les § 15 à § 17 les suivent.

## 15. Contenu de l'application (déclarations)

Play Console, NautiLink, « Règles et programmes », « Contenu de l'application ». Propositions d'après [`02-regles-metier.md`](../02-regles-metier.md) et le manifeste `app/android/app/src/main/AndroidManifest.xml` :

| Déclaration | Réponse proposée |
|-------------|------------------|
| **Règles de confidentialité** | `https://nautilink.org/index.html#confidentialite` (comme le § 6.3 ; relecture par un juriste : TODO-8.3) |
| **Accès aux applications** | « Toutes les fonctionnalités ou certaines sont limitées » : connexion obligatoire. Donner un compte de relecture créé comme au § 6.8, **distinct de celui d'Apple** (proposition : un bateau n'a qu'une navigation en cours, RG-NAV-03 ; deux relectures en même temps sur le même compte se gêneraient), avec des instructions en anglais reprises du § 6.8 |
| **Annonces** | Non, l'application ne contient pas d'annonces |
| **Identifiant publicitaire** | Non utilisé (vérifier qu'aucune bibliothèque n'ajoute `com.google.android.gms.permission.AD_ID` au manifeste fusionné : `app/build/app/intermediates/merged_manifests/`) |
| **Classification du contenu** | Questionnaire IARC, catégorie « Toutes les autres types d'applications » (ou équivalent) ; répondre non à la violence, la sexualité, les jeux d'argent, etc. ; **oui** au partage de la position avec d'autres utilisateurs (les amis) et aux échanges de contenu entre utilisateurs (journal vu des amis invités) ; pas d'achat de biens numériques hors achat intégré. Classement attendu : tout public (PEGI 3), avec la mention du partage de la position, à constater. **Obtenu le 2026-12-06** : PEGI « Accord parental », USK 12, ESRB « Adolescents », ClassInd 14 ans et plus, 12 ans et plus ailleurs, avec les mentions interactivité des utilisateurs, partage de la position et achats intégrés : réponses « oui » au contenu des utilisateurs comme source principale (journal, notes, photos) et au contenu en ligne (cartes, météo) ; interactions limitées aux amis invités, blocage par retrait d'accès (RG-PAR-06), pas de signalement ni de modération ; contact `contact@nautilink.org` ([D-244](../07-decisions.md#d-244)) |
| **Public cible** | 16 ans et plus (tranches 16-17 et 18 ans et plus, [D-244](../07-decisions.md#d-244)) ; la Play Console rappelle que les règles « Familles » peuvent s'appliquer aux moins de 18 ans selon les pays (pas d'annonces dans NautiLink) |
| **Applications d'actualités**, **gouvernementales**, **fonctionnalités financières**, **santé** | Non / aucune |
| **Sécurité des données** | Voir § 15.1 |
| **Services de premier plan** | Type `location` (« Localisation ») : service qui garde la navigation active écran éteint et envoie les positions aux amis ([étude GPS](gps-arriere-plan-android.md)). Joindre une vidéo : « Démarrer navigation », notification permanente, écran verrouillé, positions reçues sur l'Application web |
| **Autorisations SMS** (déclaration des autorisations) | Voir § 15.2 |
| **Autorisations d'accéder à la position** (position exacte, `ACCESS_FINE_LOCATION`) | Demandée par la Play Console après la première publication (date limite 2027-01-28), bien qu'il n'y ait pas de localisation en arrière-plan. Envoyée le 2026-12-07 : fonctionnalités « Partage de position ponctuel » (SOS, PAN), « Suivi en direct » (positions aux amis) et « Navigation » (trace du journal) ; justification en anglais : en mer, une position à 2 ou 3 km près ne sert ni aux amis ni aux secours, la trace du journal demande des points précis, le bouton de localisation ne suffit pas car le suivi continue écran éteint jusqu'à « Terminer la navigation », position utilisée seulement pendant une navigation démarrée par l'utilisateur (service de premier plan visible, pas d'autorisation d'arrière-plan). Pas de vidéo demandée. |

### 15.1 Sécurité des données

« Commencer », puis :

- **Collecte ou partage de données** : oui ; **chiffrées en transit** : oui (HTTPS) ;
- **Suppression des données** : l'utilisateur peut demander la suppression : dans l'application (« Assistance », « Supprimer mon compte ») et sur le Web. Google demande une **adresse Web** où demander la suppression sans installer l'application : `https://app.nautilink.org/` (connexion, page « Compte », « Supprimer mon compte », [D-244](../07-decisions.md#d-244)). Risque : Google veut que la page nomme l'application, décrive les étapes et les données supprimées ou conservées ; la page de connexion ne le fait pas sans se connecter. En cas de refus, la remplacer par une page du site qui l'explique ;
- **Données collectées**, toutes « collectées », non « partagées » (les envois aux amis sont faits à la demande du navigateur, les prestataires du serveur ne comptent pas comme partage), obligatoires sauf mention, finalité « Fonctionnalités de l'application » et « Gestion du compte » :

| Catégorie Google | Type | Pourquoi dans NautiLink |
|------------------|------|-------------------------|
| Position | Position exacte | Positions de la navigation et du SOS |
| Informations personnelles | Nom, adresse e-mail, ID utilisateur, numéro de téléphone | Compte (RG-CPT-02) ; amis saisis par le navigateur, prévenus par e-mail ou SMS |
| Informations financières | Historique des achats | Abonnement de 10 ans (le paiement passe par Google) |
| Photos et vidéos | Photos | Photos du journal et du bateau (facultatif) |
| Fichiers audio | Enregistrements vocaux ou sonores | Notes vocales (facultatif) |
| Infos et performances de l'application | — | Aucune (pas de rapport de plantage ni de statistiques) |
| ID d'appareil ou autres ID | ID d'appareil | Identifiant du téléphone, jeton des notifications push |
| Autre contenu généré par l'utilisateur | — | Notes, destination, personnes à bord, fiche du bateau |

Pas de contacts du téléphone (les amis sont saisis à la main), pas de SMS lus ni envoyés au serveur (seul leur statut d'envoi l'est, RG-SOS-12 ; à déclarer en « Messages : autres messages » si Google le demande), pas d'historique de navigation Web.

### 15.2 Autorisation d'envoi de SMS

`SEND_SMS` est déclarée dans le manifeste (SMS SOS, positions automatiques et tous les SMS de l'application, D-48, D-82, D-158). Google Play la réserve à l'application SMS par défaut, sauf exception accordée au cas par cas ([étude SMS § 1](sms-mms-android.md#1-ce-que-dit-google-play)). Dès qu'un AAB qui la contient est envoyé, la Play Console exige la **déclaration des autorisations** (« Permissions Declaration Form ») :

1. Fonction principale : sécurité en mer, alerte d'amis choisis par le navigateur.
2. Exception demandée : la ligne « sécurité / alertes d'urgence » ; préciser honnêtement que les SMS de positions automatiques et les autres SMS partent aussi automatiquement (D-158), ce qui sort de l'exception (risque accepté par D-82).
3. Vidéo : un SOS qui part écran verrouillé, sans appui sur « Envoyer » dans l'application SMS.

**Enregistrée le 2026-12-07** (demandée à la première release de test fermé « Alpha », pays France, liste « Testeurs pi-appliance ») : fonctionnalité « Applications de sécurité physique ou d'alerte d'urgence », instructions pour l'examen en anglais (SOS et PAN par SMS écran verrouillé, SMS de positions automatiques aux amis qui l'ont choisi, SMS jamais lus), les quatre engagements cochés ; vidéo ajoutée ensuite ([démonstration sur YouTube](https://youtube.com/shorts/X2AtINMnmaE) : SOS écran verrouillé, SMS reçu par l'ami). La déclaration du service de premier plan (« Partage de position à l'initiative de l'utilisateur ») est enregistrée avec sa vidéo obligatoire ([démonstration sur YouTube](https://youtu.be/WkcIVeOExxc)). La release 537 (0.5.42) du test fermé et les 14 modifications en attente (fiche, contenu de l'application, catégorie, testeurs, déclarations) ont été **envoyées à l'examen de Google le 2026-12-07** et **publiées le jour même** : le test fermé est ouvert. La déclaration SMS avec sa vidéo et celle de la position exacte (§ 15) sont reparties ensemble à l'examen le 2026-12-07 ; le test fermé reste publié pendant ce temps. Si la déclaration `SEND_SMS` est refusée, voir le paragraphe suivant.

Un refus bloque **toute la version** tant que `SEND_SMS` reste dans le manifeste ; la voie de repli est une version Google Play sans `SEND_SMS` (positions au serveur seulement, D-91 ; SMS préremplis, RG-AND-04). Elle demande une construction séparée, non faite : question pour vous (§ 20, question 3), qui rejoint Q-12.

## 16. Fiche Play Store

« Développer la présence sur le Play Store », « Fiche Play Store principale ».

- **Nom** (30 caractères au plus) : `NautiLink`.
- **Description courte** (80 caractères au plus) : proposition « Partagez votre navigation avec vos amis et alertez-les en cas de problème » (73).
- **Description complète** (4 000 caractères au plus) : reprendre celle du § 6.1, en remplaçant la phrase sur l'iPhone par : « Sur Android, les amis qui n'ont pas Internet peuvent recevoir les positions par SMS. » ; garder la dernière phrase sur les moyens officiels de secours.
- **Icône** : 512 × 512 pixels, PNG 32 bits, 1 Mo au plus (logo de la charte, [`05-identite-marque.md`](../05-identite-marque.md)).
- **Icône** prête : [`docs/assets/logo/icones/google-play-512.png`](../assets/logo/icones/google-play-512.png).
- **Image de présentation** : 1024 × 500 pixels, JPEG ou PNG 24 bits sans transparence. **Prête** (2026-12-07) : [`docs/assets/play-store/presentation-1024x500.png`](../assets/play-store/presentation-1024x500.png), logo « signature sombre » sur fond bleu marine et accroche « Partagez votre navigation, alertez vos amis », fabriquée par `generer-presentation.py` du même dossier.
- **Déclaration relative aux éléments d'IA** (étape « Avis » de la fiche, 2026-12-07) : « Signaler les éléments comme créés ou modifiés avec l'IA », libellés posés sur l'icône et l'image de présentation, tirées du logo d'origine dessiné avec une IA ; captures non signalées (vraies captures de l'application).
- **Format des captures exigé par la Play Console** (constaté le 2026-12-07) : 16:9 ou 9:16 seulement. Les captures 923 × 1795 ci-dessous sont refusées telles quelles ; leurs copies 1080 × 1920 (agrandies, marges latérales de la couleur du bord, rien de coupé) sont dans [`docs/assets/play-store/9x16/`](../assets/play-store/9x16/), fabriquées par `generer-captures-9x16.py`.
- **Captures d'écran du téléphone** : 2 à 8, JPEG ou PNG 24 bits sans transparence, côté le plus court d'au moins 320 pixels, le plus long de 3 840 pixels au plus, rapport de 2:1 au plus ; Google recommande au moins 4 captures de 1080 pixels de large. Prises sur un vrai téléphone ou un émulateur Android. Pas de captures de tablette (l'application vise le téléphone, comme sur iPhone, D-195). **Prêtes** (2026-12-06, application 0.5.37 sur un téléphone Android) : 8 captures dans [`docs/assets/play-store/`](../assets/play-store/), dans l'ordre de la fiche (accueil, « Démarrer navigation », navigation en cours, confirmation du SOS, « Que faire maintenant », récapitulatif, « Offre et abonnement », menu). Les captures du téléphone (923 × 2000, rapport 2,17) dépassaient le 2:1 : barre d'état et barre de navigation retirées, 923 × 1795. Elles montrent le nom de l'utilisateur, une position à terre et un bateau d'essai, gardés tels quels à sa demande ; à refaire en 1080 pixels de large avec un compte de démonstration si besoin.
- **Catégorie** : proposition « Cartes et navigation » ; **tags** au choix de la Play Console (voile, sécurité).
- **Coordonnées** : e-mail (obligatoire), site `https://nautilink.org/`.

## 17. Achat intégré et compte de service du serveur

### 17.1 Profil de paiement et produit

1. Play Console, « Paramètres », « Profil de paiement » : créer le profil marchand (coordonnées bancaires et fiscales). Sans lui, aucun produit ne peut être vendu.
2. La Play Console ne permet de créer un produit qu'après l'envoi d'un AAB qui contient l'autorisation de facturation : le paquet `in_app_purchase` l'ajoute ; envoyer d'abord l'AAB en test interne (§ 18.1).
3. « Monétiser », « Produits », « Produits uniques » (ou « Produits intégrés »), « Créer un produit » :
   - **ID du produit** : `nautilink_abonnement_10_ans` (exactement ; ne peut plus changer) ;
   - **Nom** : « Abonnement 10 ans » ; **description** : « Photos gardées et SMS du serveur pendant 10 ans. » (D-367 ; l'ancien texte, « Navigations sans limite… », est à changer dans la console) ;
   - **Prix** : 15,00 € (prix de base en euros, Google calcule les autres pays) ;
   - type d'achat : **achat unique, non consommable**, comme sur l'App Store : c'est le serveur qui compte les 10 ans (RG-ECO-06) ; pas d'abonnement Google Play ;
   - « Enregistrer », puis « Activer ».

   **Créé et activé le 2026-12-07** (« Monétiser avec Play », « Produits ponctuels », « Créer un produit ponctuel ») :
   - option d'achat `achat-unique`, type « Acheter », **rétrocompatible** (celle que le paquet `in_app_purchase` prend par défaut, sans code à changer), 174 pays ;
   - classification « Service » (accès au service du serveur pendant 10 ans), catégorie de taxe « Ventes d'applications numériques » ;
   - prix : la Play Console ajoute la TVA au prix saisi (15 € donnaient 17,99 € en France). Prix de base **12,50 € hors taxes** pour tous les pays, puis **15,00 €** saisi à la main pour la France, pour que l'acheteur paie 15 € (RG-ECO-06) ; les autres pays gardent le prix converti par Google (par exemple 14,99 € à 20 % de TVA).
4. **Testeurs de licence** : « Paramètres », « Test des licences » : ajouter vos adresses Gmail ; leurs achats passent par un moyen de paiement de test, sans débit.

### 17.2 Compte de service pour le serveur

Le serveur vérifie et acquitte chaque achat auprès de la Google Play Developer API (`NAUTILINK_GOOGLE_PLAY_COMPTE`, TODO-5.8).

1. [Console Google Cloud](https://console.cloud.google.com/) : créer un projet (par exemple `nautilink`), puis « API et services », « Bibliothèque », activer **Google Play Android Developer API**.
2. « IAM et administration », « Comptes de service », « Créer un compte de service » (par exemple `nautilink-serveur`), sans rôle Google Cloud ; puis « Clés », « Ajouter une clé », JSON : un fichier est téléchargé, **une seule fois**. Le garder hors du dépôt et de toute conversation.
3. Play Console, « Utilisateurs et autorisations », « Inviter de nouveaux utilisateurs » : l'adresse du compte de service (`…@….iam.gserviceaccount.com`), application NautiLink, autorisations **« Afficher les données financières »** et **« Gérer les commandes et les abonnements »**. Les droits peuvent mettre jusqu'à 24 heures à s'appliquer (retours d'usage).
4. Sur le Pi : poser le fichier JSON à côté de `server/compose.yaml`, le monter dans le conteneur et donner son chemin dans `NAUTILINK_GOOGLE_PLAY_COMPTE` du `.env` (voir `server/README.md`). Sans lui, l'achat est refusé (`achat_non_configure`).
5. Essai : un testeur de licence achète dans l'application installée depuis le test interne ; « Offre et abonnement » doit afficher l'abonnement, et l'Application web aussi (critère de TODO-5.8).

## 18. Essais et mise en production

### 18.1 Test interne

« Tester et publier », « Tests », « Test interne », « Créer une version » :

1. À la première version, choisir la clé de signature (§ 13.1).
2. Importer `app-release.aab` (§ 13.2) ; notes de version en français (`<fr-FR>…</fr-FR>`).
3. « Testeurs » : une liste d'adresses e-mail (100 au plus), puis le lien d'inscription à ouvrir sur le téléphone. La version est disponible en quelques minutes, sans relecture complète.

Installée depuis Google Play, l'application ne remplace celle des Releases GitHub que si la clé de signature est la même (§ 13.1).

### 18.2 Test fermé (compte personnel)

Obligatoire pour un compte personnel créé après le 13 novembre 2023 :

1. « Test fermé », créer un canal, envoyer la même version (ou une plus récente), testeurs par liste d'adresses ou groupe Google.
2. **12 testeurs au moins, inscrits sans interruption pendant 14 jours** au moment de la demande. Les testeurs doivent vraiment utiliser l'application : Google refuse des demandes pour engagement insuffisant (retours d'usage). Un test ouvert ne compte pas.
3. Après 14 jours, tableau de bord, « Demander l'accès à la production » : questionnaire sur le test (recrutement des testeurs, retours, corrections), réponse de Google en général sous 7 jours.

### 18.3 Production

1. « Production », « Créer une version », choisir l'AAB, notes de version.
2. « Examiner la version » : corriger les erreurs et avertissements affichés (déclarations du § 15 manquantes, version d'Android visée…).
3. « Lancer le déploiement en production » ; un déploiement progressif (par exemple 20 %) est possible. Relecture de Google : de quelques heures à 7 jours, souvent plus pour la première version ou avec la déclaration SMS.

Versions suivantes : changer la version dans `app/pubspec.yaml`, construire un AAB avec un code de version plus grand, l'envoyer en test interne, puis le promouvoir en production (« Promouvoir la version »).

### 18.4 Envoi par GitHub

Le workflow « GooglePlaySoumission » (`.github/workflows/GooglePlaySoumission.yml`, script `.github/scripts/soumettre-google-play.py`, [D-274](../07-decisions.md#d-274), [D-277](../07-decisions.md#d-277), [D-278](../07-decisions.md#d-278)) se lance à la main (Actions → GooglePlaySoumission → Run workflow) : il reprend l'AAB de la dernière exécution réussie de « AppAndroidAPK » sur `main` et de signer avec la clé fixe (artefact « aab-google-play », le dernier généré, rien n'est reconstruit), l'envoie par l'API Google Play Developer, crée la version sur la piste avec ses notes de version et la valide : elle part à l'examen de Google.

Mise en place, une fois :

1. [Console Google Cloud](https://console.cloud.google.com/), projet `nautilink` (§ 17.2) : « IAM et administration », « Comptes de service », créer un compte (par exemple `github-play`), sans rôle Google Cloud ; « Clés », « Ajouter une clé », JSON : le fichier téléchargé est le secret. L'API **Google Play Android Developer API** doit être activée dans le projet (§ 17.2). Le compte de service du serveur peut servir s'il reçoit aussi le droit de publier, mais un compte à part limite ce qu'une fuite du secret permettrait.
2. Play Console, « Utilisateurs et autorisations », « Inviter de nouveaux utilisateurs » : l'adresse du compte de service (`…@….iam.gserviceaccount.com`), application NautiLink, autorisations « Publier des versions dans des canaux de test » et, pour la production, « Publier des applications en production ». Le compte est actif tout de suite, sans e-mail à accepter ; les droits peuvent mettre jusqu'à 24 heures à s'appliquer.
3. GitHub, « Settings », « Secrets and variables », « Actions » : secret **`GOOGLE_PLAY_COMPTE_SERVICE`**, tout le contenu du fichier JSON. Les secrets de la clé (`ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`) sont déjà ceux de « AppAndroidAPK ». La piste se choisit au lancement (`alpha` par défaut, le test fermé ; `internal`, `beta`, `production`).

À chaque version : changer la version dans `app/pubspec.yaml` et la ligne « Application mobile » du tableau « Versions » du `README.md`, pousser sur `main`, attendre la fin de « AppAndroidAPK », puis lancer « GooglePlaySoumission » à la main (pas d'étiquette, [D-278](../07-decisions.md#d-278)) : le dernier AAB généré part sur la piste choisie (`alpha` par défaut, le test fermé), avec un code de version plus grand (nombre de commits). Notes de version, sans fichier à écrire : en français, la première entrée de la colonne « Modifications majeures » de la ligne « Application mobile » du `README.md`, renvois `D-nn`, `RG-…`, `TODO-…` retirés, 500 caractères au plus ; en anglais, si la fiche a l'anglais, « Version <version>: improvements and fixes. ». Au lancement : piste au choix, case « soumettre » décochée pour créer un brouillon à finir dans la Play Console. Un code de version déjà présent chez Google est repris sans nouvel envoi ; si la Play Console refuse l'envoi automatique à l'examen (publication gérée), les modifications sont enregistrées et le workflow le signale : les envoyer depuis « Vue d'ensemble de la publication ».

Promouvoir ensuite une version d'une piste à l'autre (test fermé vers production) se fait dans la Play Console (« Promouvoir la version »), ou en relançant le workflow à la main sur la piste `production` depuis le même commit.

Messages courants :

| Message | Cause et remède |
|---------|-----------------|
| « Vous avez importé un APK ou un Android App Bundle signé en mode débogage » | `NAUTILINK_KEYSTORE` absente ou fichier introuvable (§ 13.2). |
| « Votre Android App Bundle a été signé avec la mauvaise clé » | Clé d'importation différente de celle enregistrée (§ 13.1) ; une clé d'importation perdue se remplace par une demande à l'assistance de la Play Console. |
| « Le code de version … a déjà été utilisé » | Numéro de build déjà envoyé : en prendre un plus grand. |
| « Votre application doit cibler Android 16 (niveau d'API 36) ou version ultérieure » | Ne devrait pas arriver avec Flutter 3.47.9 ; à revoir à chaque nouvelle exigence annuelle de Google. |
| Déclaration des autorisations demandée ou refusée pour `SEND_SMS` | § 15.2. |
| « Déclaration de service de premier plan manquante » | § 15, ligne « Services de premier plan ». |

## 19. Une fois l'application acceptée

1. Adresse de la fiche : `https://play.google.com/store/apps/details?id=fr.nautilink.nautilink`.
2. Le lien de la fiche est déjà sur le site, carte « Android » de la section « Installer » (`site/index.html` et `site/en/index.html`, [D-272](../07-decisions.md#d-272)), avec le lien d'inscription au test fermé `https://play.google.com/apps/testing/fr.nautilink.nautilink` ; à l'ouverture, retirer les étapes du test fermé et ajouter le badge officiel « Disponible sur Google Play » pris sur la [page des badges de Google Play](https://play.google.com/intl/fr/badges/), sans le modifier.
3. À décider : garder ou retirer `nautilink.apk` des Releases GitHub ([D-145](../07-decisions.md#d-145), [D-228](../07-decisions.md#d-228)). À noter : Google étend en 2027 à tous les pays la vérification des développeurs pour les applications installées hors Google Play sur les téléphones Android certifiés ; un APK installé hors Google Play devra alors venir d'un développeur vérifié et d'un nom de paquet enregistré (à vérifier à ce moment-là).

## 20. Risques et questions à trancher avant Google Play

Risques connus :

| Règle de Google Play | Risque pour NautiLink | Parade proposée |
|----------------------|-----------------------|-----------------|
| Groupes d'autorisations SMS et journal d'appels | `SEND_SMS` hors application SMS par défaut ; usage plus large que l'exception « urgence » (D-158). | Déclaration du § 15.2 ; version de repli sans `SEND_SMS` (D-91). |
| Services de premier plan | Type `location` à justifier. | Déclaration et vidéo (§ 15). |
| Optimisation de la batterie (`REQUEST_IGNORE_BATTERY_OPTIMIZATIONS`) | Demande directe acceptée seulement si Doze empêche la fonction principale ([étude](autorisations-android.md)). | Navigation de sécurité écran éteint : cas accepté ; sinon ouvrir seulement la page des réglages. |
| Suppression du compte | Exigée dans l'application et par une adresse Web. | Fait (RG-CPT-14) ; adresse Web à donner (§ 15.1). |
| Paiements | Les achats numériques sur Android passent par la facturation Google Play. | Vérifier que l'application Android ne renvoie pas vers le paiement Web (Stripe), comme pour l'App Store (§ 9). |
| Fiche exacte, application complète | Fonctions annoncées et non ouvertes, connexion obligatoire. | Ne décrire que ce qui marche ; compte de relecture (§ 15). |

Questions pour vous :

1. ~~Compte développeur **personnel** (essai fermé de 14 jours avec 12 testeurs) ou **organisation** (D-U-N-S) ?~~ Personnel ([D-244](../07-decisions.md#d-244)).
2. Clé de signature : **garder la clé fixe de l'APK des Releases GitHub** (mises à jour par-dessus cet APK) ou laisser Google en créer une (désinstallation de l'APK des Releases) ?
3. `SEND_SMS` : soumettre la première version avec, au risque d'un refus, ou d'abord une version sans (Q-12, D-91) ?
4. ~~Envoi à Google Play : à la main (§ 13.2) ou par un job du workflow ?~~ Par le workflow « GooglePlaySoumission » (§ 18.4, [D-274](../07-decisions.md#d-274)) ; l'envoi à la main reste possible.
5. Catégorie de la fiche (public cible et adresse de suppression du compte : [D-244](../07-decisions.md#d-244)).
6. Garder l'APK des Releases GitHub après la publication (D-145, D-228) ?

## 21. Sources (Google Play)

- [Tester son application avec un test fermé, comptes personnels](https://support.google.com/googleplay/android-developer/answer/14151465) : 12 testeurs pendant 14 jours (lue en extrait le 2026-11-29).
- [Exigences de Google Play concernant le niveau d'API cible](https://support.google.com/googleplay/android-developer/answer/11926878) : API 36 au 31 août 2026 (lue en extrait le 2026-11-29).
- [Vérification des développeurs Android](https://developer.android.com/developer-verification/guides) et [annonce de juin 2026](https://android-developers.googleblog.com/2026/06/android-developer-verification.html) : quatre pays en septembre 2026, tous en 2027.
- Règles SMS et déclaration des autorisations : sources [S1] à [S4] de l'[étude SMS](sms-mms-android.md#sources) ; autorisations Android : [étude](autorisations-android.md).
- Le reste (Play App Signing, AAB, fiche, produits, compte de service) vient de l'aide de la Play Console, non relue en entier : à vérifier à la saisie.
