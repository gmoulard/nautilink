# TODO-4.39 — Demande du 2026-12-09 (conversation, D-301, RG-NOT-09) : l'alerte de retard part à tous les amis, cochés « E-mail » ou non

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-78
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-301, RG-NOT-09.

## Objectif

Demande du 2026-12-09 (conversation, [D-301](../../07-decisions.md#d-301), [RG-NOT-09](../../02-regles-metier.md#rg-not-09)) : l'alerte de retard part à tous les amis, cochés « E-mail » ou non.

## Critères d'acceptation

TS-NOT-07, TS-NAV-27 ; ami décoché « E-mail » au démarrage : il reçoit l'e-mail et la notification push de l'alerte de retard ; `gofmt`, `go vet`, `go test` (avec PostgreSQL) sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-09) : serveur 0.2.79 (`server/retard.go`, `server/push.go`, essai `TestAlerteDeRetard`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
