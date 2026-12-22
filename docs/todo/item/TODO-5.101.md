# TODO-5.101 — Position refusée ou indisponible sur l'iPhone et Android, comme l'Application web (DIF-20, RG-AND-03) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-63
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : DIF-20, RG-AND-03.

## Objectif

Position refusée ou indisponible sur l'iPhone et Android, comme l'Application web ([DIF-20](../../etudes/differences-web-iphone-android.md#dif-20), [RG-AND-03](../../02-regles-metier.md#rg-and-03)) : l'envoi part sans position (le SOS prend la dernière position connue) et l'application dit la cause (localisation refusée pour l'application, localisation du système coupée, délai dépassé) ; règle de l'iPhone écrite par TODO-1.41.

## Critères d'acceptation

chaque cause affichée avec son texte, dans les cinq langues ; refus constaté sur un iPhone et sur un téléphone Android ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : `CauseSansPosition` (`lib/depot/depot.dart`) : localisation refusée pour l'application (ou position approximative seulement), localisation du système coupée, délai dépassé, relevée par `GpsTelephone` ; l'envoi part sans position et le résultat dit la cause (« Position », note, photo, note vocale, incident, début ; écran du SOS quand la « Position du SOS » manque, le SOS partant avec la dernière position connue, TODO-5.112) ; textes dans les cinq langues ; essai `test/navigation_reel_widget_test.dart`. Reste : refus constaté sur un iPhone et un téléphone Android.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
