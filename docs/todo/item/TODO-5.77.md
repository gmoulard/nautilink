# TODO-5.77 — Demande du 2026-12-15 (conversation, capture d'écran, D-338, D-339, RG-NAV-45) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-79
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-338, D-339, RG-ADM-16, RG-NAV-45.

## Objectif

Demande du 2026-12-15 (conversation, capture d'écran, [D-338](../../07-decisions.md#d-338), [D-339](../../07-decisions.md#d-339), [RG-NAV-45](../../02-regles-metier.md#rg-nav-45), [RG-ADM-16](../../02-regles-metier.md#rg-adm-16)) : bouton « Météo » avec une liste de sites commune à tous les navigateurs, sur Android, iPhone et l'Application web ; même taille de police pour tous les boutons de l'écran de navigation.

## Critères d'acceptation

TS-NAV-36, TS-NAV-49, TS-NAV-50 et TS-ADM-15 constatés en production ; boutons de même taille sur le téléphone de l'utilisateur, texte agrandi.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-15) : serveur 0.2.98 (API 0.2.29), `server/sites_meteo.go` et ses essais, migration 40, pages `meteo.html` et `admin-sites-meteo.html` ; application 0.6.7, `app/lib/screens/meteo.dart`, `TaillePoliceBoutons` de `app/lib/theme.dart`.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
