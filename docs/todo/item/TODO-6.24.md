# TODO-6.24 — Demande du 2026-11-30 (boîte de réception, D-202, point 1) : dans le log de nav de l'Application web …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-29
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-202, RG-WEB-09, RG-WEB-14.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-202](../../07-decisions.md#d-202), point 1) : dans le log de nav de l'Application web, « Exporter en CSV » et « Exporter en YAML » pour le log de nav de chaque bateau.

## Critères d'acceptation

règle RG-WEB écrite ; une ligne par navigation du bateau visible par l'utilisateur (CSV pour les tableurs, comme RG-WEB-09) ; YAML avec les mêmes informations ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.29) : [RG-WEB-14](../../02-regles-metier.md#rg-web-14) écrite ; sous chaque « Log de nav de <bateau> » (`server/web/tableau.html`), « Exporter en CSV » et « Exporter en YAML » (`GET <chemin>/log/{bateau}/csv` et `/yaml`, `server/web_exports_log.go`) : toutes les navigations du bateau que l'utilisateur voit, toutes pages comprises, dans l'ordre du log ; fichier `log-de-nav-<bateau>.csv` ; introuvable pour un bateau sans navigation visible ; scénario TS-WEB-15 ; essai Go `TestExportsLogDeNav` (PostgreSQL 16, ami compris). Reste : fichiers ouverts dans un tableur après déploiement ; export depuis le log de nav de l'application mobile, si l'utilisateur le veut aussi.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
