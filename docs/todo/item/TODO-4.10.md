# TODO-4.10 — Relevé de la météo par le serveur au début et à la fin de chaque navigation, depuis Météo-France : AROME pour le vent et la pression, fichiers GRIB2 du modèle de vagues MFWAM pour l'état de la mer …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-74
- **Dépend de** : TODO-4.5 (conditions d'accès tranchées le 2026-11-27, D-172)

## Références

Citées dans le texte de l'action : D-169, D-172, D-88, RG-NAV-28, RG-NAV-38.

## Objectif

Relevé de la météo par le serveur au début et à la fin de chaque navigation, depuis Météo-France : AROME pour le vent et la pression, fichiers GRIB2 du modèle de vagues MFWAM pour l'état de la mer ([RG-NAV-28](../../02-regles-metier.md#rg-nav-28), [D-88](../../07-decisions.md#d-88), [D-169](../../07-decisions.md#d-169), [RG-NAV-38](../../02-regles-metier.md#rg-nav-38), [D-172](../../07-decisions.md#d-172)) ; étapes : [étude Météo-France](../../etudes/meteofrance-connexion.md) § 10.

## Critères d'acceptation

bibliothèque de décodage GRIB2 avec compression CCSDS (modèle 5.42) choisie (Go sans dépendance C de préférence ; licence compatible ; candidates : `dmarkham/grib2`, `knoweather/simple-grib`, `pspoerri/go-tiled-eccodes`, étude § 10) et vérifiée sur un vrai fichier MFWAM contre `eccodes` (0,84 m au point d'essai du 2026-11-27) ; vent, état de la mer et pression relevés au point de départ et au point d'arrivée, gardés avec la navigation et affichés sur sa page et dans le PDF ; une panne de Météo-France ne bloque jamais une navigation ; sans code posé, aucun relevé et aucune erreur ; aucun secret dans le dépôt.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-27) : serveur : client Météo-France (`server/meteo.go` : jeton OAuth2 en mémoire, redemandé après un refus 401 ; calcul publié le plus récent cherché en remontant ; vent à 10 m et pression au niveau de la mer d'AROME par le service WCS, petite grille en GRIB2 ; hauteur des vagues de MFWAM, fichier GRIB2 gardé en mémoire, point de mer le plus proche ; état de la mer selon l'échelle de Douglas) ; lecture GRIB2 et décompression CCSDS en Go seul, sans dépendance (`server/grib2.go`), mêmes valeurs qu'eccodes sur trois champs CCSDS fabriqués par eccodes (`server/testdata/`) ; tâche de fond toutes les 5 minutes, nouveaux essais pendant 1 heure puis « Météo indisponible » (RG-NAV-38) ; météo sur la page de la navigation et dans le PDF ; variable `NAUTILINK_METEOFRANCE` (`server/compose.yaml`, `server/README.md`) ; essais `TestGRIB2ContreEccodes`, `TestReleverMeteo`, `TestRelevesMeteoBase` (PostgreSQL). Reste : lecture d'un vrai fichier MFWAM (0,84 m au point d'essai du 2026-11-27) et des réponses réelles d'AROME (format GRIB2 rendu) ; mise en service (étude § 10, étape 6) ; affichage dans l'application mobile.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
