# TODO-5.98 — « Polaire en direct » dans l'application mobile, Android et iPhone (D-384, RG-NAV-63, RG-NAV-44) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-55
- **Dépend de** : TODO-4.63

## Références

Citées dans le texte de l'action : D-384, RG-NAV-44, RG-NAV-63.

## Objectif

« Polaire en direct » dans l'application mobile, Android et iPhone ([D-384](../../07-decisions.md#d-384), [RG-NAV-63](../../02-regles-metier.md#rg-nav-63), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : bouton sous « Vitesse & cap », polaire mise à jour par le GPS du téléphone toutes les 5 secondes, sans réseau, traînée de 10 minutes, point du moment, « Rejouer », « Rejouer la polaire » sur l'écran de détail, mode nuit .

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Critère d'acceptation : sur un vrai téléphone, en navigation, la polaire bouge en direct après un changement de réglage des voiles ; « Rejouer » montre sa construction depuis le début.
- Fait (2026-12-17), application 0.6.28 : `lib/reel/polaire_calcul.dart` (calcul du serveur refait sur le téléphone), `lib/screens/polaire_directe.dart`, traînée et point du moment dans `PeintrePolaire`, lissage gardé (`StockageSession.lissage`) et commun avec « Vitesse & cap », points du téléphone gardés en mémoire (`DepotReel.pointsPolaireTelephone`), limite de 80 Mo ; essais `test/polaire_directe_test.dart`. Reste à constater : sur un vrai téléphone, en navigation.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
