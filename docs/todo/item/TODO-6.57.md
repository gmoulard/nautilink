# TODO-6.57 — Demande du 2026-12-17 (conversation, D-370, RG-WEB-09) : « Exporter en GPX » sur la page d'une navigation de l'Application web …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-47
- **Dépend de** : TODO-4.52

## Références

Citées dans le texte de l'action : D-370, RG-WEB-09.

## Objectif

Demande du 2026-12-17 (conversation, [D-370](../../07-decisions.md#d-370), [RG-WEB-09](../../02-regles-metier.md#rg-web-09)) : « Exporter en GPX » sur la page d'une navigation de l'Application web, à côté de PDF, CSV et YAML.

## Critères d'acceptation

page d'une navigation terminée avec « Exporter en GPX » (navigateur et amis qui la suivent), page d'une navigation en cours sans ce bouton ; fichier identique à celui de l'API (TODO-4.52) ; TS-WEB-09 et TS-WEB-21 mis à jour ; essais Go ; page regardée sur le serveur déployé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-17 (serveur 0.2.117) : « Exporter en GPX » après « Exporter en YAML » (`web/navigation.html`, page publique comprise), route `navigations/{id}/gpx`, même fichier que l'API ; absent pendant la navigation ; TS-WEB-09 et TS-WEB-21 à jour ; essais Go `TestExportsWeb` et `TestLienPublic` passés. Reste : page regardée sur le serveur déployé.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
