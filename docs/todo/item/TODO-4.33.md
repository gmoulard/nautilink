# TODO-4.33 — Demande du 2026-12-06 (conversation) : « La longueur des bateaux est en pieds. Ajouter largeur du bateau » ; tranché le même jour (D-245) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-74
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-245, RG-BAT-01, RG-NOT-10, RG-SOS-07, RG-SOS-08.

## Objectif

Demande du 2026-12-06 (conversation) : « La longueur des bateaux est en pieds. Ajouter largeur du bateau » ; tranché le même jour ([D-245](../../07-decisions.md#d-245), [RG-BAT-01](../../02-regles-metier.md#rg-bat-01), RG-SOS-07, RG-SOS-08, RG-NOT-10) : longueur gardée en pieds, longueurs existantes converties ; largeur en mètres dans la fiche, l'export, le PDF, les deux SMS SOS et les e-mails.

## Critères d'acceptation

migration qui convertit les longueurs ; « Longueur (pieds) » et « Largeur (m) » sur la fiche de l'Application web ; API `longueurPieds` et `largeurMetres`, `longueurMetres` encore donné et accepté ; largeur dans l'export YAML, le PDF et le tableau du bateau des e-mails ; premier et second SMS SOS de l'application mobile avec la longueur en pieds et la largeur ; essais Go et Flutter ; fiche et SMS SOS constatés en production.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-06, serveur 0.2.57, API 0.2.16, application 0.5.39, site 0.0.24) : migration 30 (`longueur_pieds`, `largeur_metres`, conversion des longueurs) ; `server/bateaux.go` (champs, conversion de l'ancien `longueurMetres`), fiche `server/web/fiche-bateau.html`, `web_exports.go`, `web_pdf.go`, `mail_html.go` ; application : `BateauNl.longueurPieds` et `largeurMetres` (longueur en mètres d'un ancien serveur convertie), `sosSmsBoatSize` (premier SMS), largeur dans `sosSmsSecond`, fiche du bateau suivi ; essais `TestBateaux`, `TestPresentationMail`, `sms_test` ; TS-SOS-13, TS-BAT-01, TS-NOT-10 mis à jour. Reste : fiche et SMS SOS constatés en production.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
