# TODO-2.3 — Autorisations Android et versions visées (RG-AND-01 à RG-AND-07)

- **Section du TODO** : 1. Décisions
- **Lot** : LOT-4
- **Dépend de** : TODO-2.1, TODO-2.2

## Références

Citées dans le texte de l'action : D-80, D-81, D-89, RG-AND-01, RG-AND-03, RG-AND-04, RG-AND-05, RG-AND-06, RG-AND-07, RG-IOS-09.

## Objectif

Autorisations Android et versions visées (RG-AND-01 à RG-AND-07).

## Critères d'acceptation

liste des autorisations (localisation en arrière-plan, SMS, appareil photo, micro, notifications), version minimale d'Android choisie, parcours de demande des autorisations dessiné.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) : [étude documentaire](../../etudes/autorisations-android.md) : 12 autorisations avec versions d'Android et règles Google Play, version visée API 36, version minimale proposée (Android 8.0), parcours de demande en Mermaid (propositions tranchées). Tranché le 2026-11-25 (D-80) : Android 8.0 au minimum, autorisations demandées au moment où elles servent et redemandées à chaque besoin, localisation refusée : navigation sans positions (RG-AND-01 à RG-AND-03). Tranché aussi (D-81) : SMS refusé, réveil par minuterie (RG-AND-04, RG-AND-05). Tranché aussi (D-89) : appareil photo du téléphone sans CAMERA, SIM choisie dans les réglages, iOS minimal par défaut de Flutter 3.47.9 (RG-AND-06, RG-AND-07, RG-IOS-09). Reste : relire les pages Google Play (inaccessibles lors de la rédaction) ; essai du parcours sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
