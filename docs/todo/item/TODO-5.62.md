# TODO-5.62 — Demande du 2026-12-09 (captures, D-286, RG-AND-02) : plus de « L'appli s'est vu refuser l'accès à SMS » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-77
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-286, RG-AND-02.

## Objectif

Demande du 2026-12-09 (captures, [D-286](../../07-decisions.md#d-286), [RG-AND-02](../../02-regles-metier.md#rg-and-02)) : plus de « L'appli s'est vu refuser l'accès à SMS » ; autorisation d'envoi de SMS donnée dans les paramètres d'Android.

## Critères d'acceptation

sur Android, au démarrage d'une navigation sans autorisation d'envoi de SMS, « Envoi de SMS » avec « Plus tard » et « Ouvrir les paramètres » ; ce bouton ouvre la page de NautiLink dans les paramètres d'Android, sans fenêtre d'Android de refus ; une fois l'autorisation donnée, plus de fenêtre ; `flutter analyze`, `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-09) : application 0.5.58 (`app/lib/screens/navigation_reel.dart`, `app/lib/reel/sms.dart`, `MainActivity.kt`, textes, essai dans `app/test/navigation_reel_widget_test.dart`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
