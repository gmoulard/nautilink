# TODO-4.35 — Demande du 2026-12-07 (conversation, D-256, RG-CTC-06) : Guillaume Moulard, compte supprimé puis recréé …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-74
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-256, RG-CTC-06.

## Objectif

Demande du 2026-12-07 (conversation, [D-256](../../07-decisions.md#d-256), [RG-CTC-06](../../02-regles-metier.md#rg-ctc-06)) : Guillaume Moulard, compte supprimé puis recréé, ne voyait plus les navigations de nav4 ; « par defaut on partage les nav quand on est amis ».

## Critères d'acceptation

à la confirmation de l'adresse d'un compte créé, les amis rattachés invités (ni invitation annulée ni accès retirés) donnent l'accès de leur fiche, e-mails « nouvel accès » ; pas d'accès en retour ; amis déjà rattachés réparés par une migration ; essais Go avec PostgreSQL ; Guillaume Moulard voit les navigations de nav4 sur le serveur déployé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07) : `partagerAvecLesAmis` et `annoncerAcces` (`server/contacts.go`), appelés par `accepterInvitationsDeLAdresse` ; migration 31 ; essais `TestCompteRecreeRetrouveSesAmis`, `TestInvitationsAccepteesALaCreation` ; TS-CTC-09. Reste : constater l'accès de Guillaume Moulard aux navigations de nav4 après le déploiement.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
