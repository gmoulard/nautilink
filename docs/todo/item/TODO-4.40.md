# TODO-4.40 — Demande du 2026-12-11 (conversation, D-313, RG-SMS-11 à RG-SMS-14) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-78
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-313, RG-SMS-11, RG-SMS-14.

## Objectif

Demande du 2026-12-11 (conversation, [D-313](../../07-decisions.md#d-313), [RG-SMS-11](../../02-regles-metier.md#rg-sms-11) à [RG-SMS-14](../../02-regles-metier.md#rg-sms-14)) : « ajouter l'interface avec les sms envoyer par API », « n'envoyer des sms que quand le telephone ne l'a pas fait » : SOS, alerte de retard, début et fin envoyés par le serveur par Octopush quand le téléphone ne les a pas déclarés ; suivi Web et administration.

## Critères d'acceptation

TS-SMS-13 à TS-SMS-16 ; `gofmt`, `go vet`, `go test` (avec PostgreSQL) ; compte Octopush ouvert, variables `NAUTILINK_OCTOPUSH_*` dans `.env` du Pi, expéditeur « NautiLink » accepté ; SMS SOS d'essai reçu sur un vrai téléphone depuis l'Application web ; accusé de réception visible dans l'administration ; mention « STOP » vérifiée avec Octopush pour un SMS d'alerte.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-11) : serveur 0.2.85, API 0.2.26 : `server/sms_serveur.go` (file `sms_serveur`, déclarations `sms_declares`, tâche de chaque minute, envoi `POST /sms-campaign/send` d'Octopush avec `request_id`, plafond, essais, accusés `POST /v1/octopush/livraison/{jeton}`), migration 36, `declareSms` au démarrage et dans l'alerte SOS, `PUT /v1/navigations/{id}/sms` (et `sms_navigation` de la synchronisation), `GET /v1/navigations/{id}/sms-serveur`, SMS de l'alerte de retard (`server/retard.go`), bloc « SMS envoyés par NautiLink » de la page de la navigation, page « SMS » de l'espace administrateur ; essais `TestSmsDuServeur`, `TestSmsServeurWebEtEchecs`, `TestTexteSmsSos` (PostgreSQL 16, réussis). Reste : compte Octopush et réglage du Pi ; essai réel ; application mobile (TODO-5.68).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
