# TODO-4.88 — Connexions à la base (étude, pistes d'optimisation, § 1) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-69
- **Dépend de** : TODO-4.84 (charge de la file)

## Objectif

Connexions à la base ([étude, pistes d'optimisation](../../etudes/banc-essai-charge.md#pistes-doptimisation-pour-résister-à-une-forte-montée-en-charge), § 1) : `pool_max_conns` fixé dans `NAUTILINK_BASE` (aujourd'hui 4, défaut de `pgxpool` sur un cœur) et délai d'obtention d'une connexion de quelques secondes, au-delà `503` avec `Retry-After` au lieu d'attendre jusqu'à 60 s ; tâches de fond non urgentes de `server/taches.go` ralenties quand la file d'attente est chargée ; tâche de fond qui ignore une navigation supprimée (erreur `evenements_navigation_id_fkey` relevée aux bancs d'essai). Valeurs de l'étude proposées, non décidées : les fixer dans une décision `D-nn` du même commit.

## Critères d'acceptation

essais Go (base saturée : `503` rapide ; navigation supprimée pendant la tâche : aucune erreur dans le journal) ; essai à débit constant rejoué : plus de démarrage ni de fin de navigation au-delà de 60 s.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
