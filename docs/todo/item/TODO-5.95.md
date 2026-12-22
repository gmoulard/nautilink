# TODO-5.95 — (Orange par défaut quand l'opérateur est inconnu, D-391, application 0.6.37 ; `flutter analyze` et `flutter test` non lancés, Flutter absent) Couverture sur les cartes de l'application mobile …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-54
- **Dépend de** : TODO-4.58, TODO-4.60, TODO-5.94

## Références

Citées dans le texte de l'action : D-391, D-396, RG-NAV-58, RG-NAV-59, RG-PRM-10.

## Objectif

(Orange par défaut quand l'opérateur est inconnu, D-391, application 0.6.37 ; `flutter analyze` et `flutter test` non lancés, Flutter absent) Couverture sur les cartes de l'application mobile : couche « Couverture » de l'opérateur du téléphone, légende et source, dalles gardées autour du départ, tronçons dont les positions sont arrivées en retard ([étude § 6 et § 7](../../etudes/couverture-reseau.md#6-avant-et-pendant-la-navigation-u3)). Règles : [RG-NAV-58](../../02-regles-metier.md#rg-nav-58), [RG-NAV-59](../../02-regles-metier.md#rg-nav-59).

## Critères d'acceptation

scénarios TS-NAV-66 et TS-NAV-67 ; couche affichée en mode avion après un démarrage avec réseau, dans le rayon gardé ; mention « Source : Arcep, Mon réseau mobile, <trimestre> » visible ; constaté sur un téléphone Android et un iPhone ; `flutter analyze` et `flutter test`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17), application 0.6.32 : bouton « Couverture » sur la carte de la navigation (`CarteSuivi` : page d'une navigation suivie, détail d'une navigation, récapitulatif), couche masquée à chaque ouverture ; dalles de l'opérateur du téléphone (`<serveur>/couverture/{opérateur}/internet/{z}/{x}/{y}.png`, zooms 5 à 13, opacité 70 %), légende des niveaux, « Source : Arcep, Mon réseau mobile, <trimestre> » (trimestre lu par `GET /v1/couverture` et gardé sur le téléphone) et mise en garde, message quand l'opérateur n'est pas réglé (RG-PRM-10) ; au démarrage d'une navigation, avec Internet, dalles gardées dans le dossier de l'application dans un rayon de 30 km autour du départ (`app/lib/reel/couverture_tuiles.dart`, `_io.dart`, `_web.dart` : dalle lue sur le téléphone avant le serveur, reprise après 60 jours, aucun avertissement) ; tronçon qui mène à une position arrivée en retard (`enRetard` des événements, RG-NAV-59) en pointillé, avec la légende « Positions arrivées en retard (pas de réseau ?) » ; textes dans les cinq langues ; essais `app/test/couverture_carte_test.dart`. Reste : la carte de choix de la destination (aperçu avant le départ) n'a pas la couche ; `flutter analyze` et `flutter test` non lancés (Flutter absent de l'environnement de l'agent) ; constat sur un Android et un iPhone, en mode avion après un démarrage avec réseau (TS-NAV-66, TS-NAV-67).
- Fait (2026-12-17, application 0.6.39, [D-396](../../07-decisions.md#d-396)) : légende « transparent : zone inconnue de l'Arcep » (`coverageNone`, cinq langues).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
