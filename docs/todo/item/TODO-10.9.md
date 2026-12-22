# TODO-10.9 — Version signée pour l'App Store (D-194) : identifiant iPhone `org.moulard.nautilink` ; job du workflow qui construit l'IPA signée …

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-16
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-194.

## Objectif

Version signée pour l'App Store ([D-194](../../07-decisions.md#d-194)) : identifiant iPhone `org.moulard.nautilink` ; job du workflow qui construit l'IPA signée (signature gérée par Apple avec une clé d'API App Store Connect) et l'envoie à App Store Connect, à partir de secrets du dépôt ; guide pas à pas pour l'utilisateur (App Store Connect, secrets, fiche, soumission) ; section `#iphone` du site prête à passer au lien de l'App Store.

## Critères d'acceptation

build reçu dans App Store Connect ; guide suivi par l'utilisateur ; IPA non signée toujours construite tant que l'application n'est pas acceptée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-28) : identifiant iPhone `org.moulard.nautilink` (`app/ios/Runner.xcodeproj/project.pbxproj`, tests `org.moulard.nautilink.RunnerTests`) et identifiant attendu par le serveur pour les achats et les notifications (`NAUTILINK_APPLE_BUNDLE`, serveur 0.2.3) ; Android inchangé ; droits `aps-environment` et `com.apple.developer.applesignin` dans `app/ios/Runner/Runner.entitlements` ; `ITSAppUsesNonExemptEncryption` à « non » dans `Info.plist` (HTTPS seulement, aucun chiffrement propre dans `app/lib`) ; application 0.5.5. Workflow « Site GitHub Pages », job « ios » : après l'IPA non signée (gardée et publiée), étape « App Store » : `flutter build ios --config-only`, archive et export `app-store-connect` par `xcodebuild` avec signature automatique gérée par Apple et la clé d'API App Store Connect, envoi par `xcrun altool --upload-app` ; build = numéro d'exécution, version de `pubspec.yaml` ; sautée sans échec sans les secrets `APPLE_TEAM_ID`, `APP_STORE_CONNECT_KEY_ID`, `APP_STORE_CONNECT_ISSUER_ID`, `APP_STORE_CONNECT_KEY_P8` (contenu du `.p8` en clair, base64 accepté) ; un échec n'empêche pas la publication du site. Guide [`etudes/app-store.md`](../../etudes/app-store.md) (identifiant et capacités, application, clé, secrets, envoi, fiche, confidentialité, achat intégré non consommable, relecture, risques de refus, questions). Site 0.0.7 : blocs « Télécharger dans l'App Store » de `site/index.html` montrés seulement quand `site/app-store.txt` donne l'adresse (aujourd'hui aucune : page inchangée). Reste : secrets posés par l'utilisateur et premier build constaté dans App Store Connect ; questions du guide (§ 10 : iPad, politique de confidentialité, compte de démonstration, rôle « Admin » de la clé, suppression du compte).
- Constaté (2026-11-28) : première version signée (0.5.7, build 83) envoyée à App Store Connect par l'[exécution n° 83](https://github.com/gmoulard/NautiLink/actions/runs/46194143420) (« UPLOAD SUCCEEDED », après le correctif `--no-codesign` et l'enregistrement d'un iPhone dans « Devices »). Avertissement d'Apple (90725) : à partir d'avril 2027, construire avec le SDK iOS 27 (Xcode 27). Reste : traitement par Apple, essai par TestFlight, fiche et soumission (TODO-10.7).
- Constaté (2026-12-06) : envoi bloqué depuis début décembre par la limite de certificats « Apple Development » (un créé à chaque exécution). Corrigé : archive sans signature, signature seulement à l'export (certificat de distribution géré par Apple), contrôle des droits de l'IPA. À constater sur la prochaine exécution.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
