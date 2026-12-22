# TODO-4.11 — Lien « Météo marine » vers la recherche de Météo-France sur la commune la plus proche de la dernière position connue (RG-NAV-37, D-169)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-74
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-169, RG-JRN-10, RG-NAV-37.

## Objectif

Lien « Météo marine » vers la recherche de Météo-France sur la commune la plus proche de la dernière position connue ([RG-NAV-37](../../02-regles-metier.md#rg-nav-37), [D-169](../../07-decisions.md#d-169)).

## Critères d'acceptation

`https://meteofrance.com/recherche/<commune>`, la commune étant celle du journal (RG-JRN-10), encodée dans l'adresse ; le serveur donne ce lien (page de la navigation de l'Application web, et à l'application mobile par l'API) ; sans position, la page générale ; essais. Partie application mobile : à faire après la reprise des applications mobiles.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-27) : serveur : champ `meteoMarine` des navigations dans l'API (`server/navigations.go`, `lienMeteoMarine` dans `server/web_alertes.go`), lien de la page de la navigation en cours de l'Application web (`server/web/navigation.html`) ; essais `TestLienMeteoMarine` et `TestLiensRelectureWeb`. Reste : partie application mobile ; constat sur une vraie navigation.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
