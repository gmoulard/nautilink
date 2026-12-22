# TODO-5.31 — Réponse du 2026-12-02 (D-221, point 4, D-215) : dans « Contacts » de l'application mobile, choix de la portée par deux boutons …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : TODO-5.23

## Références

Citées dans le texte de l'action : D-207, D-215, D-221.

## Objectif

Réponse du 2026-12-02 ([D-221](../../07-decisions.md#d-221), point 4, [D-215](../../07-decisions.md#d-215)) : dans « Contacts » de l'application mobile, choix de la portée par deux boutons (« Toutes mes navigations », une seule navigation).

## Critères d'acceptation

boutons aux couleurs du thème (D-207) ; choix de la navigation gardé pour une seule navigation ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : fenêtre « Ce que l'ami voit » de « Contacts » (`lib/screens/compte.dart`) : « Toutes mes navigations (présentes et futures, historique compris) » et « Une seule navigation » en deux boutons pleins, le menu de la navigation au-dessus du second, désactivé s'il n'y a aucune navigation à partager ; plus de boutons radio ni de « OK » ; essai Flutter (`compte_test.dart`) ; `flutter analyze` et `flutter test` sans erreur. Reste : écran regardé sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
