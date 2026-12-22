# TODO-5.30 — Réponse du 2026-12-02 (D-221, point 3, RG-NAV-04) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : TODO-5.26

## Références

Citées dans le texte de l'action : D-221, RG-NAV-04.

## Objectif

Réponse du 2026-12-02 ([D-221](../../07-decisions.md#d-221), point 3, [RG-NAV-04](../../02-regles-metier.md#rg-nav-04)) : choix de la destination sur une carte dans « Paramètres navigation » de l'application mobile.

## Critères d'acceptation

point choisi envoyé avec la destination (`destination.position`), point retiré possible ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : « Choisir sur la carte » sous la destination de « Paramètres navigation », même carte que l'écran de démarrage, point affiché et retirable (`lib/screens/navigation_reel.dart`) ; point gardé avec la navigation du téléphone (au démarrage, à la reprise, relu du serveur) et envoyé dans `destination.position`, texte et point ensemble ; rien n'est renvoyé si la destination ne change pas (`lib/reel/conduite.dart`, `lib/reel/depot_reel.dart`) ; essai Flutter (`navigation_reel_test.dart`) ; `flutter analyze` et `flutter test` sans erreur. Reste : écran regardé sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
