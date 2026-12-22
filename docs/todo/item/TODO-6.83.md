# TODO-6.83 — Session de l'Application web comme sur l'iPhone (DIF-12, RG-CPT-08) : 90 jours sans usage …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-60
- **Dépend de** : TODO-1.39

## Références

Citées dans le texte de l'action : DIF-12, RG-CPT-08.

## Objectif

Session de l'Application web comme sur l'iPhone ([DIF-12](../../etudes/differences-web-iphone-android.md#dif-12), [RG-CPT-08](../../02-regles-metier.md#rg-cpt-08)) : 90 jours sans usage, jamais coupée pendant une navigation en cours ; compte par défaut sans expiration.

## Critères d'acceptation

cookie et session du serveur à 90 jours ; « Rester connecté » revu selon TODO-1.39 ; essai Go de l'expiration.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `server/app.go` : session de l'Application web et cookie persistant (« Rester connecté » coché) à 90 jours sans usage, comme les applications ; jamais expirée tant que le compte mène une navigation en cours (`navigationEnCoursDuCompte`) ; compte par défaut sans expiration (inchangé) ; case « Rester connecté » gardée (décochée : cookie de session) ; espace administrateur toujours à 1 heure ; essai `TestResterConnecteWeb` (89 et 91 jours). Reste : constat dans un navigateur.
- Fait (2026-12-21) : essai `TestSessionWebPendantNavigation` (`server/rester_connecte_test.go`) : session Web de 120 jours sans usage gardée pendant une navigation en cours, expirée une fois la navigation terminée ; vu échouer quand l'exception est retirée, réussi avec PostgreSQL 16 dans Docker.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
