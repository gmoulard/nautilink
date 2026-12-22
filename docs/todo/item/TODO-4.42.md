# TODO-4.42 — Demande du 2026-12-13 (conversation) : « rend le tableau plus lisible » (liste des utilisateurs de l'espace administrateur), « prends toute la largeur de l'écran dans toute l'admin »

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-78
- **Dépend de** : aucune

## Objectif

Demande du 2026-12-13 (conversation) : « rend le tableau plus lisible » (liste des utilisateurs de l'espace administrateur), « prends toute la largeur de l'écran dans toute l'admin ».

## Critères d'acceptation

pages de l'espace administrateur sur toute la largeur de l'écran ; liste des utilisateurs sans mots coupés dans les intitulés ni les dates, compte par défaut nommé par son libellé `anonyme_…` ; affichage empilé du téléphone inchangé ; `gofmt`, `go vet`, `go test`.

## Notes de l'ancien format

- Fait (2026-12-13) : serveur 0.2.87 : `server/web/static/style.css` (règles `.admin main`, `.admin th`, `td.date`, `td.nombre`, `.defilement`), `server/web/admin/admin-comptes.html` ; `server/VERSION` rempli de nouveau (vide depuis la 0.2.85). Go absent du poste : essais laissés au workflow `webSite.yml`.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
