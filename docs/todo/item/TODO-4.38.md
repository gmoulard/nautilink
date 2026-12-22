# TODO-4.38 — Demande du 2026-12-09 (conversation, D-295, RG-CTC-02) : liste « Mes amis » de l'Application web : modifier, supprimer …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-78
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-295, RG-CTC-02.

## Objectif

Demande du 2026-12-09 (conversation, [D-295](../../07-decisions.md#d-295), [RG-CTC-02](../../02-regles-metier.md#rg-ctc-02)) : liste « Mes amis » de l'Application web : modifier, supprimer, donner et retirer l'accès, renvoyer l'invitation, comme sur mobile.

## Critères d'acceptation

[TS-CTC-10](../../tests/scenarios-fonctionnels.md) ; `gofmt`, `go vet`, `go test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-09) : serveur 0.2.75 (`server/web_contacts.go`, `server/web/contacts.html`, `server/web/static/style.css`, essai `server/web_amis_actions_test.go`). Reste : page regardée dans un navigateur, essai avec PostgreSQL des routes « Donner l'accès » et « Renvoyer ».

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
