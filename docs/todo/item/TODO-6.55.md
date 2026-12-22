# TODO-6.55 — Application web, e-mails, notifications et SMS du serveur en espagnol, italien et allemand (D-356)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-46
- **Dépend de** : TODO-9.2

## Références

Citées dans le texte de l'action : D-356.

## Objectif

Application web, e-mails, notifications et SMS du serveur en espagnol, italien et allemand ([D-356](../../07-decisions.md#d-356)).

## Critères d'acceptation

`server/langue_textes.go` et les textes écrits avec `enLangue` acceptent cinq langues ; aucun texte manquant (essai Go) ; textes du SOS, de l'alerte de retard et de l'incident relus ; espace administrateur inchangé, en français.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16) : serveur 0.2.112, API 0.2.37 : langues `es`, `it`, `de` acceptées (profil, Accept-Language, choix « Langue » de l'Application web) ; e-mails, notifications et SMS du serveur traduits (`server/langue_textes_autres.go` et trois arguments de plus à `enLangue` pour les textes composés), essai Go `langue_autres_test.go` (aucun texte d'`enLangue` sans traduction) ; procédure SOS avec canal 16 de la VHF et les secours du pays (Salvamento Marítimo 900 202 202, Guardia Costiera 1530, MRCC Bremen de la DGzRS) en plus du 112 et du 196 (CROSS). Reste : relecture par une personne de chaque langue (textes du SOS, de l'alerte de retard et de l'incident en premier) ; traduction des quelque 700 textes des pages de l'Application web (`langue_textes.go`), affichés en anglais en attendant, de la météo du début (en anglais) et de la page « Comment se désabonner » (renvoyée en anglais) ; constat en production.
- Fait (2026-12-21) : serveur 0.2.200 : les 774 textes des pages de l'Application web qui n'avaient que l'anglais traduits en espagnol, italien et allemand (`server/langue_textes_autres.go`) ; `TestCatalogueAnglais` refuse désormais un texte de page sans ces trois langues ; `go test ./...` passé (hors `TestCourrielJournalise`, qui échoue aussi sur `main` en local). Reste : relecture des traductions par une personne de chaque langue (textes de sécurité en premier : SOS, MAYDAY, conduite à tenir) ; météo du début et page « Comment se désabonner » ; pages regardées en production dans chaque langue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
