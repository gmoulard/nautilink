# TODO-5.96 — Carte des trous de réseau dans l'application mobile : réglage « Contribuer à la carte des trous de réseau » dans « Paramètres » (RG-PRM-11) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-54
- **Dépend de** : TODO-4.61, TODO-5.95

## Références

Citées dans le texte de l'action : RG-NAV-60, RG-PRM-11.

## Objectif

Carte des trous de réseau dans l'application mobile : réglage « Contribuer à la carte des trous de réseau » dans « Paramètres » ([RG-PRM-11](../../02-regles-metier.md#rg-prm-11)), cases « Réseau souvent absent » avec la couche « Couverture » ([RG-NAV-60](../../02-regles-metier.md#rg-nav-60)).

## Critères d'acceptation

scénarios TS-NAV-68 et TS-PRM-14 ; textes dans les cinq langues ; `flutter analyze` et `flutter test`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17), application 0.6.33 : « Contribuer à la carte des trous de réseau » dans « Paramètres » (réglage du compte, coché par défaut, `contribuerTrousReseau` de `PATCH /v1/compte`, mêmes textes que le Web, RG-PRM-11) ; avec la couche « Couverture » de la carte de la navigation, dalles `<serveur>/couverture/trous/{z}/{x}/{y}.png` (cases de 100 m, RG-NAV-60) et légende « Réseau souvent absent (positions des utilisateurs) » ; textes dans les cinq langues ; essais `app/test/couverture_carte_test.dart`, `app/test/compte_test.dart`. Reste : `flutter analyze` et `flutter test` non lancés (Flutter absent de l'environnement de l'agent) ; constat sur un téléphone Android et un iPhone (TS-NAV-68, TS-PRM-14).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
