# TODO-5.29 — Réponse du 2026-12-02 (D-221, point 2, RG-NAV-42) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : TODO-5.26

## Références

Citées dans le texte de l'action : D-221, RG-NAV-42.

## Objectif

Réponse du 2026-12-02 ([D-221](../../07-decisions.md#d-221), point 2, [RG-NAV-42](../../02-regles-metier.md#rg-nav-42)) : événements « paramètres » relus du serveur et affichés dans le journal de bord de l'écran de navigation de l'application mobile.

## Critères d'acceptation

événements « paramètres » du serveur (initiaux et changements) dans le journal, à leur heure, à jour à la relecture ; hors connexion, journal du téléphone gardé ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : à chaque relecture d'une navigation en cours, `GET /v1/navigations/{id}/evenements` avec le curseur `depuis` gardé dans la navigation du téléphone ; événements « paramètres » rangés à leur heure dans le journal de bord, mis à jour ou retirés quand le serveur les modifie ou les supprime, sans doublon (`lib/reel/conduite.dart`, `lib/reel/depot_reel.dart`) ; affichés « Paramètres navigation » avec leur texte (`EvenementTile`) ; hors connexion, journal du téléphone gardé ; essai Flutter (`navigation_reel_test.dart`) ; `flutter analyze` et `flutter test` sans erreur. Reste : écran regardé sur un téléphone, avec le vrai serveur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
