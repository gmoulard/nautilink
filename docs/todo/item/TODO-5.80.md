# TODO-5.80 — Demande du 2026-12-16 (conversation, D-346, RG-NAV-45) : « Météo » ouvre directement le site choisi dans « Paramètres » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-79
- **Dépend de** : TODO-5.77

## Références

Citées dans le texte de l'action : D-346, RG-NAV-45.

## Objectif

Demande du 2026-12-16 (conversation, [D-346](../../07-decisions.md#d-346), [RG-NAV-45](../../02-regles-metier.md#rg-nav-45)) : « Météo » ouvre directement le site choisi dans « Paramètres », la météo marine de Météo-France par défaut ; MétéoSuisse ajouté à la liste.

## Critères d'acceptation

TS-NAV-36, TS-NAV-49 et TS-NAV-52 constatés en production ; « MétéoSuisse » accepté par la vérification du serveur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16) : serveur 0.2.101 (API 0.2.31), migration 43, `server/sites_meteo.go`, cadre « Météo » de `server/web/parametres.html` (page `meteo.html` retirée), `go test` réussi avec PostgreSQL ; application 0.6.10, `app/lib/screens/meteo.dart`, `app/lib/screens/compte.dart`. Essais Flutter de « Météo » adaptés (`app/test/`). `flutter analyze` et `flutter test` réussis dans les workflows du 2026-12-16 (build 669).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
