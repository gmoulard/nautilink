# TODO-5.116 — Dernier vent reçu toujours sur deux lignes, abréviations plutôt qu'une police réduite (demande du 2026-12-18, D-420, RG-NAV-56) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-80
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-420, RG-NAV-56.

## Objectif

Dernier vent reçu toujours sur deux lignes, abréviations plutôt qu'une police réduite (demande du 2026-12-18, [D-420](../../07-decisions.md#d-420), [RG-NAV-56](../../02-regles-metier.md#rg-nav-56)) : direction en clair quand elle tient (« 206° (sud-sud-ouest) »), sinon « SSO », puis « nd » pour les nœuds ; police réduite seulement en dernier recours.

## Critères d'acceptation

sous le chronomètre et sur la vue ami, jamais trois lignes, grands caractères compris ; textes dans les cinq langues ; `flutter analyze` et `flutter test` sans erreur ; regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18, application 0.6.47) : `TexteDernierVent` et `LignesDernierVent` (`lib/screens/suivi_reel.dart`) : trois formes de la première ligne, la plus longue qui tient est mesurée et choisie ; `Chronos` et la vue ami ; textes `compassPointsFull`, `latestWindShort`, `latestWindShortNoGusts` dans les cinq langues ; essais `test/dernier_vent_test.dart` (formes, choix selon la largeur, police réduite seulement en dernier recours). Reste : regardé sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
