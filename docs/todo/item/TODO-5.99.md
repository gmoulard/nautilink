# TODO-5.99 — Retirer le MMS de l'application mobile (D-388, RG-SMS-05) : case « Joindre la photo en MMS » des « Paramètres » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-80
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-388, DIF-39, DIF-41, RG-SMS-05.

## Objectif

Retirer le MMS de l'application mobile ([D-388](../../07-decisions.md#d-388), [RG-SMS-05](../../02-regles-metier.md#rg-sms-05)) : case « Joindre la photo en MMS » des « Paramètres », phrase sur le MMS de « settingsIphone », MMS prérempli et repli de `app/lib/reel/sms_navigation.dart`, canal `ouvrirMms` ; libellé du serveur « Joindre la photo au message (MMS) » ; champ `photoEnMms` de l'API laissé sans effet.

## Critères d'acceptation

`flutter analyze` et `flutter test` sans erreur ; photo envoyée par SMS avec son lien, sans MMS, sur un téléphone Android.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17) côté serveur : MMS interdits ; `photoEnMms` toujours rendu à faux et ignoré à la réception, case retirée de la page « Paramètres » du Web, nouveaux comptes décochés, migration 57 qui décoche tous les comptes. Reste : l'application mobile.
- Fait (2026-12-17), application 0.6.34 : case « Joindre la photo en MMS » retirée des « Paramètres » ; phrase sur le MMS retirée de « settingsIphone » (cinq langues) ; `photoEnMms` retiré de `ParametresGeneraux` (plus lu, plus renvoyé au serveur) ; `IssueSms.automatiqueEtMms`, `mms` et `mmsRemplace`, `copierPhoto`, paramètre `photo` de `SmsNavigation.ordinaire` et paramètre `image` de `CanalSms.ouvrirPrerempli` retirés : la photo part par SMS avec son lien (RG-SMS-05) ; canal `ouvrirMms`, `FileProvider` et son `fichiers.xml` retirés d'Android ; textes `photoAsMms`, `smsResultMms`, `smsResultMmsFailed` supprimés ; essais mis à jour (`sms_test.dart`, `compte_test.dart`, `parametres_nouveau_compte_test.dart`). Reste : le libellé « Joindre la photo au message (MMS) » de `server/langue_textes.go` (traduction qui n'est plus utilisée par aucun gabarit, à retirer avec une version du serveur) ; `flutter analyze` et `flutter test` non lancés (Flutter absent de l'environnement de l'agent) ; constat d'une photo envoyée par SMS avec son lien sur un téléphone Android.
- Rappel de l'utilisateur du 2026-12-18 (boîte de réception, [DIF-39](../../etudes/differences-web-iphone-android.md#dif-39)) : jamais de MMS, sur aucun support ; la ligne [DIF-41](../../etudes/differences-web-iphone-android.md#dif-41) de l'étude parle encore de « SMS ou MMS » sur Android, corrigée avec TODO-1.38.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
