# TODO-6.91 — « Reprendre la dernière navigation » sur l'accueil de l'Application web, comme sur l'iPhone (DIF-30) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-62
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : DIF-30, RG-NAV-12, RG-NAV-33.

## Objectif

« Reprendre la dernière navigation » sur l'accueil de l'Application web, comme sur l'iPhone ([DIF-30](../../etudes/differences-web-iphone-android.md#dif-30), [RG-NAV-12](../../02-regles-metier.md#rg-nav-12), [RG-NAV-33](../../02-regles-metier.md#rg-nav-33)).

## Critères d'acceptation

bouton affiché quand une navigation du compte est en cours ; il rouvre sa page de conduite ; essais de rendu Go.

## Notes de l'ancien format

- Fait (2026-12-18) : accueil (`server/web/tableau.html`) : bouton « Reprendre la dernière navigation » sous « Démarrer navigation » quand une navigation dont le compte est le navigateur est en cours (la plus récemment démarrée, `Reprendre` de `tableauDeBord`, `server/web_navigations.go`), vers sa page de conduite ; essai `TestRenduReprendre`. Reste : constat dans un navigateur avec une vraie navigation en cours.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
