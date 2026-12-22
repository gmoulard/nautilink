# TODO-4.61 — (fait côté Go, serveur 0.2.131, API 0.2.46 : `server/couverture_trous.go`, table `trous_reseau`, colonne `utilisateurs.trous_reseau`, essai avec PostgreSQL passé) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-54
- **Dépend de** : TODO-4.60

## Références

Citées dans le texte de l'action : D-382, RG-DON-03, RG-DON-04, RG-NAV-60, RG-PRM-11.

## Objectif

(fait côté Go, serveur 0.2.131, API 0.2.46 : `server/couverture_trous.go`, table `trous_reseau`, colonne `utilisateurs.trous_reseau`, essai avec PostgreSQL passé ; reste à voir sur de vraies navigations) Carte des trous de réseau vécus ([RG-NAV-60](../../02-regles-metier.md#rg-nav-60), [RG-DON-04](../../02-regles-metier.md#rg-don-04), [D-382](../../07-decisions.md#d-382)) : tâche qui compte, par case de 100 m, les navigations et les comptes ayant eu une position arrivée en retard (comptes qui n'ont pas refusé, [RG-PRM-11](../../02-regles-metier.md#rg-prm-11), sorties de Roadlink comprises), sans heure ni identifiant ; dalles des cases au-dessus du seuil ; champ du réglage dans l'API.

## Critères d'acceptation

scénarios TS-NAV-68 et TS-PRM-14 en essais Go ; table de comptage sans colonne d'heure, de compte ni de navigation ; base légale et texte de la politique de confidentialité vérifiés avant la mise en service ([RG-DON-03](../../02-regles-metier.md#rg-don-03)) ; `openapi.yaml` à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
