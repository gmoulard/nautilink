# TODO-5.81 — Demande du 2026-12-16 (conversation, capture d'écran, RG-NAV-44) : heures du graphe de « Vitesse & cap » invisibles en mode jour

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-79
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : RG-NAV-44.

## Objectif

Demande du 2026-12-16 (conversation, capture d'écran, [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : heures du graphe de « Vitesse & cap » invisibles en mode jour.

## Critères d'acceptation

heures, nœuds et grille lisibles en mode jour sur le téléphone de l'utilisateur ; mode nuit inchangé.

## Notes de l'ancien format

- Fait (2026-12-16) : application 0.6.10, `CouleursVitesseCap.jour` de `app/lib/screens/vitesse_cap_dessins.dart` (blanc sur fond blanc, remplacé par la couleur des textes). `flutter analyze` et `flutter test` réussis dans les workflows du 2026-12-16 (build 669).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
