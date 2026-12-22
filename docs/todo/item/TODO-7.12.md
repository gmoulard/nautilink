# TODO-7.12 — Demande du 2026-12-17 (conversation, D-375, RG-ADM-07) …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-89
- **Dépend de** : TODO-6.22

## Références

Citées dans le texte de l'action : D-375, RG-ADM-07.

## Objectif

Demande du 2026-12-17 (conversation, [D-375](../../07-decisions.md#d-375), [RG-ADM-07](../../02-regles-metier.md#rg-adm-07)) : « met le sso google sur la page admin » et « fait en sorte que mon email soit admin ».

## Critères d'acceptation

sur `app.nautilink.org`, « Continuer avec Google » de `/nautilink-admin/connexion` ouvre l'espace administrateur avec `tomtomone247@gmail.com` ; une adresse hors de `NAUTILINK_ADMINS` est refusée ; `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17) : serveur 0.2.118 (`server/web_admin_google.go`, repère `admin=1` du départ dans `server/web_identites.go`, `ouvrirSessionAdmin` de `server/admin.go`, bouton dans `server/web/admin/admin-cadre.html`, essai `TestConnexionAdminGoogle`) ; `tomtomone247@gmail.com` ajoutée à la valeur par défaut de `NAUTILINK_ADMINS` dans `server/compose.yaml` et `server/compose.oracle.yaml`. Reste : constater en production ; si le `.env` du serveur pose `NAUTILINK_ADMINS`, y ajouter l'adresse.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
