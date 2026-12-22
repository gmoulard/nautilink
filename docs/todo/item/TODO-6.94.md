# TODO-6.94 — « Polaire en direct » de l'Application web comme sur l'iPhone (DIF-29, RG-NAV-63) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-62
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : D-417, D-418, DIF-29, RG-NAV-63.

## Objectif

« Polaire en direct » de l'Application web comme sur l'iPhone ([DIF-29](../../etudes/differences-web-iphone-android.md#dif-29), [RG-NAV-63](../../02-regles-metier.md#rg-nav-63)) : vitesse et route de la géolocalisation environ chaque seconde, lissées comme « Vitesse & cap », un point toutes les 5 secondes moteur arrêté, points gardés dans le navigateur Internet et jamais envoyés, écran gardé allumé, mode nuit.

## Critères d'acceptation

polaire qui bouge en direct pendant une navigation, sans attendre les positions automatiques ; regardée sur un téléphone, mode nuit compris.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `server/web/static/polaire-direct.js` : pour le navigateur pendant la navigation, vitesse et route de la géolocalisation (`watchPosition`), lissées en « Réactif » comme « Vitesse & cap » ; toutes les 5 secondes, moteur arrêté, un point avec le vent du dernier point du serveur, dessiné sur la polaire (dernier en rouge, les autres pâlissant sur 10 minutes), gardé dans le navigateur Internet (`localStorage`, par navigation) et jamais envoyé ; écran gardé allumé (Screen Wake Lock) ; échelle et centre du dessin dans l'image (`data-echelle`, `server/polaire_direct.go`) ; essai `TestPolaireDirecte…` (attributs). Fait (2026-12-21, serveur 0.2.199) : points dessinés dès le cercle vide (centre et rayon toujours dans l'image, échelle ronde prise sur les points locaux), points locaux dans « Rejouer » jusqu'au moment de chaque image, effacés du navigateur Internet à l'ouverture d'une navigation terminée, mode nuit rouge sur noir de la polaire ; essai `TestSvgPolaireDirecte` (cercle vide) ; regardé dans Chrome sans écran (polaire de jour et de nuit). Reste : vent du moment pris au dernier point du serveur (pas de fichier météo GRIB lu par la page) ; polaire regardée bouger sur un téléphone pendant une vraie navigation.
- Tranché le 2026-12-18 ([D-418](../../07-decisions.md#d-418)) : « Vitesse & cap » et « Polaire en direct » du Web gardent l'écran allumé tant qu'ils sont ouverts (verrou de `conduite.js` et de `polaire-direct.js`, déjà en place) ; la page de la navigation, non ([D-417](../../07-decisions.md#d-417)).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
