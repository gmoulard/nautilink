# TODO-5.68 — Demande du 2026-12-11 (D-313, RG-SMS-12) : l'application mobile déclare au serveur les SMS qu'elle a envoyés …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-83
- **Dépend de** : TODO-4.40

## Références

Citées dans le texte de l'action : D-313, RG-SMS-12.

## Objectif

Demande du 2026-12-11 ([D-313](../../07-decisions.md#d-313), [RG-SMS-12](../../02-regles-metier.md#rg-sms-12)) : l'application mobile déclare au serveur les SMS qu'elle a envoyés, pour que le serveur envoie seulement ceux qui ne sont pas partis : `declareSms: true` au démarrage et dans l'alerte SOS ; Android : statuts des SMS SOS (déjà envoyés) et `PUT /v1/navigations/{id}/sms` (ou `sms_navigation` de la file d'attente) pour le début et la fin acceptés par le réseau ; iPhone : résultat de la fenêtre de message (« Envoyer » touché ou annulé) déclaré pour le SOS, le début et la fin.

## Critères d'acceptation

TS-SMS-13 et TS-SMS-14 sur un vrai téléphone Android et un iPhone (aucun doublon quand le téléphone envoie ; SMS du serveur quand l'utilisateur iPhone annule la fenêtre) ; `flutter analyze`, `flutter test`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16) : application 0.6.11 : `declareSms: true` au démarrage et dans l'alerte SOS (`app/lib/reel/conduite.dart`) ; déclaration du début et de la fin par `SmsNavigation.declarerSms` (`app/lib/reel/sms_navigation.dart`) vers l'élément `sms_navigation` de la file (`FileAttente.smsNavigation`, `app/lib/reel/file_attente.dart`) ; iPhone : `CanalSms.envoiTouche()` (`app/lib/reel/sms.dart`) et méthode `fin` de la fenêtre de message (`app/ios/Runner/AppDelegate.swift`), SOS déclarés par les statuts SMS ; essais dans `app/test/sms_test.dart`. `flutter analyze` et `flutter test` pas lancés (Flutter absent du poste).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
