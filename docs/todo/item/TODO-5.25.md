# TODO-5.25 — Demande du 2026-12-02 (D-209, RG-NOT-08) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : TODO-4.25

## Références

Citées dans le texte de l'action : D-209, RG-NOT-08.

## Objectif

Demande du 2026-12-02 ([D-209](../../07-decisions.md#d-209), [RG-NOT-08](../../02-regles-metier.md#rg-not-08)) : « Invitation non envoyée » sur la fiche et dans la liste des amis de l'application mobile tant que l'e-mail d'invitation n'est pas parti.

## Critères d'acceptation

état lu de l'API, à jour à la relecture ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : champ `invitationNonEnvoyee` de l'API lu avec chaque ami (`ContactNl`, `lib/depot/modeles.dart`), gardé hors connexion (`lib/reel/compte.dart`) ; « Invitation non envoyée » au lieu de « Invitation envoyée, pas encore acceptée » dans la liste des amis et sur la fiche de l'ami (`lib/screens/compte.dart`), à jour à la relecture ; textes français et anglais ; TS-NOT-06 ; essai Flutter (`compte_test.dart`) ; `flutter analyze` et `flutter test` sans erreur. Reste : écran regardé sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
