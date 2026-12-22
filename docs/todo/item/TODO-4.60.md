# TODO-4.60 — Positions arrivées en retard : l'API marque (`enRetard`, API 0.2.44, serveur 0.2.128, `server/couverture_retard.go`) les positions reçues plus de 10 minutes après leur acquisition ; essai Go passé …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-54
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : RG-NAV-59.

## Objectif

Positions arrivées en retard : l'API marque (`enRetard`, API 0.2.44, serveur 0.2.128, `server/couverture_retard.go`) les positions reçues plus de 10 minutes après leur acquisition ; essai Go passé, reste à voir le champ sur un vrai téléphone, pour dessiner les trous de réseau ([étude § 7](../../etudes/couverture-reseau.md#7-trous-de-réseau-mesurés-u4)). Règle : [RG-NAV-59](../../02-regles-metier.md#rg-nav-59).

## Critères d'acceptation

scénario TS-NAV-67 ; essai Go avec une position reçue 40 minutes après son acquisition (TS-NAV-61) ; champ facultatif, réponses inchangées pour une application qui ne le lit pas.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
