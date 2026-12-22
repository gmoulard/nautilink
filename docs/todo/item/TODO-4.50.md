# TODO-4.50 — Demande du 2026-12-16 (conversation, D-366) : « les email de fin doivent partir avec les mêmes règles que les email de début »

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-75
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-366.

## Objectif

Demande du 2026-12-16 (conversation, [D-366](../../07-decisions.md#d-366)) : « les email de fin doivent partir avec les mêmes règles que les email de début ».

## Critères d'acceptation

à la fin d'une navigation, e-mail de fin aux amis qui ont reçu l'e-mail de début (cochés « E-mail », non désinscrits, ami sans compte à l'adresse de sa fiche), copie au navigateur si un ami au moins le reçoit ; rien en double quand la fin est rejouée ; essai Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16), serveur 0.2.111 : `emailsFin` (`server/sos.go`) appelée par `terminer`, avant le récapitulatif ; page « Comment se désabonner » complétée ; essai `server/emails_fin_test.go`. `gofmt`, `go vet` et `go test` réussis, avec PostgreSQL (2026-12-17). Reste : e-mail de fin constaté par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
