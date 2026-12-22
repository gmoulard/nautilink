# TODO-5.92 — Vent affiché pendant la navigation sur l'application mobile, Android et iPhone (D-373, RG-NAV-56)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-51
- **Dépend de** : TODO-1.33 (tranché), TODO-4.54

## Références

Citées dans le texte de l'action : D-373, D-377, D-394, RG-NAV-56.

## Objectif

Vent affiché pendant la navigation sur l'application mobile, Android et iPhone ([D-373](../../07-decisions.md#d-373), [RG-NAV-56](../../02-regles-metier.md#rg-nav-56)).

## Critères d'acceptation

sur l'écran de navigation, dernier vent reçu (force et rafales en nœuds, direction en degrés et en points cardinaux, heure de la prévision, « Météo-France »), mis à jour à chaque position ; sans réseau, le dernier vent reçu avec son heure ; vent dans le journal de bord par les éléments « Météo » de TODO-5.93 ([D-377](../../07-decisions.md#d-377)), plus sur chaque position ; « Vitesse & cap » : angle du vent réel par rapport à la route, présentation montrée sur maquette à l'utilisateur avant le code ; textes dans les cinq langues ; `flutter analyze` et `flutter test` ; constaté en mer, ou en voiture, sur un téléphone Android et sur un iPhone, en thème de jour et de nuit.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-17 (application 0.6.29) : `NavigationLocale.dernierVent` gardé sur le téléphone, relu de `GET /v1/navigations/{id}` (`dernierVentRecu`), ligne « Dernier vent reçu : Vent 12 nœuds, rafales 18 nœuds, 250° (OSO), prévision de 10:25 — Météo-France » sur l'écran de navigation et dans la vue ami en cours (`texteDernierVent`), textes `latestWind` et `compassPoints` (fichiers de `lib/l10n` écrits à la main) ; journal déjà fait par TODO-5.93. « Vitesse & cap » non codé : maquette `docs/maquettes/vitesse-cap-angle-vent.html` (présentations A, B, C) en attente de l'accord de l'utilisateur. Reste : choix sur la maquette puis code, `flutter analyze` et `flutter test` (Flutter absent ici), constats sur téléphones.
- Fait le 2026-12-17 (application 0.6.38) : « Vitesse & cap » montre l'angle du vent réel, présentation B choisie ([D-394](../../07-decisions.md#d-394)) : rose bateau vers le haut avec flèche (`RoseVent`), « Vent réel 50° tribord / bâbord » et vent reçu avec source et heure (`_BandeVent`, `angleVentReel`), mode nuit tout en rouge ; vent relu de `NavigationLocale.dernierVent` ; textes `windAngle*` dans les cinq langues (`lib/l10n` écrits à la main) ; essais `vitesse_cap_test.dart`. Reste : `flutter analyze` et `flutter test` (Flutter absent ici), constats sur téléphones.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
