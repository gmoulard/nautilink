# TODO-4.49 — Relecture du 2026-12-16 : destinataires de la fin d'alerte de retard (RG-NOT-09, RG-SMS-11)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-45
- **Dépend de** : TODO-1.30 (tranché, [D-348](../../07-decisions.md#d-348))

## Références

Citées dans le texte de l'action : D-348, RG-NOT-09, RG-SMS-11.

## Objectif

Relecture du 2026-12-16 : destinataires de la fin d'alerte de retard ([RG-NOT-09](../../02-regles-metier.md#rg-not-09), [RG-SMS-11](../../02-regles-metier.md#rg-sms-11)).

## Critères d'acceptation

la fin d'alerte part aux adresses, numéros et téléphones qui ont reçu l'alerte, pas aux autres ; essai Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté à la lecture : `finAlerteDeRetard` et `smsRetard` recalculent la liste des amis ; un ami ajouté entre-temps reçoit une fin d'alerte sans alerte, un ami retiré ne reçoit pas la fin.
- Fait (2026-12-16), serveur 0.2.107 : adresses et téléphones de l'alerte gardés avec la navigation (`retard_destinataires`, migration 45) jusqu'à sa fin, numéros retrouvés dans `sms_serveur` (SMS partis seulement) ; fin d'alerte aussi après une clôture automatique ([D-348](../../07-decisions.md#d-348)), une seule fois, au texte propre (« la navigation est terminée ») ; alerte partie avant la mise à jour : SMS aux numéros de l'alerte, e-mails et notifications aux amis du moment, faute de liste gardée. Essais Go `TestFinAlerteMemesDestinataires`, `TestFinAlerteSmsNonParti`, `TestFinAlerteClotureAutomatique`, `TestAlerteEnCoursAuDeploiement`, réussis avec PostgreSQL (horloge simulée, faux services). Reste : texte après une clôture automatique à relire par l'utilisateur ; essai en service.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
