# TODO-5.67 — Demande du 2026-12-09 (conversation, D-298, RG-NAV-25) : « Amis alertés » au démarrage et dans « Paramètres navigation » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-83
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-298, RG-NAV-25.

## Objectif

Demande du 2026-12-09 (conversation, [D-298](../../07-decisions.md#d-298), [RG-NAV-25](../../02-regles-metier.md#rg-nav-25)) : « Amis alertés » au démarrage et dans « Paramètres navigation », plus de case « Alerte seulement », aucune position automatique aux amis, SOS à tous les amis par tous les canaux, sur l'application mobile et l'Application web.

## Critères d'acceptation

TS-NAV-27 ; écran « Démarrer navigation » et « Paramètres navigation » (mobile et Web) titrés « Amis alertés », avec les seules cases « E-mail » et « SMS » (« E-mail » seule sur le Web) ; SMS de position automatique envoyé à la seule copie du navigateur ; SMS SOS à tous les amis qui ont un numéro et e-mail SOS à tous les amis qui ont une adresse, cochés ou non ; notification push SOS aux amis décochés ; `flutter analyze`, `flutter test`, `gofmt`, `go vet`, `go test` (avec PostgreSQL) sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-09) : application 0.5.66 (`app/lib/screens/navigation_reel.dart`, `app/lib/reel/sms_navigation.dart`, `app/lib/reel/conduite.dart`, essais dans `app/test/sms_test.dart`, `app/test/navigation_reel_widget_test.dart`) ; serveur 0.2.77, API 0.2.24 (`server/cases_amis.go`, `server/sos.go`, `server/push.go`, `server/web/demarrer.html`, `server/web/navigation.html`, essais `TestCasesAmis`, `TestCasesAmisWeb`, `TestAlerteSos`, `TestParametresNavigation`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
