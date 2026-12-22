# TODO-5.118 — Petite carte d'une navigation sans boutons ni légende, plein écran au toucher avec boutons, légende et « Retour » (demande du 2026-12-18, D-422) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-80
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-422, RG-NAV-66.

## Objectif

Petite carte d'une navigation sans boutons ni légende, plein écran au toucher avec boutons, légende et « Retour » (demande du 2026-12-18, [D-422](../../07-decisions.md#d-422), [RG-NAV-66](../../02-regles-metier.md#rg-nav-66)) ;

## Critères d'acceptation

dans « Log de nav », la carte n'est plus recouverte ; en plein écran, « Couverture » et « Ma position » marchent ; `flutter analyze` et `flutter test` sans erreur ;

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18, application 0.6.49) : `CarteSuivi(reduite: true)` (`lib/screens/suivi_reel.dart`), aux trois petites cartes ; essai dans `test/couverture_carte_test.dart`. Reste à constater sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
