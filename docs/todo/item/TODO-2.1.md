# TODO-2.1 — **À faire en premier.** Envoi de SMS par une application Android publiée sur Google Play (Q-12, RG-COM-01)

- **Section du TODO** : 1. Décisions
- **Lot** : LOT-4
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-48, D-82, D-91, Q-12, RG-COM-01.

## Objectif

**À faire en premier.** Envoi de SMS par une application Android publiée sur Google Play ([Q-12](../../06-questions-ouvertes.md#q-12), RG-COM-01). Tout le circuit SMS en dépend, SOS compris.

## Critères d'acceptation

règles actuelles de Google Play sur la permission SMS lues et citées ; voie retenue par l'utilisateur (exception demandée, application SMS préremplie, distribution hors Play Store…) et écrite dans les règles métier.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait : [étude documentaire](../../etudes/sms-mms-android.md) (règles Google Play, voies A à D, API `SmsManager`). Reste : relire en entier les pages d'aide Google Play (inaccessibles lors de la rédaction) ; choix de la voie par l'utilisateur, puis règles métier et `D-nn`.
- Tranché le 2026-11-24 (D-48) : exception « urgence » pour les SMS SOS, SMS ordinaires préremplis. Reste : vérifier l'exception sur la page officielle de Google Play.
- Tranché le 2026-11-25 (D-82) : SMS de positions automatiques envoyés automatiquement ; la demande de permission à Google Play doit couvrir ce cas ; risque de refus accepté (sans permission : positions au serveur seulement, D-91).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
