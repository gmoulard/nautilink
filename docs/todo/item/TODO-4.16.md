# TODO-4.16 — Demandes du 2026-11-30 (boîte de réception, D-197, point 3) : une adresse e-mail désigne une seule personne dans la base …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-26
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-197, RG-CTC-06, RG-NOT-02.

## Objectif

Demandes du 2026-11-30 (boîte de réception, [D-197](../../07-decisions.md#d-197), point 3) : une adresse e-mail désigne une seule personne dans la base ; quand le navigateur ajoute un ami avec l'adresse d'un compte existant, l'ami est rattaché à ce compte.

## Critères d'acceptation

règle RG-CTC écrite ; doublons existants recherchés en base (requête, résultat noté) et contrainte d'unicité (adresse en minuscules) posée par une migration ; ajout d'un ami par l'API, l'Application web et l'application mobile rattaché au compte existant ; essais Go avec PostgreSQL.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30) : [RG-CTC-06](../../02-regles-metier.md#rg-ctc-06) écrite, [RG-NOT-02](../../02-regles-metier.md#rg-not-02) précisée (un ami rattaché qui n'a pas encore accepté d'invitation reçoit l'e-mail de début à l'adresse de sa fiche, comme avant), TS-CTC-08, `utilisateurId` de `docs/api/openapi.yaml` ; serveur 0.2.11 : migration 17 (index unique `utilisateurs_email_minuscules` sur `lower(email)`), `compteDeLAdresse` de `server/contacts.go` (ajout par l'API, l'Application web et l'application mobile, `POST /v1/invitations`, adresse saisie ensuite), `emailsDebut` de `server/sos.go` ; essai `TestAmiRattacheAuCompte` (`server/amis_compte_test.go`) avec PostgreSQL 16, réussi ; l'application mobile passe par l'API, sans changement. Doublons : toutes les adresses sont déjà enregistrées en minuscules (`normaliserEmail`), sous la contrainte `UNIQUE` de la migration 1 ; doublons impossibles, mais la base de production n'a pas pu être interrogée. Reste : avant le déploiement, lancer sur la base de production `SELECT lower(email), count(*) FROM utilisateurs GROUP BY 1 HAVING count(*) > 1;` (doit être vide, sinon la migration 17 échoue et le serveur ne démarre pas) et noter le résultat.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
