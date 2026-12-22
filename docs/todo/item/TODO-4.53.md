# TODO-4.53 — Polaire des vitesses et fréquence réglable : serveur et API (D-371, D-372, RG-NAV-51 à RG-NAV-54)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-49
- **Dépend de** : TODO-1.32 (tranché), TODO-4.54

## Références

Citées dans le texte de l'action : D-371, D-372, D-373, RG-BAT-01, RG-NAV-05, RG-NAV-42, RG-NAV-51, RG-NAV-52, RG-NAV-53, RG-NAV-54, RG-PRM-12.

## Objectif

Polaire des vitesses et fréquence réglable : serveur et API ([D-371](../../07-decisions.md#d-371), [D-372](../../07-decisions.md#d-372), RG-NAV-51 à RG-NAV-54).

## Critères d'acceptation

vitesse et route du GPS acceptées avec les positions automatiques (`Position` de `docs/api/openapi.yaml`, migration) ; vitesse sur le fond calculée entre deux positions quand elles manquent ; vent de chaque position (TODO-4.54) ; polaire d'un bateau calculée (cases de 10°, forces 6, 8, 10, 12, 16, 20 et 25 nœuds, 90e centile, 3 points au moins, positions sans GPS, choisies sur la carte et événements masqués écartés) et donnée par l'API avec les droits du log de nav ; polaire dans le PDF du log de nav (TODO-4.52) ; essais Go avec PostgreSQL ; scénarios de RG-NAV-51 et RG-NAV-52.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Ajouts de D-372 : vitesse et route aussi avec les positions manuelles ; fréquence de 30 s, 1 min, 2 min ou 5 min au démarrage et dans « Paramètres navigation », fréquence par défaut dans les paramètres généraux (RG-NAV-05, RG-NAV-42, RG-PRM-12 ; champ en secondes, les anciennes versions gardant `frequenceMinutes`) ; événements « Moteur », « Voilure » et « Vent » (RG-NAV-53) ; voiles dans la fiche bateau (RG-BAT-01) ; vent saisi qui l'emporte, positions au moteur écartées, côté (tribord ou bâbord amures) de chaque point ; polaire d'une navigation en plus de celle du bateau, par voilure, forces classiques ou de la navigation (RG-NAV-52) ; export « Polaire » du log de nav et d'une navigation, aussi par l'API (RG-NAV-54) ; nombre d'appels à Météo-France mesuré à 30 s de fréquence ; scénarios de RG-NAV-53 et RG-NAV-54.
- Tranché le 2026-12-17 ([D-373](../../07-decisions.md#d-373)) : le vent de la polaire est celui de chaque position, relevé par TODO-4.54 ; pas de relevé par heure.
- À vérifier d'abord : nombre d'appels à Météo-France par heure de navigation et limites de son service ; jusqu'à quand les calculs d'une heure passée restent disponibles (vent des navigations déjà enregistrées). Ce qui ne peut pas être relevé est dit, sans rien inventer.
- Fait le 2026-12-17 (branche `polaire-d372`, serveur 0.2.126, API 0.2.43, migration 51) : `server/polaire.go` (calcul, SVG, export routage), `polaire_donnees.go` (points, « Moteur », « Voilure », « Vent », vent de Météo-France gardé avec chaque position par `ventsDesPositions`, TODO-4.54), `polaire_routes.go` (`GET …/polaire` et `polaire.pol`), `polaire_pdf.go` (polaire dans le PDF du log) ; fréquence en secondes (`frequenceSecondes`) au démarrage, dans les paramètres généraux et « Paramètres navigation » ; voiles de la fiche ; `openapi.yaml` ; TS-NAV-69 à TS-NAV-72 ; essais Go `TestPolaireAPI`, `TestVentsPolaire`, `TestPolaireWeb` et ceux de `polaire_test.go` passés avec PostgreSQL. Fusion avec main (serveur 0.2.126) : le relevé par heure de la branche (table `vents_navigation`, tâche `ventsPolaire`) est retiré, la polaire prend le vent gardé avec chaque position automatique (TODO-4.54) ; la première polaire de main (serveur 0.2.122 et 0.2.123, application 0.6.26) est remplacée par celle-ci. Reste : nombre d'appels à Météo-France à 30 s non mesuré ; essai réel sur le serveur déployé.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
