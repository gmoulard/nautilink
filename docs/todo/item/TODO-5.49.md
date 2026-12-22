# TODO-5.49 — Demande du 2026-12-06 (conversation, D-248) : boutons « Météo-France » et « Windy » côte à côte comme « Note », logo sur « Terminer la navigation », logos dans le menu ⋮

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-76
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-248.

## Objectif

Demande du 2026-12-06 (conversation, [D-248](../../07-decisions.md#d-248)) : boutons « Météo-France » et « Windy » côte à côte comme « Note », logo sur « Terminer la navigation », logos dans le menu ⋮.

## Critères d'acceptation

deux boutons côte à côte avec icône ; icône sur « Terminer la navigation » ; icône devant chaque entrée du menu ⋮ ; essais Flutter ; écrans constatés sur un téléphone.

## Notes de l'ancien format

- Fait (2026-12-06, application 0.5.42) : `app/lib/screens/navigation_reel.dart` (`BoutonCompact` pour les deux liens, `FilledButton.icon` pour la fin), `app/lib/screens/home.dart` (entrées du menu avec icône) ; textes `weatherMeteoFrance`, `weatherWindy` ; essai `navigation_reel_widget_test`. Reste : écrans constatés sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
