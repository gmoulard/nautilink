# TODO-5.90 — Demande du 2026-12-17 (conversation, D-370, RG-NAV-50) : exports CSV, PDF …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-47
- **Dépend de** : TODO-4.52, TODO-5.89

## Références

Citées dans le texte de l'action : D-370, RG-NAV-50.

## Objectif

Demande du 2026-12-17 (conversation, [D-370](../../07-decisions.md#d-370), [RG-NAV-50](../../02-regles-metier.md#rg-nav-50)) : exports CSV, PDF, GPX et YAML sur l'écran de détail d'une navigation de l'application mobile, Android et iPhone.

## Critères d'acceptation

« Export : CSV PDF GPX YAML » sur l'écran de détail d'une navigation terminée (`DetailNavigationScreen` de `app/lib/screens/detail_reel.dart`), absent pendant la navigation ; mêmes fichiers que la page de la navigation du Web, demandés à l'API (TODO-4.52) puis proposés au partage du téléphone, comme ceux du log de nav (TODO-5.89) ; textes dans les cinq langues (`.arb`) ; scénario de RG-NAV-50 ; `flutter analyze` et `flutter test` ; constaté sur un téléphone Android et sur un iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-17 (application 0.6.25) : « Export : CSV PDF GPX YAML » sous les informations de `DetailNavigationScreen`, navigation terminée seulement, avec `app/lib/reel/exports.dart` (TODO-5.89), textes déjà dans les cinq langues, TS-NAV-59, essai `test/exports_test.dart` écrit. Reste : flutter analyze et flutter test (Flutter absent du poste), constat sur Android et iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
