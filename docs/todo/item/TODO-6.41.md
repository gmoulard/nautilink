# TODO-6.41 — Demande du 2026-12-09 (conversation, D-294, RG-NAV-34) : compte sans bateau : « Démarrer navigation » crée d'office « Mon bateau » …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-82
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-294, RG-NAV-34.

## Objectif

Demande du 2026-12-09 (conversation, [D-294](../../07-decisions.md#d-294), [RG-NAV-34](../../02-regles-metier.md#rg-nav-34)) : compte sans bateau : « Démarrer navigation » crée d'office « Mon bateau » (voilier) et ouvre l'écran de démarrage (application mobile et Application web).

## Critères d'acceptation

[TS-NAV-48](../../tests/scenarios-fonctionnels.md) ; `flutter analyze`, `flutter test`, `gofmt`, `go vet`, `go test` (avec PostgreSQL) sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-09) : application 0.5.65 (`app/lib/screens/navigation_reel.dart`, `app/lib/screens/bateaux.dart`, essai dans `app/test/navigation_reel_widget_test.dart`) ; serveur 0.2.74 (`server/web_demarrage.go`, `server/web_bateaux.go`, `server/web/bateaux.html`, essai dans `server/web_demarrage_test.go`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
