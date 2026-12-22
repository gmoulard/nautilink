# TODO-5.65 — Demande du 2026-12-09 (conversation, D-289, RG-CPT-23) : un seul compte par défaut par téléphone, repris à la déconnexion

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-77
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-289, RG-CPT-23.

## Objectif

Demande du 2026-12-09 (conversation, [D-289](../../07-decisions.md#d-289), [RG-CPT-23](../../02-regles-metier.md#rg-cpt-23)) : un seul compte par défaut par téléphone, repris à la déconnexion.

## Critères d'acceptation

TS-CPT-17 ; connexion à un compte avec mot de passe puis « Se déconnecter » : même compte par défaut (même libellé dans « Mon compte »), aucun nouveau compte créé sur le serveur ; « Fusionner » : nouveau compte par défaut à la déconnexion ; `flutter analyze`, `flutter test`, `gofmt`, `go vet`, `go test` (avec PostgreSQL) sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-09) : application 0.5.61 (`app/lib/reel/stockage_session.dart`, `app/lib/reel/depot_reel.dart`, `app/lib/screens/compte_par_defaut.dart`, essais dans `app/test/compte_par_defaut_test.dart`) ; serveur 0.2.72, API 0.2.22 (`server/comptes_par_defaut.go`, essai dans `server/comptes_par_defaut_test.go`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
