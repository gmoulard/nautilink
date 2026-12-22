# TODO-5.84 — Relecture du 2026-12-16 : **priorité haute** : la déclaration du SMS SOS de l'iPhone est refusée par le serveur (RG-SMS-12, application 0.6.11, TODO-5.68)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-44
- **Dépend de** : TODO-5.68

## Références

Citées dans le texte de l'action : D-350, RG-SMS-12.

## Objectif

Relecture du 2026-12-16 : **priorité haute** : la déclaration du SMS SOS de l'iPhone est refusée par le serveur ([RG-SMS-12](../../02-regles-metier.md#rg-sms-12), application 0.6.11, TODO-5.68).

## Critères d'acceptation

« Envoyer » touché sur iPhone : statut enregistré par le serveur et aucun second SMS SOS ; essai Flutter qui vérifie `rang` ; TS-SMS-14 sur un vrai iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté par un essai : l'application envoie le statut sans `rang` (`app/lib/reel/sms_navigation.dart`, SOS prérempli) ; `PUT /v1/alertes-sos/{id}/sms` répond 422 (« rang 1 ou 2 »). Le serveur croit donc le SMS non parti et l'envoie une seconde fois aux mêmes amis après 2 minutes. Correction : `'rang': 1`, celui que lit `smsSos` de `server/sms_serveur.go`.
- Fait (2026-12-16) : `'rang': 1` dans les statuts du SOS prérempli (`app/lib/reel/sms_navigation.dart`) ; essai Flutter « iPhone : « Envoyer » touché, SMS SOS déclarés avec le rang 1 » (`app/test/sms_test.dart`) ; application 0.6.12. Reste : TS-SMS-14 sur un vrai iPhone.
- Tranché le 2026-12-16 pour les SMS préremplis d'Android ([D-350](../../07-decisions.md#d-350)) : TODO-5.85.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
