# TODO-5.64 — Demande du 2026-12-09 (capture, D-288, RG-CPT-22) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-77
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-288, RG-CPT-22.

## Objectif

Demande du 2026-12-09 (capture, [D-288](../../07-decisions.md#d-288), [RG-CPT-22](../../02-regles-metier.md#rg-cpt-22)) : « Créer un compte » renommé « Se connecter » dans le menu d'un compte sans mot de passe.

## Critères d'acceptation

menu ⋮ d'un compte par défaut avec « Se connecter », sans « Créer un compte » ni « Se déconnecter » ; l'entrée ouvre « Protéger mon compte » ; `flutter analyze`, `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-09) : application 0.5.60 (`app/lib/screens/home.dart`, essai dans `app/test/compte_par_defaut_test.dart`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
