# TODO-4.27 — Demande du 2026-12-02 (boîte de réception, D-210, point 2, RG-NOT-09) : alerte de retard des positions automatiques …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-32
- **Dépend de** : TODO-4.28 (procédure), TODO-4.25 (relance de l'e-mail)

## Références

Citées dans le texte de l'action : D-210, D-217, D-218, D-84, RG-NOT-08, RG-NOT-09.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-210](../../07-decisions.md#d-210), point 2, [RG-NOT-09](../../02-regles-metier.md#rg-not-09)) : alerte de retard des positions automatiques : 10 minutes après l'échéance sans position reçue, e-mail et notification push aux amis de la navigation, au format adapté du SOS, avec la procédure à suivre, copie au navigateur, une seule fois jusqu'à la position suivante ; navigations de l'Application web comprises (page fermée), position « GPS non disponible » non comptée comme reçue ; remplace la notification push « position en retard » de D-84 ([D-217](../../07-decisions.md#d-217)), push non désactivable par l'ami ([D-218](../../07-decisions.md#d-218)).

## Critères d'acceptation

échéance calculée par le serveur à chaque position reçue et au début, arrêt à la fin et à la clôture automatique ; e-mail et push envoyés une seule fois, pas de nouvel envoi à l'échéance suivante sans position ; essais Go (horloge simulée : avant et après les 10 minutes, position reçue, fin) ; scénarios `TS-NOT-…` ; e-mail reçu dans une vraie boîte et regardé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02, serveur 0.2.37, API 0.2.12) : `server/retard.go`, tâche de chaque minute `alertesDeRetard` (remplace `positionsEnRetard` de D-84) : échéance = réception de la dernière position avec coordonnées (au début, réception du début) plus la fréquence en vigueur de la navigation, plus 10 minutes ; navigations terminées, closes automatiquement ou dans la corbeille exclues ; une seule alerte jusqu'à la position suivante (`navigations.retard_push_le`). E-mail par la file des e-mails (RG-NOT-08) aux destinataires de l'e-mail SOS (amis cochés « E-mail »), sujet « Retard — <bateau> : aucune position de <navigateur> depuis <heure> », procédure en tête (`procedureSos`), bateau, personnes à bord, chef de bord, dernière position connue avec son heure et son lien Google Maps, lien vers la page de la navigation, en français ou en anglais ; copie au navigateur avec la liste des adresses ; notification push `retard` non désactivable ; case « Position en retard » retirée de « Mon compte » de l'Application web. Essai `TestAlerteDeRetard` (horloge simulée : avant et après les 10 minutes, pas de nouvel envoi, position « GPS non disponible », position reçue, fin), `TestNotificationsPush` ajusté ; [TS-NOT-07](../../tests/scenarios-fonctionnels.md). Reste : e-mail reçu dans une vraie boîte et regardé ; notification reçue sur un vrai téléphone ; l'application mobile garde dans « Mon compte » un réglage « Position en retard » devenu sans effet (`app/lib/screens/compte.dart`), à retirer (aucune action du TODO ne le prévoit encore).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
