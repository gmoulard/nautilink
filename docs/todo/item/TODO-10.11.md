# TODO-10.11 — Retours d'Apple sur la version 0.5.7 (build 83), note du 2026-11-30 (boîte de réception) : ITMS-90683, clé `NSLocationAlwaysAndWhenInUseUsageDescription` manquante dans `Info.plist` …

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-28
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-54, RG-IOS-08.

## Objectif

Retours d'Apple sur la version 0.5.7 (build 83), note du 2026-11-30 (boîte de réception) : ITMS-90683, clé `NSLocationAlwaysAndWhenInUseUsageDescription` manquante dans `Info.plist` (exigée parce qu'un paquet cite l'API « Toujours », même si l'application ne la demande pas, RG-IOS-08, D-54) ; ITMS-90725 : à partir d'avril 2027, construire avec le SDK iOS 27 (Xcode 27).

## Critères d'acceptation

build suivant reçu dans App Store Connect sans l'avertissement ITMS-90683 ; job « ios » de `.github/workflows/AppIphoneIPA.yml` sur Xcode 27 avant avril 2027.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30) : clé `NSLocationAlwaysAndWhenInUseUsageDescription` ajoutée à `app/ios/Runner/Info.plist`, même texte que « Pendant l'utilisation » ; l'application ne demande toujours que « Pendant l'utilisation » (D-54). Reste : build suivant constaté sans l'avertissement ; passage à Xcode 27.
- Fait (2026-12-16) : job « ios » de `AppIphoneIPA.yml` sur la machine GitHub `xcode-27` (`macos-latest` n'a que Xcode 26). Reste : build reçu dans App Store Connect sans les avertissements.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
