# TODO-7.2 — Demande du 2026-11-27 : écran « Réglages » de l'espace administrateur pour poser, changer, retirer et vérifier le code d'accès à Météo-France (RG-ADM-08) …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-14
- **Dépend de** : TODO-7.1, TODO-4.10

## Références

Citées dans le texte de l'action : D-174, D-175, RG-ADM-08.

## Objectif

Demande du 2026-11-27 : écran « Réglages » de l'espace administrateur pour poser, changer, retirer et vérifier le code d'accès à Météo-France ([RG-ADM-08](../../02-regles-metier.md#rg-adm-08), [D-174](../../07-decisions.md#d-174)).

## Critères d'acceptation

TS-ADM-07 constaté sur le Pi avec le vrai code de Météo-France ; météo relevée sur une navigation d'essai avec le code posé sur l'écran ; code gardé après une réinstallation du service qui garde les données.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-27) : `server/web_reglages.go`, `server/web/admin/admin-reglages.html`, lien « Réglages » du menu de l'espace administrateur, migration 14 (table `reglages`) ; `server/meteo.go` : code de l'écran prioritaire sur la variable, relu à chaque passage de la tâche de relevé, jeton redemandé quand le code change, refus de Météo-France distingué d'une panne ; essais `TestNormaliserCodeMeteo`, `TestCodeMeteoPrioritaire`, `TestReglagesMeteoAdmin` (PostgreSQL 16, réussis). Fait aussi (2026-11-27, serveur 0.1.1, D-175) : clé d'API collée sans en-tête acceptée, en-tête `apikey` ou `Bearer` choisi à la vérification, date de fin affichée, jeton d'une heure refusé ; essai `TestCleAPIMeteo`. Reste : essai sur le Pi avec le vrai code (adresse du point `/token` à confirmer, étude § 6).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
