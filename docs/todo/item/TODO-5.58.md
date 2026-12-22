# TODO-5.58 — Demande du 2026-12-08 (conversation, D-281, RG-CPT-22) : compte sans mot de passe, pas de déconnexion

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-77
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-281, RG-CPT-22.

## Objectif

Demande du 2026-12-08 (conversation, [D-281](../../07-decisions.md#d-281), [RG-CPT-22](../../02-regles-metier.md#rg-cpt-22)) : compte sans mot de passe, pas de déconnexion.

## Critères d'acceptation

menu d'un compte par défaut sans « Se déconnecter », avec « Créer un compte » vers « Protéger mon compte » ; lien « Se connecter » sur cet écran ; compte protégé : « Se déconnecter » inchangé ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : application 0.5.54, `app/lib/screens/home.dart`, `app/lib/screens/compte_par_defaut.dart` ; essai dans `app/test/compte_par_defaut_test.dart` (vérifié par la CI).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
