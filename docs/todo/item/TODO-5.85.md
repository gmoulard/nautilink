# TODO-5.85 — Décision du 2026-12-16 (D-350, RG-SMS-03, RG-SMS-12) : sur Android sans la permission d'envoi …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-44
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-350, RG-SMS-03, RG-SMS-12.

## Objectif

Décision du 2026-12-16 ([D-350](../../07-decisions.md#d-350), [RG-SMS-03](../../02-regles-metier.md#rg-sms-03), [RG-SMS-12](../../02-regles-metier.md#rg-sms-12)) : sur Android sans la permission d'envoi, laisser au serveur les SMS de début et de fin qu'il a reçus.

## Critères d'acceptation

TS-SMS-19 sur un vrai téléphone Android sans la permission ; `flutter analyze` et `flutter test` réussis.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16) : champ `smsParServeur` de `GET /v1/navigations/{id}` (API 0.2.34, serveur 0.2.108, essai Go) ; `SmsNavigation.ordinaire` (`recu`), ligne de résultat « NautiLink l'envoie à vos amis dans une dizaine de minutes » en français et en anglais, essai Flutter écrit (`app/test/sms_test.dart`). Application 0.6.17. Reste : `flutter analyze` et `flutter test`, lancés par GitHub à la publication ; essai sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
