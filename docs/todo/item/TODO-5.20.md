# TODO-5.20 — Demande du 2026-12-02 (« tous les boutons appli et web doivent avoir les mêmes couleurs ») : tous les boutons de l'application mobile …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-31
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-207.

## Objectif

Demande du 2026-12-02 (« tous les boutons appli et web doivent avoir les mêmes couleurs ») : tous les boutons de l'application mobile (`app/lib/theme.dart` et écrans) selon la palette unique de [D-207](../../07-decisions.md#d-207), point 3 (action et choisi `#0B7F86` texte blanc, non choisi `#D9F2F3` texte marine, liens seuls en bleu, thème sombre `#2BC0C6` / `#1B4A73`) : boutons d'action, boutons de choix (fréquence, filtres, types d'envoi…), menus ; bouton SOS toujours rouge.

## Critères d'acceptation

aucun bouton de l'application mobile hors de la palette (recherche des couleurs dans `app/lib/`) ; `flutter analyze` et `flutter test` sans erreur ; captures des écrans touchés en thème clair et sombre ; nouvelle construction de l'application.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : `app/lib/theme.dart` : couleurs `NlColors.choice` / `onChoice` (`#D9F2F3` / `#0B2A55`, sombre `#1B4A73` / `#E3EEF7`) ; boutons pleins (action) en turquoise foncé comme avant, boutons à contour (non choisi) en turquoise clair au lieu du blanc, boutons sans fond (« Annuler »…) en texte turquoise foncé au lieu du bleu, thèmes ajoutés pour `ElevatedButton`, `FloatingActionButton`, `SegmentedButton` (filtres de « Mes navigations », type de note) et `ChoiceChip` (filtres de « Mes amis en mer ») : choisi en turquoise foncé, non choisi en turquoise clair ; « Supprimer » du détail d'une navigation en rouge foncé `#B3261E` (AA sur le turquoise clair) ; SOS inchangé (rouge). Essai `test/theme_test.dart` (couleurs résolues de chaque bouton, thème clair et sombre). Reste : `flutter analyze` et `flutter test` (ni Flutter ni Docker sur le poste de cette session : faits par le workflow « Site GitHub Pages » avant la construction), puis captures de l'application construite (démarrage d'une navigation, « Mes navigations », « Mes amis en mer », fenêtre de note) en thème clair et sombre.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
