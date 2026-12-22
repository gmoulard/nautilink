# TODO-5.23 — Demande du 2026-12-02 (boîte de réception, D-215, points 2 et 3, RG-NAV-27) : écran de démarrage …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-207, D-215, D-217, RG-NAV-05, RG-NAV-27.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-215](../../07-decisions.md#d-215), points 2 et 3, [RG-NAV-27](../../02-regles-metier.md#rg-nav-27)) : écran de démarrage : « Personnes à bord » en menu déroulant de 1 à 100 ([D-217](../../07-decisions.md#d-217), qui remplace le 1 à 20), « Fréquence d'envoi automatique » en menu déroulant des 11 valeurs de RG-NAV-05 ; ajout d'un ami : « Cette navigation seulement » et « Toutes mes navigations » en deux boutons.

## Critères d'acceptation

valeurs préremplies comme avant (RG-NAV-27, RG-NAV-05) ; boutons de portée aux couleurs de la palette unique (D-207) ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écrans regardés sur un téléphone, étiquettes lisibles (TODO-5.21).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : écran de démarrage (`lib/screens/navigation_reel.dart`) : « Personnes à bord » en menu déroulant de 1 à 100, prérempli avec la valeur de la navigation précédente (plafonnée à 100) ; « Fréquence d'envoi automatique » était déjà un menu déroulant des 11 valeurs, prérempli par les paramètres généraux ; « Ajouter une personne » : « Cette navigation seulement » et « Toutes mes navigations » en deux boutons pleins aux couleurs du thème ; TS-NAV-30 ; essai Flutter ; `flutter analyze` et `flutter test` sans erreur. Le choix de la portée de « Contacts » (« Toutes mes navigations » ou « Une seule navigation » avec le choix de la navigation, `lib/screens/compte.dart`) n'a pas changé. Reste : écrans regardés sur un téléphone, étiquettes lisibles (TODO-5.21).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
