# TODO-6.112 — Application web : la même demande « À quelle heure la navigation s'est-elle réellement terminée ? » après « Terminer la navigation » répondu à la proposition de la page de la navigation en cours …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-70
- **Dépend de** : TODO-6.95

## Références

Citées dans le texte de l'action : D-454, RG-NAV-24.

## Objectif

Application web : la même demande « À quelle heure la navigation s'est-elle réellement terminée ? » après « Terminer la navigation » répondu à la proposition de la page de la navigation en cours ([D-454](../../07-decisions.md#d-454), [RG-NAV-24](../../02-regles-metier.md#rg-nav-24)).

## Critères d'acceptation

mêmes règles que l'application mobile (TODO-5.122), dans la fenêtre « Navigation terminée ? » (`server/web/navigation.html`, `server/web/static/conduite.js`) ; heure proposée modifiable, fin enregistrée à l'heure donnée, positions d'après masquées du tracé ; aucune question quand le navigateur termine de lui-même ; cinq langues ; essais Go ; constaté dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-21, serveur 0.2.195) : champ « À quelle heure la navigation s'est-elle réellement terminée ? » (`finReelle`, `hh:mm`) caché dans la fenêtre de confirmation (`server/web/navigation.html`), montré et rempli par `static/conduite.js` avec le début de l'immobilité seulement après « Terminer la navigation » de la proposition ; `finReelleWeb` (`server/web_conduite.go`) : heure du jour, veille si elle est à venir, jamais avant le début. Constaté : essais Go `TestFinReelleWeb`, `TestRenduProposerFin`, traductions des 5 langues ; `node --check`. Reste : essai dans un navigateur Internet ; le début de l'immobilité est gardé en mémoire par la page (perdu si elle est rechargée : l'heure proposée est alors celle du moment) ; essais avec PostgreSQL non lancés.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
