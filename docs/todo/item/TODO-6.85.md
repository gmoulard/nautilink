# TODO-6.85 — « Supprimer mon compte » de l'Application web (DIF-17, RG-CPT-14) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-60
- **Dépend de** : TODO-4.67, TODO-6.82

## Références

Citées dans le texte de l'action : DIF-17, RG-CPT-14.

## Objectif

« Supprimer mon compte » de l'Application web ([DIF-17](../../etudes/differences-web-iphone-android.md#dif-17), [RG-CPT-14](../../02-regles-metier.md#rg-cpt-14)) : compte créé par Google ou Apple supprimé par une simple confirmation ; après la suppression, aucun compte par défaut recréé d'office (TODO-6.82).

## Critères d'acceptation

essai de rendu et essai Go (TS-CPT-26 mis à jour) ; écran de connexion affiché après la suppression (TODO-1.39).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `server/web/compte.html` : compte Google ou Apple (sans mot de passe) supprimé par la case de confirmation, sans renvoi à l'application mobile ; mot de passe toujours demandé à un compte qui en a un ; après la suppression, `server/suppression_compte.go` ouvre l'écran de connexion (`/connexion?ok=compte_supprime`), aucun compte par défaut créé ; essais `TestRenduSuppressionCompteParDefaut`, `TestSupprimerMonCompteWeb`. Scénario de la suppression Web écrit (2026-12-21) : TS-CPT-30. Reste : une fois TODO-6.82 fait, vérifier que l'accueil ne recrée pas de compte par défaut après la suppression ; constat dans un navigateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
