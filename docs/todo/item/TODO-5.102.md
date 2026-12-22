# TODO-5.102 — Reprise d'une navigation en cours sans question (DIF-32, RG-NAV-33) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-63
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : DIF-32, RG-NAV-33, RG-NAV-39.

## Objectif

Reprise d'une navigation en cours sans question ([DIF-32](../../etudes/differences-web-iphone-android.md#dif-32), [RG-NAV-33](../../02-regles-metier.md#rg-nav-33), [RG-NAV-39](../../02-regles-metier.md#rg-nav-39)) : plus de question « Envoyer les positions automatiques depuis ce téléphone ? » ; le téléphone qui reprend la navigation envoie les positions automatiques d'office.

## Critères d'acceptation

navigation démarrée sur le Web ou sur un autre téléphone reprise sans question, positions automatiques parties du téléphone ; l'autre appareil continue aussi d'envoyer ses positions (TODO-1.41) ; `flutter analyze` et `flutter test` sans erreur ; essai sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : plus de question à la reprise (`openNavigationReel`) ; positions automatiques d'office, y compris sur une navigation que ce téléphone avait déjà rejointe, qui le reste sans la fin ([RG-NAV-39](../../02-regles-metier.md#rg-nav-39)) ; textes « joinQuestion », « joinYes », « joinNo » retirés, « joinedInfo » mis à jour dans les cinq langues ; essais `test/navigation_reel_widget_test.dart`. Reste : essai sur un téléphone (navigation démarrée sur le Web ou un autre téléphone, les deux appareils envoyant leurs positions).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
