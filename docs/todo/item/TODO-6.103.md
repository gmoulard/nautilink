# TODO-6.103 — Cache des fonds de carte de l'application mobile sans limite de temps, taille maximale dans « Paramètres » (500 Mo par défaut, 5 langues) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-87
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-445, RG-PRM-13.

## Objectif

Cache des fonds de carte de l'application mobile sans limite de temps, taille maximale dans « Paramètres » (500 Mo par défaut, 5 langues), préchargement à 15 milles autour de la position actuelle au démarrage, zooms 8 à 14 (demande de l'utilisateur du 2026-12-18, [D-445](../../07-decisions.md#d-445), [RG-PRM-13](../../02-regles-metier.md#rg-prm-13)). Fait (2026-12-18) : `tuiles_prechargement.dart`, `suivi_reel.dart`, `compte.dart`, `depot_reel.dart` ; `flutter test` (`tuiles_prechargement_test.dart`) passé.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Reste : constater sur un vrai téléphone (carte sans réseau, durée du préchargement, réglage appliqué au redémarrage).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
