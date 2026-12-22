# TODO-4.47 — Relecture du 2026-12-16 : exports décrits et jamais réalisés (RG-DON-02)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-45
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-360, RG-DON-02.

## Objectif

Relecture du 2026-12-16 : exports décrits et jamais réalisés ([RG-DON-02](../../02-regles-metier.md#rg-don-02)).

## Critères d'acceptation

export JSON du compte et traces GPX téléchargeables depuis « Mon compte » de l'Application web ; API et `docs/api/openapi.yaml` d'accord.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Dans `openapi.yaml` et pas dans le serveur : `GET /v1/compte/export.json`, `GET /v1/compte/traces.gpx`, `GET /v1/navigations/{id}/trace.gpx`, `GET /v1/navigations/{id}/pdf` (le PDF n'existe que comme page Web). Le site demande d'écrire à l'équipe pour obtenir ces fichiers.
- Fait (2026-12-16) : `server/exports_compte.go` : `GET /v1/compte/export.json` (compte, paramètres, bateaux, amis, accès donnés et reçus, navigations du navigateur hors corbeille avec leur journal), `GET /v1/compte/traces.gpx` (GPX 1.1, une trace par navigation, événements masqués exclus), `GET /v1/navigations/{id}/trace.gpx` (navigateur) et `GET /v1/navigations/{id}/pdf` (même PDF que la page Web, navigateur et amis) ; « Mon compte » de l'Application web : carte « Mes données » avec « Exporter mes données (JSON) » et « Exporter mes traces (GPX) » ; `openapi.yaml` : contenu des deux exports décrit ; site : plus besoin d'écrire à l'équipe pour ces fichiers ; essais Go `exports_compte_test.go` (GPX, page « Mon compte »). Serveur 0.2.104, site 0.0.41. Reste : fichiers téléchargés et ouverts dans un logiciel GPX en production.
- Fait (2026-12-16) : alertes SOS du navigateur dans l'export JSON (`alertesSos`, `alertesDuNavigateur` de `server/exports_compte.go`, essai `TestExportAlertesSos`), [D-360](../../07-decisions.md#d-360) ; serveur 0.2.109, API 0.2.35.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
