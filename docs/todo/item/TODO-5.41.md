# TODO-5.41 — Demande du 2026-12-05 (conversation, D-235) : thème sombre avec la version sombre de la palette bleue de D-232 et les textes en rouge, partout (application mobile) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-41
- **Dépend de** : TODO-5.38

## Références

Citées dans le texte de l'action : D-232, D-235.

## Objectif

Demande du 2026-12-05 (conversation, [D-235](../../07-decisions.md#d-235)) : thème sombre avec la version sombre de la palette bleue de D-232 et les textes en rouge, partout (application mobile, Application web et espace administrateur, site vitrine).

## Critères d'acceptation

`flutter analyze` et `flutter test` réussis ; `go vet` et `go test` réussis ; écrans regardés par l'utilisateur en mode sombre sur son téléphone et dans un navigateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-05, application 0.5.26, serveur 0.2.55, site 0.0.22) : couleurs sombres de `NlColors` (`app/lib/theme.dart`, avec `ink2Dark` en `onSurfaceVariant`), bloc sombre de `server/web/static/style.css`, `site/style.css`, `site/memo.css` (copies du mémo refaites) ; `theme_test.dart` mis à jour ; site regardé en mode sombre dans Chromium. Reste : regard de l'utilisateur sur le téléphone et l'Application web.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
