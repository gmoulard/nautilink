# TODO-7.11 — Demande du 2026-12-14 (conversation, D-337, RG-ADM-15) : sur la fiche d'un compte de l'espace administrateur, modifier un ami …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-89
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-337, RG-ADM-15.

## Objectif

Demande du 2026-12-14 (conversation, [D-337](../../07-decisions.md#d-337), [RG-ADM-15](../../02-regles-metier.md#rg-adm-15)) : sur la fiche d'un compte de l'espace administrateur, modifier un ami (chez jeancharlestassaux@gmail.com, l'adresse de « Guillaume Nautilink » doit être gmoulard@gmail.com).

## Critères d'acceptation

sur pi-appliance, TS-ADM-14 ; l'adresse de l'ami corrigée chez ce compte ; `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-14) : serveur 0.2.97 (route `POST /nautilink-admin/contacts/{id}` de `server/web_admin.go`, `modifierContactRattache` de `server/contacts.go`, formulaire dans `server/web/admin/admin-comptes.html`, essai `TestAdminModifieAmi`). Reste : déployer, corriger l'adresse depuis la fiche, constater TS-ADM-14.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
