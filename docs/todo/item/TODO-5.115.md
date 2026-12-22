# TODO-5.115 — Vent de Météo-France affiché sans attendre après le lancement de la navigation (demande du 2026-12-18, D-420, RG-NAV-55) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-80
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-403, D-420, RG-NAV-55.

## Objectif

Vent de Météo-France affiché sans attendre après le lancement de la navigation (demande du 2026-12-18, [D-420](../../07-decisions.md#d-420), [RG-NAV-55](../../02-regles-metier.md#rg-nav-55), [D-403](../../07-decisions.md#d-403)) : l'application ne relisait la navigation qu'au démarrage (avant que le serveur ait relevé le vent), au retour au premier plan ou au retour du réseau.

## Critères d'acceptation

vent affiché moins de 2 minutes après le lancement, sans quitter l'écran ; de même après chaque position automatique ; relectures arrêtées dès l'arrivée du vent, 5 au plus ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18, application 0.6.47) : `surVentAttendu` de `lib/reel/conduite.dart` (début lancé, début parti plus tard, position automatique reçue par le serveur) ; `lib/reel/depot_reel.dart` : relecture de la navigation en cours (`_relireNavigationEnCours`, dernier vent, paramètres, journal avec l'élément « Météo ») toutes les 30 s (`pasRelectureVent`), 5 fois au plus, arrêtée à l'arrivée du vent ; essais `test/navigation_reel_test.dart` (« vent de Météo-France »). Reste : constaté sur un téléphone pendant une navigation.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
