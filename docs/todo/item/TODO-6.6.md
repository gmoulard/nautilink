# TODO-6.6 — Vue de l'ami (RG-PAR-07, RG-PAR-08)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-13
- **Dépend de** : TODO-6.2, TODO-4.3

## Références

Citées dans le texte de l'action : D-164, RG-PAR-06, RG-PAR-07, RG-PAR-08, RG-SOS-20.

## Objectif

Vue de l'ami (RG-PAR-07, RG-PAR-08).

## Critères d'acceptation

lecture seule ; fiche bateau, autres amis et export visibles ; plus rien après un retrait.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : vue du suiveur faite avec TODO-6.1 à TODO-6.4 (tableau de bord « Comme suiveur », page de la navigation en lecture seule avec fiche du bateau, suiveurs et contacts SOS, alertes SOS, journal, export PDF) ; ajouts : mention « Navigation de <navigateur> : vous la suivez en lecture seule. » en tête de la page (`server/web/navigation.html`), historique des alertes SOS du suiveur (TODO-6.5, RG-SOS-20) ; essais Go (`server/web_suiveur_test.go`) : rendu, et avec PostgreSQL (réussis le 2026-11-26 avec PostgreSQL 16) périmètre *navigation* limité à sa navigation, périmètre *navigateur*, formulaires absents, PDF, plus rien (page, PDF, tableau de bord) après le retrait global (RG-PAR-06). Lecture de RG-PAR-08 (suiveurs de la navigation consultée) confirmée par l'utilisateur : [D-164](../../07-decisions.md#d-164). Reste : essai dans un vrai navigateur Internet.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
