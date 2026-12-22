# TODO-4.79 — Un achat n'ouvre qu'un abonnement (`ouvrirAbonnement`, `server/achats.go`, note de sécurité du 2026-12-18, privée, constat NL-10)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-68
- **Dépend de** : aucune

## Objectif

Un achat n'ouvre qu'un abonnement (`ouvrirAbonnement`, `server/achats.go`, note de sécurité du 2026-12-18, privée, constat NL-10).

## Critères d'acceptation

index unique sur la référence d'achat non vide (nouvelle migration), conflit rendu comme « achat déjà utilisé » ; essai Go de deux demandes simultanées.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : migration 64 (doublons éventuels marqués `#doublon-`, puis index unique `abonnements_reference` sur la référence non vide), violation d'unicité rendue comme `achat_deja_utilise` ; essai Go `TestAchatSimultane` passé avec PostgreSQL. Reste : migration passée sur la base de production.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
