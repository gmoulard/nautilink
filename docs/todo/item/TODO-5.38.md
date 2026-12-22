# TODO-5.38 — Demande du 2026-12-05 (atelier du look, D-232) : palette bleue du thème clair partout (application mobile, Application web et espace administrateur, site vitrine) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-41
- **Dépend de** : TODO-5.37

## Références

Citées dans le texte de l'action : D-232, RG-NAV-10, RG-NAV-37.

## Objectif

Demande du 2026-12-05 (atelier du look, [D-232](../../07-decisions.md#d-232)) : palette bleue du thème clair partout (application mobile, Application web et espace administrateur, site vitrine) ; dans l'application : texte du bandeau en blanc, texte à 95 %, boutons moins hauts, icônes du menu ⋮ ; écran de navigation : « Distance parcourue : x,x milles » sous « Dernier envoi » (RG-NAV-10) et « Prévision AROME » sur Windy (RG-NAV-37).

## Critères d'acceptation

`flutter analyze` et `flutter test` réussis ; `go vet` et `go test` réussis ; écrans regardés par l'utilisateur sur son téléphone (thème clair et sombre) ; Application web et site regardés dans un navigateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-05, application 0.5.24, serveur 0.2.52, site 0.0.20) : `NlColors` (`app/lib/theme.dart` : `sky`, `surface`, `line`, `accent`, `button`, `choice`, `onChoice`), facteur de texte 0,95, boutons 48 et 46 px, bandeau en blanc sur voile sombre ; menu ⋮ à icônes et filet avant « Se déconnecter » (`home.dart`, pas dans la démonstration) ; `NavigationLocale.distanceParcourue` et `dernierePositionConnue` (`conduite.dart`), `aromeUrl` et `fmtMilles` (`data.dart`), lignes « Distance parcourue » et « Prévision AROME » (`navigation_reel.dart`) ; essais `distance_arome_test.dart`, `theme_test.dart` et écran de navigation mis à jour ; variables du thème clair de `server/web/static/style.css`, `site/style.css`, `site/memo.css` (copies du mémo refaites par `copier-memo.sh`). Reste : essai sur le téléphone et regard de l'utilisateur sur l'Application web et le site.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
