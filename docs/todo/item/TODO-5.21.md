# TODO-5.21 — Signalement de l'utilisateur du 2026-12-02 (capture de « Démarrer navigation », application 0.5.19, build 105) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-31
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-144, RG-PRM-08.

## Objectif

Signalement de l'utilisateur du 2026-12-02 (capture de « Démarrer navigation », application 0.5.19, build 105) : les étiquettes « Personnes à bord » et « Fréquence d'envoi automatique » ne se lisent pas. L'étiquette flottante d'un champ est posée sur son bord, hors de son fond blanc, donc sur la photo de mer, en gris clair (`InputDecorator` et `DropdownButtonFormField` de `app/lib/screens/navigation_reel.dart`). Défaut d'apparence, sans nouvelle règle : rendre lisibles toutes les étiquettes flottantes des champs posés sur l'image de fond, une seule fois dans l'`inputDecorationTheme` de `app/lib/theme.dart` (thème clair et sombre), avec un contraste AA sur n'importe quel fond, celui que l'utilisateur pose compris (TODO-4.21, RG-PRM-08).

## Critères d'acceptation

étiquettes lisibles sur l'écran de démarrage et sur les autres écrans à champs, en thème clair et sombre ; essai de widget.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Modifié (2026-12-02) : `floatingLabelStyle` de l'`inputDecorationTheme` : texte bleu marine `#0B2A55` (sombre `#E3EEF7`) en gras sur la couleur des champs (blanc, sombre `#15314D`), rouge foncé en cas d'erreur ; vaut pour tous les champs (la démonstration, figée, n'est pas reconstruite, [D-144](../../07-decisions.md#d-144)). Essai de widget ajouté dans `test/theme_test.dart` (« étiquette flottante sur fond de champ », thème clair et sombre), pas encore exécuté. Reste : `flutter analyze` et `flutter test` (pas de Flutter sur le poste de cette session ; lancés par le workflow « Site GitHub Pages »), puis capture de « Démarrer navigation » dans l'application construite, en thème clair et sombre, avec et sans fond personnel.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
