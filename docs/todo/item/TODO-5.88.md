# TODO-5.88 — Demande du 2026-12-17 (conversation, D-368, RG-NAV-44, RG-NAV-47) : « Vitesse & cap » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-79
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-368, RG-NAV-44, RG-NAV-47.

## Objectif

Demande du 2026-12-17 (conversation, [D-368](../../07-decisions.md#d-368), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44), [RG-NAV-47](../../02-regles-metier.md#rg-nav-47)) : « Vitesse & cap » : pleine page au toucher, barres « GPS » et « Vitesse », courbe de cap des 10 dernières minutes, unité de vitesse, écritures fines en mode nuit.

## Critères d'acceptation

TS-NAV-56 sur un téléphone ; `flutter analyze` et `flutter test` réussis ; écran de nuit jugé assez sombre en mer.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17) : `app/lib/screens/vitesse_cap.dart` (`_Page`, `_Legende`), `vitesse_cap_dessins.dart` (`GrapheRoute`, `BarreVitesse`, boussole transparente), `HistoriqueRoute`, `app/lib/reel/unite_vitesse.dart`, « Unité de vitesse » dans `compte.dart`, textes dans les cinq langues, police `Inter-Light.ttf` ; Application web : choix de l'unité dans `server/web/navigation.html` et `conduite.js`. Application 0.6.23, serveur 0.2.114. Reste : essais Flutter lancés par GitHub à la publication ; constat sur le téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
