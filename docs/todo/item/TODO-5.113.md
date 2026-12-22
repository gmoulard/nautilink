# TODO-5.113 — Lien vers la navigation dans les SMS de l'application, sur l'iPhone et Android (demande du 2026-12-18, TODO-1.38, RG-SMS-09) : SOS, début, position, note, photo …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-66
- **Dépend de** : TODO-1.38

## Références

Citées dans le texte de l'action : RG-SMS-09.

## Objectif

Lien vers la navigation dans les SMS de l'application, sur l'iPhone et Android (demande du 2026-12-18, TODO-1.38, [RG-SMS-09](../../02-regles-metier.md#rg-sms-09)) : SOS, début, position, note, photo, note vocale, incident, fin, avec le lien public de la navigation quand le téléphone le connaît.

## Critères d'acceptation

chaque SMS porte le lien ; SOS hors navigation : lien de la dernière navigation du bateau (TODO-1.38) ; démarrage hors connexion : lien de la page de la navigation ([RG-SMS-09](../../02-regles-metier.md#rg-sms-09)) ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : lien vers la navigation (« Suivre la navigation : … », lien public quand le téléphone le connaît, sinon la page avec connexion) dans les SMS de début, position, note, fin, et lien de l'élément pour photo, note vocale et incident ; SOS : lien dans le second SMS, hors navigation celui de la dernière navigation du bateau (`lienSos`), et dans le SMS « Position du SOS » ; essais `test/navigation_reel_widget_test.dart`. Reste : constater sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
