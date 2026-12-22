# TODO-6.18 — Demandes du 2026-11-27 (D-180) : toutes les cartes de l'Application web (log de nav, page de la navigation) et le PDF exporté sur fond OpenStreetMap et OpenSeaMap …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-20
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-180, RG-NAV-29, RG-WEB-11.

## Objectif

Demandes du 2026-11-27 ([D-180](../../07-decisions.md#d-180)) : toutes les cartes de l'Application web (log de nav, page de la navigation) et le PDF exporté sur fond OpenStreetMap et OpenSeaMap, avec « Fond de carte © les contributeurs d'OpenStreetMap · balisage © OpenSeaMap » ; le PDF porte le logo NautiLink en tête et le pied de page des écrans avec ses liens actifs (« NautiLink · Version bêta · Mémo sécurité en mer · Tous droits réservés · NautiLink · version · build · commit »).

## Critères d'acceptation

PDF d'essai relu (logo, carte avec son fond, liens actifs) ; cartes Web constatées dans Chromium ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-27, [RG-NAV-29](../../02-regles-metier.md#rg-nav-29) réécrite, [RG-WEB-11](../../02-regles-metier.md#rg-web-11)) : aperçu du log de nav sur le fond OpenStreetMap et OpenSeaMap avec la mention (la page de la navigation l'avait déjà) ; PDF : logo en tête (lien vers le site), carte sur le fond assemblé par le serveur (`server/dalles.go`, dalles gardées en mémoire), mention et pied de page des écrans avec liens actifs sur chaque page (`server/pdf.go`, `server/web_pdf.go`) ; PDF d'essai relu (logo, fond, 7 liens actifs) et cartes Web constatées dans Chromium, les deux avec un faux serveur de dalles (le réseau de l'essai refuse les serveurs de dalles) ; essais Go. Reste : PDF relu avec les vraies dalles, sur le serveur de pi-appliance (qui doit joindre `tile.openstreetmap.org` et `tiles.openseamap.org`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
