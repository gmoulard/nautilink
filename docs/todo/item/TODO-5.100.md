# TODO-5.100 — Choisir la position sur une carte quand elle manque, sur l'iPhone et Android, comme l'Application web (DIF-21) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-63
- **Dépend de** : TODO-1.41, TODO-4.68

## Références

Citées dans le texte de l'action : D-212, DIF-21, RG-WEB-05.

## Objectif

Choisir la position sur une carte quand elle manque, sur l'iPhone et Android, comme l'Application web ([DIF-21](../../etudes/differences-web-iphone-android.md#dif-21), [RG-WEB-05](../../02-regles-metier.md#rg-web-05), [D-212](../../07-decisions.md#d-212)) : « Position », début de la navigation, SOS et incident ; position marquée « choisie sur la carte » ; pour un SOS, second e-mail « Position du SOS » (TODO-4.68).

## Critères d'acceptation

carte proposée quand le GPS ne donne pas de position ; position envoyée marquée « choisie sur la carte » dans le journal et les alertes ; mode nuit ; textes dans les cinq langues ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un téléphone Android et un iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : sans position du GPS, « Position », le début de la navigation et l'incident proposent la carte (`PositionCarteScreen`, `choisirPositionSurCarte`, cause affichée) ; la position choisie part avec `choisieSurCarte` (`PositionGps`), comme position manuelle pour « Position » et l'incident, comme position du début au démarrage ; journal du téléphone : « (choisie sur la carte) » ; textes dans les cinq langues ; essai `test/navigation_reel_widget_test.dart`. Fait (SOS, 2026-12-18, application 0.6.46) : serveur : `PUT /v1/alertes-sos/{alerteId}/position` avec `choisieSurCarte` vrai passe par `positionChoisieSos` (dernière position connue marquée « choisie sur la carte », position manuelle au journal avec l'origine du téléphone, second e-mail « Position du SOS », notification push, SMS du serveur ; 409 si l'alerte a déjà sa position actuelle), `openapi.yaml` à jour, essai `TestPositionChoisieSosMobile` réussi avec PostgreSQL jetable ; application : sans position du GPS après l'alerte, l'écran du SOS ouvre la carte (bouton « Choisir la position du SOS sur la carte » pour y revenir), envoie la position marquée et, sur Android, le SMS « Position du SOS » avec « (choisie sur la carte) » ; textes dans les cinq langues ; essai `test/navigation_reel_test.dart`. Reste : mode nuit à regarder et constat sur un téléphone Android et un iPhone (journal, alertes, second e-mail).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
