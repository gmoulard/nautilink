# TODO-5.61 — Demande du 2026-12-08 (conversation, D-285, RG-CPT-09) : adresse confirmée annoncée sur l'accueil de l'application mobile

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-77
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-285, RG-CPT-09.

## Objectif

Demande du 2026-12-08 (conversation, [D-285](../../07-decisions.md#d-285), [RG-CPT-09](../../02-regles-metier.md#rg-cpt-09)) : adresse confirmée annoncée sur l'accueil de l'application mobile.

## Critères d'acceptation

après le lien, retour dans l'application : « Adresse e-mail confirmée. » en tête de l'accueil, fermable ; page du Web hors session sans « Créer un compte », avec « Se connecter » ; `flutter analyze`, `flutter test`, `go vet`, `go test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : application 0.5.57 (`app/lib/reel/depot_reel.dart`, `app/lib/screens/home.dart`, essai dans `app/test/compte_test.dart`) ; serveur 0.2.71 (`server/web.go`, `server/web/accueil.html`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
