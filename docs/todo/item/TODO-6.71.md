# TODO-6.71 — Écran de navigation en cours, mobile et Web (« Boutons de l'interface » de `CLAUDE.md`) : dans le chronomètre, après « HH:mm:ss », ajouter la distance parcourue « x,x milles » (une décimale) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-85
- **Dépend de** : aucune ; à faire avec TODO-6.70

## Références

Citées dans le texte de l'action : RG-NAV-10.

## Objectif

Écran de navigation en cours, mobile et Web (« Boutons de l'interface » de `CLAUDE.md`) : dans le chronomètre, après « HH:mm:ss », ajouter la distance parcourue « x,x milles » (une décimale) ; enlever le texte au-dessus du bouton « Météo ». Demande de l'utilisateur du 2026-12-17.

## Critères d'acceptation

« 01:23:45 12,3 milles » dans le chronomètre (format des nombres selon la langue) ; plus de texte au-dessus du bouton « Météo » ; règle mise à jour ; textes dans les cinq langues ; essais Flutter et Go ; écrans regardés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté en local (2026-12-17) : distance « 6,2 milles » dans le chronomètre à 1280 et 390 px, plus recouverte par le bouton du mode nuit (serveur local 0.2.141) ; app mobile non vue.
- Fait (2026-12-17) : distance dans le chronomètre (mobile : `l.distanceNm`, cinq langues ; Web : `#chrono-distance`, relu en direct, « milles » traduit dans les cinq langues), ligne « Distance parcourue » retirée ; RG-NAV-10 mise à jour. Reste : regarder les écrans.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
