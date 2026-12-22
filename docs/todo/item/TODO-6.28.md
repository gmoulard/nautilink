# TODO-6.28 — Demande du 2026-12-02 (boîte de réception, « tous les boutons appli et web doivent avoir les mêmes couleurs ») …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-31
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-207, RG-WEB-10.

## Objectif

Demande du 2026-12-02 (boîte de réception, « tous les boutons appli et web doivent avoir les mêmes couleurs ») : tous les boutons de l'Application web et de l'espace administrateur selon la palette unique de [D-207](../../07-decisions.md#d-207), point 3 (action et choisi `#0B7F86` texte blanc, non choisi `#D9F2F3` texte marine, liens seuls en bleu, thème sombre `#2BC0C6` / `#1B4A73`) : menus (« Log de nav », « Bateaux », « Contacts »… ; « Tableau de bord », « Utilisateurs », « Bateaux »…) en turquoise clair, page ouverte en turquoise foncé ; boutons d'action en turquoise foncé au lieu du bleu `#1565C0` ; bouton SOS toujours rouge.

## Critères d'acceptation

aucun bouton hors de la palette dans `server/web/` (recherche de `#1565C0` et des variables de bouton) ; page ouverte en turquoise foncé dans les deux menus ; thème sombre et écran de téléphone vérifiés ; `go test ./...` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : `server/web/static/style.css` : `--action` et `--bouton` en turquoise foncé (`#0B7F86`, sombre `#2BC0C6`), nouvelle variable `--lien` (bleu) pour les liens et le contour de focus, menu `--menu` / `--menu-actif` en turquoise clair et foncé (la surcharge blanche et bleu foncé du look du 2026-11-30 retirée), boutons « secondaire » (« Menu », « Annuler », « Se déconnecter » de l'administration) en turquoise clair, filtres du Log de nav (« Toutes », « Comme navigateur », « Mes amis en mer ») en boutons de choix ; administration : entrées du menu en pilules, page ouverte marquée par `aria-current` (`Rubrique` de `donneesAdmin`, `rubriqueAdminDe`, essai `TestMenuAdmin`), « Log de nav » en bouton d'action ; [RG-WEB-10](../../02-regles-metier.md#rg-web-10) et TS-WEB-10 passés au turquoise. Plus de `#1565C0` sur un bouton (reste sur une vague décorative des écrans d'accès). Boutons Google et Apple laissés à leurs couleurs imposées. `gofmt`, `go vet` sans remarque ; `go test` : seul `TestCourrielJournalise` échoue en local (Go 1.26 met la réponse du relais entre guillemets), sans lien avec ce changement. Reste : rendu regardé sur le serveur déployé (Application web et administration, thème clair et sombre, téléphone).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
