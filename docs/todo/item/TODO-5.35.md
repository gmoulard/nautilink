# TODO-5.35 — Demande du 2026-12-03 (conversation, D-231) : mémo sécurité en anglais dans l'application mobile, tiré de `site/en/index.html` par `app/outils/copier-memo.sh` (RG-SOS-22)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-40
- **Dépend de** : TODO-3.30

## Références

Citées dans le texte de l'action : D-231, RG-SOS-22.

## Objectif

Demande du 2026-12-03 (conversation, [D-231](../../07-decisions.md#d-231)) : mémo sécurité en anglais dans l'application mobile, tiré de `site/en/index.html` par `app/outils/copier-memo.sh` (RG-SOS-22).

## Critères d'acceptation

copie hors ligne anglaise (`assets/memo/securite-en.html`) ouverte quand l'application est en anglais, et le lien « Memo » des pieds de page vers `https://nautilink.org/en/memo.html` ; essai `test/memo_test.dart` étendu ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-05, application 0.5.28) : `copier-memo.sh` fabrique aussi `assets/memo/securite-en.html` (copie de `site/en/memo.html` ; `copier-memo.sh <fichier> en` pour la seule copie anglaise) ; `securityMemoAssetFor` et `securityMemoUrlFor` (`lib/screens/memo.dart`) choisissent la copie et la page du site (`securityMemoUrlEn`, `lib/data.dart`) selon la langue de l'application ; essai anglais dans `test/memo_test.dart` ; `flutter analyze` et `flutter test` réussis (Flutter 3.47.9). Reste : mémo ouvert en anglais sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
