# TODO-6.56 — Demande du 2026-12-17 (conversation) : log de nav de l'Application web : exports CSV, PDF, GPX et YAML (D-369, RG-WEB-14) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-47
- **Dépend de** : TODO-4.52

## Références

Citées dans le texte de l'action : D-369, RG-WEB-14, RG-WEB-15.

## Objectif

Demande du 2026-12-17 (conversation) : log de nav de l'Application web : exports CSV, PDF, GPX et YAML ([D-369](../../07-decisions.md#d-369), [RG-WEB-14](../../02-regles-metier.md#rg-web-14), [RG-WEB-15](../../02-regles-metier.md#rg-web-15)).

## Critères d'acceptation

sur la ligne de titre de chaque bateau, « Export : » suivi de « CSV », « PDF », « GPX » et « YAML » ; fichiers identiques à ceux de l'API (TODO-4.52), mêmes droits ; TS-WEB-15 mis à jour ; essais Go ; boutons regardés en largeur ordinateur et téléphone (titres jusqu'à 2 mm de « Export : »).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Tranché le 2026-12-17 ([D-369](../../07-decisions.md#d-369)) : « YAML » gardé à côté des trois autres ; RG-WEB-14 réécrite.
- Fait le 2026-12-17 (serveur 0.2.116) : « PDF » et « GPX » entre « CSV » et « YAML » (`web/tableau.html`), routes `log/{bateau}/pdf` et `gpx` (`server/exports_log.go`), mêmes fichiers que l'API ; TS-WEB-15 à jour ; essai Go `TestExportsLogDeNav` passé. Reste : boutons regardés en largeur ordinateur et téléphone sur le serveur déployé.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
