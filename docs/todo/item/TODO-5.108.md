# TODO-5.108 — « Forum » et « Notez NautiLink » dans « Paramètres » de l'application (DIF-76, RG-WEB-17) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-65
- **Dépend de** : TODO-1.40

## Références

Citées dans le texte de l'action : D-416, DIF-76, RG-WEB-17.

## Objectif

« Forum » et « Notez NautiLink » dans « Paramètres » de l'application ([DIF-76](../../etudes/differences-web-iphone-android.md#dif-76), [RG-WEB-17](../../02-regles-metier.md#rg-web-17)) : ils ouvrent le forum de l'Application web dans le navigateur Internet du téléphone, comme « Couverture réseau ».

## Critères d'acceptation

entrées visibles dans « Paramètres » sur l'iPhone et Android ; page du forum ouverte dans le navigateur Internet du téléphone ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : « Forum » et « Notez NautiLink » dans « Paramètres », après « Corbeille » ([D-416](../../07-decisions.md#d-416)), ouvrent `/forum` (et `/forum#note`) de l'Application web dans le navigateur Internet du téléphone, comme « Couverture réseau » ; textes dans les cinq langues ; essai `test/mon_compte_test.dart`. Reste : constater sur l'iPhone et Android que la page du forum s'ouvre.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
