# TODO-5.70 — Demande du 2026-12-14 (conversation, D-325) : dans l'application mobile, même taille de police pour tous les boutons

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-83
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-325.

## Objectif

Demande du 2026-12-14 (conversation, [D-325](../../07-decisions.md#d-325)) : dans l'application mobile, même taille de police pour tous les boutons.

## Critères d'acceptation

sur un vrai téléphone Android et un iPhone, tous les boutons de la vraie application (action, non choisi, « Annuler » et autres boutons sans fond, choix, « SOS - Mayday », « PAN - Incident ») ont la même taille de texte ; seul un libellé trop long pour son bouton se réduit.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-14) : application 0.6.1, `kTaillePoliceBouton` (15) dans `app/lib/theme.dart` pour tous les thèmes de boutons et les boutons rouges ; essais dans `app/test/theme_test.dart`. Reste à constater sur les téléphones.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
