# TODO-2.86 — Couverture du réseau mobile : données de l'Arcep, opérateur du téléphone, usages dans les alertes et sur les cartes (étude)

- **Section du TODO** : 1. Décisions
- **Lot** : LOT-53
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-378, D-382, D-395, D-396.

## Objectif

Couverture du réseau mobile : données de l'Arcep, opérateur du téléphone, usages dans les alertes et sur les cartes ([étude](../../etudes/couverture-reseau.md)). Demande du 2026-12-17.

## Critères d'acceptation

les huit points du [§ 9 de l'étude](../../etudes/couverture-reseau.md#9-à-vérifier-avant-de-coder-todo-286) constatés et notés dans l'étude, en particulier : taille des fichiers de la métropole, de la grille et des dalles, durée de la préparation ; couverture en mer près des côtes ; valeurs du champ `niveau` ; adresse de « Mon réseau mobile » centrée sur un point ; lecture de l'opérateur sur Android et sur iPhone ; réseau des opérateurs virtuels.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17) : étude écrite, sans code, à la demande de l'utilisateur (« je ne veux pas que tu fasses directement les modifications mais que tu détailles bien ce qu'il faut faire dans des notes explicatives et dans les to do ») ; anciennes questions 112 à 116 (tranchées : D-378 à D-382). Décisions prises le 2026-12-17 (D-378 à D-382, TODO-1.34).
- Fait (2026-12-17, 2e passe) : constats du réseau public notés dans le [§ 9.1 de l'étude](../../etudes/couverture-reseau.md) : trimestre de `last/` = 2026_T3 en 4G seulement (voix dans 2026_T2), arborescence et opérateurs de chaque zone d'outre-mer (dont `ZEOP`, 5G à La Réunion et Mayotte). **Reste ouvert** : tout ce qui demande le stockage `arcep.s3.rbx.io.cloud.ovh.net` (bloqué par le réseau de la session : tailles, mer, champ `niveau`, MCC+MNC, documentation, débit), « Mon réseau mobile » (`monreseaumobile.arcep.fr`, bloqué), licence à reconfirmer sur data.gouv.fr, Android et iPhone (téléphone).
- Fait (2026-12-17, 3e passe, hôtes Arcep joignables) : [§ 9.1 de l'étude](../../etudes/couverture-reseau.md) : tailles (64 fichiers, 2 133 Mo dont 2 049 Mo en métropole, mesurées par `HEAD`), mer (polygones arrêtés à la côte, un fichier d'outre-mer), champ `niveau` (`TBC`, `BC`, `CL`, présent en 4G outre-mer), `ZEOP` = 64704, documentation lue, débit d'un fichier ; deux questions posées puis tranchées ([D-395](../../07-decisions.md#d-395), [D-396](../../07-decisions.md#d-396)). **Reste ouvert** : fichiers de métropole non ouverts (mer, durée), paramètres d'adresse de « Mon réseau mobile » (application rendue côté navigateur, rien dans la page ni ses scripts), licence à reconfirmer sur data.gouv.fr, débit du total, Android et iPhone (téléphone).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
