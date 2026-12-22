# TODO-4.54 — Vent de Météo-France relevé à chaque position automatique, serveur et API (D-373, RG-NAV-55) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-49
- **Dépend de** : TODO-1.33 (tranché), TODO-4.55

## Références

Citées dans le texte de l'action : D-373, RG-NAV-55, RG-NAV-56.

## Objectif

Vent de Météo-France relevé à chaque position automatique, serveur et API ([D-373](../../07-decisions.md#d-373), [RG-NAV-55](../../02-regles-metier.md#rg-nav-55), [RG-NAV-56](../../02-regles-metier.md#rg-nav-56)).

## Critères d'acceptation

à chaque position automatique reçue, vent (force, rafales, direction) au point de la position, interpolé entre les deux prévisions horaires, gardé avec elle (migration) et donné par l'API dans le journal et le dernier vent de la navigation ; données de Météo-France prises dans le cache de TODO-4.55, un seul appel pour la même valeur ; position arrivée en retard : vent relevé à son arrivée ; Météo-France sans réponse : position gardée sans vent, sans blocage ; positions des navigations enregistrées avant : vent relevé si Météo-France le donne encore (pour la polaire) ; vent dans le journal du PDF et des exports CSV et YAML ; SMS et e-mails inchangés ; `docs/api/openapi.yaml` à jour ; essais Go avec PostgreSQL (faux service Météo-France) ; scénarios de RG-NAV-55.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- À vérifier d'abord : limites du service de Météo-France (12 positions par heure et par navigation en cours, nombre d'appels mesuré avec le cache de TODO-4.55) ; jusqu'à quand une heure passée reste disponible.
- Fait (2026-12-17), serveur 0.2.121, API 0.2.40 : tâche `ventsDesPositions` (`server/vent_positions.go`), colonnes `vent` et `vent_cherche_le` des événements (migration 48) ; `Evenement.vent`, `Navigation.dernierVent` et schéma `Vent` de `docs/api/openapi.yaml` ; vent dans le journal du PDF, du CSV et du YAML d'une navigation ; essais `server/vent_positions_test.go` (PostgreSQL, faux service Météo-France) ; scénarios TS-NAV-60 à TS-NAV-62 ; `docs/08-architecture.md` §3.6. `gofmt`, `go vet` et `go test` réussis avec PostgreSQL. Reste : le point « À vérifier d'abord » ci-dessus (Météo-France n'est pas joignable depuis le poste de développement), dont le nom de la couverture des rafales (`WIND_SPEED_GUST__SPECIFIC_HEIGHT_LEVEL_ABOVE_GROUND`, hauteur 10 m) et sa présence dans ARPEGE ; vent constaté sur le serveur déployé.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
