# TODO-5.34 — Demande du 2026-12-03 (conversation) : sur l'écran de navigation en cours de l'application mobile, retirer le chronomètre « Depuis le dernier envoi position » et garder « Depuis le début »

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-39
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-229, RG-NAV-10, RG-PRM-07.

## Objectif

Demande du 2026-12-03 (conversation) : sur l'écran de navigation en cours de l'application mobile, retirer le chronomètre « Depuis le dernier envoi position » et garder « Depuis le début ». La phrase « Prochaine position automatique : hh:mm » devient « Dernier envoi hh:mm, prochain prévu hh:mm ».

## Critères d'acceptation

`D-nn` et règle de l'écran de navigation modifiée (01-cahier-des-charges, parcours) ; libellés français et anglais (`app_fr.arb`, `app_en.arb` : `sinceLastSend` retiré, `nextAutoPosition` remplacé) ; heures selon RG-PRM-07 ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Tranché le 2026-12-03 ([D-229](../../07-decisions.md#d-229)) : dernière position automatique ou manuelle ; avant la première, l'heure du début ; seulement une position reçue par le serveur (pas en file, pas les SMS). Règle modifiée : [RG-NAV-10](../../02-regles-metier.md#rg-nav-10) ; cahier des charges §5.4, parcours §3.2, architecture §5, TS-NAV-10 mis à jour.
- Fait (2026-12-03, application 0.5.23) : un seul chronomètre « Depuis le début » ; « Dernier envoi hh:mm, prochain prévu hh:mm » en heure locale (heure d'acquisition de la dernière position reçue par le serveur, retenue sur le téléphone, sinon l'heure du début), absente sans positions automatiques ; `sinceLastSend` retiré, `nextAutoPosition` remplacé par `lastAndNextPosition` (français et anglais) ; démonstration alignée (un chronomètre) ; essais Flutter (`navigation_reel_test.dart`, `navigation_reel_widget_test.dart`, `widget_test.dart`). Reste : écran regardé sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
