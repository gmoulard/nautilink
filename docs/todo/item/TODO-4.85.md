# TODO-4.85 — Priorités des requêtes (étude, pistes d'optimisation, § 1) : une file par classe …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-69
- **Dépend de** : TODO-4.84

## Objectif

Priorités des requêtes ([étude, pistes d'optimisation](../../etudes/banc-essai-charge.md#pistes-doptimisation-pour-résister-à-une-forte-montée-en-charge), § 1) : une file par classe, servie dans l'ordre SOS, alertes et positions ; démarrage et fin de navigation ; consultation (pages de l'Application web, log de nav) ; PDF, exports et création de compte par défaut ; réserve de places pour la première classe, refus `503` d'abord pour la dernière. Valeurs de l'étude proposées, non décidées : les fixer dans une décision `D-nn` du même commit.

## Critères d'acceptation

essais Go (file saturée par des PDF : un SOS et une position passent quand même) ; essai à débit constant rejoué avec des SOS et des positions mêlés : aucun refusé tant que des PDF sont refusés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
