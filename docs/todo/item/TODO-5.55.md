# TODO-5.55 — Demande du 2026-12-07 (conversation, D-255, RG-PRM-03) : « Langue » en deux petits drapeaux (français, anglais) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-76
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-255, RG-PRM-03.

## Objectif

Demande du 2026-12-07 (conversation, [D-255](../../07-decisions.md#d-255), [RG-PRM-03](../../02-regles-metier.md#rg-prm-03)) : « Langue » en deux petits drapeaux (français, anglais), celui de la langue affichée entouré, en dernier dans « Paramètres » et sur la mer de l'écran de connexion, à droite au-dessus de « Connexion » ; anglais pour une langue de téléphone inconnue.

## Critères d'acceptation

drapeaux aux deux endroits, langue affichée entourée ; téléphone en allemand : application en anglais ; essais Flutter ; écrans constatés sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07, application 0.5.46) : `ChoixLangue` et `langueParDefaut` (`app/lib/screens/langue.dart`), `BandeauPhoto.basDroite` (`theme.dart`), `connexion.dart`, `main.dart` ; essais `langue_test.dart`, `mon_compte_test.dart`, scénario TS-PRM-03. Reste : rendu des drapeaux (émojis) constaté sur Android et iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
