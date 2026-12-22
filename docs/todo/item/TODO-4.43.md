# TODO-4.43 — Demande du 2026-12-13 (conversation, D-316) : « dans l'admin quand j'offre un abonnement 10 ans envoie le mail suivant en français et anglais en me mettant en copie »

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-78
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-316.

## Objectif

Demande du 2026-12-13 (conversation, [D-316](../../07-decisions.md#d-316)) : « dans l'admin quand j'offre un abonnement 10 ans envoie le mail suivant en français et anglais en me mettant en copie ».

## Critères d'acceptation

TS-ADM-08 ; un abonnement offert sur le Pi, e-mail reçu par le compte et en copie par l'administrateur, réponse reçue par l'administrateur ; `gofmt`, `go vet`, `go test` (avec PostgreSQL).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-13) : serveur 0.2.88 : `envoyerAbonnementOffert` de `server/web_admin_abonnements.go` (texte français puis anglais) ; copie (Cc et Reply-To) dans `server/mail.go`, colonne `copie` de la file `emails_a_envoyer` (migration 37) ; essais `TestEnvoiSMTPCopie` et `TestAbonnementsAdmin` complété (PostgreSQL 16 dans Docker, réussis). Reste : constat sur le Pi.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
