# TODO-4.25 — Demande du 2026-11-30 (TODO-4.22) tranchée le 2026-12-02 (D-209, RG-NOT-08) : tout e-mail refusé par le serveur d'envoi …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-32
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-159, D-209, RG-NOT-08, RG-SOS-18.

## Objectif

Demande du 2026-11-30 (TODO-4.22) tranchée le 2026-12-02 ([D-209](../../07-decisions.md#d-209), [RG-NOT-08](../../02-regles-metier.md#rg-not-08)) : tout e-mail refusé par le serveur d'envoi, ou sans réponse, est réessayé chaque minute pendant 24 heures comme le SOS (RG-SOS-18) ; « Invitation non envoyée » sur la fiche et dans la liste des amis de l'Application web tant que l'e-mail d'invitation n'est pas parti, état donné par l'API pour l'application mobile (TODO-5.25). L'e-mail par position automatique de la trace au navigateur reste (D-159).

## Critères d'acceptation

file des e-mails à envoyer gardée par le serveur (redémarrage compris), essai chaque minute pendant 24 heures, sans doublon une fois accepté ; état de l'invitation dans l'API (`docs/api/openapi.yaml`) ; « Invitation non envoyée » puis « Invitation envoyée » sur l'Application web ; essais Go (refus du relais simulé, puis acceptation) ; scénarios `TS-NOT-…` à jour ; rendu regardé dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02, serveur 0.2.34, API 0.2.10) : `server/file_emails.go` : tout e-mail passé par `courriel` (invitation, copie, nouvel accès, début, météo du début, vérification de l'adresse, mot de passe, trace au navigateur…) est inscrit dans la table `emails_a_envoyer` (migration 23), essayé aussitôt, puis par la tâche de chaque minute `relancerEmails` (remis depuis plus d'une minute, moins de 24 heures ; essai pris par un seul envoi à la fois) ; accepté : retiré de la file, jamais renvoyé ; 24 heures sans succès : abandonné et inscrit dans les journaux. Les e-mails SOS gardent leur relance (RG-SOS-18). L'e-mail d'invitation accepté pose `invitations.email_parti_le` (invitations passées réputées parties) ; API : `invitationNonEnvoyee` (ami), `nonEnvoyee` (invitation) ; Application web : « Invitation non envoyée » dans la liste des amis et sur la fiche. Essai `TestFileEmails` (refus du relais simulé, avant et après une minute, acceptation, pas de doublon, abandon après 24 heures), essais Go avec PostgreSQL passés en local ; [TS-NOT-06](../../tests/scenarios-fonctionnels.md). Reste : rendu regardé dans un navigateur Internet ; essai réel sur pi-appliance (relais coupé puis rétabli).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
