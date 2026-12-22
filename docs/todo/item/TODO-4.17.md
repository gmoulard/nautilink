# TODO-4.17 — Demandes du 2026-11-30 (boîte de réception, D-197, point 2, RG-PAR-05 réécrite) : une invitation non acceptée expire au bout d'un mois ; dans la liste des amis …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-26
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-197, D-37, RG-PAR-05.

## Objectif

Demandes du 2026-11-30 (boîte de réception, [D-197](../../07-decisions.md#d-197), point 2, RG-PAR-05 réécrite) : une invitation non acceptée expire au bout d'un mois ; dans la liste des amis, « Renvoyer l'invitation » tant que l'ami n'a pas de compte (Application web et application mobile).

## Critères d'acceptation

date d'expiration en base (migration ; invitations déjà en attente : un mois à partir de la migration, à confirmer pendant l'action) ; lien expiré refusé avec un message qui invite à demander une nouvelle invitation ; renvoi par e-mail (serveur) ou par SMS (Android) ; API et `docs/api/openapi.yaml` à jour ; scénarios de tests ; essais Go et Flutter.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30) : [RG-PAR-05](../../02-regles-metier.md#rg-par-05) complétée (bouton, canal, message du lien expiré, durée dans l'e-mail), [D-37](../../07-decisions.md#d-37) annotée, TS-PAR-12 et TS-PAR-13 ; serveur 0.2.12 : migration 18 (`invitations.expire_le`, un mois ; invitations déjà en attente : un mois à partir de la migration, proposition de l'action à faire confirmer), état calculé `expiree` (`etatInvitationI` de `server/contacts.go`), lien expiré refusé (410 `invitation_expiree`, page d'invitation comprise), `POST /v1/contacts/{contactId}/renvoi-invitation` (409 `ami_avec_compte` si l'ami a un compte, rattaché ou à son adresse), « Renvoyer l'invitation » dans la liste et sur la fiche de l'ami de l'Application web (`server/web/contacts.html`, `contact.html`) ; API 0.2.2 (`expireLe`, état `expiree`, renvoi) ; application 0.5.12 : « Renvoyer l'invitation » dans la liste des amis (`renvoyerInvitation` de `app/lib/screens/compte.dart` : e-mail par le serveur, SMS sur Android, lien à copier sur iPhone), état « Invitation expirée » ; essais `TestInvitationExpireEtRenvoi` (PostgreSQL 16) et widget « Renvoyer l'invitation » de `app/test/compte_test.dart`, réussis. Reste : confirmer le mois accordé aux invitations déjà en attente ; essai sur un vrai téléphone Android (SMS renvoyé).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
