# TODO-6.31 — Demande du 2026-12-02 (boîte de réception, D-215, point 4, RG-WEB-12) : page de la navigation de l'Application web …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-33
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-207, D-215, RG-WEB-12.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-215](../../07-decisions.md#d-215), point 4, [RG-WEB-12](../../02-regles-metier.md#rg-web-12)) : page de la navigation de l'Application web (`server/web/navigation.html`) : section « Journal de bord » en dernier, après « Amis », juste avant « Modification » ; « Modification » et « Retour au log de nav » en boutons.

## Critères d'acceptation

ordre des sections constaté pour le navigateur et pour un ami (qui n'a pas « Modification »), navigation en cours et terminée ; boutons aux couleurs de la palette unique (D-207) ; essai Go ; rendu regardé dans un navigateur Internet d'ordinateur et de téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : `server/web/navigation.html` : partie en direct coupée en deux (`navigation-haut` : informations, carte, alertes SOS ; `navigation-journal`, placé après « Amis »), les deux relues par `static/navigation.js` ; « Modification » en bouton turquoise, « Retour au log de nav » en bouton turquoise clair (palette « Boutons ») ; TS-WEB-12 à jour, essai `TestOrdreSectionsNavigation` (navigateur et ami, en cours et terminée) ; serveur 0.2.42. Rendu regardé le 2026-12-02 dans Edge sans interface (ordinateur, environnement `compose.test.yaml`) : carte du choix de position avec ses dalles, page de la navigation (journal après « Amis », « Paramètres navigation » ouvert), page « Position du SOS » ; second e-mail « Position du SOS » constaté dans Mailpit. Reste : rendu regardé dans un navigateur Internet d'ordinateur et de téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
