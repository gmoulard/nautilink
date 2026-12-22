# TODO-5.19 — Demande du 2026-11-30 (boîte de réception, D-202, point 3) : sur l'écran de détail d'une navigation de l'application mobile …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-29
- **Dépend de** : TODO-6.25 (même règle)

## Références

Citées dans le texte de l'action : D-202, RG-WEB-13.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-202](../../07-decisions.md#d-202), point 3) : sur l'écran de détail d'une navigation de l'application mobile, un bouton flèche droite vers la navigation précédente et un bouton flèche gauche vers la suivante.

## Critères d'acceptation

mêmes règles que TODO-6.25 ; essais Flutter.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, application 0.5.17) : en haut de l'écran de détail (`DetailNavigationScreen` de `app/lib/screens/detail_reel.dart`) : bouton flèche gauche « Suivante » et bouton flèche droite « Précédente » (en anglais « Next », « Previous ») vers les navigations voisines données par le serveur (`suivanteId`, `precedenteId`, API 0.2.8, TODO-6.25), qui remplacent l'écran ; absents en bout de log ([RG-WEB-13](../../02-regles-metier.md#rg-web-13)) ; essai Flutter « flèches » de `app/test/detail_reel_test.dart` ; `flutter analyze` et `flutter test` réussis (sauf `memo_test`, qui ne peut pas lancer `outils/copier-memo.sh` depuis une copie Windows aux fins de ligne CRLF, déjà en échec avant ce changement). Reste : écran regardé sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
