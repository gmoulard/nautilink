# TODO-6.9 — Demande du 2026-11-26 (boîte de réception) : menu « Administration » dans l'Application web, visible des seuls administrateurs (RG-ADM-01, RG-ADM-07), qui ouvre l'espace administrateur …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-13
- **Dépend de** : TODO-7.1

## Références

Citées dans le texte de l'action : D-150, RG-ADM-01, RG-ADM-07, RG-WEB-03.

## Objectif

Demande du 2026-11-26 (boîte de réception) : menu « Administration » dans l'Application web, visible des seuls administrateurs (RG-ADM-01, RG-ADM-07), qui ouvre l'espace administrateur (session et cookie propres, inchangés).

## Critères d'acceptation

lien présent pour un compte de `NAUTILINK_ADMINS`, absent pour les autres ; l'espace administrateur demande toujours sa propre connexion ; essai Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : lien « Administration » dans le menu de l'Application web pour un compte dont l'adresse confirmée figure dans `NAUTILINK_ADMINS`, relu à chaque page (RG-ADM-07, RG-WEB-03, D-150), vers `<chemin>/admin/`, qui garde sa connexion, son cookie et sa session (`server/web.go`, `server/web/cadre.html`) ; essais Go : rendu, et avec PostgreSQL (réussis le 2026-11-26 avec PostgreSQL 16) administrateur, adresse non confirmée, autre compte, espace administrateur sans sa connexion (`server/web_menu_admin_test.go`). Reste : essai dans un vrai navigateur Internet.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
