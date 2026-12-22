# TODO-3.34 — Relecture du 2026-12-16 : identifiants en double ou introuvables

- **Section du TODO** : 3. Préparation du développement
- **Lot** : LOT-45
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-109, D-166, D-172, D-258, D-313, D-314, D-333, D-336, D-390, RG-ADM-14, RG-ADM-16, RG-ADM-17.

## Objectif

Relecture du 2026-12-16 : identifiants en double ou introuvables.

## Critères d'acceptation

aucun identifiant en double ; tout identifiant cité par les documents ou le code est défini.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- [RG-ADM-14](../../02-regles-metier.md#rg-adm-14) désigne deux règles : listes triées et filtrées ([D-336](../../07-decisions.md#d-336)) et identifiants Octopush ([D-314](../../07-decisions.md#d-314)). Donner à la seconde le numéro suivant du domaine (17) et corriger `server/web_reglages.go`, `server/web_reglages_sms.go`, `server/sms_serveur_test.go`, TS-SMS-17, D-314 et `docs/etudes/sms-serveur.md`.
- La décision n° 258 (« Ajouter un ami » sans quitter « Démarrer navigation ») est citée par `server/web_demarrage.go`, `server/web/static/conduite.js` et `style.css`, mais absente des décisions : l'écrire, seul trou de la numérotation.
- Questions closes encore citées par le code (39, 52, 94, 102) : citer la décision à la place. D-333 cite une action 5.76 qui n'existe pas.
- Fait (2026-12-16) : règle des identifiants Octopush renumérotée [RG-ADM-17](../../02-regles-metier.md#rg-adm-17) (placée après RG-ADM-16) et citée ainsi par D-314, TS-SMS-17, `docs/etudes/sms-serveur.md`, `server/web_reglages.go`, `server/web_reglages_sms.go` et `server/sms_serveur_test.go` ; [D-258](../../07-decisions.md#d-258) écrite d'après ce qui est en service depuis le commit `259d80c` ; questions closes citées par le code remplacées par leur décision (39 : D-172, 52 : D-109, 94 : D-313, 102 : D-166) ; renvoi à l'action 5.76 inexistante retiré de D-333. Contrôle de CLAUDE.md sans écart, aucun identifiant défini deux fois, aucun trou dans les décisions ; le code ne cite plus que des identifiants définis. Commentaires seulement dans le code : pas de changement de version.
- Fait (2026-12-17) : contrôle mis en script, `outils/verifier-identifiants.sh` (cités non définis, définis deux fois, code de retour 1 sinon) ; trois écarts corrigés : deux identifiants de Fil de Route (une question et une règle de ce dépôt-là, cités par `docs/api/openapi.yaml`) reformulés sans identifiant NautiLink, renvoi mort vers la question 118 tranchée retiré de D-390 ; ligne en double de la version 0.2.130 de `docs/09-versions.md` fusionnée (deux actions ont pris le même numéro). Sortie vide.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
