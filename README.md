# NautiLink

*Your sea, your safety, your story.*

Français · [English](README.en.md)

- **Site : <https://nautilink.org/>**
- **TechDoc : https://gmoulard.github.io/NautiLink-techDoc/**

NautiLink est une solution connectée pour les plaisanciers : une application Android pour le navigateur à bord (positions, journal de bord, SOS par SMS), une application iPhone équivalente (SMS préremplis, à envoyer soi-même), et une Application web pour suivre, consulter et gérer les navigations avec ses proches.

NautiLink est sponsorisée par la SRT ([srtoulon.fr](https://srtoulon.fr/)).

## Nouveautés

- **Polaire des vitesses** : NautiLink calcule la polaire de chaque navigation et celle du bateau, sur toutes ses navigations : vitesse selon l'angle et la force du vent, tribord et bâbord amures, en nœuds ou en % du vent, avec la voilure et le moteur ; « Polaire en direct » pendant la navigation, même sans réseau, et « Rejouer la polaire » d'une navigation terminée, pour affiner le réglage des voiles ([RG-NAV-52](docs/02-regles-metier.md#rg-nav-52), [RG-NAV-63](docs/02-regles-metier.md#rg-nav-63)).
- **Vitesse & cap** : vitesse et route du GPS en direct, en pleine page, boussole, graphe de la vitesse et courbe du cap, unité au choix, mode nuit ([RG-NAV-44](docs/02-regles-metier.md#rg-nav-44), [RG-NAV-47](docs/02-regles-metier.md#rg-nav-47)).
- **Couverture du réseau mobile** (en préparation) : d'après les cartes de l'Arcep et l'opérateur du téléphone, niveau de couverture dans l'alerte de retard et l'e-mail SOS, couche « Couverture » sur les cartes, carte des trous de réseau vécus ([RG-NOT-11](docs/02-regles-metier.md#rg-not-11), [RG-NAV-58](docs/02-regles-metier.md#rg-nav-58) à [RG-NAV-60](docs/02-regles-metier.md#rg-nav-60), [étude](docs/etudes/couverture-reseau.md)).
- **Roadlink**, l'application jumelle de NautiLink pour les sorties à terre (à pied, en roller, à vélo…), nouveau nom de Fil de Route : même serveur, même compte, mêmes amis et même abonnement ; en cours de développement ([dépôt](https://github.com/gmoulard/roadlink), [D-386](docs/07-decisions.md#d-386)).

Ce dépôt contient la **spécification fonctionnelle**, le **site de présentation** et le **serveur** (Go) et l'**application mobile** (Flutter, Android et iPhone).


## Télécharger et installer l'application mobile

L'application NautiLink pour iPhone est sur l'[App Store](https://apps.apple.com/app/nautilink/id6840381632) ([D-259](docs/07-decisions.md#d-259)) ; celle pour Android n'est pas encore ouverte à tous sur Google Play. Chaque nouvelle version du code de la vraie application (branchée sur le serveur de production) est publiée dans les [Releases GitHub](https://github.com/gmoulard/nautilink/releases) du dépôt ([D-228](docs/07-decisions.md#d-228)) ; la plus récente est marquée « Latest ».

| Fichier | Adresse stable (dernière version) |
|---|---|
| Android (APK) | <https://github.com/gmoulard/nautilink/releases/latest/download/nautilink-android.apk> |
| iPhone (IPA non signée) | <https://github.com/gmoulard/nautilink/releases/latest/download/nautilink-iphone.ipa> |
| Empreintes SHA-256 | <https://github.com/gmoulard/nautilink/releases/latest/download/SHA256SUMS.txt> |

**Version** : le titre de la release donne la version et le build (« Application 0.5.22 (build 470) »), ses notes le commit construit. Chaque release porte aussi les mêmes fichiers sous un nom qui porte la version et le commit court (`nautilink-android-<version>-<commit court>.apk` et `nautilink-iphone-<version>-<commit court>.ipa`, [D-214](docs/07-decisions.md#d-214), [D-290](docs/07-decisions.md#d-290)) ; les anciennes versions restent dans la [liste des releases](https://github.com/gmoulard/nautilink/releases). L'application affiche sa version en pied de page de chaque écran.

### Android

1. Sur le téléphone Android, ouvrez <https://github.com/gmoulard/nautilink/releases/latest/download/nautilink-android.apk> : le fichier se télécharge.
2. Ouvrez le fichier téléchargé. Android demande d'autoriser votre navigateur à installer des applications : touchez « Paramètres », activez « Autoriser cette source », puis revenez.
3. Touchez « Installer ». Google Play Protect peut prévenir que l'application n'est pas connue, car elle n'est pas publiée sur Google Play : choisissez d'installer quand même si vous faites confiance à ce dépôt.
4. Ouvrez NautiLink et acceptez l'avertissement.

NautiLink est signée avec une clé fixe ([D-145](docs/07-decisions.md#d-145)) : une nouvelle version s'installe par-dessus la précédente, sans perdre la session ni les envois en attente. Seule exception : la première version signée avec cette clé demande de désinstaller une dernière fois l'ancienne.

### iPhone

Le plus simple est l'[App Store](https://apps.apple.com/app/nautilink/id6840381632). Sans l'App Store, vous installez NautiLink vous-même depuis un ordinateur (Windows ou Mac), avec votre identifiant Apple habituel : pas besoin de compte payant. Le fichier n'est pas signé : un outil d'installation gratuit, sur l'ordinateur, le signe à votre nom avec votre identifiant Apple, comme Apple l'exige.

1. Sur l'ordinateur, installez [Sideloadly](https://sideloadly.io/) ou [AltStore](https://altstore.io/) en suivant leurs instructions. Sur Windows, ils peuvent demander d'installer aussi iTunes et iCloud.
2. Sur l'ordinateur, téléchargez <https://github.com/gmoulard/nautilink/releases/latest/download/nautilink-iphone.ipa>.
3. Branchez l'iPhone à l'ordinateur avec son câble, déverrouillez-le et touchez « Se fier » si l'iPhone le demande.
4. Dans l'outil, choisissez le fichier téléchargé, entrez votre identifiant Apple et son mot de passe, puis lancez l'installation.
5. Sur l'iPhone, autorisez le développeur : Réglages, Général, VPN et gestion de l'appareil, touchez votre identifiant Apple, puis « Faire confiance ».
6. Si l'iPhone le demande, activez le mode développeur : Réglages, Confidentialité et sécurité, Mode développeur, puis redémarrez l'iPhone.
7. Ouvrez NautiLink, acceptez l'avertissement, puis autorisez la localisation « Pendant l'utilisation de l'app » : une navigation démarrée continue écran éteint.



**À refaire tous les 7 jours.** Avec un identifiant Apple gratuit, Apple limite l'installation à 7 jours : passé ce délai, NautiLink ne s'ouvre plus. Rebranchez l'iPhone et refaites l'installation avec l'outil (AltStore peut la renouveler seul quand l'ordinateur et l'iPhone sont sur le même Wi-Fi). Pensez-y avant de partir en mer.

Une nouvelle version s'installe de la même façon, par-dessus la précédente. Sur iPhone, les SMS s'ouvrent préremplis et vous les envoyez vous-même. Le nombre d'applications installées ainsi est limité par Apple ; ces règles sont celles d'Apple et peuvent changer.

### Vérifier un fichier

Le fichier `SHA256SUMS.txt` de chaque release donne l'empreinte SHA-256 de chacun de ses fichiers. Elle permet de vérifier que le fichier téléchargé est bien celui construit par les workflows du dépôt (dossier `app/`), par exemple avec `sha256sum nautilink-android.apk` (Linux), `shasum -a 256 nautilink-android.apk` (Mac) ou `certutil -hashfile nautilink-android.apk SHA256` (Windows).

## Site et téléchargements

| | Adresse |
|---|---|
| **Site de présentation** | **<https://nautilink.org/index.html>** |
| Pour commencer : trois étapes, Application web | <https://nautilink.org/index.html#installer> |
| **Application mobile (Android, iPhone), dernière version** | **<https://github.com/gmoulard/nautilink/releases/latest>** ([mode d'emploi](#télécharger-et-installer-lapplication-mobile)) |
| Version gratuite et abonnement | <https://nautilink.org/index.html#tarifs> |
| Propositions de design (11 maquettes) | <https://nautilink.org/designs/> |
| Maquettes de l'application Android et Web (design « Radar de pluie ») | <https://nautilink.org/designs/app.html> |
| Variantes du design « Météo marine » (10 maquettes) | <https://nautilink.org/designs/meteo.html> |
| Mémo sécurité en mer | <https://nautilink.org/index.html#securite> |
| Mémo sécurité en mer, page à part des applications ([D-193](docs/07-decisions.md#d-193)) | <https://nautilink.org/memo.html> |
| Questions fréquentes | <https://nautilink.org/index.html#faq> |
| À propos | <https://nautilink.org/index.html#a-propos> |
| Avertissement bêta | <https://nautilink.org/index.html#avertissement> |
| Politique de confidentialité | <https://nautilink.org/index.html#confidentialite> |

Le site tient sur une seule page à sections ([D-192](docs/07-decisions.md#d-192)) ; les anciennes adresses (`telecharger.html`, `abonnement.html`, `securite.html`, `faq.html`, `a-propos.html`, `avertissement.html`) restent valables et renvoient à leur section (`securite.html` à `memo.html`). Le site ne propose plus les fichiers de l'application ni la démonstration V0 ([D-228](docs/07-decisions.md#d-228)) : <https://nautilink.org/downloads/> et les anciennes adresses des fichiers renvoient vers les Releases GitHub.

L'application iPhone est sur l'App Store ([D-259](docs/07-decisions.md#d-259)) ; l'application Android est en test fermé sur Google Play, testeurs sur demande ([D-268](docs/07-decisions.md#d-268), [guide](docs/etudes/app-store.md)) ; le workflow « AppIphoneIPA » envoie chaque IPA à App Store Connect, et « AppAndroidAPK » construit l'AAB pour Google Play. Quatre workflows ([D-214](docs/07-decisions.md#d-214)) : « AppAndroidAPK » (APK) et « AppIphoneIPA » (IPA) à chaque modification de `app/` sur `main`, « webSite » (image du serveur) à chaque modification de `server/`, « vitrine » (site GitHub Pages) à chaque modification de `site/` et à la fin de « webSite » ; « AppAndroidAPK » et « AppIphoneIPA » publient l'APK et l'IPA d'un même commit dans une même release GitHub ([D-228](docs/07-decisions.md#d-228)) ; il faut que GitHub Pages soit activé (Settings → Pages → Source : GitHub Actions). Le workflow « AppStoreSoumission » soumet une version à la vérification d'Apple ([D-269](docs/07-decisions.md#d-269), [D-273](docs/07-decisions.md#d-273)).

## Versions

| Composant | Version | Modifications majeures |
|-----------|---------|------------------------|
| Serveur (API, Application web, espace administrateur) | 0.2.135 (API 0.2.46) | Boutons identiques Web / mobile, lignes d'export de largeur égale (TODO-6.69, RG-WEB-22, D-392) ; avant : Réglage « Contribuer à la carte des trous de réseau » dans « Paramètres » du Web (TODO-6.62) ; avant : Page « couverture » d'une navigation et couche « Couverture » sur sa carte (TODO-6.61) ; avant : boutons de l'écran de navigation dans le même ordre que sur mobile (TODO-6.69) |
| Application mobile (Android, iPhone) | 0.6.35 | Boutons identiques Web / mobile, lignes d'export de largeur égale (TODO-6.69, RG-WEB-22, D-392) ; avant : MMS retirés : plus de réglage « Joindre la photo en MMS », la photo part toujours par SMS avec son lien (RG-SMS-05, D-388) ; avant : « Contribuer à la carte des trous de réseau » dans « Paramètres » et cases « Réseau souvent absent » avec la couche « Couverture » (RG-PRM-11, RG-NAV-60) ; avant : Couverture du réseau mobile sur la carte de la navigation : bouton « Couverture », dalles de l'opérateur gardées 30 km autour du départ, légende et source Arcep, tronçons arrivés en retard en pointillé (RG-NAV-58, RG-NAV-59) ; avant : « Réseau de mon téléphone » dans « Paramètres » : opérateur de la carte SIM proposé sur Android, choix sur iPhone, envoyé au serveur avec l'appareil (RG-PRM-10, D-379) ; avant : Ligne « Vagues prévues (GRIB) » sous le vent prévu (RG-NAV-62, D-390) ; avant : Dernier vent de Météo-France affiché pendant la navigation (RG-NAV-56) ; Polaire des vitesses à deux côtés, boutons « Moteur », « Voilure », « Vent », fréquence des positions réglable (D-372) ; fichier météo GRIB2 gardé sans réseau (D-383) ; « Polaire en direct » avec le GPS du téléphone, même sans réseau, « Rejouer la polaire » (D-384) ; avant : Élément « Météo » du journal de bord, écrit par le serveur quand le vent change (D-377) ; avant : Polaire des vitesses sous chaque log de nav, vitesse et route du GPS envoyées avec les positions automatiques (D-371) ; avant : Écran de détail d'une navigation terminée : « Export : CSV PDF GPX YAML » (D-370) ; avant : Log de nav : « Export : CSV PDF GPX YAML », fichier proposé au partage du téléphone (D-369) ; avant : « Vitesse & cap » : pleine page, barres « GPS » et « Vitesse », courbe de cap, unité au choix, nuit plus sombre (D-368) ; avant : « Offre et abonnement » : navigation gratuite sans limite (D-367) ; avant : Espagnol, italien et allemand (D-356) ; avant : Serveur appelé à `app.nautilink.org` (machine Oracle, D-362) ; avant : « SMS » décoché pour tous les amis : plus aucun SMS de navigation, copie comprise (D-361) ; avant : Avertissement en rouge sur « Démarrer navigation » quand la liste d'amis est vide (D-359) ; avant : Android sans permission d'envoi : SMS de début et de fin laissés au serveur, plus de doublon (D-350) ; avant : « Écrire à l'équipe NautiLink » ouvre un e-mail à `contact@nautilink.org` (RG-COM-09) ; avant : Message à l'écran de navigation à l'épuisement du quota, puis 1 heure avant la clôture automatique, et à la clôture (RG-ECO-05, RG-ECO-12) ; avant : 18 textes jamais affichés retirés ; avant : Textes du SOS : il part à tous les amis qui ont un numéro, cochés ou non (RG-SOS-05, D-298) ; avant : Déclaration du SMS SOS de l'iPhone acceptée par le serveur, plus de SOS envoyé deux fois (RG-SMS-12) ; avant : SMS envoyés par le téléphone déclarés au serveur, qui n'envoie que les autres (D-313) ; avant : « Météo » ouvre directement le site choisi dans « Paramètres », la météo marine de Météo-France par défaut (D-346) ; « Vitesse & cap » : heures du graphe lisibles en mode jour ; avant : Positions toutes les 5 minutes sans choix (D-342) ; mode nuit de l'écran de navigation (D-344) ; boussole au bord fin, au moins 5 heures sous le graphe (D-345) ; avant : « Vitesse & cap » sans vitesse maximale (D-340) ; avant : Bouton « Météo » : liste de sites commune à tous les navigateurs (D-338) ; même taille de police pour tous les boutons de l'écran de navigation, texte du téléphone agrandi compris (D-339) ; avant : « Vitesse & cap » : route au centre d'une boussole, vitesse sur son graphe (D-333) ; avant : Destination : petite cible à droite du champ, nom de l'endroit choisi sur la carte (D-331) ; avant : « Vitesse & cap » : mode nuit sans blanc (D-328), lissage « Mixte » avec les quatre valeurs (D-329) ; avant : Photo du journal ouverte en grand, zoom à deux doigts, « Partager » pour l'enregistrer dans la galerie (D-327) ; avant : « Vitesse & cap » : vitesse filtrée pour un voilier, bouton « Réactif » / « Stable » (D-326) ; avant : Même taille de police pour tous les boutons, SOS et PAN compris (D-325) ; avant : Version 0.6.0, même contenu que la 0.5.71 ; avant : « Vitesse & cap » : vitesse et route filtrées, écran gardé allumé (D-320, D-321) ; avant : Écran « Vitesse & cap » : vitesse et route en direct, mode nuit (D-319) ; avant : Raison d'un échec de la connexion Google affichée et envoyée au serveur (D-318) ; avant : Fréquence de 1 minute retirée (D-310) ; avant : SMS préremplis sur iPhone : SOS, début, fin, incident et invitation (D-303) ; SMS de position à la main, de notes, de photos et de notes vocales désactivés par défaut (D-304) ; avant : « Amis alertés » au démarrage, plus de case « Alerte seulement » ; aucune position automatique aux amis ; SMS SOS à tous les amis (RG-NAV-25, D-298) ; avant : Compte sans bateau : « Démarrer navigation » crée « Mon bateau » et ouvre le démarrage (D-294) ; avant : « Se connecter » du menu d'un compte sans mot de passe ouvre la connexion (D-293) ; avant : Première release aux fichiers `nautilink-android.apk` et `nautilink-iphone.ipa` (D-290) ; avant : « Paramètres » en blocs distincts, bandeau du compte sans mot de passe lisible sur un écran étroit ; avant : Un seul compte par défaut par téléphone, repris à la déconnexion (D-289) ; avant : « Se connecter » à la place de « Créer un compte » dans le menu d'un compte sans mot de passe (D-288) ; avant : Nom du navigateur à la place de l'identifiant du compte dans le pied de page (D-287) ; avant : Autorisation d'envoi de SMS donnée dans les paramètres d'Android, plus de fenêtre de refus d'Android (D-286) ; avant : Adresse confirmée annoncée sur l'accueil (D-285), accueil sans avertissements de compte (D-283), identifiant du compte dans le pied de page (D-284) ; avant : Construite avec les identifiants de connexion par Google et par Apple ; avant : Bouton « Continuer sans compte » sur la connexion (D-282) ; avant : Compte sans mot de passe : « Créer un compte » à la place de « Se déconnecter » (D-281) ; avant : « Démarrer navigation » allégé : sans rappel de la première navigation ni encadrés d'avertissement, nom du bateau modifiable (D-280) ; avant : Avertissement bêta de nouveau pour un compte par défaut perdu, « Continuer sans mot de passe » sur la connexion (D-279) ; avant : Limite des e-mails sans phrase sur les SMS sur iPhone (RG-IOS-02) ; avant : Limite des 20 e-mails par jour signalée dans le bandeau du compte par défaut (RG-CPT-21) ; avant : Premier lancement sans Internet : « Mon bateau » créé sur le téléphone, navigation et SOS possibles avant le compte (D-267) ; avant : Compte par défaut, sans mot de passe : créé d'office au premier lancement, « Protéger mon compte », fusion ou abandon à la connexion (D-265, D-266) ; avant : « Démarrer navigation » sans bateau ouvre la fiche « Nouveau bateau » (D-262), connexion par Apple sur Android (D-263), messages d'erreur noir sur blanc, liseré rouge ; avant : « Mon compte » dans « Paramètres » et gestion des bateaux (D-252), bouton « Log de nav » (D-253), menu déroulant des bateaux au démarrage (D-254), « Langue » en deux drapeaux (D-255) ; avant : Connexion par l'e-mail ou par le nom (D-251) ; avant : Titre « Log de nav de <navigateur> sur <bateau> » (D-250) ; avant : Plus de filtre dans « Navigations enregistrées » (D-249) ; avant : Boutons « Météo-France » et « Windy », icônes de « Terminer la navigation » et du menu ⋮ (D-248) ; avant : Lien public dans le SMS de début, « Suivre la navigation » (D-247) ; avant : « Navigations enregistrées » : logs de nav repliables, rangés par ordre alphabétique (D-246) ; avant : SMS SOS et fiche du bateau suivi : longueur en pieds, largeur (D-245) ; avant : « Paramètres navigation » avec l'icône des réglages dans le récapitulatif ; « Quota et abonnement » en heure locale, consommé et disponible au même format (TODO-5.46) ; avant : Thème clair de l'atelier du look annulé : couleurs, texte à 92 %, boutons et menu ⋮ d'avant (D-243) ; avant : « SOS - Mayday » sans « SOS » en double, « Note » (D-242) ; avant : « Mon compte » : téléphone, « Recevoir les SMS », e-mail du début et notifications (D-241) ; avant : Fond des pages opaque à 95 % et rien sous la barre du téléphone (D-240) ; avant : Écran « Mon compte » (menu ⋮ : e-mail, nom, langue, lien public, « Supprimer mon compte », D-239) ; avant : Flèche retour dans la barre de titre du récapitulatif ; avant : Distances avec la virgule décimale en français dans le récapitulatif, le suivi et le détail ; avant : Choix « Langue » aussi sur l'écran de connexion (D-238) ; avant : Liens des SMS sur `app.nautilink.org` (D-237) ; avant : Mémo sécurité en mer en anglais quand l'application est en anglais (D-231) ; avant : Lien public des navigations (D-233) : SMS de photo, de note vocale et d'incident, case « Lien public pour mes nouvelles navigations », « Copier le lien » sur le détail ; avant : Thème sombre de D-235 (palette bleue assombrie, textes en rouge) ; avant : Menu « Contacts » renommé « Mes amis », menu « Mes amis en mer » retiré : navigations des amis dans « Navigations enregistrées » (D-234) ; avant : Thème clair bleu de D-232, menu ⋮ à icônes, « Distance parcourue » et « Prévision AROME » sur l'écran de navigation ; avant : Écran de navigation : un seul chronomètre, « Dernier envoi hh:mm, prochain prévu hh:mm » ; avant : écran « Que faire maintenant » après chaque SOS |
| Site de présentation | 0.0.45 | Politique de confidentialité : carte des trous de réseau (RG-DON-04) ; avant : Fonctions : polaire des vitesses, « Vitesse & cap », couverture du réseau mobile (bientôt) ; annonce de Roadlink, l'application jumelle, nouveau nom de Fil de Route (D-386) ; avant : Tarifs : gratuit (free), sans limite de temps (D-367) ; avant : Copie des messages au navigateur (D-361) ; avant : Politique de confidentialité : export JSON et traces GPX depuis « Mon compte » (RG-DON-02) ; avant : Politique de confidentialité à jour (Octopush, durées de RG-DON-02, forum, `contact@nautilink.org`), SMS préremplis de l'iPhone (D-303) ; avant : Positions envoyées toutes les 5 minutes (D-342) ; avant : Liens Google Play pas encore actifs renvoyés vers la section « Installer » (D-332) ; avant : Badges App Store et Google Play à droite du titre des cartes iPhone et Android, badge « Disponible sur le Web » à la place du bouton « Ouvrir l'Application web » (D-330) ; avant : Drapeau pour changer de langue à la place des boutons English et Français, badge Google Play dans la carte Android (D-324) ; avant : Plus de boutons « Version de développement » dans les cartes iPhone et Android (D-323) ; avant : Badges App Store et Google Play de même taille, en haut à droite de l'accueil, badge App Store à la place du bouton de la carte iPhone (D-322) ; avant : Bande d'icônes de l'accueil centrée, textes d'introduction et bloc des trois étapes sur toute la largeur ; avant : « Version de développement » sous les boutons des cartes iPhone et Android : derniers IPA et APK des Releases GitHub, pas encore dans les stores (D-291) ; avant : Page 404 : anciens noms des fichiers de l'application renvoyés vers `nautilink-android.apk` et `nautilink-iphone.ipa` (D-290) ; avant : Cartes « iPhone » et « Android » séparées, liens Google Play du test fermé (D-272) ; avant : Appel aux testeurs Android du test fermé de Google Play, par e-mail (D-268) ; avant : Application iPhone sur l'App Store : bouton « Télécharger dans l'App Store », section « Installer » (D-259) ; avant : Fiches des bateaux et « Log de nav » dans la liste des fonctions (D-252, D-253) ; avant : Largeur dans la fiche bateau des fonctions (D-245) ; avant : Thème clair de l'atelier du look annulé (D-243) ; avant : Thème sombre de D-235 ; avant : Liste des fonctions : « Mes amis » et navigations des amis dans « Navigations enregistrées » (D-234) ; avant : Thème clair bleu de D-232 ; avant : `robots.txt` et `.well-known/security.txt` (contact `contact@nautilink.org`) ; avant : version anglaise sous `/en/`, accueil et mémo (RG-PRM-09, D-231) ; avant : contact de l'offre bêta `contact@nautilink.org` (D-230) de l'APK et de l'IPA ni de démonstration (Releases GitHub, D-228) ; avant : offre bêta : 20 abonnements de 10 ans offerts |
| Démonstration V0 | 0.0.1 (figée, plus publiée, D-228) | Première démonstration, figée au commit `8ac9c1a` |

Compatibilité entre ces versions et historique : [docs/09-versions.md](docs/09-versions.md). [`README.en.md`](README.en.md) n'en reprend que la première entrée de chaque composant, traduite.

## Documents

| Fichier | Contenu |
|---------|---------|
| [`README.en.md`](README.en.md) | Traduction anglaise de ce README ([D-276](docs/07-decisions.md#d-276)), à modifier en même temps ; le README français fait foi. |
| [`docs/00-glossaire.md`](docs/00-glossaire.md) | Vocabulaire commun à tous les documents. |
| [`docs/01-cahier-des-charges.md`](docs/01-cahier-des-charges.md) | Périmètre, architecture, fonctionnalités écran par écran. |
| [`docs/02-regles-metier.md`](docs/02-regles-metier.md) | Règles détaillées numérotées `RG-…`. **Fait foi en cas d'écart.** |
| [`docs/03-parcours-utilisateur.md`](docs/03-parcours-utilisateur.md) | Parcours pas à pas du navigateur et de ses amis. |
| [`docs/04-modele-economique.md`](docs/04-modele-economique.md) | Navigation gratuite sans limite, abonnement. |
| [`docs/05-identite-marque.md`](docs/05-identite-marque.md) | Nom, signature, logo, couleurs, typographie, ton. |
| [`docs/06-questions-ouvertes.md`](docs/06-questions-ouvertes.md) | Tout ce qui n'est pas décidé, numéroté `Q-…`. |
| [`docs/07-decisions.md`](docs/07-decisions.md) | Journal des arbitrages, numérotés `D-…`. |
| [`docs/08-architecture.md`](docs/08-architecture.md) | Architecture technique : applications Flutter, serveur Go, PostgreSQL, fichiers, e-mails, notifications push ; décisions et propositions. |
| [`docs/09-versions.md`](docs/09-versions.md) | Versions du serveur, de l'application et du site, numéros de build, matrice de compatibilité. |
| [`docs/api/openapi.yaml`](docs/api/openapi.yaml) | Description de l'API du serveur (OpenAPI 3.1) : chaque opération cite les règles `RG-…` qu'elle sert ; validée ([D-115](docs/07-decisions.md#d-115)). |
| [`docs/todo/TODO.md`](docs/todo/TODO.md) | Feuille de route : actions `TODO-x.y`, états, dépendances, critères d'acceptation. |
| [`docs/todo/Todo-done.md`](docs/todo/Todo-done.md) | Actions réalisées et validées. |
| [`docs/todo/Todo-ithem-for-todo.md`](docs/todo/Todo-ithem-for-todo.md) | Demandes notées en vrac, à reporter dans le TODO. |
| [`docs/tests/scenarios-fonctionnels.md`](docs/tests/scenarios-fonctionnels.md) | Scénarios de tests fonctionnels `TS-…`, chacun avec la règle `RG-…` qu'il vérifie. |
| [`docs/etudes/sms-mms-android.md`](docs/etudes/sms-mms-android.md) | Étude : envoi de SMS et MMS sur Android, règles Google Play, voies possibles. |
| [`docs/etudes/sms-serveur.md`](docs/etudes/sms-serveur.md) | Étude : SMS envoyés par le serveur, prestataire retenu (Octopush), autres options (AWS, Twilio, Gammu, téléphone passerelle), coût, réglage du serveur ([D-313](docs/07-decisions.md#d-313)). |
| [`docs/etudes/gps-arriere-plan-android.md`](docs/etudes/gps-arriere-plan-android.md) | Étude : GPS en arrière-plan sur Android, batterie, constructeurs, reprise après redémarrage. |
| [`docs/etudes/autorisations-android.md`](docs/etudes/autorisations-android.md) | Étude : autorisations Android, versions concernées, règles Google Play, parcours de demande. |
| [`docs/etudes/localisation-arriere-plan-iphone.md`](docs/etudes/localisation-arriere-plan-iphone.md) | Étude : localisation en arrière-plan sur iPhone, batterie, règles de l'App Store. |
| [`docs/etudes/notes-vocales.md`](docs/etudes/notes-vocales.md) | Étude : notes vocales, formats audio, durée, transcription en français hors connexion. |
| [`docs/etudes/meteofrance-connexion.md`](docs/etudes/meteofrance-connexion.md) | Mode d'emploi : compte et codes d'accès de l'API Météo-France, utilisation par le serveur. |
| [`docs/etudes/offre-beta.md`](docs/etudes/offre-beta.md) | Étude : offre bêta, 20 abonnements de 10 ans offerts (offre, parcours, annonce sur le site, canaux, traitement des demandes, suivi des places, messages d'annonce et réponses types, fermeture, risques). |
| [`docs/etudes/domaine-nautilink.md`](docs/etudes/domaine-nautilink.md) | Guide : enregistrements DNS de `nautilink.org`, réglages GitHub Pages et pi-appliance, vérification (workflow « Vérifier le domaine », `outils/verifier-domaine.sh`). |
| [`docs/etudes/adresses-email.md`](docs/etudes/adresses-email.md) | Notice : adresses e-mail de `nautilink.org` (`contact@`, `nautilink@`, `admin@`, `guillaume@`, `info@`), rôle de chacune, réglages OVH. |
| [`docs/etudes/smartscreen-microsoft.md`](docs/etudes/smartscreen-microsoft.md) | Étude : faire réanalyser `nautilink.org` et `app.nautilink.org` par Microsoft Defender SmartScreen (causes probables, formulaire de contestation à utiliser, démarche du 2026-12-10, suite). |
| [`docs/etudes/nom-nautilink.md`](docs/etudes/nom-nautilink.md) | Étude : disponibilité du nom NautiLink, antériorité, domaines, réseaux sociaux. |
| [`docs/etudes/shom-cartes.md`](docs/etudes/shom-cartes.md) | Étude : données du SHOM sur la carte de l'Application web, licences, service WMTS. |
| [`docs/etudes/versions-web.md`](docs/etudes/versions-web.md) | Étude : plusieurs versions de l'Application web, déploiement et compatibilité. |
| [`docs/etudes/couverture-reseau.md`](docs/etudes/couverture-reseau.md) | Étude : couverture du réseau mobile (cartes de l'Arcep) dans les alertes de retard, sur les cartes et dans les applications, opérateur du téléphone ; rien de codé. |
| [`docs/etudes/restauration-base.md`](docs/etudes/restauration-base.md) | Guide : sauvegarde de la base, non chiffrée, sur un autre Raspberry Pi, vérifiée chaque nuit par une restauration (`server/compose.sauvegarde.yaml`) ; remise en service à partir d'une copie. |
| [`docs/etudes/compte-par-defaut.md`](docs/etudes/compte-par-defaut.md) | Étude : compte créé par défaut, sans mot de passe (impacts fonctionnels et techniques, garde-fous contre l'abus des e-mails, questions ; tranché par D-265). |
| [`docs/etudes/app-store.md`](docs/etudes/app-store.md) | Mode d'emploi, avec sommaire : publier l'application iPhone sur l'App Store (identifiant, App Store Connect, clé d'API, secrets du workflow, fiche, relecture, lien du site) et l'application Android sur Google Play (compte, clé de signature, AAB, déclarations, achat intégré, essais, production). |
| [`docs/etudes/etudeLook2dec/`](docs/etudes/etudeLook2dec/README.md) | Étude du look de l'application mobile (2026-12-05) : diagnostic de la 0.5.23, proposition d'évolution, 10 propositions de look, atelier interactif ; choix du 2026-12-05 : [D-232](docs/07-decisions.md#d-232), thème clair annulé le même jour ([D-243](docs/07-decisions.md#d-243)). |
| [`docs/textes/avertissement-beta.md`](docs/textes/avertissement-beta.md) | Texte de l'avertissement : version bêta et responsabilité. |
| [`docs/textes/conduite-apres-sos.md`](docs/textes/conduite-apres-sos.md) | Texte de l'écran « Que faire maintenant » : conduite à tenir après un SOS, en français et en anglais (RG-SOS-24). |
| [`docs/assets/`](docs/assets/) | Logo et images ; fichiers du logo (vectoriels, déclinaisons, icônes) dans [`docs/assets/logo/`](docs/assets/logo/) ; captures de la fiche Google Play dans [`docs/assets/play-store/`](docs/assets/play-store/). |
| [`app/`](app/) | Application mobile Flutter (Android, iPhone), voir son [README](app/README.md). |
| [`server/`](server/) | Serveur central en Go (API, Application web, espace administrateur), image Docker, `compose.yaml` pour pi-appliance et `compose.oracle.yaml` pour la machine Oracle Cloud (D-362), `compose.relais.yaml` pour le relais du Pi (D-363), voir son [README](server/README.md). |
| [`site/`](site/) | Site de présentation publié sur GitHub Pages (accueil, mémo sécurité en mer, avertissement), par le workflow « vitrine » (`.github/workflows/vitrine.yml`). |

## Statut des informations

- **Décidé** : écrit dans les règles métier ou le cahier des charges, sans renvoi à une question.
- **Ouvert** : renvoie à une question `Q-…` ; une « proposition » y est une suggestion non validée.
- **Évolution future** : listée au §9 du cahier des charges, sans engagement.

## Licence

Tous droits réservés : voir [`LICENSE`](LICENSE). Versions et compatibilité des composants : [`docs/09-versions.md`](docs/09-versions.md).

Pour travailler avec Claude Code sur ce dépôt, voir [`CLAUDE.md`](CLAUDE.md).
