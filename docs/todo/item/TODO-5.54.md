# TODO-5.54 — Demande du 2026-12-07 (conversation, D-254, RG-NAV-34) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-76
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-254, RG-NAV-34.

## Objectif

Demande du 2026-12-07 (conversation, [D-254](../../07-decisions.md#d-254), [RG-NAV-34](../../02-regles-metier.md#rg-nav-34)) : menu déroulant des bateaux dans « Démarrer navigation » dès que le compte a plusieurs bateaux.

## Critères d'acceptation

tous les bateaux du compte proposés, ceux du téléphone en premier ; un seul bateau : pas de choix ; essais Flutter.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07, application 0.5.46) : `bateauxPourDemarrer` (`depot_reel.dart`), clé `start-boat` (`navigation_reel.dart`) ; essai `navigation_reel_widget_test.dart`, scénario TS-NAV-02. Reste : constaté sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
