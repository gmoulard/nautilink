# TODO-7.13 — Demande du 2026-12-17 (conversation, D-376, RG-ADM-18) : liste blanche des administrateurs modifiable dans l'espace administrateur …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-89
- **Dépend de** : TODO-7.12

## Références

Citées dans le texte de l'action : D-376, RG-ADM-18.

## Objectif

Demande du 2026-12-17 (conversation, [D-376](../../07-decisions.md#d-376), [RG-ADM-18](../../02-regles-metier.md#rg-adm-18)) : liste blanche des administrateurs modifiable dans l'espace administrateur, gardée en base.

## Critères d'acceptation

sur `app.nautilink.org`, `tomtomone247@gmail.com` ajoutée dans « Réglages » se connecte par « Continuer avec Google » ; `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17) : serveur 0.2.120 (`server/web_reglages_admins.go`, `estAdmin` lit la base, carte dans `server/web/admin/admin-reglages.html`, essai `TestReglagesAdmins`). Reste : ajout de l'adresse en production par un administrateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
