# TODO-6.50 — Demande du 2026-12-14 (conversation, D-334, RG-NAV-44) : bouton « Vitesse & cap » dans l'Application web

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-84
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-334, RG-NAV-44.

## Objectif

Demande du 2026-12-14 (conversation, [D-334](../../07-decisions.md#d-334), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : bouton « Vitesse & cap » dans l'Application web.

## Critères d'acceptation

sur pi-appliance, la page d'une navigation en cours ouverte dans le navigateur Internet d'un téléphone en mouvement montre « Vitesse & cap » à côté de « Envoyer position » ; l'écran affiche vitesse et route qui suivent le GPS sans sauts, « — » pour la route à l'arrêt, mode nuit lisible, écran qui ne s'éteint pas (Chrome Android, Safari iPhone) ; « Retour aux messages » ramène à la page, positions automatiques toujours envoyées ; localisation refusée : la cause s'affiche.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté en local (2026-12-17) : « Vitesse & cap » s'ouvre à 1280 et 390 px (vitesse, route, vent réel, retour) ; géolocalisation refusée dans Chromium sans position : valeurs « — », rose du vent non vue en marche (serveur local 0.2.141).
- Fait (2026-12-14) : serveur 0.2.94 (`server/web/navigation.html`, `server/web/static/conduite.js`, `server/web/static/style.css`, textes anglais dans `server/langue_textes.go`, essai dans `TestRenduNavigation` de `server/web_navigation_test.go`) ; vérifié dans un navigateur avec une position simulée (portrait, paysage, mode nuit, retour). Reste à constater sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
