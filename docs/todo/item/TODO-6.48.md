# TODO-6.48 — Demande du 2026-12-11 (conversation, D-312) : espace administrateur à l'adresse `/nautilink-admin/`, séparée de `/nautilink/`

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-84
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-312.

## Objectif

Demande du 2026-12-11 (conversation, [D-312](../../07-decisions.md#d-312)) : espace administrateur à l'adresse `/nautilink-admin/`, séparée de `/nautilink/`.

## Critères d'acceptation

sur pi-appliance, après le redéploiement de `server/compose.yaml`, `https://app.nautilink.org/nautilink-admin/` ouvre la connexion de l'administration ; `/nautilink/admin/` y renvoie ; le menu « Administration » de l'Application web y mène.

## Notes de l'ancien format

- Fait (2026-12-11) : serveur 0.2.84 (`cheminAdmin` dans `server/config.go`, `server/routes.go`, `server/admin_api.go`, `server/web_admin.go`, cookie, pages `web/admin/`, routeurs Traefik de `server/compose.yaml`, essais).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
