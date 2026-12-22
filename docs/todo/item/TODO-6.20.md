# TODO-6.20 — Demande du 2026-11-30 (boîte de réception, D-197, point 5) : page de la navigation de l'Application web en lecture seule …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-27
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-197, D-200, RG-WEB-12.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-197](../../07-decisions.md#d-197), point 5) : page de la navigation de l'Application web en lecture seule ; section « Informations » avec les données en gras ; en bas, un lien « Modification » vers une page où tout est modifiable : nom, chef de bord, journal, suppression de la navigation, ajout de notes et de photos.

## Critères d'acceptation

règle RG-WEB écrite ; aucune modification possible depuis la page en lecture ; conduite d'une navigation en cours (« Envoyer », « Terminer la navigation », SOS) gardée sur la page ([D-200](../../07-decisions.md#d-200)) ; vue de l'ami sans le lien ; essais Go ; rendu regardé à 375 px et en largeur d'ordinateur. Phrase inachevée de la demande abandonnée (D-200).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.17) : [RG-WEB-12](../../02-regles-metier.md#rg-web-12) écrite ; `server/web/navigation.html` : page en lecture seule (informations en gras, `dl.resume.infos`, exports), lien « Modification » en bas pour le navigateur hors corbeille, absent pour un ami ; page « Modification » (`GET /navigations/{id}/modification`, `web_navigation.go`, refusée à un ami et dans la corbeille) : nom, chef de bord, destination, bateau, heures, textes et suppression des éléments du journal, « Ajouter au journal », retrait d'un ami, suppression ; les formulaires y reviennent après l'envoi (`?ok=`) ; conduite d'une navigation en cours gardée sur la page de la navigation ; cahier des charges §6.2, scénario TS-WEB-12 ; essais Go (`TestRenduNavigation`, `TestRenduModifier`, `TestPageNavigationWeb` avec PostgreSQL) ; rendu regardé dans Edge sans interface (gabarits rendus avec des données d'essai, thème clair) à 390 et 1280 px.
- Débloqué (2026-11-30, [D-200](../../07-decisions.md#d-200)) : conduite d'une navigation en cours gardée sur la page en lecture ; fin de phrase inachevée abandonnée.
- Fait (2026-11-30) : RG-WEB-12 définitive (plus de mention « en attendant ») ; page en lecture d'une navigation en cours : conduite (« Envoyer un SOS », « Météo marine », « Envoyer position », note, photo, note vocale, « Terminer la navigation ») ; page « Modification » de la même navigation : ni conduite, ni bateau, ni heures (nom et chef de bord, journal) ; scénario TS-WEB-12 complété ; essai Go `TestRenduConduite` complété ; pages en lecture (390 px) et « Modification » (1280 px) d'une navigation en cours regardées dans Edge sans interface (gabarits rendus avec des données d'essai, thème clair). Reste : rendu regardé dans un vrai navigateur Internet après déploiement, thème sombre compris ; relecture par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
