# TODO-4.57 — Préparation des cartes de couverture de l'Arcep, service `couverture` à part sur la machine Oracle (D-381), métropole et tout l'outre-mer …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-54
- **Dépend de** : TODO-2.86 (tailles mesurées : fait ; place disque de la machine Oracle : 2,1 Go de .7z, environ 13 Go décompressés). Fait (2026-12-17, 2e passe) : `outils/couverture-grille.py` (reprojection EPSG:4326, grille NLCV1 de 100 m lue par `server/couverture.go`, dalles PNG zooms 5 à 13 ; essayé sur `2026_T3_couv_974_ZEOP_4G_data` : grille de 40 Ko, 223 dalles, 1 min 42 s, scratchpad hors dépôt ; GDAL absent de la session, outil écrit avec pyogrio, shapely, pyproj, Pillow ; niveau absent traité par `--sans-niveau`, proposition non validée) ; reste : essai sur un fichier de métropole (120 à 349 Mo, temps et mémoire non mesurés), un réseau par fichier à fusionner par réseau, service et planification sur la machine Oracle. Fait (2026-12-17) : `outils/couverture-arcep.sh` (liste les fichiers du dernier trimestre et de la dernière voix, tailles, téléchargement sur demande ; rien lancé de lourd, tailles `?` tant que le stockage OVH est bloqué) ; restent reprojection, grille et dalles, après lecture d'un fichier (champ `niveau`, mer). Exigence ([D-21dec26-09:32-534](../../07-decisions.md#d-21dec26-09:32-534)) : dalles transparentes là où il n'y a pas de couverture (la carte s'en sert comme masque)

## Références

Citées dans le texte de l'action : D-21dec26-09:32-534, D-381.

## Objectif

Préparation des cartes de couverture de l'Arcep, service `couverture` à part sur la machine Oracle ([D-381](../../07-decisions.md#d-381)), métropole et tout l'outre-mer : téléchargement quand `last/` change, reprojection, grille par opérateur et par usage (Internet 4G, appels et SMS), dalles PNG ([étude § 8.1](../../etudes/couverture-reseau.md#81-préparation-des-données)).

## Critères d'acceptation

préparation lancée deux fois de suite, la seconde sans travail quand `last/` n'a pas changé ; grille et dalles des opérateurs de métropole et d'outre-mer produites, chaque zone dans sa projection ; durée et place disque notées ; niveau lu dans la grille identique à celui de « Mon réseau mobile » en dix points choisis (ville, campagne, montagne, côte, mer) ; mention de la source et du trimestre gardée avec les données ; aucune dépendance à GDAL dans l'image du serveur ; service ajouté à `server/compose.oracle.yaml`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

2026-12-22 : les dalles PNG ne sont plus préparées, le serveur 0.2.204 les dessine à la demande d'après les grilles ([D-22dec26-06:14-106](../../07-decisions.md#d-22dec26-06:14-106), `server/couverture_dalles.go`). Reste à préparer : les grilles. Le critère « dalles produites » ne s'applique plus.

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
