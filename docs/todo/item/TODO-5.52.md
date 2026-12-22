# TODO-5.52 — Demande du 2026-12-07 (conversation, D-252, RG-CPT-15, RG-BAT-06) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-76
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-252, RG-BAT-06, RG-CPT-15.

## Objectif

Demande du 2026-12-07 (conversation, [D-252](../../07-decisions.md#d-252), [RG-CPT-15](../../02-regles-metier.md#rg-cpt-15), [RG-BAT-06](../../02-regles-metier.md#rg-bat-06)) : « Mon compte » fusionné dans « Paramètres » de l'application mobile, page à rubriques ; gestion des bateaux comme sur le Web.

## Critères d'acceptation

plus de « Mon compte » dans le menu ⋮ ; « Paramètres » montre chaque réglage une fois ; « Bateaux » liste les bateaux, ajoute, modifie, pose la photo, associe ce téléphone ; essais Flutter ; écrans constatés sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07, application 0.5.46) : `RubriqueCompte` et `RubriqueSuivi` (`app/lib/screens/mon_compte.dart`, plus d'écran `MonCompteScreen`), `SettingsScreen` à rubriques (`compte.dart`), `RubriqueBateaux` et `FicheBateauScreen` (`app/lib/screens/bateaux.dart`), `enregistrerBateau`, `associerBateau`, `poserPhotoBateau`, `photoBateau` (`depot_reel.dart`), `BateauNl.aUnePhoto` ; essais `mon_compte_test.dart` (compte, bateaux), faux serveur (`POST`/`PATCH /v1/bateaux`, photo), scénario TS-BAT-06. `flutter analyze` et `flutter test` sans erreur (Docker). Reste : écrans constatés sur un téléphone ; la photo n'est essayée que sur le serveur (JPEG seulement : une image PNG de la galerie est refusée avec le message du serveur).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
