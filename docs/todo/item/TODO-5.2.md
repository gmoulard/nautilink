# TODO-5.2 — Démarrage d'une navigation (RG-NAV-02 à RG-NAV-08, RG-ECO-04, RG-SOS-14)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-10
- **Dépend de** : TODO-5.1, TODO-4.6

## Références

Citées dans le texte de l'action : D-132, D-140, D-141, RG-AND-02, RG-AND-03, RG-COM-03, RG-COM-06, RG-CPT-09, RG-ECO-04, RG-GPS-05, RG-IOS-04, RG-NAV-02, RG-NAV-04, RG-NAV-05, RG-NAV-06, RG-NAV-08, RG-NAV-12, RG-NAV-23, RG-NAV-25, RG-NAV-26, RG-NAV-27, RG-PAR-02, RG-SMS-03, RG-SOS-14.

## Objectif

Démarrage d'une navigation (RG-NAV-02 à RG-NAV-08, RG-ECO-04, RG-SOS-14).

## Critères d'acceptation

bateau, destination, fréquence, paramètres de la navigation ; refus si quota épuisé ; avertissement sans ami alerté.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) : vraie application (`app/lib/reel/conduite.dart`, `app/lib/screens/navigation_reel.dart`) : « Démarrer navigation » de l'accueil, rappel avant la première navigation du téléphone (RG-NAV-23), écran de démarrage repris de la démonstration : bateau (sans choix avec un seul bateau du téléphone, RG-NAV-02 ; D-141), destination en texte (RG-NAV-04), personnes à bord préremplies avec la navigation précédente (RG-NAV-27), fréquence préremplie par les paramètres généraux (RG-NAV-05), « Paramètres de cette navigation » (RG-NAV-06), personnes alertées toutes cochées (RG-NAV-25), avertissement sans contact SOS (RG-SOS-14) ; à « Envoi message – Début de navigation » : heure de début, position acquise (autorisation de localisation demandée après une explication, RG-AND-02 ; sans GPS, démarrage sans position, RG-AND-03), démarrage par la file d'attente (`PUT /v1/navigations/{id}`), résultat affiché (RG-COM-03) ; refus avant l'envoi si le dernier quota reçu est épuisé sans abonnement, avec l'heure du retour des minutes et « Quota et abonnement » (RG-ECO-04, RG-COM-06), refus du serveur affiché avec son message (quota, adresse non confirmée…), démarrage hors connexion envoyé au retour (D-140) ; bateau associé à un autre téléphone passé à celui-ci (D-132) ; navigation gardée sur le téléphone (RG-NAV-12) ; essais avec le faux serveur. Reste : SMS de début (RG-NAV-08, RG-SMS-03, avec TODO-5.4) ; destination choisie sur une carte (RG-NAV-04) ; « Ajouter une personne » (RG-NAV-26 : périmètre de l'accès du nouveau suiveur à choisir, avec TODO-5.7) ; exclusion de l'optimisation de la batterie au premier démarrage (RG-GPS-05) ; avertissement iPhone sans SMS (RG-IOS-04, TODO-10.3) ; essai sur un vrai téléphone.
- Fait (2026-11-26) : « Ajouter une personne » (RG-NAV-26) : nouveau contact coché pour la navigation, périmètre choisi « Cette navigation seulement » ou « Toutes mes navigations » (RG-PAR-02), enregistré au démarrage (suiveur seulement avec une adresse confirmée, RG-CPT-09) ; SMS de début prérempli (RG-NAV-08) ; autorisation SMS, notifications et batterie demandées au démarrage. Reste : destination choisie sur une carte (RG-NAV-04) ; essai sur un vrai téléphone.
- Fait (2026-11-26) : destination choisie sur une carte, seule ou avec le texte (RG-NAV-04).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
