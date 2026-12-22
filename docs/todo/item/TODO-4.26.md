# TODO-4.26 — Demande du 2026-12-02 (boîte de réception, D-210, point 1, RG-NAV-25) : case « Alerte seulement » par ami au démarrage …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-32
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-210, RG-NAV-25, RG-NOT-06.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-210](../../07-decisions.md#d-210), point 1, [RG-NAV-25](../../02-regles-metier.md#rg-nav-25)) : case « Alerte seulement » par ami au démarrage, cochée par défaut : gardée par le serveur avec les cases « E-mail » et « SMS » de la navigation, donnée et reçue par l'API ; écran de démarrage de l'Application web avec les cases « Alerte seulement » et « E-mail » ; aucun e-mail de position automatique aux amis cochés.

## Critères d'acceptation

champ dans l'API (`docs/api/openapi.yaml`) et la base, coché par défaut, navigations déjà en cours comprises ; Application web : trois états visibles et enregistrés ; essais Go ; scénario TS-NAV-27 et suivants à jour ; rendu regardé dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02, serveur 0.2.35, API 0.2.11) : `casesAmis` du démarrage (`server/cases_amis.go`) : pour chaque ami, `alerteSeulement`, `email`, `sms` ; absentes, « Alerte seulement » et « E-mail » cochées (« E-mail » d'après `personnesAlertees` si elle est donnée) ; sans `personnesAlertees`, les amis cochés « E-mail » ; colonne `navigations.cases_amis` (migration 24), rendue au navigateur dans le détail de la navigation ; navigations d'avant sans cases : toutes réputées cochées. Le serveur n'envoie aucun e-mail de position automatique aux amis (RG-NOT-06 : trace au navigateur seul) ; les SMS de positions automatiques partent du téléphone Android, qui lira ces cases (TODO-5.22). Application web : cases « Alerte seulement » (cochée par défaut) et « E-mail » par ami, gardées après une erreur de saisie. Essais `TestCasesAmis` (avec PostgreSQL, passé en local) et `TestCasesAmisWeb` ; TS-NAV-27 à jour. Reste : rendu regardé dans un navigateur Internet.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
