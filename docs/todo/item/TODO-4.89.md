# TODO-4.89 — Sites météo ajoutés par un navigateur relus par un administrateur (D-435, précisée par D-439 : utilisable par son auteur) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-68
- **Dépend de** : TODO-1.42

## Références

Citées dans le texte de l'action : D-435, D-439, RG-ADM-16, RG-NAV-45.

## Objectif

Sites météo ajoutés par un navigateur relus par un administrateur ([D-435](../../07-decisions.md#d-435), précisée par [D-439](../../07-decisions.md#d-439) : utilisable par son auteur, seul le partage attend l'administrateur, [RG-NAV-45](../../02-regles-metier.md#rg-nav-45), [RG-ADM-16](../../02-regles-metier.md#rg-adm-16)).

## Critères d'acceptation

site ajouté listé et choisissable par son auteur, invisible aux autres avant l'acceptation ; page « Sites météo » de l'administration avec l'auteur et « Accepter » ; message de l'ajout sur le Web et l'application mobile ; essais Go et Flutter.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : migration 68 (`a_relire`), `sitesMeteo`, `choisirSiteMeteo`, route `…/sites-meteo/{id}/acceptation`, messages Web et mobile (5 langues) ; essais Go et `flutter test` passés ; serveur 0.2.163, API 0.2.53, application 0.6.51 ; correction D-439 (2026-12-18) : serveur 0.2.165, API 0.2.54, application 0.6.53. Reste : constater sur la production.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
