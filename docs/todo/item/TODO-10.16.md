# TODO-10.16 — iPhone : viser l'autorisation « Toujours » et la relance par le système après un redémarrage du téléphone ou une fermeture, avec la notification qui invite à rouvrir l'application …

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-70
- **Dépend de** : TODO-10.2

## Références

Citées dans le texte de l'action : D-21dec26-12:33-725, D-455, DIF-24, RG-IOS-08, RG-NAV-12.

## Objectif

iPhone : viser l'autorisation « Toujours » et la relance par le système après un redémarrage du téléphone ou une fermeture, avec la notification qui invite à rouvrir l'application ([D-455](../../07-decisions.md#d-455), [RG-IOS-08](../../02-regles-metier.md#rg-ios-08), [RG-NAV-12](../../02-regles-metier.md#rg-nav-12), [DIF-24](../../etudes/differences-web-iphone-android.md#dif-24)).

## Critères d'acceptation

suivi des changements de position importants (500 mètres environ) qui relance l'application après une fermeture par balayage, un redémarrage et une terminaison par le système ; notification qui invite à rouvrir ; refus de « Toujours » sans blocage ; texte et commentaire de `NSLocationAlwaysAndWhenInUseUsageDescription` dans `app/ios/Runner/Info.plist` ; usage « Toujours » déclaré dans les notes de relecture de l'App Store ([guide](../../etudes/app-store.md)) ; essai TS-IOS-12 ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un iPhone réel.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Question sur « Toujours » tranchée le 2026-12-21 ([D-21dec26-12:33-725](../../07-decisions.md#d-21dec26-12:33-725)) : demande au premier « Démarrer navigation » réussi, refus sans blocage, texte de la notification ; reste la faisabilité à constater sur un iPhone réel.
- Fait (2026-12-21, application 0.6.76, sans iPhone ni Xcode) : `RepriseNavigation` dans `app/ios/Runner/AppDelegate.swift` (canal `fr.nautilink/reprise`) : suivi des changements de position importants pendant une navigation avec « Toujours », notification « Navigation en cours : rouvrez NautiLink pour continuer à envoyer vos positions. » quand iOS relance l'application (`launchOptions[.location]`) avec `flutter.navigation_en_cours`, suivi repris au lancement, demande des notifications puis de « Toujours » ; Dart : `app/lib/reel/reprise_iphone.dart`, `proposerToujours` (une phrase, puis la fenêtre d'iOS, une seule fois) après le premier « Démarrer navigation » réussi, `ReglageToujours` dans « Paramètres » (« Ouvrir les réglages »), textes des 5 langues ; `Info.plist` (texte de « Toujours ») ; notes de relecture de l'App Store ([guide](../../etudes/app-store.md) § 6.8). Constaté : `test/reprise_iphone_test.dart` (suivi au début et à la fin avec les textes, demande unique, ligne de « Paramètres »), `flutter analyze` et `flutter test` réussis ; Swift : seulement `swiftc -parse` (pas de Xcode : compilé par `AppIphoneIPA.yml` après l'envoi). Reste : compilation par la CI ; essai TS-IOS-12 sur un iPhone réel (fermeture par balayage, redémarrage, terminaison par le système, délai de la relance à la voile).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
