# TODO-5.107 — « Corbeille » dans « Paramètres » de l'application (DIF-66, RG-NAV-20) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-65
- **Dépend de** : TODO-1.40

## Références

Citées dans le texte de l'action : D-416, DIF-66, RG-NAV-20, RG-NAV-30.

## Objectif

« Corbeille » dans « Paramètres » de l'application ([DIF-66](../../etudes/differences-web-iphone-android.md#dif-66), [RG-NAV-20](../../02-regles-metier.md#rg-nav-20), [RG-NAV-30](../../02-regles-metier.md#rg-nav-30)) : navigations supprimées, « Restaurer ».

## Critères d'acceptation

navigation supprimée sur le téléphone visible dans la corbeille du téléphone et du Web, et restaurable des deux côtés ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : « Corbeille » dans « Paramètres », après « Bateaux » ([D-416](../../07-decisions.md#d-416)) : écran `CorbeilleScreen` (`GET /v1/corbeille`), nom, bateau, début et date de suppression définitive, « Restaurer » (`POST /v1/navigations/{id}/restauration`) ; textes de la page du Web dans les cinq langues ; essai `test/mon_compte_test.dart`. Reste : constater sur un téléphone qu'une navigation supprimée sur le téléphone se voit et se restaure aussi sur le Web.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
