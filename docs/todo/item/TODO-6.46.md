# TODO-6.46 — Demande du 2026-12-11 (conversation, D-310) : retirer la fréquence de 1 minute

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-84
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-310.

## Objectif

Demande du 2026-12-11 (conversation, [D-310](../../07-decisions.md#d-310)) : retirer la fréquence de 1 minute.

## Critères d'acceptation

[TS-NAV-40](../../tests/scenarios-fonctionnels.md) sur l'application mobile et l'Application web.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-11) : serveur 0.2.84 (`frequenceAdmise`, migration 35, essai `TestFrequenceUneMinute`), API 0.2.25, application 0.5.68 (`frequencies` de `app/lib/data.dart`, essais adaptés), site. `flutter analyze` et `flutter test` non joués en local (Flutter absent du poste) : à constater par le workflow.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
