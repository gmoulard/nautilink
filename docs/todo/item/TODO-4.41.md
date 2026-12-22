# TODO-4.41 — Demandes du 2026-12-11 et du 2026-12-12 (conversation, D-314, D-315) : « les identifiant OCTOPUSH doivent etre dans la console d'admin » …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-78
- **Dépend de** : TODO-4.40

## Références

Citées dans le texte de l'action : D-314, D-315.

## Objectif

Demandes du 2026-12-11 et du 2026-12-12 (conversation, [D-314](../../07-decisions.md#d-314), [D-315](../../07-decisions.md#d-315)) : « les identifiant OCTOPUSH doivent etre dans la console d'admin » ; « seul les navigateur sans compte valider ne peuvent envoyer que des sms de SOS via Octopush ».

## Critères d'acceptation

TS-SMS-17 ; identifiants posés sur l'écran « Réglages » du Pi, SMS d'essai reçu ; `gofmt`, `go vet`, `go test` (avec PostgreSQL).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-12) : serveur 0.2.86 : `server/web_reglages_sms.go` (réglage `octopush` de la table `reglages`, vérification par un envoi en simulation, adresse des accusés de réception, SMS d'essai, retrait), section de `server/web/admin/admin-reglages.html`, envoi et accusés lus dans le réglage en service ; `compteValide` de `server/sms_serveur.go` (SOS seul pour un compte non validé) ; essais `TestReglagesSmsAdmin`, `TestSmsCompteNonValide` (PostgreSQL 16, réussis). Reste : réglage sur le Pi et SMS d'essai reçu.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
