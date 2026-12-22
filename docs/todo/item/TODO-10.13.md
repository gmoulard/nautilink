# TODO-10.13 — SOS sans Internet sur l'iPhone, comme sur Android (DIF-51, RG-IOS-03) …

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-66
- **Dépend de** : TODO-1.38

## Références

Citées dans le texte de l'action : DIF-51, RG-COM-01, RG-IOS-03.

## Objectif

SOS sans Internet sur l'iPhone, comme sur Android ([DIF-51](../../etudes/differences-web-iphone-android.md#dif-51), [RG-IOS-03](../../02-regles-metier.md#rg-ios-03), [RG-COM-01](../../02-regles-metier.md#rg-com-01)) : le SMS SOS prérempli s'ouvre tout de suite, sans attendre Internet (circuit SMS indépendant) ; l'alerte au serveur part de la file d'attente au retour de la connexion.

## Critères d'acceptation

données mobiles et Wi-Fi coupés, réseau mobile gardé : SOS, fenêtre de message préremplie ouverte tout de suite ; alerte au serveur envoyée au retour de la connexion ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : le SOS n'attend plus le GPS (TODO-5.112) et la fenêtre de message préremplie s'ouvre pendant l'envoi de l'alerte, sans l'attendre (`_lancer`, circuits indépendants) ; sans Internet, l'alerte reste dans la file d'attente et part au retour de la connexion, l'écran le dit (« iosSosOffline ») ; essai `test/navigation_reel_widget_test.dart` (SMS prérempli ouvert hors connexion, alerte envoyée au retour). Reste : constater sur un iPhone, données mobiles et Wi-Fi coupés.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
