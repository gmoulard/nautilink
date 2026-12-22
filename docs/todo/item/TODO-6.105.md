# TODO-6.105 — Mesures du GPS de l'application mobile toutes les 5 secondes sur « Vitesse & cap », « Polaire en direct » et « Carte », toutes les 5 minutes ailleurs (demande de l'utilisateur du 2026-12-18) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-87
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-447, RG-NAV-70.

## Objectif

Mesures du GPS de l'application mobile toutes les 5 secondes sur « Vitesse & cap », « Polaire en direct » et « Carte », toutes les 5 minutes ailleurs (demande de l'utilisateur du 2026-12-18, [D-447](../../07-decisions.md#d-447), [RG-NAV-70](../../02-regles-metier.md#rg-nav-70)). Fait (2026-12-18) : `frequence_gps.dart`, `gps.dart`, `vitesse_cap.dart`, `polaire_directe.dart`, `carte_cap.dart` ; `flutter test` (`frequence_gps_test.dart`) passé.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Reste : constater sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
