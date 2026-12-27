# NautiLink — Cahier des charges fonctionnel

*Your sea, your safety, your story.*

Ce document décrit le périmètre et les fonctionnalités, écran par écran. Les règles détaillées (calculs, cas limites, contenus des messages) sont dans [02-regles-metier.md](02-regles-metier.md) et ne sont pas répétées ici : on y renvoie par identifiant `RG-…`. Vocabulaire : [00-glossaire.md](00-glossaire.md).

## 1. Présentation

NautiLink est une solution connectée pour les plaisanciers et leurs proches. Elle permet de partager sa position en mer, de transmettre des informations pendant une navigation, de déclencher une alerte SOS et de conserver un journal de bord consultable sur le Web.

Elle comprend :

- **NautiLink Android** : l'application du navigateur à bord (démarrage et fin de navigation, positions, journal de bord, SOS par SMS et par Internet) ;
- **NautiLink iPhone** : les mêmes fonctions, avec des SMS préremplis envoyés par l'utilisateur (RG-IOS-02), plus le suivi des navigations avec notifications push (§5.6) ;
- **NautiLink Application web** : l'application de consultation, de suivi et de gestion, ouverte dans un navigateur Internet (navigations, journaux, bateaux, amis, paramètres, abonnement) ([D-147](07-decisions.md#d-147)) ;
- **le serveur NautiLink** : API HTTPS, stockage, état de l'abonnement, envoi des e-mails ;
- **l'espace administrateur** : application Web distincte réservée à l'équipe NautiLink.

## 2. Objectifs

1. Permettre au navigateur de démarrer et terminer une navigation.
2. Enregistrer et transmettre régulièrement sa position, et à la demande.
3. Transmettre des notes écrites, des photos et des notes vocales.
4. Déclencher une alerte SOS fiable, même sans Internet.
5. Permettre aux proches autorisés de suivre une navigation en temps réel.
6. Conserver toutes les informations dans un journal de bord.
7. Consulter et gérer les navigations depuis le Web.

## 3. Périmètre

