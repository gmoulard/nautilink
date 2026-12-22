# TODO-5.117 — Bouton bleu « Carte » de l'écran de navigation, mobile et Web : carte plein écran, point bleu de la position, trait rouge du cap, zoom, « Retour » en bas à droite (demande du 2026-12-18) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-80
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-421, RG-NAV-65.

## Objectif

Bouton bleu « Carte » de l'écran de navigation, mobile et Web : carte plein écran, point bleu de la position, trait rouge du cap, zoom, « Retour » en bas à droite (demande du 2026-12-18, [D-421](../../07-decisions.md#d-421), [RG-NAV-65](../../02-regles-metier.md#rg-nav-65)) ;

## Critères d'acceptation

bouton sur la ligne de « Vitesse & cap » et « Polaire en direct », même largeur ; carte qui suit la position ; trait absent à l'arrêt ; `flutter analyze`, `flutter test`, `go test` sans erreur ;

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18, application 0.6.48, serveur 0.2.157) : `lib/screens/carte_cap.dart` (`CarteCapScreen`), bouton `carte-ouvrir` ; Web : `ouvrir-carte-cap` (`web/navigation.html`, `static/conduite.js`) ; essais `test/carte_cap_test.dart`, `web_navigation_test.go`. Reste à constater sur un téléphone et un navigateur Internet.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
