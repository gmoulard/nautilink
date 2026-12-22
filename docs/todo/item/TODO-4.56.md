# TODO-4.56 — Météo dans le journal de bord toutes les 5 minutes, écrite seulement si elle change, serveur et API (D-377, RG-NAV-57)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-52
- **Dépend de** : TODO-4.54, TODO-4.55

## Références

Citées dans le texte de l'action : D-377, RG-NAV-57.

## Objectif

Météo dans le journal de bord toutes les 5 minutes, écrite seulement si elle change, serveur et API ([D-377](../../07-decisions.md#d-377), [RG-NAV-57](../../02-regles-metier.md#rg-nav-57)). Demande du 2026-12-17.

## Critères d'acceptation

tâche de fond qui relève le vent des navigations en cours toutes les 5 minutes à la dernière position connue (cache de TODO-4.55) ; élément `meteo` écrit seulement si force, rafales (au nœud) ou direction (à 10°) changent, premier relevé toujours écrit ; sans position, sans effet sur le tracé, la dernière position et l'alerte de retard ; élément dans le PDF, le CSV et le YAML ; vent plus écrit sur chaque position dans le journal du PDF ; `docs/api/openapi.yaml` à jour ; essais Go ; TS-NAV-65 constaté sur le serveur déployé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-17 (serveur 0.2.124, API 0.2.42) : `server/meteo_journal.go` (tâche `meteoDuJournal`, `meteoChange`), migration 50 (`navigations.meteo_journal_le`), essai `TestMeteoChange` ; élément exclu de l'e-mail récapitulatif. `gofmt`, `go vet` et `go test` réussis (2026-12-17) ; essais avec PostgreSQL non rejoués ici (pas de serveur PostgreSQL).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
