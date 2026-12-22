# TODO-4.18 — Demande du 2026-11-30 (boîte de réception, D-197, point 4) : à la création d'un compte (e-mail, Google ou Apple) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-26
- **Dépend de** : TODO-4.16, TODO-4.17

## Références

Citées dans le texte de l'action : D-197, RG-CPT-09, RG-CTC-06, RG-PAR-12.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-197](../../07-decisions.md#d-197), point 4) : à la création d'un compte (e-mail, Google ou Apple), les invitations en attente envoyées à cette adresse sont acceptées : le nouveau compte devient ami des navigateurs qui l'ont invité, avec le périmètre de chaque invitation.

## Critères d'acceptation

règle RG-PAR écrite ; seules les invitations non expirées et non annulées comptent ; adresse confirmée exigée avant d'accorder l'accès (RG-CPT-09, à vérifier pendant l'action) ; essais Go avec PostgreSQL.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30) : [RG-PAR-12](../../02-regles-metier.md#rg-par-12) écrite (adresse confirmée exigée : sans elle, n'importe qui pourrait créer un compte à l'adresse d'un autre et suivre ses navigateurs ; invitations par téléphone exclues, elles attendent leur lien), [RG-CTC-06](../../02-regles-metier.md#rg-ctc-06) complétée, TS-PAR-14 ; serveur 0.2.13 : `accepterInvitationsDeLAdresse` de `server/contacts.go`, appelée à la confirmation de l'adresse (`verifierEmail`), à la création d'un compte Google ou Apple à l'adresse vérifiée et au rattachement d'une identité Google ou Apple (`server/comptes.go`) ; essai `TestInvitationsAccepteesALaCreation` (`server/invitations_compte_test.go` : e-mail puis confirmation, Google vérifié et non vérifié, invitations expirée, annulée et par téléphone) avec PostgreSQL 16, réussi. Reste : constat sur le serveur déployé (création d'un compte invité).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
