# TODO-5.89 — Demande du 2026-12-17 (conversation) : exports CSV, PDF, GPX et YAML du log de nav dans l'application mobile, sur Android et sur iPhone, comme sur l'Application web …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-47
- **Dépend de** : TODO-4.52

## Références

Citées dans le texte de l'action : D-369, RG-NAV-43, RG-NAV-48, RG-WEB-14.

## Objectif

Demande du 2026-12-17 (conversation) : exports CSV, PDF, GPX et YAML du log de nav dans l'application mobile, sur Android et sur iPhone, comme sur l'Application web ([D-369](../../07-decisions.md#d-369), [RG-NAV-48](../../02-regles-metier.md#rg-nav-48), [RG-NAV-43](../../02-regles-metier.md#rg-nav-43), [RG-WEB-14](../../02-regles-metier.md#rg-web-14)).

## Critères d'acceptation

« Export : CSV PDF GPX YAML » sur la ligne de titre de chaque log de nav (`app/lib/screens/home.dart`) ; fichier demandé à l'API (TODO-4.52) puis proposé au partage du téléphone (`share_plus`, déjà dans l'application) ; sans réseau, un message et rien d'autre ; textes dans les cinq langues (`.arb`) ; scénario de RG-NAV-48 ; `flutter analyze` et `flutter test` ; constaté sur un téléphone Android et sur un iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-17 (application 0.6.24) : `app/lib/reel/exports.dart` (chemins de l'API, partage par `share_plus`, message sans réseau), « Export : CSV PDF GPX YAML » dans le titre de chaque log de nav (`home.dart`), textes `exportLabel` et `exportOffline` dans les cinq `.arb` et les fichiers générés (mis à jour à la main), TS-NAV-58, essai `test/exports_test.dart` écrit. Reste : flutter analyze et flutter test (Flutter absent du poste), constat sur Android et iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
