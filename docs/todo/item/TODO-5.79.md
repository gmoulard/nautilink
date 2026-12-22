# TODO-5.79 — Demande du 2026-12-16 (conversation, D-342, D-343, D-344, D-345) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-79
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-342, D-343, D-344, D-345, RG-NAV-05, RG-NAV-44, RG-NAV-46, RG-NOT-09.

## Objectif

Demande du 2026-12-16 (conversation, [D-342](../../07-decisions.md#d-342), [D-343](../../07-decisions.md#d-343), [D-344](../../07-decisions.md#d-344), [D-345](../../07-decisions.md#d-345), [RG-NAV-05](../../02-regles-metier.md#rg-nav-05), [RG-NOT-09](../../02-regles-metier.md#rg-not-09), [RG-NAV-46](../../02-regles-metier.md#rg-nav-46), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : positions automatiques toutes les 5 minutes sans choix, alerte après 1 heure sans nouvelles et fin d'alerte, mode nuit de l'écran de navigation, boussole au bord fin et sans « ° », au moins 5 heures sous le graphe de vitesse.

## Critères d'acceptation

TS-NAV-05, TS-NAV-51, TS-NOT-07 et TS-NOT-13 constatés sur un téléphone et en production.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16) : serveur 0.2.100 (API 0.2.30), `server/retard.go`, migration 42, `server/web/static/nuit.js` ; application 0.6.9, `app/lib/screens/mode_nuit.dart`, `themeNuit` de `app/lib/theme.dart`, `app/lib/reel/historique_vitesse.dart`.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
