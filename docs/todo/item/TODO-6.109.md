# TODO-6.109 — « Polaire en direct » : allures du bateau même sans point (vitesse optimale selon l'allure, droites du meilleur angle de remontée et de descente à bâbord et à tribord) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-88
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-451, RG-NAV-71.

## Objectif

« Polaire en direct » : allures du bateau même sans point (vitesse optimale selon l'allure, droites du meilleur angle de remontée et de descente à bâbord et à tribord), bouton « Info » à côté de « Rejouer » qui montre le texte d'explication complété (VMG, performances selon la force du vent, angles à éviter), application mobile et Application web, 5 langues (demande de l'utilisateur du 2026-12-19, [D-451](../../07-decisions.md#d-451), [RG-NAV-71](../../02-regles-metier.md#rg-nav-71)). Fait (2026-12-19) : `server/polaire_allures.go`, `polaire-direct.html`, `polaire-direct.js`, `polaire_directe.dart` ; `go test` et `flutter test` passés. Reste : constater sur un téléphone et sur le Web avec un bateau qui a déjà une polaire.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
