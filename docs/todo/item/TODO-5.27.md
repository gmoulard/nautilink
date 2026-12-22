# TODO-5.27 — Question rendue par LOT-32 (D-219, point 3) : retirer de « Mon compte » de l'application mobile le réglage de notification « Position en retard » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : TODO-4.27

## Références

Citées dans le texte de l'action : D-217, D-219, RG-NOT-09.

## Objectif

Question rendue par LOT-32 ([D-219](../../07-decisions.md#d-219), point 3) : retirer de « Mon compte » de l'application mobile le réglage de notification « Position en retard », sans effet depuis l'alerte de retard ([RG-NOT-09](../../02-regles-metier.md#rg-not-09), [D-217](../../07-decisions.md#d-217)).

## Critères d'acceptation

réglage absent de « Mon compte » (textes français et anglais retirés) ; aucun envoi au serveur de ce réglage ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : interrupteur « Position en retard » retiré des notifications push de « Paramètres » (`lib/screens/compte.dart`, le seul endroit où il figurait), texte `pushLate` retiré en français et en anglais ; plus aucun envoi de `positionEnRetard` ; essai Flutter (`compte_test.dart`) ; `flutter analyze` et `flutter test` sans erreur ; application 0.5.20 (`docs/09-versions.md`, `README.md`). Reste : écran regardé sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
