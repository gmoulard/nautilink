# TODO-7.3 — Demande du 2026-11-30 (boîte de réception, D-202, point 5) : le journal des actions de l'espace administrateur ne garde qu'une semaine d'historique

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-29
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-202, RG-ADM-03, RG-DON-02.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-202](../../07-decisions.md#d-202), point 5) : le journal des actions de l'espace administrateur ne garde qu'une semaine d'historique.

## Critères d'acceptation

RG-ADM-03 et RG-DON-02 réécrites ; purge quotidienne par le serveur, pas seulement à la connexion ; essai Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.26) : [RG-ADM-03](../../02-regles-metier.md#rg-adm-03) et [RG-DON-02](../../02-regles-metier.md#rg-don-02) réécrites ([D-202](../../07-decisions.md#d-202), point 5) ; journal des actions gardé une semaine (`dureeJournalAdmin` de `server/admin.go`), purgé chaque minute par les tâches de fond (`purgerJournalAdmin`, `server/taches.go`) et à chaque connexion à l'espace administrateur ; texte de la page « Journal », `server/README.md` et `docs/api/openapi.yaml` mis à jour ; essai Go `TestPurgeJournalAdmin` (PostgreSQL 16). Reste : constat sur le Pi (entrées de plus d'une semaine effacées après le déploiement).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
