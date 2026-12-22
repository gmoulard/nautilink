# TODO-5.69 — Demande du 2026-12-13 (conversation, D-319, RG-NAV-44) : bouton « Vitesse & cap » à côté de « Envoyer position » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-83
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-319, D-320, D-321, RG-NAV-44.

## Objectif

Demande du 2026-12-13 (conversation, [D-319](../../07-decisions.md#d-319), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : bouton « Vitesse & cap » à côté de « Envoyer position » ; écran de la vitesse en nœuds et de la route en degrés en direct, chacune sur une moitié de l'écran ; petit bouton rouge pour le mode nuit (fond noir, gros caractères rouges) ; « Retour aux messages ».

## Critères d'acceptation

sur un vrai téléphone Android et un iPhone en mouvement, vitesse et route suivent le GPS environ chaque seconde, sans sauts, la route sans saut au passage du nord ; « — » à l'arrêt pour la route ; mode nuit lisible dans le noir ; écran qui ne s'éteint pas tant que « Vitesse & cap » est ouvert, puis se met en veille comme d'habitude après « Retour aux messages » ; « Retour aux messages » ramène à l'écran de navigation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-13) : application 0.5.70, filtre et écran gardé allumé en 0.5.71 (`app/lib/screens/vitesse_cap.dart`, `app/lib/screens/navigation_reel.dart`, `MesureVitesse`, `VitesseRoute` et `mesuresVitesse()` de `app/lib/depot/depot.dart`, `app/lib/reel/gps.dart`, filtre `app/lib/reel/filtre_vitesse.dart` ([D-320](../../07-decisions.md#d-320)), écran gardé allumé par `wakelock_plus` ([D-321](../../07-decisions.md#d-321)), essais `app/test/vitesse_cap_test.dart`). Libellés générés écrits à la main : `flutter analyze` et `flutter test` pas lancés (Flutter absent du poste).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
