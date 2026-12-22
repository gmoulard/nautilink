# TODO-6.64 — « Polaire en direct » sur l'Application web (D-384, RG-NAV-63) : page de la polaire de la navigation en cours …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-55
- **Dépend de** : TODO-4.63

## Références

Citées dans le texte de l'action : D-384, RG-NAV-63.

## Objectif

« Polaire en direct » sur l'Application web ([D-384](../../07-decisions.md#d-384), [RG-NAV-63](../../02-regles-metier.md#rg-nav-63)) : page de la polaire de la navigation en cours, mise à jour à chaque position, traînée, « Rejouer » ; « Rejouer la polaire » sur la page d'une navigation terminée.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Critère d'acceptation : dans un vrai navigateur, la page suit la navigation en cours et « Rejouer » montre la construction de la polaire.
- Fait (2026-12-17), serveur 0.2.126 : `server/web/polaire-direct.html`, `server/web/static/polaire-direct.js` (image relue toutes les 30 secondes, « Rejouer » : 40 images en 10 secondes), bouton à côté de « Vitesse & cap », « Polaire en direct » pour les amis qui suivent, « Rejouer la polaire » sous « Polaire de la navigation ». Reste à constater : dans un vrai navigateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
