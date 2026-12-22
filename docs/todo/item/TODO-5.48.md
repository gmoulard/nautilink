# TODO-5.48 — Demande du 2026-12-06 (conversation, D-247) : par défaut, tout lien vers une navigation envoyé par e-mail ou par SMS est son lien public, qui s'ouvre sans connexion

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-75
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-247.

## Objectif

Demande du 2026-12-06 (conversation, [D-247](../../07-decisions.md#d-247)) : par défaut, tout lien vers une navigation envoyé par e-mail ou par SMS est son lien public, qui s'ouvre sans connexion.

## Critères d'acceptation

SMS de début avec « Suivre la navigation : <lien public> » ; e-mails de trace et récapitulatif au navigateur avec le lien public ; sans lien valable, la page avec connexion ; `go vet`, `go test`, `flutter analyze` et `flutter test` sans erreur ; SMS et e-mails constatés sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-06, serveur 0.2.58, application 0.5.41) : `lienVersNavigation` (`server/trace.go`), utilisé par les e-mails de trace, le récapitulatif, l'incident et le début ; `relireLienPublic` (`app/lib/reel/depot_reel.dart`) appelé avant le SMS de début (`navigation_reel.dart`), lien public dans `smsFollowLine` (`sms_navigation.dart`) ; essais `trace_test.go`, `sms_test.dart` ; TS-PAR-23, TS-PAR-24. Reste : `go vet`, `go test`, `flutter analyze` et `flutter test` (ni Flutter ni accès aux modules Go sur le poste de cette session : la CI les lance au push) ; constat sur un téléphone. Dépend de : aucune.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
