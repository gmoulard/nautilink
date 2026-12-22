# TODO-6.92 — Reprise d'une navigation en cours par la page de l'Application web, sans question (DIF-32, RG-NAV-33) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-62
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : DIF-32, RG-NAV-33, RG-NAV-39.

## Objectif

Reprise d'une navigation en cours par la page de l'Application web, sans question ([DIF-32](../../etudes/differences-web-iphone-android.md#dif-32), [RG-NAV-33](../../02-regles-metier.md#rg-nav-33), [RG-NAV-39](../../02-regles-metier.md#rg-nav-39)) : la page qui rouvre une navigation en cours en envoie les positions automatiques d'office.

## Critères d'acceptation

navigation démarrée sur un téléphone reprise par la page, positions automatiques parties de la page ; l'autre appareil continue aussi d'envoyer ses positions (TODO-1.41) ; essais Go.

## Notes de l'ancien format

- Fait (2026-12-18) : la page de la navigation en cours (`server/web/navigation.html`) porte toujours `#positions-auto` : `conduite.js` envoie les positions automatiques d'office, sans question, même quand la navigation est rattachée au téléphone associé (qui continue d'envoyer les siennes ; le serveur accepte les deux) ; essai de rendu `TestRenduConduite`/démarrage mis à jour. Reste : navigation démarrée sur un téléphone, reprise par la page, positions des deux appareils constatées.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
