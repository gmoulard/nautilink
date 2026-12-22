# TODO-7.10 — Demande du 2026-12-14 (conversation, D-336, RG-ADM-12) …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-89
- **Dépend de** : TODO-7.7

## Références

Citées dans le texte de l'action : D-336, RG-ADM-12, RG-ADM-14.

## Objectif

Demande du 2026-12-14 (conversation, [D-336](../../07-decisions.md#d-336), [RG-ADM-12](../../02-regles-metier.md#rg-adm-12)) : « ajoute le nombre de nav des navigateurs » dans « Utilisateurs » de l'espace administrateur ; puis tri et filtre par colonne, sans cadre de recherche, dans « Utilisateurs » et « Bateaux » ([RG-ADM-14](../../02-regles-metier.md#rg-adm-14)).

## Critères d'acceptation

sur pi-appliance, la liste « Utilisateurs » TS-ADM-13 : colonne « Navigations » (corbeille comprise), tri et filtres de « Utilisateurs » et « Bateaux » ; `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-14) : serveur 0.2.96 (`utilisateursAdminLimite` et `bateauxAdminLimite` de `server/admin.go`, `server/web_admin.go`, `server/web/admin/admin-comptes.html`, `server/web/static/tableau.js` et `style.css`, essai dans `server/activite_test.go`) ; `gofmt`, `go vet`, `go test` réussis avec PostgreSQL ; tri, filtres cumulés et compteur vérifiés dans un navigateur sur une page d'essai. Reste : constat sur pi-appliance.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
