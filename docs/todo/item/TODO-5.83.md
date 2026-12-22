# TODO-5.83 — Relecture du 2026-12-16 : textes et réglages morts

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-45
- **Dépend de** : aucune

## Objectif

Relecture du 2026-12-16 : textes et réglages morts.

## Critères d'acceptation

clés et textes inutilisés retirés, ou branchés ; `flutter analyze`, `flutter test`, `go test`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- 18 clés jamais utilisées de `app/lib/l10n/` : `aromeLink`, `aromeNote`, `followNoVoyage`, `followUpdated`, `followWebPage`, `homeFreeLeft`, `iphoneNoSmsInvite`, `languagePhone`, `limitReached`, `noBoatYet`, `noFriendChecked`, `noSosContact`, `onlineOnly`, `phoneRequired`, `smsAutoOffNotice`, `smsNotYet`, `sosPositionCurrent`, `weatherLink` ; 3 textes de `server/langue_textes.go` : « Écrivez un message. », « À choisir », « Supprimer ce contact ? ».
- Fait (2026-12-16) : les 18 clés retirées des `.arb` français et anglais et des fichiers générés (`app_localizations*.dart`), après vérification qu'aucune n'est lue par `app/lib` ni `app/test` ; les 3 textes de `server/langue_textes.go` retirés (aucun gabarit ni code ne les emploie ; « Écrivez un message ou ajoutez une photo. » du forum gardé). Application 0.6.14, serveur 0.2.105. `flutter analyze`, `flutter test` et `go test` par la CI.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
