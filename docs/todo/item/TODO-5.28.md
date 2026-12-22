# TODO-5.28 — Réponse du 2026-12-02 (D-221, point 1, RG-SOS-07) : chef de bord dans le premier SMS SOS de l'application mobile …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : TODO-5.24

## Références

Citées dans le texte de l'action : D-221, RG-SOS-07.

## Objectif

Réponse du 2026-12-02 ([D-221](../../07-decisions.md#d-221), point 1, [RG-SOS-07](../../02-regles-metier.md#rg-sos-07)) : chef de bord dans le premier SMS SOS de l'application mobile, s'il est connu du téléphone ; sinon aucune mention.

## Critères d'acceptation

chef de bord relu du serveur avec la navigation et gardé sur le téléphone ; ligne absente sans chef de bord connu ; textes français et anglais ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; SMS SOS d'essai reçu.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : chef de bord (`chefDeBord` de `GET /v1/navigations/{id}`) gardé avec la navigation du téléphone, relu à chaque relecture et à la reprise (`lib/reel/conduite.dart`, `lib/reel/depot_reel.dart`) ; « Chef de bord : <nom>. » après les personnes à bord dans le premier SMS SOS, absent sans chef de bord connu (SOS depuis l'accueil sans navigation, navigation pas encore relue) (`lib/screens/navigation_reel.dart`) ; textes français et anglais ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur. Reste : SMS SOS d'essai reçu.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
