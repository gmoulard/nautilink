# TODO-6.51 — Demande du 2026-12-14 (conversation, D-335, RG-WEB-09) : « dans tout les export en yaml il faut mettre les photos »

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-85
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-335, RG-WEB-09.

## Objectif

Demande du 2026-12-14 (conversation, [D-335](../../07-decisions.md#d-335), [RG-WEB-09](../../02-regles-metier.md#rg-web-09)) : « dans tout les export en yaml il faut mettre les photos ».

## Critères d'acceptation

TS-WEB-09 sur pi-appliance, par la page de la navigation et par son lien public : le YAML téléchargé se relit avec un lecteur YAML et ses photos, sa note vocale et la photo du bateau, décodées, s'ouvrent ; `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Notes de l'ancien format

- Fait (2026-12-14) : serveur 0.2.95 (`fichiersDeLaNavigation`, `fichier` et `exportYAML` de `server/web_exports.go`, export du lien public dans `server/public.go`, essai `TestExportYAML` de `server/web_exports_test.go`) ; `go vet` et `go test` réussis, avec PostgreSQL. Reste : constat sur pi-appliance.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
