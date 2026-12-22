# TODO-6.104 — Dalles de carte prises au serveur NautiLink seulement (relais `/dalles/…` avec cache, application mobile et Application web), préchargement réduit au zoom 14 et à 5 milles …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-87
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-446, RG-NAV-69, RG-PRM-13.

## Objectif

Dalles de carte prises au serveur NautiLink seulement (relais `/dalles/…` avec cache, application mobile et Application web), préchargement réduit au zoom 14 et à 5 milles (demande de l'utilisateur du 2026-12-18, [D-446](../../07-decisions.md#d-446), [RG-NAV-69](../../02-regles-metier.md#rg-nav-69), [RG-PRM-13](../../02-regles-metier.md#rg-prm-13)). Fait (2026-12-18) : `dalles_relais.go`, `dalles.go`, `carte.go`, `conduite.js`, `couverture.js`, `tuiles_prechargement.dart` et cartes de l'application ; essais Go (`dalles_relais_test.go`) et `flutter test` passés.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Reste : constater sur un vrai téléphone et sur le Web que les cartes s'affichent par le serveur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
