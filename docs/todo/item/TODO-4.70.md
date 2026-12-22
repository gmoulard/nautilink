# TODO-4.70 — Nombre de dalles demandées aux serveurs d'OpenStreetMap et d'OpenSeaMap limité (D-424, RG-NAV-29) : cache en base …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-74
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-424, RG-NAV-29.

## Objectif

Nombre de dalles demandées aux serveurs d'OpenStreetMap et d'OpenSeaMap limité ([D-424](../../07-decisions.md#d-424), [RG-NAV-29](../../02-regles-metier.md#rg-nav-29)) : cache en base, demandes conditionnelles, un seul téléchargement par dalle, plafond par minute et par jour, pause après un refus.

## Critères d'acceptation

essais Go (demande conditionnelle et 304, plafond, pause sur 429, téléchargement unique, fraîcheur, cache en mémoire borné) ; migration 63 passée sur la base de production ; PDF regardé deux fois de suite sur la machine Oracle, le second sans téléchargement (journal) ; aucun refus d'OpenStreetMap dans le journal après un banc d'essai NAV_TYPE1.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18), serveur 0.2.158 : `server/dalles.go` (`cacheDallesBase`, `cacheDallesMemoire`, `autoriser`, `suspendre`, `fraicheurDalle`), migration 63 `dalles_carte`, tâche horaire `purgerDalles`, `Referrer-Policy: strict-origin-when-cross-origin` ; essais Go passés sans PostgreSQL (`TestDalleConditionnelle`, `TestPlafondDalles`, `TestPauseDalles`, `TestUnSeulTelechargement`, `TestFraicheurDalle`, `TestCacheMemoireBorne`). Reste : essai avec PostgreSQL (`cacheDallesBase`), déploiement et constat sur la machine Oracle.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
