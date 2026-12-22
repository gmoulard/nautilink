# TODO-5.72 — Demande du 2026-12-14 (conversation, D-327, RG-JRN-12) : dans l'application mobile …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-83
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-327, RG-JRN-12.

## Objectif

Demande du 2026-12-14 (conversation, [D-327](../../07-decisions.md#d-327), [RG-JRN-12](../../02-regles-metier.md#rg-jrn-12)) : dans l'application mobile, agrandir une photo du journal et l'enregistrer dans la galerie du téléphone.

## Critères d'acceptation

TS-JRN-12 sur un vrai téléphone Android et un iPhone, pour le navigateur et pour un ami (photo ouverte en plein écran, zoom à deux doigts, « Partager » puis enregistrement dans les photos du téléphone, sans demande d'autorisation).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-14) : application 0.6.3, `PhotoPleinEcran` de `app/lib/screens/photo_plein_ecran.dart` (`InteractiveViewer`, partage par `share_plus` d'une copie dans le dossier temporaire), ouverte au toucher de la photo par `EvenementSuiviTile` (`app/lib/screens/suivi_reel.dart`, journal suivi, récapitulatif et « Modification ») ; textes `photoOpen`, `photoClose`, `photoShare`, `photoShareFailed` ; essais `app/test/photo_plein_ecran_test.dart`. Reste à constater sur les téléphones.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
