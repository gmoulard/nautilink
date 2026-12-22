# TODO-4.34 — Demande du 2026-12-07 (conversation, D-251, RG-CPT-16) : se connecter soit avec son e-mail, soit avec son nom

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-74
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-251, RG-CPT-16.

## Objectif

Demande du 2026-12-07 (conversation, [D-251](../../07-decisions.md#d-251), [RG-CPT-16](../../02-regles-metier.md#rg-cpt-16)) : se connecter soit avec son e-mail, soit avec son nom.

## Critères d'acceptation

champ « E-mail ou nom » sur l'Application web et l'application mobile ; connexion par le nom sans majuscules ni accents ; deux comptes du même nom départagés par le mot de passe ; essais Go (avec PostgreSQL) et Flutter ; connexion par le nom constatée sur le serveur déployé et sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-07, serveur 0.2.62, API 0.2.18, application 0.5.45) : `connexionEmail` (`server/comptes.go`, clé `cleNomSQL` en SQL, comptes essayés du plus ancien au plus récent), adresse du compte dans la réponse de `POST /v1/sessions` ; champ `champ-identifiant` de `server/web/acces.html` ; texte `emailOrName` et champ de `app/lib/screens/connexion.dart`, adresse rendue retenue par `connexion` (`app/lib/reel/depot_reel.dart`) ; essais `TestConnexionParNom`, `TestRenduAcces`, `reel_widget_test.dart`. Reste : `go test` et `flutter test` (ni Go ni Flutter sur le poste de cette session : faits par les workflows), essais réels.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
