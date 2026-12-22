# TODO-6.19 — Demande du 2026-11-30 (boîte de réception, D-197, point 6) : numéro de navigation par bateau (1, 2) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-27
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-197, D-199, RG-NAV-22, RG-NAV-40.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-197](../../07-decisions.md#d-197), point 6) : numéro de navigation par bateau (1, 2, 3… dans l'ordre de démarrage) dans la log de nav de l'Application web et sur la page de la navigation.

## Critères d'acceptation

règle RG-NAV écrite (numéro gardé quand une autre navigation va à la corbeille ou est supprimée, à préciser pendant l'action) ; numéro calculé ou stocké par le serveur, donné par l'API ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.15, API 0.2.4) : [RG-NAV-40](../../02-regles-metier.md#rg-nav-40) écrite ; numéro stocké par le serveur (migration 19 : colonne `numero` des navigations, numérotation des navigations existantes dans l'ordre de leur début enregistré, compteur `navigations_numerotees` du bateau, jamais redonné), champ `numero` de l'API ; « n° 3 · » en tête de la ligne du log de nav (`titreLog`) et « Numéro » dans les informations de la page ; changement de bateau : numéro suivant du nouveau bateau ; scénario TS-NAV-41 ; essais Go `TestNumeroNavigation` (avec PostgreSQL), `TestTitreLog`. Reste : log de nav regardé dans un navigateur Internet après déploiement.
- Tranché (2026-11-30, [D-199](../../07-decisions.md#d-199), RG-NAV-22, RG-NAV-40) : bateau d'une navigation en cours non modifiable (refus du serveur, champ absent ou désactivé dans les interfaces) ; navigation terminée changée de bateau : numéro suivant du nouveau bateau.
- Fait (2026-11-30, serveur 0.2.20) : refus du serveur déjà en place dans l'API (`PATCH /v1/navigations/{id}` : `navigation_en_cours`) ; la page « Modification » de l'Application web ne propose pas le bateau pendant la navigation et transmet désormais au serveur un bateau envoyé quand même, qui le refuse avec son message au lieu de l'ignorer (`champsModifies` de `server/web_journal.go`) ; renumérotation à la fin : numéro suivant du nouveau bateau, ancien numéro jamais redonné, même en revenant sur le premier bateau ; scénario TS-NAV-42 ; essai Go `TestNumeroNavigation` complété (PostgreSQL 16). Écran « Modification » de l'application mobile : TODO-5.18.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
