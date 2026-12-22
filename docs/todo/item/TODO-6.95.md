# TODO-6.95 — Proposition de terminer sur la page de la navigation de l'Application web (DIF-36, RG-NAV-24) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-62
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : DIF-36, RG-NAV-24.

## Objectif

Proposition de terminer sur la page de la navigation de l'Application web ([DIF-36](../../etudes/differences-web-iphone-android.md#dif-36), [RG-NAV-24](../../02-regles-metier.md#rg-nav-24)) : après 2 heures sans s'éloigner de plus de 10 mètres, « Terminer la navigation » ou « Continuer ».

## Critères d'acceptation

même règle que l'application mobile (TODO-5.103) ; jamais de fin d'office ; nouvelle proposition 2 heures après « Continuer » ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : fenêtre « Navigation terminée ? » de la page de la navigation en cours (`server/web/navigation.html`), « Vous ne vous êtes pas éloigné de plus de 10 mètres depuis 2 heures. », « Terminer la navigation » (ouvre la confirmation habituelle) ou « Continuer » (nouvelle proposition 2 heures plus tard) ; `server/web/static/conduite.js` la propose d'après les positions automatiques de la page (distance de chacune au point d'ancrage, ancrage remis à zéro au-delà de 10 m ; compte repris à l'ouverture de la page) ; jamais de fin d'office ; essai `TestRenduProposerFin`. Reste : constat sur une vraie navigation (2 heures à quai, puis « Continuer »).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
