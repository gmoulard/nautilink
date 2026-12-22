# TODO-5.57 — Demande du 2026-12-08 (conversation, D-280, RG-NAV-02, RG-NAV-23) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-76
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-280, RG-NAV-02, RG-NAV-23, RG-SOS-14.

## Objectif

Demande du 2026-12-08 (conversation, [D-280](../../07-decisions.md#d-280), [RG-NAV-02](../../02-regles-metier.md#rg-nav-02), [RG-NAV-23](../../02-regles-metier.md#rg-nav-23), [RG-SOS-14](../../02-regles-metier.md#rg-sos-14)) : « Démarrer navigation » allégé.

## Critères d'acceptation

plus de fenêtre « Avant votre première navigation » ; avec un seul bateau, nom modifiable sur l'écran, le bateau renommé au démarrage ; plus d'encadrés « Sans autorisation d'envoi de SMS… », « Vous n'avez aucun ami… » ni « aucun ami coché » ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : application 0.5.53, `app/lib/screens/navigation_reel.dart` ; essai `un seul bateau : nom modifiable…` dans `app/test/navigation_reel_widget_test.dart` (vérifié par la CI : Flutter absent du poste).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
