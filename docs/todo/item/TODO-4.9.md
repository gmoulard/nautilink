# TODO-4.9 — Demande du 2026-11-26 (boîte de réception) : paramètres d'un nouveau compte : tous les envois activés, photo jointe en MMS comprise, et fréquence par défaut de 1 heure (RG-PRM-06) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-18
- **Dépend de** : TODO-4.4

## Références

Citées dans le texte de l'action : D-148, D-154, D-304, D-372, D-388, RG-PRM-06, RG-PRM-12.

## Objectif

Demande du 2026-11-26 (boîte de réception) : paramètres d'un nouveau compte : tous les envois activés, photo jointe en MMS comprise, et fréquence par défaut de 1 heure (RG-PRM-06, [D-148](../../07-decisions.md#d-148)).

## Critères d'acceptation

un compte créé sur le serveur a ces valeurs (`GET /v1/parametres`), l'application mobile les affiche tant que rien n'est reçu (`app/lib/screens/compte.dart`) ; comptes existants inchangés ; essai Go et essai de l'application (TS-PRM-06).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : serveur : paramètres de RG-PRM-06 enregistrés avec le compte, par e-mail comme par Google ou Apple, dans la même requête (`parametresNouveauCompte`, `server/parametres.go`, `server/comptes.go`) : SMS activés, tous les types cochés (« Incidents - avaries » compris, D-154), photo jointe en MMS, fréquence de 1 heure ; comptes existants inchangés ; essai `TestParametres` (avec PostgreSQL, non exécuté sur ce poste). Reste : application mobile (valeurs affichées tant que rien n'est reçu, `app/lib/screens/compte.dart`), non touchée sur consigne de l'utilisateur (pas de construction des applications mobiles).
- Relecture du 2026-12-03 : à corriger dans l'application mobile (valeurs affichées tant que rien n'est reçu, `app/lib/screens/compte.dart`), sans MMS (voir TODO-2.4).
- Fait (2026-12-17) : valeurs affichées tant que rien n'est reçu alignées sur `parametresNouveauCompte` du serveur et RG-PRM-06 tel qu'il est aujourd'hui (D-304) : photo jointe en MMS décochée par défaut (MMS abandonnés, D-388, choix de l'utilisateur du 2026-12-17), fréquence de 5 minutes au lieu de 30 (`ParametresGeneraux.depuisJson`, `app/lib/depot/modeles.dart`) ; types de SMS déjà selon `smsParDefaut` ; essai `app/test/parametres_nouveau_compte_test.dart`. La fréquence de 1 heure et le « sans MMS » de la relecture sont remplacés par RG-PRM-06 et RG-PRM-12 (D-304, D-372). Reste : essais Flutter (absent de ce poste) et constat par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
