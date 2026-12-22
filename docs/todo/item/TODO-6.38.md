# TODO-6.38 — Demande du 2026-12-07 (conversation, D-261, RG-WEB-12) : page d'une navigation en cours de l'Application web …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-82
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-261, RG-WEB-12.

## Objectif

Demande du 2026-12-07 (conversation, [D-261](../../07-decisions.md#d-261), [RG-WEB-12](../../02-regles-metier.md#rg-web-12)) : page d'une navigation en cours de l'Application web : « Pendant la navigation », « Journal de bord », « Carte » ; informations, bateau, lien public et amis sur la page « Modification » ; sans « Précédente », « Suivante » ni « Retour au log de nav ».

## Critères d'acceptation

[TS-WEB-22](../../tests/scenarios-fonctionnels.md) ; page d'une navigation terminée identique à la 0.2.65.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07) : `server/web/navigation.html` (gabarit `navigation-carte` séparé de `navigation-haut`, carte sous le journal, partie « en direct » adaptée), méthode `EnNav` (`server/web_navigation.go`), retour sur « Modification » après un changement du lien public (`server/public.go`) ; essais Go. Reste : page regardée sur une vraie navigation en cours.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
