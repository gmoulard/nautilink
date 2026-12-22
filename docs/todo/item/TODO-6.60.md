# TODO-6.60 — Élément « Météo » du journal de bord sur l'Application web (D-377, RG-NAV-57)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-52
- **Dépend de** : TODO-4.56. Remplace, pour le journal, le vent sur chaque position de TODO-6.59

## Références

Citées dans le texte de l'action : D-377, RG-NAV-57.

## Objectif

Élément « Météo » du journal de bord sur l'Application web ([D-377](../../07-decisions.md#d-377), [RG-NAV-57](../../02-regles-metier.md#rg-nav-57)).

## Critères d'acceptation

élément « Météo » dans le journal de la page d'une navigation, pour le navigateur et ses amis, mis à jour en direct avec la page ; textes dans les cinq langues ; essais Go ; page regardée sur le serveur déployé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-17 (serveur 0.2.124) : libellé « Météo » et texte du vent (`meteoDans`, `server/web_navigation.go`, `server/web/navigation.html`), textes espagnol, italien, allemand et anglais.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
