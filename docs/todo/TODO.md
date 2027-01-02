# TODO

Feuille de route de NautiLink, dans l'ordre de construction : décisions, études, préparation, serveur, Android, Web, administration, lancement, puis iPhone. Les identifiants `RG-…` renvoient aux [règles métier](../02-regles-metier.md), les `Q-nn` aux [questions ouvertes](../06-questions-ouvertes.md), les `D-nn` au [journal des décisions](../07-decisions.md).

États : `[ ]` à faire ; `[~]` en cours (fait en partie, ou une vérification automatisable n'est pas encore passée) ; `[?]` à valider par une personne (tout ce qui est automatisable est passé, il reste un constat humain, décrit dans « Validation humaine attendue » de la fiche : ces actions sont déplacées dans [Actions à valider](Todo-a-valider.md) et passent dans [Actions réalisées](Todo-done.md) en `[x]` une fois le constat fait) ; `[!]` bloqué (attend une décision, un accès ou un matériel : la raison est dite) ; `[x]` réalisé et validé. Une action ouverte dit de quoi elle dépend (« Dépend de : ») et ses critères d'acceptation ; elle n'est cochée `[x]` qu'une fois ses critères remplis. Les actions réalisées tiennent sur une ligne ; une fois validées, elles sont déplacées dans [Actions réalisées](Todo-done.md), sauf si un de leurs points reste ouvert. Chaque action ouverte tient sur une ligne ; son détail et ses critères d'acceptation sont dans sa fiche `item/<identifiant>.md` (`h` à la place de `:` dans le nom du fichier). Les actions `[~]` d'avant le 2026-12-22 peuvent encore attendre un constat humain : elles passent en `[?]` quand on les revoit.

## Lots

Groupes d'actions cohérents, réalisés chacun par le sous-agent `todo` (une action = un commit poussé). Un lot de décisions rend les questions à poser : le sous-agent ne tranche rien.

| Lot | Titre | Actions | Dépend de | État |
|-----|-------|---------|-----------|------|
| LOT-1 | Décisions sur les navigations et le partage | TODO-1.4, TODO-1.5, TODO-1.6, TODO-1.7, TODO-1.8, TODO-1.11, TODO-1.19 | aucun | [x] |
| LOT-2 | Décisions sur les notifications, le quota et l'abonnement | TODO-1.12, TODO-1.13, TODO-1.14, TODO-10.1, TODO-1.20, TODO-1.27 | aucun | [x] |
| LOT-3 | Décisions sur l'administration, les données et la conformité | TODO-1.15, TODO-1.16, TODO-1.17 | aucun | [x] |
| LOT-4 | Études SMS et MMS sur Android | TODO-2.1, TODO-2.3, TODO-2.4, TODO-1.10, TODO-1.21, TODO-1.26 | aucun | [?] |
| LOT-5 | Études GPS, batterie, reprise et notes vocales | TODO-2.2, TODO-10.2, TODO-1.9, TODO-2.5 | aucun | [?] |
| LOT-6 | Architecture, API et synchronisation | TODO-3.1, TODO-3.2, TODO-2.7, TODO-2.6, TODO-3.4, TODO-3.7, TODO-3.11 | LOT-4, LOT-5 | [?] |
| LOT-7 | Maquettes, scénarios de tests et prototype | TODO-3.3, TODO-3.5, TODO-3.6, TODO-3.8, TODO-3.9, TODO-3.10, TODO-3.12, TODO-3.13, TODO-3.16 | aucun | [x] |
| LOT-8 | Serveur : comptes, bateaux, contacts, paramètres | TODO-4.1, TODO-4.2, TODO-4.3, TODO-4.4 | LOT-1, LOT-6 | [?] |
| LOT-9 | Serveur : navigations, quota, SOS, corbeille | TODO-4.5, TODO-4.6, TODO-4.7, TODO-4.8 | LOT-2, LOT-8 | [x] |
| LOT-10 | Android : accueil, démarrage, positions, SOS | TODO-5.1, TODO-5.2, TODO-5.3, TODO-5.5 | LOT-7, LOT-9 | [?] |
| LOT-11 | Android : journal, fin, contacts, abonnement | TODO-5.4, TODO-5.6, TODO-5.7, TODO-5.8 | LOT-10 | [?] |
| LOT-12 | Web : consultation des navigations | TODO-6.1, TODO-6.2, TODO-6.3, TODO-6.4 | LOT-7, LOT-9 | [?] |
| LOT-13 | Web : compte, vue de l'ami, abonnement | TODO-6.5, TODO-6.6, TODO-6.7, TODO-6.8, TODO-6.9 | LOT-12 | [?] |
| LOT-14 | Administration | TODO-7.1, TODO-7.2 | LOT-3, LOT-8 | [?] |
| LOT-15 | Marque et publication Android | TODO-3.15, TODO-8.1, TODO-8.2, TODO-8.3, TODO-8.4, TODO-8.5, TODO-8.6, TODO-8.7, TODO-8.8 | LOT-3, LOT-11 | [~] |
| LOT-16 | Application iPhone | TODO-10.3, TODO-10.4, TODO-10.5, TODO-10.6, TODO-10.7, TODO-10.8, TODO-10.9, TODO-10.10, TODO-10.12 | LOT-11, LOT-13, LOT-15 ; repris le 2026-11-28 ([D-191](../07-decisions.md#d-191)) | [?] |
| LOT-17 | Évolutions futures | TODO-9.3 | LOT-13, LOT-14 | [?] |
| LOT-18 | Demandes du 2026-11-26 : nom, pied de page, paramètres, chef de bord, incidents | TODO-3.17, TODO-3.19, TODO-4.9, TODO-5.10, TODO-5.11 | LOT-11 | [?] |
| LOT-19 | Demandes du 2026-11-27 : amis, plusieurs téléphones, météo dans le monde | TODO-4.13, TODO-4.14, TODO-4.12 | aucun | [?] |
| LOT-20 | Demandes du 2026-11-27 : Application web | TODO-6.14, TODO-6.15, TODO-6.16, TODO-6.17, TODO-6.18 | aucun | [~] TODO-6.14 à TODO-6.17 faits ; reste TODO-6.18 : PDF relu avec les vraies dalles OpenStreetMap et OpenSeaMap sur le serveur déployé |
| LOT-21 | Demandes du 2026-11-27 : look et écrans de l'application mobile | TODO-3.21, TODO-5.14, TODO-5.15 | LOT-19 | [?] |
| LOT-22 | Demandes du 2026-11-27 : site vitrine | TODO-3.22 | aucun | [x] |
| LOT-23 | Fin de la compatibilité avec les applications d'avant la 0.5.0 | TODO-4.15 | LOT-19, LOT-21 | [x] |
| LOT-24 | Deuxième atelier du look de l'application mobile | TODO-5.16 | LOT-21 | [?] |
| LOT-25 | Site vitrine sur une seule page | TODO-3.23 | LOT-22 | [x] |
| LOT-26 | Demandes du 2026-11-30 : amis, invitations, fréquence de 1 minute, météo du début | TODO-4.16, TODO-4.17, TODO-4.18, TODO-4.19, TODO-4.20 | aucun | [?] |
| LOT-27 | Demandes du 2026-11-30 : log de nav, détail des navigations, look et connexion de l'Application web, site vitrine | TODO-3.24, TODO-5.17, TODO-5.18, TODO-6.19, TODO-6.20, TODO-6.21, TODO-6.22, TODO-6.23 | aucun | [?] |
| LOT-28 | Retours d'Apple sur la version 0.5.7 | TODO-10.11 | aucun | [?] |
| LOT-29 | Demandes du 2026-11-30 (2) : exports du log de nav, fond d'écran personnel, navigation précédente et suivante, icône de l'onglet, invitations par e-mail, administration | TODO-6.24, TODO-4.21, TODO-6.25, TODO-5.19, TODO-6.26, TODO-6.27, TODO-7.3, TODO-7.4, TODO-7.5, TODO-7.6 | aucun | [?] |
| LOT-30 | Demandes du 2026-12-02 : création du compte préremplie, invitant devenu ami | TODO-4.23, TODO-4.24 | aucun | [?] |
| LOT-31 | Demandes du 2026-12-02 : mêmes boutons turquoise partout, étapes et version sur le site vitrine | TODO-3.25, TODO-3.26, TODO-6.28, TODO-5.20, TODO-5.21 | aucun | [?] |
| LOT-32 | Demandes du 2026-12-02 (2) : serveur et e-mails (relance des e-mails refusés, invitations, « Alerte seulement », alerte de retard, procédure SOS, logo) | TODO-4.25, TODO-4.22, TODO-4.26, TODO-4.28, TODO-4.27, TODO-4.29, TODO-4.30 | aucun | [?] |
| LOT-33 | Demandes du 2026-12-02 (2) : Application web (position choisie sur la carte, textes modèles, page de la navigation, pied de page, « Paramètres navigation ») | TODO-6.29, TODO-6.30, TODO-6.31, TODO-6.32, TODO-6.33 | LOT-32 (TODO-4.30) pour TODO-6.33 seulement | [?] |
| LOT-34 | Demandes du 2026-12-02 (2) : application mobile (« Alerte seulement », menus déroulants, boutons de portée, textes modèles, procédure SOS, « Invitation non envoyée », « Paramètres navigation ») | TODO-5.22, TODO-5.23, TODO-5.24, TODO-5.25, TODO-5.26, TODO-5.27, TODO-5.28, TODO-5.29, TODO-5.30, TODO-5.31 | LOT-32 (TODO-4.25, TODO-4.26, TODO-4.30) | [~] dix actions faites (2026-12-02, application 0.5.20 ; TODO-5.28 à TODO-5.31 après D-221) ; restent à constater sur un vrai téléphone Android et un iPhone : écrans (thème clair et sombre), SMS de positions automatiques filtrés, SMS SOS d'essai, « Paramètres navigation » avec le vrai serveur |
| LOT-35 | Demandes du 2026-12-02 (2) : administration (dernière connexion, page de détail d'un utilisateur) | TODO-7.7, TODO-7.8 | aucun | [?] |
| LOT-36 | Demandes du 2026-12-02 (2) : workflows GitHub et noms des fichiers de l'application | TODO-3.27, TODO-3.28 | aucun | [x] |
| LOT-37 | Demandes du 2026-12-03 : présentation et titres des e-mails, bouton « PAN - Incident » à côté de « SOS - Mayday », conduite à tenir après un SOS | TODO-4.31, TODO-5.32, TODO-6.34, TODO-5.33 | aucun (points tranchés le 2026-12-03 : D-224 à D-227) | [~] quatre actions faites (2026-12-03, serveur 0.2.48, application 0.5.22) ; restent à constater : e-mails dans Gmail, Outlook et une application e-mail de téléphone, pages web et écrans sur un vrai téléphone |
| LOT-38 | Demande du 2026-12-03 : applications mobiles dans les Releases GitHub, plus sur le site | TODO-3.29 | aucun (points tranchés le 2026-12-03 : D-228) | [x] |
| LOT-39 | Demande du 2026-12-03 : chronomètres et heure des positions sur l'écran de navigation de l'application mobile | TODO-5.34 | aucun (points tranchés le 2026-12-03, D-229) | [?] |
| LOT-40 | Demandes du 2026-12-03 : site, Application web et application mobile en anglais | TODO-3.30, TODO-5.35, TODO-5.36, TODO-6.35 | aucun (points tranchés le 2026-12-03, D-231, et le 2026-12-05, D-239 et D-241) | [~] TODO-3.30, TODO-6.35, TODO-5.35 et TODO-5.36 faits ; écran « Mon compte » de l'application mobile (D-239, application 0.5.33 ; téléphone, SMS, e-mail du début et notifications, D-241, application 0.5.35) ; reste : vérification sur un téléphone |
| LOT-41 | Demandes du 2026-12-05 : étude et troisième atelier du look de l'application mobile, palette bleue partout | TODO-5.37, TODO-5.38, TODO-5.41, TODO-5.43, TODO-5.44, TODO-5.45 | aucun (D-232, D-235, D-240, D-242, D-243) | [~] TODO-5.37 fait ; TODO-5.38, TODO-5.41, TODO-5.43, TODO-5.44 et TODO-5.45 (annulation du thème clair de TODO-5.38) faits, à regarder sur le téléphone |
| LOT-42 | Demande du 2026-12-05 : lien public d'une navigation, visible sans compte | TODO-4.32, TODO-5.39 | aucun (points tranchés le 2026-12-05, D-233) | [~] TODO-4.32 et TODO-5.39 faits, à vérifier en production |
| LOT-43 | Demande du 2026-12-08 : compte par défaut, sans mot de passe | TODO-4.37, TODO-5.56, TODO-6.40, TODO-7.9 | aucun (D-265, D-266) | [~] TODO-4.37, TODO-5.56, TODO-6.40 et TODO-7.9 faits, à valider |
| LOT-44 | Relecture de la documentation et du code du 2026-12-16 : défauts, priorité haute | TODO-4.44 (fait), TODO-4.45, TODO-4.46, TODO-5.82, TODO-5.84, TODO-5.85, TODO-6.53, TODO-6.54, TODO-8.14 | aucun | [?] |
| LOT-45 | Relecture de la documentation et du code du 2026-12-16 : mise en accord des documents et de l'API | TODO-1.28, TODO-1.29, TODO-1.30, TODO-3.31, TODO-3.32, TODO-3.33, TODO-3.34, TODO-3.35, TODO-4.47, TODO-4.48, TODO-4.49, TODO-5.83 | aucun | [?] |
| LOT-46 | Décisions du 2026-12-16 : espagnol, italien et allemand | TODO-9.2, TODO-5.86, TODO-6.55, TODO-8.15 | relecture des textes de sécurité par une personne qui parle chaque langue | [?] |
| LOT-47 | Demande du 2026-12-17 : exports CSV, PDF, GPX et YAML du log de nav et du détail d'une navigation (Application web, applications mobiles), GeoJSON en plus par l'API | TODO-4.52, TODO-6.56, TODO-5.89, TODO-5.90, TODO-6.57 | aucun (points tranchés le 2026-12-17, D-369 et D-370) |  | [?] |
| LOT-48 | Décisions du 2026-12-17 : polaire des vitesses dans le log de nav | TODO-1.32 | aucun | [x] |
| LOT-49 | Cache de la météo, vent à chaque position, polaire des vitesses et fréquence réglable : serveur, Application web, application mobile, site | TODO-4.55, TODO-4.54, TODO-4.53, TODO-6.58, TODO-5.91 | LOT-48, LOT-50 (tranchés le 2026-12-17, D-371, D-372, D-373, D-374) | [~] Les cinq actions faites (serveur 0.2.126, API 0.2.43, application 0.6.28, polaire de la branche `polaire-d372`) ; reste : constats sur le serveur déployé avec le vrai Météo-France, sur un téléphone Android et un iPhone |
| LOT-50 | Décisions du 2026-12-17 : vent à chaque position, affiché pendant la navigation | TODO-1.33 | aucun | [x] |
| LOT-51 | Vent affiché pendant la navigation : application mobile, Application web | TODO-5.92, TODO-6.59 | LOT-49 (TODO-4.54) || [~] Dernier vent affiché (application 0.6.29, serveur 0.2.127) ; fait : angle du vent sur « Vitesse & cap », présentation B (D-394), application 0.6.38 et serveur 0.2.138 ; reste : flutter analyze / flutter test, constats sur téléphones et serveur déployé |
| LOT-52 | Météo dans le journal de bord toutes les 5 minutes, écrite si elle change : serveur, Application web, application mobile | TODO-4.56, TODO-6.60, TODO-5.93 | aucun (demande du 2026-12-17, D-377, hypothèses à confirmer) | [~] Les trois actions faites (serveur 0.2.124, API 0.2.42, application 0.6.27) ; reste : essais Go et flutter analyze / flutter test non lancés ici, constats sur le serveur déployé et sur un téléphone, hypothèses de D-377 à confirmer |
| LOT-53 | Demande du 2026-12-17 : couverture du réseau mobile dans les alertes et sur les cartes, vérifications et décisions | TODO-2.86, TODO-1.34 | aucun (étude écrite le 2026-12-17, rien de codé à la demande de l'utilisateur) | [~] Décisions prises (D-378 à D-382) ; reste TODO-2.86 |
| LOT-54 | Couverture du réseau mobile : cartes de l'Arcep, alerte de retard renseignée, opérateur du téléphone, cartes du Web et de l'application | TODO-4.57, TODO-4.58, TODO-4.59, TODO-4.60, TODO-4.61, TODO-5.94, TODO-5.95, TODO-5.96, TODO-6.61, TODO-6.62 | LOT-53 | [~] Serveur fait (4.58 à 4.61, `[~]`, essais Go passés) ; restent 4.57 (préparation Arcep, dépend de TODO-2.86), 5.94 à 5.96 (écrits, `[~]` : `flutter analyze` et `flutter test` à lancer, Flutter non installé ici) et 6.61, 6.62 (Web) |
| LOT-55 | Polaire en direct, avec traînée et rejeu ; fichier météo de 80 Mo : serveur, Application web, application mobile | TODO-4.63, TODO-6.64, TODO-5.98 | aucun (tranché le 2026-12-17, D-384, D-385) | [?] |
| LOT-56 | Fichier météo GRIB2 importé : serveur, Application web, application mobile | TODO-4.62, TODO-6.63, TODO-5.97 | aucun (tranché le 2026-12-17, D-383) ; abandonné (D-428) | [x] |
| LOT-57 | Décisions du 2026-12-18 (relecture de l'étude des différences Web / iPhone / Android) : SMS et SOS, compte, menus et pied de page, conduite de la navigation | TODO-1.38, TODO-1.39, TODO-1.40, TODO-1.41 | aucun | [x] (240ae0a) |
| LOT-58 | Serveur : SMS de l'Application web, SOS envoyé aussi par le serveur, e-mail météo d'Android, suppression du compte, « Position du SOS » des applications, lien vers la navigation dans les alertes et les SMS | TODO-4.64, TODO-4.65, TODO-4.66, TODO-4.67, TODO-4.68, TODO-4.69 | LOT-57 | [~] (9fa5255) Faits : 4.65, 4.66, 4.67, 4.68, 4.69 ; `[~]` : 4.64 (SMS d'invitation du serveur fait pour l'Application web ; reste la déclaration des invitations et des essais) ; serveur 0.2.148, 0.2.154, 0.2.155 |
| LOT-59 | Application web : SMS et notifications push | TODO-6.80, TODO-6.81 | LOT-58 | [~] (6.80 et 6.81 `[~]` : constats sur téléphone et navigateur) |
| LOT-60 | Application web : compte par défaut, session, connexion avec Apple, suppression du compte | TODO-6.82, TODO-6.83, TODO-6.84, TODO-6.85 | LOT-58 | [~] (TODO-6.82, 6.83, 6.85 faites, à constater ; TODO-6.84 attend les réglages Apple) |
| LOT-61 | Application web : menu et « Paramètres » comme les applications, drapeaux, pied de page et logo, suppression d'un bateau | TODO-6.86, TODO-6.87, TODO-6.88, TODO-6.89 | LOT-57 | [~] (reste à constater dans un navigateur) |
| LOT-62 | Application web : navigation en arrière-plan, reprise, « Vitesse & cap », « Polaire en direct », proposition de terminer, fichiers météo | TODO-6.90, TODO-6.91, TODO-6.92, TODO-6.93, TODO-6.94, TODO-6.95, TODO-6.96 | LOT-57 | [~] (reste à constater sur appareils ; TODO-6.93, TODO-6.94 partielles) |
| LOT-63 | Application mobile : position choisie sur la carte, refus de la localisation, reprise sans question, proposition de terminer à 10 m, SOS sans attendre le GPS | TODO-5.100, TODO-5.101, TODO-5.102, TODO-5.103, TODO-5.112 | LOT-58 | [~] Fait : 5.103 ; `[~]` : 5.100 (SOS fait, serveur et application ; constat sur téléphone), 5.101, 5.102, 5.112 (constat sur téléphone) ; application 0.6.42, 0.6.46 |
| LOT-64 | Application mobile : navigations terminées (« Modification », détail) | TODO-5.104, TODO-5.105 | LOT-57 | [?] |
| LOT-65 | Application mobile : « Mes données », « Corbeille », « Forum », pied de page et logo, suppression du compte | TODO-5.106, TODO-5.107, TODO-5.108, TODO-5.109, TODO-5.110 | LOT-58 | [~] `[~]` : 5.106 à 5.110 (constat sur téléphone) ; application 0.6.43 |
| LOT-66 | Applications mobiles : SMS météo d'Android, lien vers la navigation dans les SMS, SOS de l'iPhone (sans Internet, copie au navigateur), deux cartes SIM | TODO-5.111, TODO-5.113, TODO-10.13, TODO-10.14, TODO-10.15 | LOT-58 | [~] `[~]` : 5.111, 5.113, 10.13, 10.14 (constat sur téléphone), 10.15 (étude faite, RG-IOS-12 écrite ; essai sur un iPhone à deux lignes) ; application 0.6.44 |
| LOT-67 | Sécurité, priorité haute (note de sécurité du 2026-12-18, privée) : lecture des fichiers GRIB2, rattachement d'une identité Google ou Apple, fusion de comptes, reprise d'un téléphone | TODO-4.71, TODO-4.72, TODO-4.73, TODO-4.74, TODO-5.119 | aucun ; TODO-4.71 avant tout le reste | [?] |
| LOT-68 | Sécurité, suite (même note) : décisions, fichiers météo, e-mails, connexion, push du Web, achats, secrets, déploiement, application Android, durcissements | TODO-1.42, TODO-3.37, TODO-3.38, TODO-4.75, TODO-4.76, TODO-4.77, TODO-4.78, TODO-4.79, TODO-4.80, TODO-4.81, TODO-4.82, TODO-4.83, TODO-4.89, TODO-5.120 | LOT-67 ; TODO-1.42 pour TODO-4.75, TODO-4.76, TODO-4.80, TODO-4.82 et TODO-5.120 | [?] |
| LOT-69 | Montée en charge : le serveur fait attendre au lieu de planter, les applications attendent et réessaient (bancs d'essai du 2026-12-18) | TODO-4.84, TODO-4.85, TODO-4.86, TODO-4.87, TODO-4.88, TODO-5.121, TODO-6.98 | aucun ; TODO-4.84 pour TODO-4.85, TODO-4.88, TODO-5.121 et TODO-6.98 | [?] |
| LOT-70 | Fin d'une navigation (heure réelle) et reprise de l'iPhone après un redémarrage (réponses de l'utilisateur du 2026-12-18 à l'étude des différences, D-454, D-455) | TODO-5.122, TODO-6.112, TODO-10.16 | aucun ; TODO-10.16 après D-21dec26-12:33-725 | [?] |
| LOT-71 | Carte publique « Couverture réseau » par opérateurs | TODO-21dec26-08:57-702 | aucun (D-21dec26-09:02-641) | [?] |
| LOT-72 | Couverture du téléphone sur la carte de navigation | TODO-21dec26-09:06-573 | LOT-71 | [?] |
| LOT-73 | Relecture des écarts Web, iPhone et Android | TODO-3.36 | aucun | [?] |
| LOT-74 | Serveur : météo, comptes, bateaux et dalles de carte | TODO-4.10, TODO-4.11, TODO-4.33, TODO-4.34, TODO-4.35, TODO-4.36, TODO-4.51, TODO-4.70 | LOT-9 | [?] |
| LOT-75 | Android : e-mails de fin, heures, menus et liens de navigation | TODO-4.50, TODO-5.9, TODO-5.12, TODO-5.13, TODO-5.40, TODO-5.46, TODO-5.47, TODO-5.48 | LOT-10, LOT-11, LOT-18 | [?] |
| LOT-76 | Android : boutons de la navigation, filtres, drapeaux et logs | TODO-5.49, TODO-5.50, TODO-5.51, TODO-5.52, TODO-5.53, TODO-5.54, TODO-5.55, TODO-5.57 | aucun | [?] |
| LOT-77 | Compte sans mot de passe : accueil, pied de page, compte par défaut | TODO-5.58, TODO-5.59, TODO-5.60, TODO-5.61, TODO-5.62, TODO-5.63, TODO-5.64, TODO-5.65 | aucun | [?] |
| LOT-78 | Amis, SMS, administration et compte sans bateau | TODO-4.38, TODO-4.39, TODO-4.40, TODO-4.41, TODO-4.42, TODO-4.43, TODO-6.39, TODO-6.42 | aucun | [?] |
| LOT-79 | « Vitesse & cap » et météo : destination, sites, graphe | TODO-5.75, TODO-5.77, TODO-5.78, TODO-5.79, TODO-5.80, TODO-5.81, TODO-5.87, TODO-5.88 | aucun | [?] |
| LOT-80 | Retrait du MMS, « Vitesse & cap », cartes et lissage | TODO-5.99, TODO-5.114, TODO-5.115, TODO-5.116, TODO-5.117, TODO-5.118, TODO-20dec26-13:31-316, TODO-20dec26-13:31-317 | aucun | [?] |
| LOT-81 | Application mobile : log de nav, bateaux, « Instruments », « Rose & courbes » | TODO-20dec26-13:45-402, TODO-20dec26-13:45-403, TODO-20dec26-14:05-417, TODO-20dec26-15:55-529, TODO-20dec26-17:58-938, TODO-20dec26-20:07-994 | aucun | [?] |
| LOT-82 | Application web : connexion, log de nav, compte sans bateau | TODO-6.10, TODO-6.11, TODO-6.12, TODO-6.13, TODO-6.36, TODO-6.37, TODO-6.38, TODO-6.41 | LOT-12 | [?] |
| LOT-83 | Application mobile : amis alertés, SMS déclarés, « Vitesse & cap » | TODO-5.66, TODO-5.67, TODO-5.68, TODO-5.69, TODO-5.70, TODO-5.71, TODO-5.72, TODO-5.73 | LOT-78 | [?] |
| LOT-84 | Application web : connexion sans compte, amis, téléphones, forum | TODO-6.43, TODO-6.44, TODO-6.45, TODO-6.46, TODO-6.47, TODO-6.48, TODO-6.49, TODO-6.50 | aucun | [?] |
| LOT-85 | Boutons identiques Web et mobile, journal de bord, polaire | TODO-6.51, TODO-6.52, TODO-6.69, TODO-6.70, TODO-6.71, TODO-6.72, TODO-6.73, TODO-6.74 | LOT-79 | [?] |
| LOT-86 | Couverture réseau, polaire et fréquence | TODO-6.76, TODO-6.77, TODO-6.78, TODO-21dec26-09:32-686, TODO-21dec26-09:32-965, TODO-21dec26-12:06-814, TODO-6.79, TODO-6.99 | aucun | [?] |
| LOT-87 | Cartes, dalles, GPS et journal de bord | TODO-6.100, TODO-6.101, TODO-6.102, TODO-6.103, TODO-6.104, TODO-6.105, TODO-6.106, TODO-6.108 | aucun | [?] |
| LOT-88 | « Polaire en direct » et « Instruments » du Web | TODO-6.109, TODO-6.110, TODO-6.111, TODO-6.107, TODO-20dec26-17:58-701, TODO-20dec26-14:49-453 | aucun | [?] |
| LOT-89 | Espace administrateur : fiche d'un compte, liste blanche | TODO-7.10, TODO-7.11, TODO-7.12, TODO-7.13 | LOT-27, LOT-35 | [?] |
| LOT-90 | Site vitrine, application sur app.nautilink.org et sauvegarde | TODO-8.9, TODO-8.10, TODO-8.11, TODO-8.12, TODO-8.13, TODO-8.17, TODO-8.18 | LOT-6 | [?] |
| LOT-91 | Mot de passe pour tous les comptes (même créés par Google ou Apple) et dépannage par l'administrateur (compte de JC, 2026-12-22) | TODO-22dec26-05:58-417, TODO-22dec26-05:58-652, TODO-22dec26-05:58-238, TODO-22dec26-05:58-871, TODO-22dec26-05:58-126 | aucun ; TODO-22dec26-05:58-417 pour TODO-22dec26-05:58-652, TODO-22dec26-05:58-238 et TODO-22dec26-05:58-871 | [?] |
| LOT-92 | Cartes de couverture des opérateurs : grilles de l'Arcep préparées puis mises à jour chaque trimestre, dalles dessinées à la demande | TODO-22dec26-06:25-67, TODO-22dec26-06:25-132, TODO-22dec26-06:25-86, TODO-22dec26-06:25-808 | aucun ; TODO-22dec26-06:25-67 et TODO-22dec26-06:25-132 pour TODO-22dec26-06:25-86 | [~] |
| LOT-93 | Mignons sur les écrans de l'application mobile et de l'Application web | TODO-21dec26-09:24-959 | aucun (D-21dec26-12:51-484) | [?] |
| LOT-105 | Miniature plus grande : ×2 sur mobile, ×4 sur le Web (demande du 2026-12-22) | TODO-22dec26-10:45-383 | aucun | [?] |
| LOT-94 | Page d'une navigation : polaire seulement dans les instruments (demande du 2026-12-22) | TODO-22dec26-10:45-337 | aucun | [?] |
| LOT-95 | Instruments : rose et courbes en pleine page au toucher (demande du 2026-12-22) | TODO-22dec26-10:55-360 | aucun | [?] |
| LOT-96 | « Log de nav » (mobile et Web) : une carte par navigation avec l'aperçu de la trace (demande du 2026-12-22) | TODO-22dec26-11:26-4 | aucun | [?] |
| LOT-97 | Instrument « Tangage & roulis » dans « Instruments » (demande du 2026-12-22) | TODO-22dec26-11:32-214 | aucun | [?] |
| LOT-98 | « Log de nav » mobile sans nom de navigation ; lien public de la navigation en cours au-dessus de « Paramètres navigation » (demandes du 2026-12-22) | TODO-22dec26-12:20-1, TODO-22dec26-12:20-2 | aucun | [?] |
| LOT-99 | Instruments : météo (températures air et eau, baromètre) et point de destination sur « Carte » (demandes du 2026-12-22) | TODO-22dec26-12:27-718, TODO-22dec26-12:27-518 | aucun | [?] |
| LOT-100 | Demande du 2026-12-22 : reprendre une navigation de la liste et la redémarrer | TODO-22dec26-05:59-529 | aucun (D-22dec26-07:05-412) | [?] |
| LOT-101 | Demande du 2026-12-24 : photos enregistrées dans la galerie | TODO-24dec26-22:02-300 | aucun | [?] |
| LOT-102 | Appareil, secret et connexion Google (signalements du 2026-12-21) | TODO-21dec26-11:25-380, TODO-21dec26-11:25-234, TODO-21dec26-11:25-297 | aucun | [!] |
| LOT-103 | Kit de communication : captures des écrans | TODO-21dec26-12:04-876, TODO-21dec26-12:04-49, TODO-21dec26-12:15-827, TODO-21dec26-12:15-274 | aucun | [~] session_01GwDBoYyWMTRSNzkUnsc1wA-lot103 · main · 2027-01-02 15:11 |
| LOT-104 | Navigation : rose, lien public, journal, positions, polaires | TODO-20dec26-23:50-611, TODO-20dec26-23:50-612, TODO-20dec26-23:58-704, TODO-21dec26-00:05-318, TODO-21dec26-00:12-742 | aucun | [~] |
| LOT-106 | Vitesse et cap absents sur quatre appareils sur cinq (essai en navigation du 2026-12-27) | TODO-27dec26-16:49-783, TODO-27dec26-16:49-713, TODO-27dec26-16:49-549 | aucun | [?] |
| LOT-107 | Vitesse et cap du GPS sans amortisseur (demande du 2026-12-27) | TODO-27dec26-18:41-660 | LOT-106 | [?] |
| LOT-108 | Cartes en mode nuit (demande du 2026-12-27) | TODO-27dec26-19:20-512 | aucun | [?] |
| LOT-109 | Vitesse et route du GPS sans lissage (demande du 2026-12-27) | TODO-27dec26-22:05-347 | aucun | [?] |
| LOT-110 | « Tangage & roulis » sur un socle (demande du 2026-12-27) | TODO-27dec26-22:45-214 | aucun | [?] |
| LOT-111 | Instrument « Météo » : vent et vagues (demande du 2026-12-27) | TODO-27dec26-22:16-861 | aucun | [?] |
| LOT-112 | Instrument « Météo » affiché dès l'ouverture (demande du 2026-12-27) | TODO-27dec26-22:54-625 | aucun | [?] |
| LOT-113 | Température de l'eau (Open-Meteo Marine et HTMNET) (demande du 2026-12-27) | TODO-27dec26-22:55-307 | aucun | [~] session_01GwDBoYyWMTRSNzkUnsc1wA-lot113 · claude/keen-turing-splpca · 2027-01-02 15:11 |
| LOT-120 | Délai entre deux positions GPS réglable (demande du 2026-12-31) | TODO-31dec26-17:50-170 | aucun (D-31dec26-17:50-602) | [?] |
| LOT-119 | Altitude du GPS sur le baromètre (demande du 2026-12-29) | TODO-29dec26-07:23-105 | aucun (D-29dec26-07:26-144) | [?] |
| LOT-118 | Cap donné par la boussole du téléphone (demande du 2026-12-28) | TODO-28dec26-19:46-798 | aucun (D-28dec26-19:53-208) | [?] |
| LOT-117 | Espace disque et applications par compte, administration (demande du 2026-12-28) | TODO-28dec26-07:18-888 | aucun | [?] |
| LOT-116 | Fiche complète d'une navigation, administration (demande du 2026-12-28) | TODO-28dec26-00:10-537 | aucun | [?] |
| LOT-115 | Place prise par chaque navigation, administration (demande du 2026-12-27) | TODO-27dec26-23:45-980 | aucun | [?] |
| LOT-114 | Route à la voile vers le point de destination sur « Carte » (demande du 2026-12-27) | TODO-27dec26-22:55-649 | aucun | [?] |

## 0. Ménage du dépôt

Tout est réalisé : voir [Actions réalisées](Todo-done.md).

## 1. Décisions

Pour chaque action : critères d'acceptation communs — choix de l'utilisateur tracé en `D-nn`, règle écrite dans les règles métier, question retirée des questions ouvertes.

Les actions précédentes sont réalisées : voir [Actions réalisées](Todo-done.md).



## 3. Préparation du développement



## 4. Étape 1 — Serveur
- [~] **[TODO-22dec26-06:25-86](item/TODO-22dec26-06h25-86.md)**: Préparation trimestrielle automatique des grilles de couverture sur la machine Oracle (service `couverture` de `server/compose.oracle.yaml`, D-381) avec alerte en cas d'échec. Dépend de : TODO-22dec26-06:25-67, TODO-22dec26-06:25-132.
- [~] **[TODO-22dec26-06:25-808](item/TODO-22dec26-06h25-808.md)**: Dalles de couverture : petit cache en mémoire, `ETag` lié au trimestre et zoom minimal (suite de D-22dec26-06:14-106). Dépend de : aucune (dalles à la demande faites, serveur 0.2.204).









## 5. Étape 2 — Android










- [x] **TODO-5.103**: Proposition de terminer après 2 heures sans s'éloigner de plus de 10 mètres, au lieu de 20 ([DIF-36](../etudes/differences-web-iphone-android.md#dif-36), [RG-NAV-24](../02-regles-metier.md#rg-nav-24)). Dépend de : TODO-1.41.
  - Critères d'acceptation : seuil de 10 m dans le code et dans les essais ; `flutter analyze` et `flutter test` sans erreur.
  - Fait : `rayonImmobile` = 10 m (`lib/reel/conduite.dart`) et démonstration (`lib/data.dart`), texte « 10 mètres » dans les cinq langues ; essais `test/navigation_reel_test.dart` et `test/widget_test.dart` à 10 m ; `flutter analyze` et `flutter test` sans erreur.

- [x] **<a id="todo-21dec26-11:26-612"></a>[TODO-21dec26-11:26-612](item/TODO-21dec26-11h26-612.md)**: ~~Photo envoyée gardée dans la galerie du téléphone (recoupe TODO-24dec26-22:02-300).~~ Retiré le 2026-12-25 : livré par TODO-24dec26-22:02-300 (RG-JRN-14).
- [!] **<a id="todo-21dec26-11:25-380"></a>[TODO-21dec26-11:25-380](item/TODO-21dec26-11h25-380.md)**: Téléphone bloqué sur un autre compte sans secret gardé. Dépend de : aucune. Bloqué par : décision attendue : tirer un nouvel identifiant de téléphone après un refus `telephone_autre_compte` ?
- [~] **<a id="todo-21dec26-11:25-234"></a>[TODO-21dec26-11:25-234](item/TODO-21dec26-11h25-234.md)**: Roadlink : envoyer le secret du téléphone comme NautiLink. Dépend de : aucune. Secret envoyé par Roadlink 0.3.2 ; reste le nouvel essai (TODO-21dec26-11:25-380) et le constat.
- [!] **<a id="todo-21dec26-11:25-297"></a>[TODO-21dec26-11:25-297](item/TODO-21dec26-11h25-297.md)**: Connexion Google de Roadlink sur Android refusée par Google. Dépend de : aucune. Bloqué par : réglage de la console Google Cloud, à faire par l'utilisateur.
- [!] **<a id="todo-20dec26-23:58-704"></a>[TODO-20dec26-23:58-704](item/TODO-20dec26-23h58-704.md)**: Journal de bord sans coordonnées nues. Dépend de : aucune. Bloqué par : question : cacher aussi les positions sans nom autres qu'automatiques (début, fin, « Position ») ? Les automatiques le sont déjà (RG-JRN-13).
- [ ] **<a id="todo-27dec26-22:55-307"></a>[TODO-27dec26-22:55-307](item/TODO-27dec26-22h55-307.md)**: Instrument « Météo » : température de l'eau, par HTMNET près de ses capteurs et Open-Meteo Marine ailleurs. Dépend de : aucune.

## 6. Étape 3 — Application web













## 7. Étape 4 — Administration








## 8. Lancement

- [ ] **[TODO-8.3](item/TODO-8.3.md)**: Conditions d'utilisation, politique de confidentialité et [avertissement bêta](../textes/avertissement-beta.md) relus par un juriste (RG-DON-03, D-56). Dépend de : TODO-1.17.
- [ ] **[TODO-8.4](item/TODO-8.4.md)**: Publication sur Google Play. Dépend de : TODO-2.1, TODO-5.1 à TODO-5.8, TODO-8.3.

- [~] **<a id="todo-21dec26-12:04-49"></a>[TODO-21dec26-12:04-49](item/TODO-21dec26-12h04-49.md)**: Captures de tous les écrans de l’application pour les stores. Dépend de : aucune.
- [ ] **<a id="todo-21dec26-12:15-827"></a>[TODO-21dec26-12:15-827](item/TODO-21dec26-12h15-827.md)**: Captures automatiques sur un émulateur Android. Dépend de : aucune.
- [ ] **<a id="todo-21dec26-12:15-274"></a>[TODO-21dec26-12:15-274](item/TODO-21dec26-12h15-274.md)**: Captures automatiques sur le simulateur d’iPhone. Dépend de : aucune.

## 9. Évolutions futures


## 10. Étape 5 — iPhone (16)

Construite après l'application Android et le Web (D-33).

Reprise depuis le 2026-11-28 ([D-191](../07-decisions.md#d-191), qui lève le blocage de [D-155](../07-decisions.md#d-155)) : l'IPA est reconstruite à chaque changement de l'application (workflow « AppIphoneIPA ») et l'application est sur l'App Store ([D-259](../07-decisions.md#d-259)) ; le code reste commun avec Android (D-58).

