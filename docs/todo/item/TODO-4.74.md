# TODO-4.74 — Téléphone associé à un bateau (note de sécurité du 2026-12-18, privée, constat NL-04)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-67
- **Dépend de** : TODO-5.119 pour la preuve de possession

## Références

Citées dans le texte de l'action : D-429.

## Objectif

Téléphone associé à un bateau (note de sécurité du 2026-12-18, privée, constat NL-04).

## Critères d'acceptation

`appareilAssocieId` absent de la fiche du bateau envoyée à un ami (`detailler`, `server/navigations.go`) ; reprise d'un téléphone par un autre compte (`reprendreAppareil`, `server/bateaux.go`) seulement avec le secret tiré par ce téléphone à son premier enregistrement ; anciennes applications sans secret traitées comme décidé avec l'utilisateur ; `openapi.yaml` à jour ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-18 : `appareilAssocieId` à null dans la fiche lue par un ami (`TestFicheBateauSansTelephonePourLesAmis`, `openapi.yaml`). Fait le 2026-12-18 ([D-429](../../07-decisions.md#d-429), serveur 0.2.160) : empreinte du secret gardée au premier enregistrement (migration 66), reprise refusée sans le même secret (403 `telephone_autre_compte`, message clair), `openapi.yaml`, essai Go `TestBateaux` avec PostgreSQL. Reste : serveur déployé et reprise constatée avec un vrai téléphone (TODO-5.119).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
