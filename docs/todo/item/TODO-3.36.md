# TODO-3.36 — Relecture du 2026-12-17 : écarts Web / iPhone / Android et incohérences relevées

- **Section du TODO** : 3. Préparation du développement
- **Lot** : LOT-73
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-410, DIF-01, DIF-77, RG-AND-01, RG-CPT-14.

## Objectif

Relecture du 2026-12-17 : écarts Web / iPhone / Android et incohérences relevées.

## Critères d'acceptation

une étude donne les différences entre l'Application web, l'application iPhone et l'application Android, chacune sous un numéro `DIF-nn` ; les écarts entre documents trouvés en la préparant sont corrigés ; le code suit les règles corrigées.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17, [D-410](../../07-decisions.md#d-410)) : étude [`differences-web-iphone-android.md`](../../etudes/differences-web-iphone-android.md) (77 différences, `DIF-01` à `DIF-77`) ; libellé « Position » et « Vitesse & cap », menu de l'Application web, fréquence des positions du Web, photo et note vocale du Web, assistance, ajouts après la navigation, fichiers météo et case « SMS » du Web corrigés dans les règles, le cahier des charges, le glossaire, le parcours, l'architecture, les scénarios, les études et le `README` du serveur ; `minSdk` d'Android fixé à 26 ([RG-AND-01](../../02-regles-metier.md#rg-and-01), application 0.6.40) ; « Supprimer mon compte » proposé à un compte par défaut sur l'Application web ([RG-CPT-14](../../02-regles-metier.md#rg-cpt-14), serveur 0.2.145, essai `TestRenduSuppressionCompteParDefaut`).
- Reste : `flutter analyze` et `flutter test` n'ont pas été lancés (Flutter absent de la session), ni les essais du serveur qui demandent PostgreSQL (`NAUTILINK_BASE_TEST`) ; à constater : l'APK 0.6.40 s'installe sur Android 8.0 (API 26) ; cinq points ouverts (étude, § 5.2) à poser comme questions si l'utilisateur veut les trancher.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
