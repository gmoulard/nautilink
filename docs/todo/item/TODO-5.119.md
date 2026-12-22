# TODO-5.119 — Secret du téléphone (note de sécurité du 2026-12-18, privée, constat NL-04) : tiré au premier lancement, gardé dans le Keystore ou le trousseau, envoyé à l'enregistrement du téléphone …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-67
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-429.

## Objectif

Secret du téléphone (note de sécurité du 2026-12-18, privée, constat NL-04) : tiré au premier lancement, gardé dans le Keystore ou le trousseau, envoyé à l'enregistrement du téléphone (`PUT /v1/appareils/{id}`).

## Critères d'acceptation

secret envoyé par l'iPhone et Android ; jamais affiché ni journalisé ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-18 : `secretAppareil` (32 octets aléatoires, `CoffreTelephone` de `app/lib/reel/stockage_session.dart`) envoyé dans `PUT /v1/appareils/{id}` ; `flutter analyze` et `flutter test` sans erreur. Reste : constat sur un vrai téléphone Android et un iPhone ; exigé par le serveur pour la reprise par un autre compte ([D-429](../../07-decisions.md#d-429)).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
