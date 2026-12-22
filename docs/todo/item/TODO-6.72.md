# TODO-6.72 — Log affiché à la fin d'une navigation : même format et mêmes informations que la page d'une navigation ouverte depuis la liste des navigations (log de nav) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-85
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : RG-NAV-13, RG-NAV-14.

## Objectif

Log affiché à la fin d'une navigation : même format et mêmes informations que la page d'une navigation ouverte depuis la liste des navigations (log de nav), sur l'Application web et sur les applications mobiles (« Boutons de l'interface » de `CLAUDE.md`). Demande de l'utilisateur du 2026-12-17.

## Critères d'acceptation

écarts relevés entre l'écran de fin et la consultation d'une navigation terminée, puis supprimés (de préférence un seul gabarit ou widget partagé) ; règle mise à jour ; essais Go et Flutter ; écrans regardés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17) : Web déjà identique (la fin renvoie sur la page de la navigation) ; mobile : avec la fin reçue, « Terminer la navigation » ouvre `DetailNavigationScreen` (écran de la liste) avec retour à l'accueil, au lieu de `RecapitulatifScreen`, gardé hors ligne (RG-NAV-14) ; RG-NAV-13 mise à jour ; essais Flutter passés. Reste : regarder les écrans.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
