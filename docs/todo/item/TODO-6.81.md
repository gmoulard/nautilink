# TODO-6.81 — Notifications push sur l'Application web (DIF-47, RG-IOS-06, RG-AND-08) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-59
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : DIF-47, RG-AND-08, RG-IOS-06.

## Objectif

Notifications push sur l'Application web ([DIF-47](../../etudes/differences-web-iphone-android.md#dif-47), [RG-IOS-06](../../02-regles-metier.md#rg-ios-06), [RG-AND-08](../../02-regles-metier.md#rg-and-08)) : notifications du navigateur Internet (Web Push, service worker) pour l'ami : SOS, début et fin, nouvelle photo, alerte de retard et sa fin ; chaque type désactivable, sauf le SOS et l'alerte de retard.

## Critères d'acceptation

autorisation demandée au moment où elle sert ; notification reçue page fermée sur Chrome (ordinateur et Android) et sur un iPhone avec l'Application web ajoutée à l'écran d'accueil (limite d'iOS dite dans la règle) ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `server/webpush.go` (chiffrement aes128gcm RFC 8291, VAPID RFC 8292, sans bibliothèque ajoutée), clé par `NAUTILINK_VAPID_PRIVEE` et `NAUTILINK_VAPID_SUJET` (`server/README.md`), table `abonnements_web_push` (migration 62), abonnements joints aux téléphones dans `telephonesANotifier` et `notifierUtilisateur` (mêmes types et préférences, SOS et alerte de retard non désactivables), abonnement périmé (404, 410) oublié ; `sw.js` à la racine de l'Application web, `static/push.js` et bloc « Activer les notifications » de « Mon compte » (autorisation demandée au clic, limite d'iOS dite) ; textes dans les cinq langues ; RG-IOS-06 complétée. Constaté : `TestWebPushChiffrement` et `TestNotificationsWebPush` (notification de début déchiffrée, lien vers la navigation, abonnement retiré oublié) réussis avec PostgreSQL jetable local. Reste : clé VAPID posée sur le serveur déployé ; notification reçue page fermée sur Chrome (ordinateur, Android) et sur un iPhone avec l'Application web à l'écran d'accueil.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
