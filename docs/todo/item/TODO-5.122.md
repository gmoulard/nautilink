# TODO-5.122 — Application mobile : après « Terminer la navigation » répondu à la proposition de terminer, demander « À quelle heure la navigation s'est-elle réellement terminée ? » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-70
- **Dépend de** : TODO-5.103

## Références

Citées dans le texte de l'action : D-454, RG-NAV-14, RG-NAV-22, RG-NAV-24.

## Objectif

Application mobile : après « Terminer la navigation » répondu à la proposition de terminer, demander « À quelle heure la navigation s'est-elle réellement terminée ? » ([D-454](../../07-decisions.md#d-454), [RG-NAV-24](../../02-regles-metier.md#rg-nav-24)).

## Critères d'acceptation

heure proposée = début de l'immobilité (heure du point à partir duquel le bateau est resté à moins de 10 mètres), modifiable ; fin enregistrée à l'heure donnée, hors connexion avec son heure réelle ([RG-NAV-14](../../02-regles-metier.md#rg-nav-14)) ; positions et événements d'après gardés mais masqués du tracé ([RG-NAV-22](../../02-regles-metier.md#rg-nav-22)) ; aucune question quand le navigateur termine de lui-même ; textes dans les cinq langues ; essai TS-NAV-73 ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-21, application 0.6.75) : `debutImmobilite` et `bornerFin` dans `app/lib/reel/conduite.dart`, `terminer(finReelle:)` dans `conduite.dart` et `depot_reel.dart` ; après « Terminer la navigation » de la proposition, `_demanderFinReelle` (`app/lib/screens/navigation_reel.dart`) demande « À quelle heure la navigation s'est-elle réellement terminée ? » avec l'heure de l'arrêt, « Modifier l'heure » (heure à venir : la veille), « Annuler » ou « Terminer la navigation » ; heure ramenée entre le début et maintenant ; textes des 5 langues (`realEndQuestion`, `changeTime`). Constaté : essai `test/navigation_reel_test.dart` (heure de l'arrêt, bornes, heure envoyée au serveur), `flutter analyze` et `flutter test` réussis. Reste : essai de la fenêtre sur un téléphone (pas d'essai de widget de la fenêtre).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
