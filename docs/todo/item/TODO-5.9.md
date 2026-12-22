# TODO-5.9 — Demande du 2026-11-26 : envoyer les heures en UTC et en heure locale dans ce qui part vers les amis (SMS, MMS, e-mails, notifications push ; aujourd'hui : heure locale du téléphone dans les SMS) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-75
- **Dépend de** : décision sur le format, les messages concernés et le fuseau de l'heure locale (celui du téléphone du navigateur ?), à poser en question puis à écrire dans les règles métier

## Références

Citées dans le texte de l'action : D-146, RG-PRM-07, RG-SOS-17.

## Objectif

Demande du 2026-11-26 : envoyer les heures en UTC et en heure locale dans ce qui part vers les amis (SMS, MMS, e-mails, notifications push ; aujourd'hui : heure locale du téléphone dans les SMS, UTC seule dans l'e-mail SOS, RG-SOS-17).

## Critères d'acceptation

chaque heure envoyée apparaît en UTC et en heure locale, au format décidé, dans les SMS (SOS compris), les e-mails et les notifications push ; essais de l'application et du serveur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : décision D-146, règle RG-PRM-07 (« 14:32 (13:32 UTC) », date locale en tête dans les e-mails ; fuseau du téléphone du navigateur, lu dans le décalage RFC 3339 des heures envoyées, gardé par le serveur), scénarios TS-PRM-07 à TS-PRM-09. Application : `heureEnvoyee` dans les SMS et MMS ordinaires et les SMS SOS (`app/lib/reel/sms_navigation.dart`, `app/lib/screens/navigation_reel.dart`, texte `timeWithUtc`), essai dans `app/test/sms_test.dart`. Serveur : colonne `decalage_minutes` (navigations, alertes SOS, migration 9), heures doubles dans l'e-mail SOS, l'e-mail de début et toutes les notifications push, qui donnent désormais l'heure de l'événement (`server/sos.go`, `server/push.go`), essais `server/heures_test.go` et `TestNotificationsPush`. Reste : constater les messages reçus sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
