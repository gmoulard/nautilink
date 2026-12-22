# TODO-6.10 — Demandes du 2026-11-26 (boîte de réception) : « Log de nav de <bateau> » sous le filtre, une ligne par navigation, fenêtre de détail au survol, logo devant « NautiLink » …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-82
- **Dépend de** : TODO-6.1

## Références

Citées dans le texte de l'action : D-156.

## Objectif

Demandes du 2026-11-26 (boîte de réception) : « Log de nav de <bateau> » sous le filtre, une ligne par navigation, fenêtre de détail au survol, logo devant « NautiLink » ([D-156](../../07-decisions.md#d-156)).

## Critères d'acceptation

page conforme à D-156 dans un vrai navigateur Internet ; essais Go.

## Notes de l'ancien format

- Fait (2026-11-26) : `server/web_navigations.go` (`titreLog`, `parBateau`), `server/web/tableau.html`, `server/web/static/style.css`, logo `server/web/static/logo-nautilink.png` (copie réduite de `site/assets/logo-nautilink.png`) dans `server/web/cadre.html`, menu « Log de nav » ; essais `TestTitreLog`, `TestRenduTableau`, `TestTableauDeBordWeb` (avec PostgreSQL, réussi) ; rendu et survol vérifiés dans Chromium sur une page rendue avec des données d'essai. Reste : relecture par l'utilisateur ; déploiement du serveur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
