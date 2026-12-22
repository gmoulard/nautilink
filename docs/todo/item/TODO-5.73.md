# TODO-5.73 — Demande du 2026-12-14 (conversation, capture d'écran, D-328, RG-NAV-44) : en mode nuit de « Vitesse & cap », aucun blanc

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-83
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-328, RG-NAV-44.

## Objectif

Demande du 2026-12-14 (conversation, capture d'écran, [D-328](../../07-decisions.md#d-328), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : en mode nuit de « Vitesse & cap », aucun blanc.

## Critères d'acceptation

sur un vrai téléphone Android et un iPhone, en mode nuit, rien de blanc ni de clair à l'écran (boutons, barres du système) ; barres du système revenues au mode jour et après « Retour aux messages ».

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-14) : application 0.6.4, fond noir des boutons `lissage` et `retour-messages` et `barresSysteme` (`SystemChrome.setEnabledSystemUIMode`) dans `app/lib/screens/vitesse_cap.dart` ; essai dans `app/test/vitesse_cap_test.dart`. Reste à constater sur les téléphones.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
