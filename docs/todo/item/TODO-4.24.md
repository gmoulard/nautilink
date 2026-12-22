# TODO-4.24 — Demande du 2026-12-02 (boîte de réception, RG-PAR-14, D-207, point 2) : à toute acceptation d'une invitation (lien, RG-PAR-12) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-30
- **Dépend de** : TODO-4.23

## Références

Citées dans le texte de l'action : D-207, D-234, D-249, RG-CTC-06, RG-NOT-02, RG-NOT-03, RG-PAR-12, RG-PAR-14.

## Objectif

Demande du 2026-12-02 (boîte de réception, [RG-PAR-14](../../02-regles-metier.md#rg-par-14), [D-207](../../07-decisions.md#d-207), point 2) : à toute acceptation d'une invitation (lien, RG-PAR-12, compte existant), l'invitant devient ami de l'invité avec un accès *navigateur* accepté d'office ; déjà ami : l'accès lui est donné ; accès retiré auparavant par l'invité : rien n'est redonné.

## Critères d'acceptation

essais du serveur pour les trois chemins d'acceptation, le cas « déjà ami » et le cas « accès retiré » ; l'invitant voit les navigations de l'invité dans « Navigations enregistrées » (sous « Mes amis en mer », D-234, D-249) ; API (`docs/api/openapi.yaml`) et scénarios de tests (`TS-PAR-…`) à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : `invitantDevientAmi` (`server/contacts.go`), appelée par `accepterInvitation`, donc pour les trois chemins (lien de l'Application web, `POST /v1/invitations/acceptation`, création du compte par RG-PAR-12) : ami de l'invité retrouvé par son compte ou son adresse (RG-CTC-06), complété (téléphone, e-mail manquants) ou créé, accès de périmètre *navigateur* inséré, invitation de même périmètre de l'invité à l'invitant encore en attente marquée acceptée ; e-mail « nouvel accès » à l'invitant et copie à l'invité (RG-NOT-02, RG-NOT-03). Retraits : colonne `contacts.acces_retire` (migration 22, remplie pour les retraits passés), posée par le retrait global et la suppression d'un ami qui avait un accès, levée quand l'invité redonne un accès par une invitation. Essai `TestInvitantDevientAmi` (trois chemins, « déjà ami », « accès retiré ») ; essais `suppression_compte_test.go` et `corbeille_test.go` ajustés (accès réciproques) ; API et scénarios [TS-PAR-16 à TS-PAR-18](../../tests/scenarios-fonctionnels.md). Essais Go avec PostgreSQL constatés dans le workflow « Serveur ». Reste : essai réel sur pi-appliance (« Mes amis en mer » de l'invitant).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
