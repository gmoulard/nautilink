# TODO-5.45 — Demande du 2026-12-05 (conversation, D-243) : annuler le changement de look de l'atelier (D-232) sur l'Application web, le site vitrine et les applications …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-41
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-232, D-235, D-243, RG-PRM-05, RG-WEB-08.

## Objectif

Demande du 2026-12-05 (conversation, [D-243](../../07-decisions.md#d-243)) : annuler le changement de look de l'atelier (D-232) sur l'Application web, le site vitrine et les applications ; thème sombre de D-235, distance parcourue et « Prévision AROME » gardés. Fait (application 0.5.37, serveur 0.2.56, site 0.0.23) : `NlColors` et `nlTheme` (texte à 92 %, boutons de 50 et 48 px, bandeau en bleu marine), menu ⋮ sans icônes, `server/web/static/style.css`, `site/style.css`, `site/memo.css`, mémos ; §15 de l'identité, RG-PRM-05, RG-WEB-08. Reste à regarder sur le téléphone et sur le Web.

## Critères d'acceptation

plus aucune couleur de D-232 dans le code ; `flutter analyze`, `flutter test`, `go vet` et `go test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
