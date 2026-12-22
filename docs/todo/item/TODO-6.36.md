# TODO-6.36 — Demande du 2026-12-07 (conversation, D-257, RG-WEB-15) : log de nav de l'Application web : logs du navigateur en premier …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-82
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-257, RG-WEB-15.

## Objectif

Demande du 2026-12-07 (conversation, [D-257](../../07-decisions.md#d-257), [RG-WEB-15](../../02-regles-metier.md#rg-web-15)) : log de nav de l'Application web : logs du navigateur en premier, boutons de titre agrandis et de même largeur jusqu'à 2 mm de « Export : », plus de bouton SOS.

## Critères d'acceptation

bateaux du navigateur avant ceux des amis ; boutons de titre de même largeur, à 2 mm de « Export : » ; « SOS - Mayday » absent du log de nav ; essai `TestRenduTableau` ; rendu regardé sur le serveur déployé, en largeur d'ordinateur et de téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07) : `parBateau` (`server/web_navigations.go`, tri stable), `server/web/tableau.html`, `.tete-log` de `server/web/static/style.css` ; essai `TestRenduTableau`. Reste : rendu regardé dans un navigateur Internet.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
