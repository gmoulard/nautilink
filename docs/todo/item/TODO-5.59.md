# TODO-5.59 — Demande du 2026-12-08 (conversation, D-283, RG-CPT-22) : accueil sans avertissements de compte

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-77
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-283, RG-CPT-22.

## Objectif

Demande du 2026-12-08 (conversation, [D-283](../../07-decisions.md#d-283), [RG-CPT-22](../../02-regles-metier.md#rg-cpt-22)) : accueil sans avertissements de compte.

## Critères d'acceptation

compte par défaut : ni bandeau « Compte sans mot de passe… » ni « Confirmez votre adresse e-mail () » sur l'accueil ; bandeau toujours dans « Paramètres » ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : application 0.5.57, `app/lib/screens/home.dart` ; essai `premier lancement…` de `app/test/compte_par_defaut_test.dart`, faux serveur rendu fidèle (compte par défaut non confirmé).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
