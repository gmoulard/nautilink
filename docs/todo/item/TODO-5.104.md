# TODO-5.104 — « Modification » d'une navigation terminée sur l'iPhone et Android, comme la page du Web (DIF-57, RG-JRN-05) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-64
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : DIF-57, RG-COM-05, RG-JRN-05, RG-NAV-41.

## Objectif

« Modification » d'une navigation terminée sur l'iPhone et Android, comme la page du Web ([DIF-57](../../etudes/differences-web-iphone-android.md#dif-57), [RG-JRN-05](../../02-regles-metier.md#rg-jrn-05), [RG-NAV-41](../../02-regles-metier.md#rg-nav-41)) : textes, photos, notes vocales et informations complémentaires.

## Critères d'acceptation

chaque ajout envoyé au serveur et visible sur le Web ; hors connexion, gardé et envoyé au retour ([RG-COM-05](../../02-regles-metier.md#rg-com-05)) ; textes dans les cinq langues ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : écran « Modification » d'une navigation terminée, « Texte ou information », « Ajouter une photo » ou « Ajouter une note vocale » (1 minute au plus, un fichier par ajout comme le Web) ; l'ajout passe par la file d'attente (`/v1/synchronisation`) : sans Internet, « Ajout gardé sur le téléphone, envoyé au retour de la connexion. » ; textes dans les cinq langues ; essai `test/detail_reel_test.dart`. Reste à constater sur un téléphone, ajout visible sur le Web compris.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
