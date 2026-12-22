# TODO-4.63 — Polaire en direct, serveur et API (D-384, RG-NAV-63) : points de la polaire d'une navigation, en cours comprise, avec leur heure …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-55
- **Dépend de** : TODO-1.36 (tranché)

## Références

Citées dans le texte de l'action : D-384, D-385, RG-NAV-63.

## Objectif

Polaire en direct, serveur et API ([D-384](../../07-decisions.md#d-384), [RG-NAV-63](../../02-regles-metier.md#rg-nav-63)) : points de la polaire d'une navigation, en cours comprise, avec leur heure (`GET /v1/navigations/{id}/polaire/points`), et image de la polaire à un moment donné, avec la traînée et une échelle fixe ; taille d'un fichier météo portée à 80 Mo ([D-385](../../07-decisions.md#d-385)).

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Critère d'acceptation : pendant une navigation, l'API rend ses points de polaire avec leur heure et leur vent ; un fichier météo de 57 Mo est accepté, un de plus de 80 Mo refusé.
- Fait (2026-12-17), serveur 0.2.126 (API 0.2.43) : `server/polaire_direct.go` (points avec leur heure et leur vent, image de la polaire à un moment donné à l'échelle de toute la navigation, traînée de 10 minutes, point du moment, heure du fuseau de la navigation), `Echelle` dans `optionsPolaire`, `tailleMaxFichierMeteo` à 80 Mo ; essais `TestSvgPolaireDirecte`, `TestPolaireDirecteAPI`. Reste à constater : sur le serveur déployé, et l'envoi d'un vrai fichier de 57 Mo.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
