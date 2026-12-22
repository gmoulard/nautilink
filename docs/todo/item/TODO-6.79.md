# TODO-6.79 — Demande de l'utilisateur du 2026-12-17 (D-409, RG-PRM-12) : plus de choix de la fréquence par défaut dans « Paramètres » …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-86
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-409, RG-PRM-12.

## Objectif

Demande de l'utilisateur du 2026-12-17 ([D-409](../../07-decisions.md#d-409), [RG-PRM-12](../../02-regles-metier.md#rg-prm-12)) : plus de choix de la fréquence par défaut dans « Paramètres », 5 minutes pour tous (migration 60 du serveur). Reste : `go test`, `flutter analyze`, `flutter test`.

## Critères d'acceptation

source choisie et tracée en `D-nn` ; état de la mer visible sur l'écran de navigation mobile et le Web (mêmes boutons, mêmes endroits) ; règles et essais à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17, serveur 0.2.130, application 0.6.30) : hauteur significative des vagues (GRIB2 10.0.3) lue dans `server/meteo_fichier.go` et `app/lib/reel/grib2.dart`, ligne « Vagues prévues (GRIB) : 1,5 m » sous le vent prévu (`server/web/navigation.html`, `app/lib/screens/fichiers_meteo.dart`), cinq langues ; essai Go `TestVentFichier` réussi. Reste : `flutter analyze` et `flutter test` (Flutter non installé dans cette session), essai avec un vrai fichier MFWAM/AROME.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
