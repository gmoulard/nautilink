# TODO-6.39 — Demande du 2026-12-08 (conversation, D-262, RG-NAV-34) : compte sans bateau …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-78
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-262, D-265, RG-NAV-34.

## Objectif

Demande du 2026-12-08 (conversation, [D-262](../../07-decisions.md#d-262), [RG-NAV-34](../../02-regles-metier.md#rg-nav-34)) : compte sans bateau : « Démarrer navigation » passe directement à la création du bateau (application mobile et Application web), puis à l'écran de démarrage.

## Critères d'acceptation

[TS-NAV-48](../../tests/scenarios-fonctionnels.md).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : Application web : `GET /demarrer` sans bateau renvoie vers `/bateaux?suite=demarrer#ajouter-bateau`, l'ajout revient à `/demarrer` (`server/web_demarrage.go`, `server/web_bateaux.go`, `server/web/bateaux.html`, texte anglais) ; application : `openStartReel` ouvre `FicheBateauScreen(fermerApresCreation: true)` puis l'écran de démarrage (`app/lib/screens/navigation_reel.dart`, `app/lib/screens/bateaux.dart`) ; essai Go. Reste : `go test`, `flutter analyze`, `flutter test` (Go et Flutter absents du poste), essai sur téléphone.
- Fait (2026-12-08) : `server/web_comptes_par_defaut.go`, `web/fusion.html` : « Continuer sans mot de passe » sur la connexion où mènent « Démarrer navigation », « Ajouter un ami » et le SOS ; cookie de 10 ans ; bandeau du cadre ; identifiant et « Protéger mon compte » dans « Mon compte » ; page du lien de fusion ; « Votre nom (facultatif) » sur `/sos` ; textes anglais ; essai `TestPagesWebCompteParDefaut`. Libellé « Continuer sans mot de passe » choisi à la rédaction (non tranché par D-265).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
