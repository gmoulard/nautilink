# TODO-6.37 — Demande du 2026-12-07 (conversation, D-260, RG-WEB-09) : retirer « Exporter en PDF » …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-82
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-260, RG-WEB-09.

## Objectif

Demande du 2026-12-07 (conversation, [D-260](../../07-decisions.md#d-260), [RG-WEB-09](../../02-regles-metier.md#rg-web-09)) : retirer « Exporter en PDF », « Exporter en CSV » et « Exporter en YAML » de la page d'une navigation en cours de l'Application web.

## Critères d'acceptation

page d'une navigation en cours sans les trois boutons ; page d'une navigation terminée avec eux ([TS-WEB-21](../../tests/scenarios-fonctionnels.md)).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07) : condition `{{if not .EnCours}}` dans `server/web/navigation.html` ; essai `web_journal_test.go`. Reste : page regardée sur une navigation en cours.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
