# TODO-6.35 — Demande du 2026-12-03 (conversation) : l'Application web ne change pas de langue (RG-PRM-03, D-93, D-231)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-40
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-231, D-93, RG-ADM-04, RG-PRM-03, RG-PRM-04.

## Objectif

Demande du 2026-12-03 (conversation) : l'Application web ne change pas de langue ([RG-PRM-03](../../02-regles-metier.md#rg-prm-03), [D-93](../../07-decisions.md#d-93), [D-231](../../07-decisions.md#d-231)). Constat : les pages de `server/web/` sont écrites en français ; le choix « Langue » de « Mon compte » ne règle que la langue des messages envoyés (RG-PRM-04) ; rien dans « Paramètres ».

## Critères d'acceptation

toutes les pages de l'Application web (hors espace administrateur, RG-ADM-04) et les messages du serveur affichés en français et en anglais ; langue du navigateur Internet par défaut, puis celle du compte ; choix « Langue » aussi dans « Paramètres » ; essais Go ; pages regardées dans les deux langues.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (serveur 0.2.50) : `server/langue.go` (langue de la page : `Accept-Language`, puis `langue` du compte ; deux jeux de gabarits ; fonction `t` ; dates, durées, distances, coordonnées, météo et fréquences en anglais) et `server/langue_textes.go` (catalogue français → anglais, vocabulaire de `app_en.arb` : « trip », « skipper », « friend », « logbook », « web app ») ; tous les gabarits de `server/web/` hors `admin/`, les messages après un renvoi, les titres et les erreurs du serveur affichées ; textes de `static/*.js` selon `<html lang>` ; « Langue » dans « Paramètres » (`POST /parametres/langue`) et « Mon compte », avec la même aide ; « Comment se désabonner » dans la langue de la page, `?langue=` gardé pour les liens des e-mails ; modèle anglais du problème rencontré (« Distress on … : ») reconnu comme le français ; essais `server/langue_test.go` (dont un avec PostgreSQL). Restent en français : espace administrateur (RG-ADM-04), exports PDF, CSV et YAML. Reste à constater par l'utilisateur : pages regardées dans les deux langues, relecture de l'anglais.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
