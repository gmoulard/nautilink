# TODO-4.59 — (fait côté Go, serveur 0.2.130, `server/couverture_alertes.go`, essais avec un faux jeu de grilles passés ; restent) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-54
- **Dépend de** : TODO-4.58

## Références

Citées dans le texte de l'action : D-378, RG-NOT-11, RG-SOS-07.

## Objectif

(fait côté Go, serveur 0.2.130, `server/couverture_alertes.go`, essais avec un faux jeu de grilles passés ; restent : l'image de la carte jointe à l'e-mail et le lien vers la page de couverture de la navigation, qui attendent TODO-6.61 ; essai réel avec les grilles de TODO-4.57) Couverture du réseau mobile dans les alertes ([RG-NOT-11](../../02-regles-metier.md#rg-not-11), [D-378](../../07-decisions.md#d-378)) : paragraphe « Réseau mobile » de l'e-mail de l'alerte de retard (opérateur, trimestre, niveaux au dernier point, taux de couverture dans le rayon d'1 heure, image de la carte, liens, mise en garde), phrase de la notification push, ligne de l'e-mail SOS ; rien dans les SMS du serveur ([étude § 4](../../etudes/couverture-reseau.md#4-alerte-de-retard-renseignée-u1)).

## Critères d'acceptation

scénarios TS-NOT-19 à TS-NOT-22 passés en essais Go, dans les cinq langues ; procédure de [RG-SOS-07](../../02-regles-metier.md#rg-sos-07) toujours en tête ; SMS du serveur inchangés ; alerte d'une sortie de Roadlink avec ses mots ; e-mail reçu et lu sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
