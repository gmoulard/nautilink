# TODO-6.26 — Demande du 2026-11-30 (boîte de réception, D-202, point 4) : quand le chef de bord est le navigateur …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-29
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-202, RG-NAV-41, RG-WEB-12.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-202](../../07-decisions.md#d-202), point 4) : quand le chef de bord est le navigateur, la ligne « Navigateur » est retirée des informations de la navigation (Application web, PDF, écran de détail de l'application mobile).

## Critères d'acceptation

RG-WEB-12 et RG-NAV-41 complétées ; essais Go et Flutter.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.27) : [RG-WEB-12](../../02-regles-metier.md#rg-web-12) complétée ; ligne « Navigateur » des informations donnée seulement si le chef de bord est une autre personne (noms comparés sans les espaces ni la casse, `NavigateurAffiche` de `server/navigations.go`), sur la page de la navigation (`server/web/navigation.html`) et dans le PDF (`server/web_pdf.go`) ; l'écran de détail de l'application mobile ne donnait déjà que « Chef de bord » (le navigateur à défaut, `app/lib/screens/detail_reel.dart`) : RG-NAV-41 inchangée, rien à changer dans l'application ; essai Go `TestNavigateurChefDeBord`. Reste : page regardée dans un navigateur Internet après déploiement.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
