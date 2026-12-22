# TODO-6.70 — Indication météo « dernier vent reçu » (RG-NAV-55) déplacée juste sous le chronomètre, dans la zone blanche de l'écran de navigation en cours …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-85
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : RG-NAV-55, RG-NAV-56.

## Objectif

Indication météo « dernier vent reçu » ([RG-NAV-55](../../02-regles-metier.md#rg-nav-55)) déplacée juste sous le chronomètre, dans la zone blanche de l'écran de navigation en cours, sur l'application mobile (`app/lib/screens/navigation_reel.dart`) et, selon « Boutons de l'interface » de `CLAUDE.md`, au même endroit sur l'Application web. Demande de l'utilisateur du 2026-12-17.

## Critères d'acceptation

vent sous le chronomètre, dans la zone blanche, mobile et Web ; règle mise à jour ; essais Flutter et Go ; écrans regardés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté en local (2026-12-17) : vent sous le chronomètre à 1280 et 390 px ; défaut corrigé : bouton du mode nuit sur le texte du chronomètre sur téléphone (serveur 0.2.141) ; sur pi-appliance non.
- Fait (2026-12-17) : vent dans la carte du chronomètre (mobile : `Chronos`, Web : `#chrono-vent`, relu en direct) ; RG-NAV-56 mise à jour. Reste : regarder les écrans.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
