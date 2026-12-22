# TODO-5.106 — « Mes données » dans « Mon compte » de l'application (DIF-65, RG-DON-02) : « Exporter mes données » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-65
- **Dépend de** : TODO-1.40

## Références

Citées dans le texte de l'action : DIF-65, RG-DON-02.

## Objectif

« Mes données » dans « Mon compte » de l'application ([DIF-65](../../etudes/differences-web-iphone-android.md#dif-65), [RG-DON-02](../../02-regles-metier.md#rg-don-02)) : « Exporter mes données (JSON) » et « Exporter mes traces (GPX) », proposés au partage du téléphone.

## Critères d'acceptation

fichiers identiques à ceux du Web (TS-DON-02) ; sans réseau, message clair ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : rubrique « Mes données » sous « Mon compte » de « Paramètres » : « Exporter mes données (JSON) » (`GET /v1/compte/export.json`) et « Exporter mes traces (GPX) » (`GET /v1/compte/traces.gpx`), fichiers du serveur proposés au partage du téléphone ; sans réseau, « Pas de réseau : rien n'a été exporté. » ; textes dans les cinq langues ; essai `test/mon_compte_test.dart`. Reste : constater sur un téléphone que les fichiers sont ceux du Web.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
