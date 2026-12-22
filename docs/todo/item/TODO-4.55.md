# TODO-4.55 — Demande du 2026-12-17 (conversation, D-374, RG-NAV-38) : garder en cache les appels à Météo-France

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-49
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-374, RG-NAV-38.

## Objectif

Demande du 2026-12-17 (conversation, [D-374](../../07-decisions.md#d-374), [RG-NAV-38](../../02-regles-metier.md#rg-nav-38)) : garder en cache les appels à Météo-France.

## Critères d'acceptation

réponses de Météo-France gardées en base (migration), clé modèle, donnée, calcul, heure de prévision et morceau de grille ; un relevé dont la donnée est en cache ne fait aucun appel ; donnée redemandée seulement pour un calcul plus récent ; calcul pas encore publié pas redemandé avant 10 minutes ; entrées de plus de 7 jours effacées ; météo du départ et de l'arrivée passées par le cache (`server/meteo.go`, `relever`, `valeurWCS`, `hauteurVagues`) ; nombre d'appels écrit dans le journal du serveur ; essais Go avec PostgreSQL et faux service Météo-France (deux relevés au même point et à la même heure : un seul appel ; redémarrage : cache gardé) ; `docs/08-architecture.md` à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17), serveur 0.2.119 : table `cache_meteo` (migration 47) et `server/meteo_cache.go` ; `valeurWCS` demande un morceau aligné de 11 × 11 points, `hauteurVagues` garde le seul message de la hauteur des vagues ; marque des calculs pas encore publiés (10 minutes), purge à 7 jours, ligne « Météo-France : … appels » dans le journal ; essais `server/meteo_cache_test.go` (PostgreSQL, faux service Météo-France) et `server/meteo_test.go` ; `docs/08-architecture.md` §3.6. `gofmt`, `go vet` et `go test` réussis avec PostgreSQL. Reste : nombre d'appels constaté dans le journal du serveur déployé, avec le vrai Météo-France (morceau de 11 × 11 points accepté par son service WCS, bords des domaines).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
