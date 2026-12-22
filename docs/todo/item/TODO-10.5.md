# TODO-10.5 — « Mes amis en mer » sur iPhone et notifications push (RG-IOS-05, RG-IOS-06)

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-16
- **Dépend de** : TODO-6.2, TODO-10.1, TODO-1.20

## Références

Citées dans le texte de l'action : D-143, D-176, D-186, D-187, D-191, D-84, RG-AND-09, RG-IOS-05, RG-IOS-06, RG-PAR-08.

## Objectif

« Mes amis en mer » sur iPhone et notifications push (RG-IOS-05, RG-IOS-06).

## Critères d'acceptation

navigation suivie en direct avec la carte ; notification push d'un SOS reçue application fermée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : vue suiveur dans l'application, sur iPhone et aussi sur Android (D-143, RG-AND-09) : menu « Navigations suivies » : tableau de bord (en cours en haut, historique, filtres « Toutes », « Comme navigateur », « Comme suiveur ») ; page de la navigation en lecture seule : informations, navigateur, lieux, durée, distance, personnes à bord, carte OpenStreetMap et OpenSeaMap avec le tracé et la dernière position, fiche du bateau, suiveurs et contacts SOS (RG-PAR-08), alertes SOS, journal avec les photos et l'écoute des notes vocales (paquet `audioplayers`), relu toutes les 30 secondes avec `depuis` pendant une navigation en cours (`app/lib/reel/suivi.dart`, `app/lib/screens/suivi_reel.dart`, essais `app/test/suivi_reel_test.dart`). Reste : notifications push (identifiants APNs et FCM) ; export PDF (route `GET /v1/navigations/{id}/pdf` absente du serveur, TODO-6.4) ; essai sur un vrai iPhone.
- Fait (2026-11-26) : notifications push : serveur (`server/push.go`) : SOS, début, fin, photo, position en retard une seule fois jusqu'à la position suivante (D-84), préférences de chaque suiveur sauf le SOS, FCM pour Android et APNs pour l'iPhone, jeton périmé oublié, essai avec de faux FCM et APNs ; application : jeton remis au serveur, autorisation demandée à l'ouverture des navigations suivies, notification touchée qui ouvre la navigation (Android et iPhone, RG-AND-09), préférences par type dans « Paramètres » (`app/lib/reel/notifications.dart`). Reste : projet Firebase et clé APNs (`NAUTILINK_FCM_*`, `NAUTILINK_APNS_*`), capacité « Push Notifications » dans Xcode, essai sur de vrais téléphones.
- Fait (2026-11-28, D-191) : relu après les amis (D-176, D-186, D-187) : menu « Mes amis en mer », filtres « Comme navigateur » et « Mes amis en mer », liste « Amis » de la page de la navigation ; même écran sur iPhone et Android (essai `suivi_reel_test.dart` pour les deux) ; mode d'arrière-plan `remote-notification` dans `Info.plist`. Reste : notifications push sur iPhone : compte Apple Developer payant (un identifiant Apple gratuit ne permet pas les notifications push), clé APNs, capacité « Push Notifications » (droit `aps-environment`, déclaré dans `app/ios/Runner/Runner.entitlements` par TODO-10.9), projet Firebase et identifiants `NAUTILINK_FCM_*` donnés à la construction de l'IPA ; essai sur de vrais iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
