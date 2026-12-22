# TODO-6.110 — Navigation terminée : pas de section polaire (ni « Rejouer la polaire ») quand il n'y a pas assez de points, application mobile et Application web …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-88
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-452, RG-NAV-72.

## Objectif

Navigation terminée : pas de section polaire (ni « Rejouer la polaire ») quand il n'y a pas assez de points, application mobile et Application web ; pas de section polaire dans le PDF du log de nav dans le même cas (demande de l'utilisateur du 2026-12-19, [D-452](../../07-decisions.md#d-452), [RG-NAV-72](../../02-regles-metier.md#rg-nav-72)). Fait (2026-12-19) : `web_navigation.go`, `polaire_pdf.go`, `PolaireVitesses` (`masquerSiVide`), `detail_reel.dart` ; `go test` et `flutter test` passés. Reste : constater sur une navigation terminée sans points.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
