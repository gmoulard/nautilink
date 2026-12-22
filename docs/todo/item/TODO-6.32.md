# TODO-6.32 — Demande du 2026-12-02 (boîte de réception, D-215, point 5, RG-WEB-11) : pied de page de l'Application web (et du PDF exporté) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-33
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-128, D-215, RG-WEB-11.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-215](../../07-decisions.md#d-215), point 5, [RG-WEB-11](../../02-regles-metier.md#rg-web-11)) : pied de page de l'Application web (et du PDF exporté, qui le reprend) avec un seul « NautiLink », le premier, lié à <https://nautilink.org> : « NautiLink · Version bêta · Mémo sécurité en mer », puis « Tous droits réservés · V… · build … · commit … ».

## Critères d'acceptation

pied de page de toutes les pages de l'Application web et du PDF ; `docs/09-versions.md` § 2 et `docs/05-identite-marque.md` à jour ; essai Go ; rendu regardé dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : `server/web/cadre.html` (toutes les pages de l'Application web) et `piedPDF` de `server/web_pdf.go` : « NautiLink » lié à <https://nautilink.org> en tête de la première ligne, « Tous droits réservés · V… · build … · commit … » sans « NautiLink » ; lien « Confidentialité » gardé ; `docs/09-versions.md` § 2 et `docs/05-identite-marque.md` à jour ; essais `TestPiedDePage` et `TestExportPDF` ; serveur 0.2.43. Reste : rendu regardé dans un navigateur Internet ; l'espace administrateur garde son pied de page avec l'adresse du dépôt (D-128).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
