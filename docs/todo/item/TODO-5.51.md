# TODO-5.51 — Demande du 2026-12-07 (capture, D-250) : titres du log de nav en boutons « Log de nav de <navigateur> sur <bateau> » qui ouvrent ou ferment la liste …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-76
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-250.

## Objectif

Demande du 2026-12-07 (capture, [D-250](../../07-decisions.md#d-250)) : titres du log de nav en boutons « Log de nav de <navigateur> sur <bateau> » qui ouvrent ou ferment la liste (premier log du navigateur ouvert) ; « Export : CSV YAML » tout à droite sur la même ligne (Application web) ; même titre sur l'application mobile.

## Critères d'acceptation

boutons ouvrir/fermer sur l'Application web, premier log du navigateur seul ouvert ; « Export : CSV YAML » à droite dans le cadre blanc ; titre avec le nom du navigateur sur les deux ; essais Go et Flutter ; écrans constatés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07, serveur 0.2.61, API 0.2.17, application 0.5.44) : `resumer` (`server/navigations.go`) donne `nomNavigateur` ; `groupeBateau` avec `Navigateur` et `Ouvert` (`server/web_navigations.go`) ; `server/web/tableau.html`, `log.js` (ouvrir, fermer), styles `.tete-log`, `.exports-log` ; textes « Log de nav de %s sur %s », « Export : » ; `ResumeNavigation.nomNavigateur` et texte `logOfSkipperBoat` (`app/`) ; essais `TestRenduTableau`, `TestTableauDeBordWeb`, `TestExportsLogDeNav`, `suivi_reel_test.dart`, scénarios TS-NAV-47, TS-WEB-15, TS-WEB-20. Rendu regardé sur une copie statique de la page (ordinateur et téléphone, clic). Reste : `go test` et `flutter test` (ni Go ni Flutter sur le poste : faits par les workflows), écrans constatés sur le serveur déployé et un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
