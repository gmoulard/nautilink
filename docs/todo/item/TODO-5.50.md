# TODO-5.50 — Demande du 2026-12-07 (capture, D-249) : enlever le filtre « Afficher : Toutes · Comme navigateur · Mes amis en mer » du Log de nav de l'Application web et de « » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-76
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-249.

## Objectif

Demande du 2026-12-07 (capture, [D-249](../../07-decisions.md#d-249)) : enlever le filtre « Afficher : Toutes · Comme navigateur · Mes amis en mer » du Log de nav de l'Application web et de « Navigations enregistrées » de l'application mobile.

## Critères d'acceptation

plus de filtre sur les deux ; mes navigations puis celles de mes amis toujours affichées ; essais Go et Flutter ; écrans constatés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07, serveur 0.2.60, application 0.5.43) : `server/web/tableau.html` sans filtre, `tableauDeBord` sans rôle (`server/web_navigations.go`), textes du filtre retirés (`server/langue_textes.go`), styles `.filtres` retirés ; `app/lib/screens/home.dart` sans `ChoiceChip` ; essai `TestRenduTableau` (`server/web_navigations_test.go`) et `suivi_reel_test.dart` ajustés. Reste : `go test` et `flutter test` (ni Go ni Flutter sur le poste de cette session : faits par les workflows), écrans constatés.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
