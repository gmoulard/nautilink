# TODO-4.58 — (fait côté Go, serveur 0.2.129, API 0.2.45 : `server/couverture.go`, colonne `appareils.operateur`, `NAUTILINK_COUVERTURE` ; essais avec un faux jeu de grilles passés) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-54
- **Dépend de** : TODO-4.57 ; opérateur : [RG-PRM-10](../../02-regles-metier.md#rg-prm-10)

## Références

Citées dans le texte de l'action : D-395, D-396, RG-PRM-10.

## Objectif

(fait côté Go, serveur 0.2.129, API 0.2.45 : `server/couverture.go`, colonne `appareils.operateur`, `NAUTILINK_COUVERTURE` ; essais avec un faux jeu de grilles passés ; reste à essayer avec les vraies grilles de TODO-4.57, dalles et usage Roadlink non vérifiés) Couverture côté serveur : champ `operateur` de l'appareil (MCC+MNC), couverture au point et part couverte dans un rayon, `GET /v1/couverture`, dalles servies avec un cache long ([étude § 8.2](../../etudes/couverture-reseau.md#82-serveur)).

## Critères d'acceptation

essais Go avec un faux jeu de grilles (niveau au point, pourcentage dans un cercle, opérateur inconnu, point hors des cartes) ; `openapi.yaml` à jour ; une requête sans `operateur` répond comme avant ; Roadlink peut lire les mêmes dalles.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17, serveur 0.2.139, [D-395](../../07-decisions.md#d-395), [D-396](../../07-decisions.md#d-396)) : `server/couverture.go` connaît les quatre réseaux de métropole et les dix réseaux d'outre-mer de l'Arcep (`ZEOP` compris, table MCC+MNC de l'étude § 2.2, 64710 = `SRR`) ; « zone inconnue de l'Arcep » hors de toute carte (alertes, page « couverture », cinq langues) ; essais Go passés.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
