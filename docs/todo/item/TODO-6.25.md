# TODO-6.25 — Demande du 2026-11-30 (boîte de réception, D-202, point 3) : sur la page d'une navigation de l'Application web …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-29
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-202, RG-WEB-13.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-202](../../07-decisions.md#d-202), point 3) : sur la page d'une navigation de l'Application web, un bouton flèche droite vers la navigation précédente et un bouton flèche gauche vers la suivante.

## Critères d'acceptation

règle RG-WEB écrite ; navigations du même bateau visibles par l'utilisateur, dans l'ordre du log de nav ; boutons absents en bout de log ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.28, API 0.2.8) : [RG-WEB-13](../../02-regles-metier.md#rg-web-13) écrite ; navigations voisines calculées par le serveur (`voisines` de `server/navigations.go` : même bateau, celles que l'utilisateur voit, ordre du début, corbeille écartée) et données par l'API dans le détail (`precedenteId`, `suivanteId` de `GET /v1/navigations/{navigationId}`) ; en haut de la page en lecture (`server/web/navigation.html`) : flèche gauche « Suivante » et flèche droite « Précédente », absentes en bout de log et sur la page « Modification » ; scénario TS-WEB-14 ; essai Go `TestNavigationsVoisines` (PostgreSQL 16, ami compris). Reste : page regardée dans un navigateur Internet après déploiement.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
