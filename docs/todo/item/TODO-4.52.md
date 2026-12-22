# TODO-4.52 — Demande du 2026-12-17 (conversation) : exports du log de nav par l'API en CSV, PDF, GPX, YAML et, en plus, GeoJSON (D-369, RG-NAV-49) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-47
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-369, RG-DON-02, RG-NAV-19, RG-NAV-48, RG-NAV-49, RG-WEB-14.

## Objectif

Demande du 2026-12-17 (conversation) : exports du log de nav par l'API en CSV, PDF, GPX, YAML et, en plus, GeoJSON ([D-369](../../07-decisions.md#d-369), [RG-NAV-49](../../02-regles-metier.md#rg-nav-49), [RG-WEB-14](../../02-regles-metier.md#rg-web-14), [RG-NAV-19](../../02-regles-metier.md#rg-nav-19), [RG-DON-02](../../02-regles-metier.md#rg-don-02)).

## Critères d'acceptation

log de nav d'un bateau (`GET /v1/bateaux/{id}/log.csv`, `.pdf`, `.gpx`, `.yaml`, `.geojson`) et navigation seule (`GET /v1/navigations/{id}/export.csv`, `/pdf`, `/trace.gpx`, `/export.yaml`, `/trace.geojson`) ; droits du log de nav : navigations du navigateur hors corbeille et celles qu'il suit comme ami ; GPX 1.1 ; PDF d'un log de nav : tableau des navigations du bateau et carte de toutes leurs traces ; GeoJSON selon la RFC 7946 (une `Feature` `LineString` par navigation, un `Point` par événement avec son type et son heure UTC, événements masqués exclus) ; `docs/api/openapi.yaml` à jour (RG-NAV-48 et RG-NAV-49 dans les `x-regles` des routes d'export) ; essais Go avec PostgreSQL ; scénarios de RG-NAV-49 et RG-WEB-14.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Existe déjà : `GET /v1/navigations/{id}/pdf`, `GET /v1/navigations/{id}/trace.gpx` (navigateur seul) et `GET /v1/compte/traces.gpx` (TODO-4.47) ; CSV et YAML du log de nav par les seules pages de l'Application web (`server/web_exports_log.go`).
- Tranché le 2026-12-17 ([D-369](../../07-decisions.md#d-369)) : PDF d'un log de nav fait du tableau des navigations et d'une carte de toutes leurs traces ; YAML ajouté aux trois autres formats ; GPX d'une navigation ouvert aussi aux amis qui la suivent. Règles écrites : RG-WEB-14, RG-NAV-19, RG-NAV-48, RG-NAV-49.
- Fait le 2026-12-17 (serveur 0.2.115, API 0.2.39) : routes `log.<format>` et `export.csv`, `export.yaml`, `trace.gpx` (amis compris), `trace.geojson` dans `server/exports_log.go`, PDF du log (tableau et carte des traces), `openapi.yaml`, TS-NAV-57, essai Go `TestExportsAPI` passé avec PostgreSQL. Reste : PDF du log regardé sur le serveur déployé, avec le fond de carte (dalles inaccessibles depuis le poste de développement).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
