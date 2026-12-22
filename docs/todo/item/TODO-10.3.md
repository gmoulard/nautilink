# TODO-10.3 — Navigateur sur iPhone, sans SMS : accueil, démarrage, positions, NOTE, Photo, Vocal, fin, contacts, paramètres (RG-IOS-01, RG-IOS-02, RG-IOS-04)

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-16
- **Dépend de** : TODO-5.1 à TODO-5.7, TODO-10.2

## Références

Citées dans le texte de l'action : D-176, D-177, D-178, D-184, D-186, D-187, D-190, D-191, D-54, D-58, RG-IOS-01, RG-IOS-02, RG-IOS-04, RG-IOS-08, RG-IOS-09, RG-IOS-10.

## Objectif

Navigateur sur iPhone, sans SMS : accueil, démarrage, positions, NOTE, Photo, Vocal, fin, contacts, paramètres (RG-IOS-01, RG-IOS-02, RG-IOS-04).

## Critères d'acceptation

mêmes essais que l'application Android sur un vrai iPhone ; aucun SMS envoyé ; avertissement de démarrage avec la liste des amis sans e-mail.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : même code que l'application Android (D-58) ; positions en arrière-plan (`UIBackgroundModes` `location`, `AppleSettings` : pause automatique désactivée, indicateur bleu, RG-IOS-08) ; aucun SMS ni demande de permission SMS sur iPhone (RG-IOS-02) ; avertissement de l'écran de démarrage : SOS par Internet seulement, réglages SMS sans effet, amis sans e-mail (RG-IOS-04) ; essai `navigation_reel_widget_test.dart` (« iPhone »).
- Fait (2026-11-28, D-191) : relu après les amis (D-176, D-186, D-187), rejoindre une navigation (D-177, D-184), le look (D-178) et le récapitulatif (D-190) : même code commun, sans SMS sur iPhone (pas de colonne « SMS » parmi les personnes alertées, invitation par lien, réglages SMS sans effet, RG-IOS-10). `app/ios/Runner/Info.plist` à jour : nom « NautiLink », langues fr et en, localisation « Pendant l'utilisation » seulement (RG-IOS-08, D-54), appareil photo, photothèque (exigée par `image_picker`), micro, modes d'arrière-plan `location` et `remote-notification` ; iOS 15.0 minimum, valeur par défaut de Flutter 3.47.9 (RG-IOS-09) et minimum des paquets Firebase et Google ; paquets par Swift Package Manager (pas de Podfile) ; icône NautiLink. Essais « iPhone » : avertissement de démarrage avec les amis sans e-mail, pas de colonne « SMS », rejoindre une navigation sans SMS. Reste : première construction de l'IPA sur macOS par le workflow (TODO-10.8) et essais sur de vrais iPhone (positions écran éteint, NOTE, Photo, Vocal, fin, récapitulatif) ; à voir dans `navigation_reel.dart` (réservé au LOT-24 pendant ce lot) : l'avertissement compte comme « sans e-mail » un ami qui a un compte sans adresse sur sa fiche, alors que sa case « E-mail » est possible (notifications).
- Fait (2026-12-18) : `server/compose.oracle.yaml` transmet `NAUTILINK_FCM_COMPTE`, `NAUTILINK_APNS_*`, `NAUTILINK_APP_STORE_*` et `NAUTILINK_GOOGLE_PLAY_COMPTE` au serveur ; fichiers dans `secrets/` de la machine (`apns.p8`, `fcm.json`, `app-store.p8`, `google-play.json`), chemins `/run/secrets/…` dans `.env`. Clé APNs posée le 2026-12-18 (clé `MM7X9J766A`, la même que « Continuer avec Apple »). Workflows « AppAndroidAPK » et « AppIphoneIPA » : identifiants Firebase passés à la construction depuis les variables du dépôt `NAUTILINK_FCM_*` (`app/README.md`). Reste : projet Firebase, variables du dépôt, `secrets/fcm.json` sur la machine Oracle, clé de l'App Store Server API ; notification reçue sur de vrais téléphones.
- Fait (2026-11-28) : avertissement de démarrage sur iPhone : un ami avec un compte n'est plus compté « sans e-mail » (même test que la case « E-mail ») ; fond des cartes d'alerte lisible en thème sombre (`app/lib/screens/navigation_reel.dart`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
