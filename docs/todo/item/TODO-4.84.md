# TODO-4.84 — File d'attente à l'entrée du serveur (étude, pistes d'optimisation, § 1) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-69
- **Dépend de** : aucune

## Objectif

File d'attente à l'entrée du serveur ([étude, pistes d'optimisation](../../etudes/banc-essai-charge.md#pistes-doptimisation-pour-résister-à-une-forte-montée-en-charge), § 1) : intergiciel qui borne le nombre de requêtes traitées en même temps, fait attendre les suivantes dans une file bornée (durée d'attente maximale), puis répond `503` avec `Retry-After` quand la file est pleine ou l'attente trop longue ; nombre de requêtes en cours et en attente écrit dans le journal. Valeurs de l'étude proposées, non décidées : les fixer dans une décision `D-nn` du même commit.

## Critères d'acceptation

essais Go (requêtes au-delà de la limite mises en attente puis servies ; file pleine : `503` et `Retry-After` immédiats) ; essai à débit constant de l'étude rejoué en production (`DEBIT=100 PERIODE=2s DUREE=400s`) : aucun arrêt du conteneur (`RestartCount` inchangé), mémoire sous `mem_limit`, refus en `503` et non en `EOF`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
