# TODO-6.93 — « Vitesse & cap » de l'Application web comme sur l'iPhone (DIF-27, DIF-28) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-62
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : D-320, D-326, DIF-27, DIF-28, RG-NAV-44, RG-NAV-47.

## Objectif

« Vitesse & cap » de l'Application web comme sur l'iPhone ([DIF-27](../../etudes/differences-web-iphone-android.md#dif-27), [DIF-28](../../etudes/differences-web-iphone-android.md#dif-28), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44), [RG-NAV-47](../../02-regles-metier.md#rg-nav-47)) : deux moitiés (vitesse avec son graphe sur 2 heures, route avec sa boussole), barres « GPS » et « Vitesse », pleine page au toucher, lissage « Réactif », écran gardé allumé, mode nuit ; unité de vitesse choisie dans « Paramètres ».

## Critères d'acceptation

écran comparé côte à côte avec celui de l'iPhone ; filtre de [D-320](../../07-decisions.md#d-320) gardé ; regardé sur un téléphone, mode nuit compris.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `server/web/navigation.html`, `server/web/static/conduite.js`, `style.css` : bouton « Réactif » (3 s) ; graphe de la vitesse filtrée derrière le chiffre, depuis l'ouverture et sur 2 heures au plus, coupé sans mesure ; boussole fixe nord en haut (graduations 5°, degrés 30°, N E S W), pointe rouge ; toucher une moitié l'affiche seule, de nouveau les deux ; mode nuit en rouge ; filtre de D-320 et verrou d'écran gardés ; essai `TestRenduDemarrage`. Fait (2026-12-21, serveur 0.2.198) : heures hh:mm sous le graphe (toutes les 5, 10, 15, 30 ou 60 minutes, quatre au plus), barres « GPS » (vitesse et route mesurées) et « Vitesse » / « Route » (filtrées) au bord droit, place laissée à droite de la courbe comme dans l'application, légende des barres, courbe « Cap des 10 dernières minutes » derrière la boussole (routes déroulées, axe en nombres ronds comme `echelleRoute`), refaite avec le journal du GPS à l'ouverture ; regardé dans Chrome sans écran avec un GPS simulé, jour et nuit (pas sur un téléphone). Reste : seuils de D-326 (précision 0,5 m/s, 1 m/s², pondération) à revoir ; écran comparé à l'iPhone sur un téléphone, mode nuit compris.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
