# TODO-6.90 — Navigation de l'Application web qui continue tant que la page est ouverte, même quand elle n'est pas au premier plan (DIF-22) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-62
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : D-417, DIF-22, DIF-23, RG-WEB-05.

## Objectif

Navigation de l'Application web qui continue tant que la page est ouverte, même quand elle n'est pas au premier plan ([DIF-22](../../etudes/differences-web-iphone-android.md#dif-22), [DIF-23](../../etudes/differences-web-iphone-android.md#dif-23), [RG-WEB-05](../../02-regles-metier.md#rg-web-05)) : étudier ce que permettent les navigateurs Internet (géolocalisation et minuteries d'un onglet en arrière-plan, verrou d'écran « Screen Wake Lock » ; Chrome, Firefox, Safari sur iPhone), puis le faire dans `server/web/static/conduite.js`.

## Critères d'acceptation

étude écrite (ce qui marche et ce qui ne marche pas, navigateur par navigateur) ; positions automatiques constatées avec l'onglet en arrière-plan sur un ordinateur, un téléphone Android et un iPhone ; limites restantes dites au démarrage et dans [RG-WEB-05](../../02-regles-metier.md#rg-web-05).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : étude [navigation-web-arriere-plan.md](../../etudes/navigation-web-arriere-plan.md) (Chrome, Edge, Firefox, Chrome sur Android, Safari sur iPhone : minuteries, géolocalisation, verrou d'écran) ; `server/web/static/conduite.js` : échéance vérifiée toutes les 15 secondes (les minuteries retardées d'un onglet caché n'ajoutent plus un intervalle entier), envoi dès le retour au premier plan ; [RG-WEB-05](../../02-regles-metier.md#rg-web-05) renvoie à l'étude. Fait aussi (2026-12-18) : bandeau d'avertissement de [D-417](../../07-decisions.md#d-417) sur la page de la navigation en cours (`server/web/navigation.html`), pas de verrou d'écran ; essai `TestRenduDemarrage`. Reste : positions constatées onglet en arrière-plan sur un ordinateur, un téléphone Android et un iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
