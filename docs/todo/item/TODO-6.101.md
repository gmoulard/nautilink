# TODO-6.101 — Historiques de « Vitesse & cap » et de « Polaire en direct » faits avec toutes les positions GPS de la navigation, remis à zéro seulement entre deux navigations …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-87
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-443, RG-NAV-67.

## Objectif

Historiques de « Vitesse & cap » et de « Polaire en direct » faits avec toutes les positions GPS de la navigation, remis à zéro seulement entre deux navigations, application mobile et Application web (demande de l'utilisateur du 2026-12-18, [D-443](../../07-decisions.md#d-443), [RG-NAV-67](../../02-regles-metier.md#rg-nav-67)). Fait (2026-12-18) : `journal_gps.dart`, `vitesse_cap.dart`, `polaire_directe.dart`, `journal-gps.js`, `conduite.js`, `polaire-direct.js` ; `flutter test` (`journal_gps_test.dart`) et essais Go passés.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Reste : constater sur un vrai téléphone (écran quitté, application redémarrée) et dans un navigateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
