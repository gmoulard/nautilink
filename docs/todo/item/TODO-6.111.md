# TODO-6.111 — « Polaire en direct » : allures nommées d'après le tableau de l'utilisateur (bout au vent, près, bon plein, travers, largue, grand largue, vent arrière), tableau sous le texte « Info », 5 langues …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-88
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-453, RG-NAV-71.

## Objectif

« Polaire en direct » : allures nommées d'après le tableau de l'utilisateur (bout au vent, près, bon plein, travers, largue, grand largue, vent arrière), tableau sous le texte « Info », 5 langues ; droites orange vers la destination quand elle est connue (meilleur VMG vers elle, bâbord et tribord), sinon vers le vent arrière (demande de l'utilisateur du 2026-12-19, suite de TODO-6.109, [D-453](../../07-decisions.md#d-453), [RG-NAV-71](../../02-regles-metier.md#rg-nav-71)). Fait (2026-12-19) : `polaire.go`, `polaire_allures.go`, `polaire_routes.go`, `polaire-direct.html`, `polaire.dart`, `polaire_directe.dart` ; `go test` et `flutter test` passés. Reste : constater sur un téléphone et sur le Web ; points « À confirmer » de D-453.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
