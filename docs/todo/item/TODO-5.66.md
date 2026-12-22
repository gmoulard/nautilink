# TODO-5.66 — Demande du 2026-12-09 (conversation, D-293, RG-CPT-22) : « Se connecter » du menu d'un compte sans mot de passe mène à la connexion …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-83
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-293, RG-CPT-22.

## Objectif

Demande du 2026-12-09 (conversation, [D-293](../../07-decisions.md#d-293), [RG-CPT-22](../../02-regles-metier.md#rg-cpt-22)) : « Se connecter » du menu d'un compte sans mot de passe mène à la connexion, plus à « Protéger mon compte ».

## Critères d'acceptation

menu ⋮ d'un compte par défaut, « Se connecter » ouvre l'écran de connexion ; « Protéger mon compte » toujours ouvert par le bandeau de « Paramètres » ; `flutter analyze`, `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-09) : application 0.5.64 (`app/lib/screens/home.dart`, essai dans `app/test/compte_par_defaut_test.dart`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
