# TODO-5.82 — Relecture du 2026-12-16 : textes faux de l'application mobile sur les amis prévenus du SOS (RG-SOS-05, D-298)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-44
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-298, RG-SOS-05.

## Objectif

Relecture du 2026-12-16 : textes faux de l'application mobile sur les amis prévenus du SOS ([RG-SOS-05](../../02-regles-metier.md#rg-sos-05), [D-298](../../07-decisions.md#d-298)).

## Critères d'acceptation

textes français et anglais d'accord avec les règles ; `flutter analyze`, `flutter test`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- `sosReelSmsNoContact` (« Aucun ami coché « SMS » avec un numéro ») : le SOS part à tous les amis qui ont un numéro ; `contactsFriends` (« vos alertes SOS par les canaux cochés au démarrage ») : le SOS ne dépend pas des cases.
- Fait (2026-12-16) : `sosReelSmsNoContact` : « Aucun ami avec un numéro : pas de SMS SOS. » (« No friend with a number: no SOS text message. ») ; `contactsFriends` : messages par les canaux cochés au démarrage, alertes SOS toujours, par tous les canaux connus, cochés ou non ; `.arb` et fichiers générés de `app/lib/l10n/` ; essai `app/test/textes_sos_test.dart`. Application 0.6.13. `flutter analyze` et `flutter test` par la CI (pas de Flutter sur le poste).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
