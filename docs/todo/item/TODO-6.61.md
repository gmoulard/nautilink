# TODO-6.61 — (fait, serveur 0.2.133 : page `/navigations/{id}/couverture`, bouton « Couverture » de la carte de la page de la navigation, lien dans l'e-mail de l'alerte de retard) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-54
- **Dépend de** : TODO-4.58, TODO-4.60. Question posée : la question sur la couche par défaut

## Références

Citées dans le texte de l'action : D-391, RG-NAV-29, RG-NAV-58, RG-NAV-59, RG-NOT-11.

## Objectif

(fait, serveur 0.2.133 : page `/navigations/{id}/couverture`, bouton « Couverture » de la carte de la page de la navigation, lien dans l'e-mail de l'alerte de retard ; couche montrée quand l'opérateur est inconnu : Orange, « Internet » ([D-391](../../07-decisions.md#d-391), serveur 0.2.137) ; restent : dalles réelles de TODO-4.57, couleurs de la légende à confirmer avec elles, image de la carte jointe à l'e-mail de TODO-4.59, carte de l'application mobile de TODO-5.94) Page « couverture » d'une navigation (lien des alertes) : tracé, dernier point, couche de l'opérateur du navigateur, sélecteur des autres opérateurs et d'« Internet » ou « Appels et SMS », légende, source, lien vers « Mon réseau mobile » ; couche « Couverture » et trous de réseau sur la carte de la page de la navigation ([RG-NAV-29](../../02-regles-metier.md#rg-nav-29), [étude § 5](../../etudes/couverture-reseau.md#5-carte-de-couverture-u2)). Règles : [RG-NAV-58](../../02-regles-metier.md#rg-nav-58), [RG-NAV-59](../../02-regles-metier.md#rg-nav-59), lien des alertes : [RG-NOT-11](../../02-regles-metier.md#rg-not-11).

## Critères d'acceptation

scénarios TS-NAV-66 et TS-NAV-67 côté Web ; mêmes droits que la page de la navigation ; lisible sur un petit téléphone ; couleurs lisibles par les daltoniens ; textes dans les cinq langues ; essais Go ; page regardée sur le serveur déployé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté en local (2026-12-17) : page de couverture : Orange par défaut avec la mention « opérateur pas connu », carte et trous de réseau vécus à 1280 et 390 px ; pas de grille Arcep locale, « zone inconnue de l'Arcep » non vue (serveur local 0.2.141).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