**Inclus** : application Android, Application web, application iPhone (construite après l'application Android et le Web), espace administrateur, interfaces en français et en anglais (RG-PRM-03), thème clair et thème sombre, offre gratuite et abonnement.

**Exclus au lancement** :

- envoi automatique de SMS depuis un iPhone (RG-IOS-02) ;
- accès anonyme aux navigations, hors du lien public d'une navigation (RG-PAR-01, RG-PAR-15) ;
- gestion de plusieurs versions de l'application Web (RG-ADM-05) ;
- autres langues que le français et l'anglais.

Les évolutions futures sont listées au §9.

## 4. Architecture générale

```mermaid
flowchart LR
  A[Android<br/>navigateur] -- API HTTPS --> S[(Serveur NautiLink)]
  I[iPhone<br/>navigateur et amis] -- API HTTPS --> S
  S -- notification push --> I
  W[Web<br/>navigateur et amis] -- API HTTPS --> S
  ADM[Espace administrateur] -- API HTTPS --> S
  A -- SMS par la SIM --> D[Amis avec téléphone<br/>copie au navigateur]
  I -- SMS préremplis --> D
  S -- "SMS non envoyés par le téléphone" --> D
  S -- e-mail --> E[Amis avec e-mail, invités,<br/>copie au navigateur]
  G((GPS)) --> A
  G --> I
```

- Hébergement pendant la bêta : un seul serveur, en Go, sur un Raspberry Pi sous pi-appliance, à l'adresse `https://app.nautilink.org` ([D-62](07-decisions.md#d-62), [D-203](07-decisions.md#d-203)) ; après la bascule, sur une machine Oracle Cloud « Always Free » ([D-362](07-decisions.md#d-362)).
- Le circuit Internet et le circuit SMS sont indépendants ; le GPS ne dépend d'aucun des deux (RG-COM-01, RG-COM-02, RG-GPS-01).
- L'application mobile stocke localement positions, événements, paramètres et contacts, et les synchronise dès que possible (RG-GPS-03, RG-GPS-04, RG-PRM-02, RG-CTC-03).
- Le serveur est la référence pour les paramètres, les accès et l'abonnement (RG-PRM-01, RG-ECO-09).
- Architecture technique (serveur, base, fichiers, e-mails, notifications push) : [08-architecture.md](08-architecture.md).

## 5. Applications mobiles

Les §5.1 à §5.5 décrivent l'application Android ; l'application iPhone est identique, sauf ce que dit le §5.6.

### 5.1 Connexion

Connexion par e-mail et mot de passe, Google ou Apple (RG-CPT-02, RG-CPT-11) ; sans rien saisir, compte par défaut sans mot de passe, avec ses limites et « Protéger mon compte » (RG-CPT-18 à RG-CPT-25) ; « Mot de passe oublié ? » (RG-CPT-10). À la création du compte, acceptation de l'avertissement bêta (RG-CPT-06) et confirmation de l'adresse e-mail, exigée pour démarrer une navigation et pour inviter (RG-CPT-09) ; lien « Version bêta » vers l'avertissement dans le pied de page tant que dure la bêta (RG-CPT-07) . Enregistrement du téléphone (RG-BAT-05) ; téléphone repris par un autre compte (RG-BAT-04).

### 5.2 Écran d'accueil

Trois boutons, de la même couleur ([D-178](07-decisions.md#d-178)) :

- **Démarrer navigation** ;
- **Reprendre la dernière navigation** : ouvre l'écran de la navigation en cours (RG-NAV-12) ;
- **Log de nav** (bouton de l'accueil, anciennement « Navigations enregistrées », [D-253](07-decisions.md#d-253)) : liste récupérée depuis le serveur, au format du log de nav de l'Application web (§6.1, [D-156](07-decisions.md#d-156)) : « Log de nav de <navigateur> sur <bateau> » ([RG-NAV-43](02-regles-metier.md#rg-nav-43)), une ligne par navigation précédée de son numéro ([RG-NAV-40](02-regles-metier.md#rg-nav-40)), en cours d'abord ; la sélection ouvre l'écran de détail de la navigation, en lecture seule, avec le lien « Modification » vers l'écran « Modification » ([RG-NAV-41](02-regles-metier.md#rg-nav-41)). Sous mes navigations, celles de mes amis (« Mes amis en mer »), sans filtre ([D-249](07-decisions.md#d-249)) ; la sélection d'une navigation d'ami ouvre sa page en lecture seule, carte comprise ([RG-AND-09](02-regles-metier.md#rg-and-09), [D-234](07-decisions.md#d-234)).

L'accueil affiche aussi le bouton rouge **SOS - Mayday** (RG-SOS-15, RG-SOS-01) ; « PAN - Incident » n'y figure pas (RG-JRN-11).

L'accueil donne aussi accès aux paramètres généraux, aux contacts (les amis, D-176), à l'offre et à l'abonnement, à l'historique des alertes SOS et à l'assistance.

L'accueil donne enfin accès au mémo sécurité en mer du site de présentation, par « Mémo sécurité en mer » (intégré, lisible hors connexion : RG-SOS-22), aussi présent dans le pied de page de chaque écran.

### 5.3 Écran de démarrage

- choix du bateau, s'il y en a plusieurs (RG-NAV-02) ;
- destination facultative, en texte ou sur une carte (RG-NAV-04) ;
- nombre de personnes à bord (RG-NAV-27) ;
- chef de bord, prérempli avec le nom du navigateur (RG-NAV-35, RG-NAV-36) ;
- « Amis alertés », avec leurs cases « E-mail » et « SMS » cochées, et « Ajouter une personne » (RG-NAV-25, RG-NAV-26) ;
- fréquence des positions automatiques : 5 minutes pour tous, changée ensuite dans « Paramètres navigation » (RG-NAV-05, RG-PRM-12) ;
- bouton **Début de navigation** (RG-NAV-08), au-dessus des personnes alertées, puis le lien **Paramètres de cette navigation** pour adapter les réglages à cette navigation (RG-NAV-06) ; les personnes alertées viennent dessous, en tableau sans bordure à trois colonnes : nom, « E-mail », « SMS » (TODO-5.14).

Le démarrage est toujours gratuit (RG-ECO-13).

### 5.4 Écran de navigation en cours

- un chronomètre « Depuis le début », puis « Envois position hh:mm ok, prochain hh:mm » : dernière position reçue par le serveur et prochaine position automatique (RG-NAV-10) ;
- boutons « Météo », site météo choisi dans « Paramètres » (RG-NAV-45), et « Windy » (RG-NAV-37) ;
- **Position** : position manuelle, SMS si prévu, envoi au serveur, résultat affiché (RG-COM-03, RG-SMS-04) ;
- **Instruments**, turquoise comme « Météo » et « Windy », sur leur ligne (RG-NAV-73, [D-20dec26-17:58-54](07-decisions.md#d-20dec26-17:58-54)) : un instrument à la fois, en boucle, avec les flèches de la ligne du haut, en glissant ou en touchant : « Rose & courbes », sur une seule page : rose des vents cap en haut avec le bateau, le cap et la vitesse (RG-NAV-74), et dessous vitesse ou cap sur toute la navigation, réglables au doigt (RG-NAV-75) ; rose ou courbes en pleine page au toucher ; « Vitesse & cap » ; « Polaire en direct » (RG-NAV-63) ; « Carte » : carte plein écran, point bleu de la position actuelle, trait rouge du cap, zoom (RG-NAV-65, D-421) ;
- **Météo**, instrument de « Instruments » (RG-NAV-83, [D-22dec26-15:38-705](07-decisions.md#d-22dec26-15:38-705)) : baromètre avec tendance sur 3 heures, températures de l'air et de l'eau (« indisponible » quand la donnée manque).
- **Point de destination** sur « Carte » (RG-NAV-82, [D-22dec26-15:24-363](07-decisions.md#d-22dec26-15:24-363)) : un point posé, déplacé ou retiré sur la carte, trait bleu avec le cap et la distance.
- **Route à la voile** jusqu'à ce point (RG-NAV-89, [D-27dec26-23:36-514](07-decisions.md#d-27dec26-23:36-514)) : pointillés bleus, bords selon le vent et la polaire, sans traverser les côtes.
- **Tangage & roulis**, instrument de « Instruments » (RG-NAV-73, RG-NAV-80, [D-22dec26-12:00-214](07-decisions.md#d-22dec26-12:00-214)) : horizon artificiel avec silhouette d'avion, roulis (gîte) et tangage en degrés avec leur sens, courbe des 2 dernières minutes, d'après l'accéléromètre du téléphone ; mode nuit ;
- **Vitesse & cap**, instrument de « Instruments » (RG-NAV-73) : écran de la vitesse, sur le graphe de la vitesse depuis l'ouverture de l'écran, et de la route en degrés, au centre d'une boussole, en direct, chacune en pleine page au toucher, unité au choix (RG-NAV-47), mode nuit (fond noir, chiffres rouges) (RG-NAV-44) ;
- **Note**, sur la ligne de « Position », « Photo » et « Vocal » (D-387) : note écrite (RG-JRN-02) ;
- **Photo** : prise ou sélection d'une photo (RG-SMS-05) ;
- **Vocal** : enregistrement de la voix, sans transcription (RG-JRN-04, RG-SMS-06) ;
- **SOS - Mayday** : bouton rouge, confirmation (RG-SOS-01 à RG-SOS-14), puis l'écran « Que faire maintenant » (RG-SOS-24) ;
- **PAN - Incident** : bouton rouge à côté de « SOS - Mayday », saisie de l'incident ou de l'avarie (RG-JRN-11) ;
- **Terminer la navigation** : confirmation puis clôture (RG-NAV-13, RG-NAV-14) ;
- **Navigation longue** : question après 8 heures, puis chaque semaine ; arrêt sans réponse (RG-NAV-85 à RG-NAV-87) ;
- **Mode nuit**, bouton rond avec la lune ou le soleil : fond noir, textes rouges (RG-NAV-46).
- **Moteur**, **Voilure** et **Vent**, dans l'écran « Polaire en direct » : moteur en marche ou à l'arrêt, voiles envoyées, vent réel saisi, pour la polaire (RG-NAV-53, D-387) ;
- **Paramètres navigation**, sous le journal de bord : bateau, destination, personnes à bord, personnes alertées, fréquence des positions automatiques, changés en cours de navigation (RG-NAV-42).

Chaque note, photo et note vocale est enregistrée dans le journal et transmise selon les paramètres de la navigation. Le bouton « Carte » ouvre une carte plein écran avec la position et le cap (RG-NAV-65, D-421).

### 5.5 Autres écrans

- **Paramètres** (menu ⋮) : page à rubriques « Mon compte », « Bateaux », « Navigation et SMS », « Météo », « Quand je suis une navigation », « Fond d'écran », « Supprimer mon compte », puis « Langue » (deux drapeaux, [D-255](07-decisions.md#d-255)) ([RG-CPT-15](02-regles-metier.md#rg-cpt-15), [D-252](07-decisions.md#d-252)) ; paramètres généraux (RG-PRM-01, RG-SMS-02) ; bateaux : création et modification des fiches, photo, « Associer ce téléphone » ([RG-BAT-06](02-regles-metier.md#rg-bat-06)) ;
- **Mes amis** (menu « Mes amis », anciennement « Contacts », [D-234](07-decisions.md#d-234)) : liste unique des amis, sans rôle à choisir (D-176), invitations, périmètre, retrait (RG-CTC-01 à RG-CTC-05, RG-PAR-02 à RG-PAR-06) ;
- **Offre et abonnement**, souscription Google Play (RG-ECO-07, RG-ECO-09) ;
- **Historique des alertes SOS** (RG-SOS-13) ;
- **Assistance** : contact de l'équipe NautiLink ; « Supprimer mon compte » (RG-CPT-14).

### 5.6 Particularités de l'iPhone

- SMS préremplis, que l'utilisateur envoie lui-même ; aucun MMS (RG-IOS-02, [D-303](07-decisions.md#d-303)). Réglages SMS : RG-IOS-10.
- SOS : SMS prérempli et alerte au serveur, e-mails, notifications push ; sans Internet, l'alerte part dès le retour de la connexion (RG-IOS-03). Avertissement au démarrage (RG-IOS-04).
- Invitation par téléphone : SMS prérempli ou lien à copier (RG-PAR-11).
- Ami qui suit des navigations : tableau de bord et page de navigation comme sur le Web, avec la carte (RG-IOS-05) ; notifications push (RG-IOS-06).
- Abonnement par achat intégré de l'App Store (RG-IOS-07).

## 6. Application web

Hors session, la page d'accueil est l'écran « Se connecter » (connexion par e-mail, Google ou Apple, RG-CPT-02), précédé de la présentation, de « Démarrer navigation » et de « SOS - Mayday » ([D-306](07-decisions.md#d-306)).

### 6.1 Log de nav

Page d'accueil après connexion, appelée « Log de nav » ([D-23](07-decisions.md#d-23), [D-156](07-decisions.md#d-156)) : une liste par bateau, mes bateaux d'abord puis ceux de mes amis ([D-257](07-decisions.md#d-257)), sans filtre ([D-249](07-decisions.md#d-249)), sous un bouton « Log de nav de <navigateur> sur <bateau> » qui l'ouvre ou la ferme, avec « Export : CSV PDF GPX YAML Polaire » à droite ([RG-WEB-15](02-regles-metier.md#rg-web-15), [RG-WEB-14](02-regles-metier.md#rg-web-14), [RG-NAV-54](02-regles-metier.md#rg-nav-54)), une ligne par navigation, précédée de son numéro pour le bateau ([RG-NAV-40](02-regles-metier.md#rg-nav-40)), navigations en cours d'abord ; au survol, une fenêtre donne le détail et l'aperçu.

Sous chaque log de nav, la polaire des vitesses du bateau ([RG-NAV-52](02-regles-metier.md#rg-nav-52), [D-371](07-decisions.md#d-371)).

### 6.2 Page d'une navigation

- informations générales et fiche du bateau (RG-NAV-16, RG-PAR-08) ;
- export PDF, CSV, GPX et YAML, pour le navigateur et ses amis, aussi sur l'écran de détail de l'application mobile (RG-NAV-19, RG-WEB-09, RG-NAV-50), et « Polaire » (RG-NAV-54) ;
- « Polaire de la navigation », navigation terminée, aussi sur l'écran de détail de l'application mobile (RG-NAV-52) ;
- carte : dernière position, positions successives, tracé, dates et heures, événements ;
- pendant la navigation, dernier vent de Météo-France (RG-NAV-55, RG-NAV-56), et élément « Météo » dans le journal de bord quand le vent relevé toutes les 5 minutes change (RG-NAV-57) ;
- journal de bord chronologique avec photos et notes vocales lisibles (RG-JRN-02, RG-JRN-03) ;
- alertes SOS de la navigation ;
- pendant une navigation en cours, boutons « Météo » (RG-NAV-45) et « Windy » (RG-NAV-37) ;
- heures en heure locale seule, en UTC avec la mention « UTC » quand le fuseau est inconnu ; le PDF donne l'heure locale puis UTC (RG-PRM-07) ;
- page en lecture seule, informations en gras ([RG-WEB-12](02-regles-metier.md#rg-web-12)) ; pour le navigateur seulement, un bouton « Modification » en bas ouvre la page où il peut renommer et modifier destination, bateau et heures (RG-NAV-17, RG-NAV-22), ajouter et modifier des éléments du journal (RG-JRN-05, RG-JRN-06), supprimer (RG-NAV-20), gérer les accès des amis à la navigation.

Pendant une navigation en cours, la page se met à jour à mesure que les positions arrivent sur le serveur.

### 6.3 Gestion du compte

- **Bateaux** : création et modification des fiches (RG-BAT-01) ;
- **Mes amis** (menu « Mes amis », anciennement « Contacts », [D-234](07-decisions.md#d-234)) : liste unique des amis, sans rôle à choisir (D-176), invitations, périmètre, retrait (RG-CTC-01 à RG-CTC-05, RG-PAR-02 à RG-PAR-06) ;
- **Paramètres généraux** (RG-PRM-01) ;
- **Offre et abonnement**, souscription Web (RG-ECO-07, RG-ECO-09) ;
- **Corbeille** : navigations supprimées, restauration (RG-NAV-20) ;
- **Historique des alertes SOS** (RG-SOS-13) ;
- **Mon compte** : profil, notifications, « Supprimer mon compte » (RG-CPT-14) ;
- **Assistance**.

### 6.4 Côté ami

L'ami voit sur son tableau de bord les navigations auxquelles il a accès et les consulte en lecture seule ; il voit aussi la fiche du bateau (pas la liste « Amis », D-431), et peut exporter en PDF (RG-PAR-07, RG-PAR-08). Le suivi est gratuit (RG-ECO-08).

### 6.5 Fonctions de l'application mobile

L'Application web a aussi toutes les fonctions de l'application mobile, conduite d'une navigation et SOS compris, par Internet seulement ; les SMS de ses navigations sont envoyés par le serveur (RG-WEB-01, RG-WEB-02, RG-SMS-11, [D-150](07-decisions.md#d-150)) ; pas de menu « Administration », l'espace administrateur s'ouvrant à sa propre adresse (RG-WEB-03). Conduite depuis un navigateur Internet : géolocalisation du navigateur Internet, positions automatiques tant que la page reste ouverte, démarrage sans téléphone repris par un téléphone du compte, fuseau du navigateur Internet (RG-WEB-05 à RG-WEB-07) ; « Instruments » sur la ligne de « Météo » et « Windy », comme sur le téléphone (RG-NAV-73) (RG-NAV-44, [D-334](07-decisions.md#d-334), [D-392](07-decisions.md#d-392)).

### 6.6 Forum

Entrée « Forum » du menu, pour tout compte connecté : sujets (« Discussion » ou « Retour d'expérience ») et réponses, note de l'application de 1 à 5, 10 messages par heure au plus par compte et par adresse IP, copie de chaque message à l'équipe par e-mail, photos dans les messages (4 au plus, sans leur position GPS), modération après coup par l'auteur et les administrateurs (RG-WEB-17 à RG-WEB-21, [D-317](07-decisions.md#d-317)).

## 7. Espace administrateur

Fonctions au lancement : RG-ADM-01 à RG-ADM-04 ; annonces : RG-ADM-06 ; accès des administrateurs : RG-ADM-07 ; tableau de bord, consommation du système : RG-ADM-10 ; écran « Réglages » : code d'accès à Météo-France (RG-ADM-08), serveur d'envoi des e-mails (RG-ADM-11), mise à jour automatique (RG-ADM-13), identifiants Octopush (RG-ADM-17) ; « Utilisateurs » : abonnements (RG-ADM-09), activité d'un compte (RG-ADM-12), amis d'un compte (RG-ADM-15) ; tri et filtres des listes « Utilisateurs » et « Bateaux » : RG-ADM-14 ; sites météo : RG-ADM-16 ; suivi des SMS du serveur : RG-SMS-14. Profils d'administrateurs et traçabilité : [D-47](07-decisions.md#d-47).

## 8. Exigences transverses

- **Fiabilité** : le SOS et l'enregistrement des positions fonctionnent sans Internet (RG-GPS-01, RG-SOS-05) ; aucune étape d'une transmission n'en bloque une autre (RG-COM-02).
- **Ergonomie à bord** : gros boutons, bonne lisibilité, confirmation avant le SOS et la fin de navigation, résultat de chaque transmission affiché, distinction nette entre navigation et suivi.
- **Interface** : identité visuelle de [05-identite-marque.md](05-identite-marque.md), thème clair et thème sombre, français et anglais (RG-PRM-03), accessibilité WCAG 2.2 niveau AA (RG-PRM-05) ; Application web utilisable dans le navigateur Internet d'un téléphone (RG-WEB-04).
- **Sécurité** : API HTTPS ; les accès respectent les droits donnés par le navigateur ; un retrait d'accès empêche toute consultation ultérieure (RG-PAR-06). Le reste : [D-45](07-decisions.md#d-45).
- **Conservation** : RG-DON-01, RG-DON-02.

## 9. Évolutions futures

Hors lancement, sans engagement :

- couche « Épaves et obstructions » du SHOM sur le Web ([D-354](07-decisions.md#d-354)) ;
- espagnol, italien et allemand ([D-356](07-decisions.md#d-356)) ;
- instance d'essai de l'Application web, réservée aux administrateurs, avant un changement risqué ([D-355](07-decisions.md#d-355)).
