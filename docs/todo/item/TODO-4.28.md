# TODO-4.28 — Demande du 2026-12-02 (boîte de réception, D-210, point 3, RG-SOS-17) : procédure à suivre en tête de l'e-mail SOS …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-32
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-210, D-217, RG-SOS-07, RG-SOS-17.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-210](../../07-decisions.md#d-210), point 3, [RG-SOS-17](../../02-regles-metier.md#rg-sos-17)) : procédure à suivre en tête de l'e-mail SOS (« Appelez d'abord <navigateur> au <téléphone>, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS). », sans numéro s'il n'est pas connu, RG-SOS-07, [D-217](../../07-decisions.md#d-217)), aussi en tête de l'e-mail de l'alerte de retard.

## Critères d'acceptation

procédure dans l'e-mail SOS et sa copie au navigateur, en français et en anglais ; essai Go du texte ; e-mail SOS d'essai regardé dans une vraie boîte.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02, serveur 0.2.36) : `procedureSos` (`server/sos.go`), avec le nom et le téléphone du profil du navigateur, sans numéro s'il n'est pas connu, en tête de l'e-mail SOS (`texteSos`) ; la copie au navigateur garde la liste des adresses d'abord, puis le même texte ; anglais pour un navigateur de langue anglaise (« First call <navigateur> on <téléphone>, then, if there is no answer, alert the rescue services: VHF channel 16 or 196 (CROSS). ») ; fonction reprise par l'alerte de retard (TODO-4.27). Essai `TestProcedureSos` ; [TS-SOS-22](../../tests/scenarios-fonctionnels.md). Reste : e-mail SOS d'essai regardé dans une vraie boîte. Le SMS SOS (RG-SOS-07) est fait par l'application Android (TODO-5.24).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
