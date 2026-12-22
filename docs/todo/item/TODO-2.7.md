# TODO-2.7 — File d'attente des envois et doublons (RG-GPS-04, RG-COM-05)

- **Section du TODO** : 1. Décisions
- **Lot** : LOT-6
- **Dépend de** : TODO-3.2

## Références

Citées dans le texte de l'action : D-110, RG-COM-05, RG-GPS-04, RG-NAV-05.

## Objectif

File d'attente des envois et doublons (RG-GPS-04, RG-COM-05).

## Critères d'acceptation

mécanisme écrit (identifiant unique par événement, ordre, renvoi) et essayé avec une coupure de 2 heures.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) : mécanisme écrit, en proposition, dans [08-architecture.md §5](../../08-architecture.md#5-file-dattente-et-doublons) (UUID par événement, numéro d'ordre, renvoi idempotent, priorités, sortie de la file) et porté par l'API (`PUT` rejouables, `POST /v1/synchronisation`) ; scénario TS-GPS-07 ajouté (TS-GPS-03 corrigé : fréquence de 5 minutes, impossible selon RG-NAV-05). Validé le 2026-11-25 (D-110, RG-COM-05). Reste : essai avec une coupure de 2 heures sur un vrai téléphone, possible seulement avec l'application et le serveur (TODO-5.3).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
