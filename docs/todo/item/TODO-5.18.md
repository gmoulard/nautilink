# TODO-5.18 — Demande du 2026-11-30 (boîte de réception, D-197, point 5) : écran de la navigation de l'application mobile en lecture seule, informations en gras …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-27
- **Dépend de** : TODO-6.20 (même règle)

## Références

Citées dans le texte de l'action : D-197, D-199, D-200, RG-NAV-20, RG-NAV-41.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-197](../../07-decisions.md#d-197), point 5) : écran de la navigation de l'application mobile en lecture seule, informations en gras, lien « Modification » en bas vers un écran où tout est modifiable (suppression de la navigation, ajout de notes et de photos).

## Critères d'acceptation

mêmes règles que TODO-6.20 ; essais Flutter.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Débloqué (2026-11-30, [D-200](../../07-decisions.md#d-200), [RG-NAV-41](../../02-regles-metier.md#rg-nav-41)) : nouvel écran de détail en lecture seule ouvert depuis « Navigations enregistrées », avec son écran « Modification » (nom, chef de bord ; une fois terminée destination, bateau, heures ; journal ; ajout de notes et de photos ; suppression) ; l'écran de conduite ne change pas.
- Fait (2026-11-30, application 0.5.16, serveur 0.2.22, API 0.2.7) : « Navigations enregistrées » ouvre l'écran de détail dans l'application (`DetailNavigationScreen` de `app/lib/screens/detail_reel.dart`) au lieu de la page Web : informations en gras (numéro, bateau, personnes à bord, chef de bord, départ, lieux, destination, arrivée, météo, durée, distance), carte, journal, lien « Modification » en bas pour le navigateur hors corbeille ; écran « Modification » (`ModificationNavigationScreen`) : nom, chef de bord, et une fois la navigation terminée destination, bateau, début et fin ; textes et suppression des notes, photos, notes vocales, ajouts et incidents ; « Ajouter au journal » (texte, photo prise par l'appareil photo) et « Supprimer la navigation » avec confirmation, une fois terminée ; pendant la navigation, ni bateau ni heures (D-199) ; appels directs au serveur (`modifierNavigation`, `changerEvenementDe`, `ajouterAuJournal`, `supprimerNavigation` de `app/lib/reel/depot_reel.dart`) ; hors connexion, l'écran ne s'ouvre pas (message inchangé) ; serveur : suppression acceptée depuis une session des applications mobiles (plus de `web_seulement`, `server/corbeille.go`, RG-NAV-20) ; scénarios TS-NAV-43, TS-NAV-21, TS-JRN-05 ; essais Flutter `app/test/detail_reel_test.dart` et Go `TestCorbeille` ; `flutter analyze`, `flutter test`, `go test` (PostgreSQL 16) réussis. Reste : écrans regardés sur un vrai téléphone Android et un iPhone (photo de l'appareil photo comprise) ; relecture par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
