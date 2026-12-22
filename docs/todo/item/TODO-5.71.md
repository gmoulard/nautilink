# TODO-5.71 — Demande du 2026-12-14 (conversation, D-326, RG-NAV-44) : filtre de « Vitesse & cap » réglé pour un voilier de moins de 20 nœuds …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-83
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-326, RG-NAV-44.

## Objectif

Demande du 2026-12-14 (conversation, [D-326](../../07-decisions.md#d-326), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : filtre de « Vitesse & cap » réglé pour un voilier de moins de 20 nœuds (vitesse plus réelle).

## Critères d'acceptation

sur un vrai téléphone Android et un iPhone, en voilier, la vitesse affichée ne baisse pas quand la route oscille dans la houle et reste proche de celle d'un GPS de bord ; elle tombe vers 0 au mouillage ; la vitesse reste calme avec « Réactif ».

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-14) : application 0.6.2, `FiltreVitesseRoute` de `app/lib/reel/filtre_vitesse.dart` (vitesse lissée à part, cohérence de la route, rejets resserrés, pondération par la précision, `tauReactif`), texte `smoothingReactive` ; essais dans `app/test/vitesse_cap_test.dart`. Reste à constater en mer.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
