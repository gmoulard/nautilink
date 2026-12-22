# TODO-6.33 — Demande du 2026-12-02 (conversation, D-216, RG-NAV-42) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-33
- **Dépend de** : TODO-4.30

## Références

Citées dans le texte de l'action : D-216, D-217, D-220, RG-NAV-42, RG-WEB-05.

## Objectif

Demande du 2026-12-02 (conversation, [D-216](../../07-decisions.md#d-216), [RG-NAV-42](../../02-regles-metier.md#rg-nav-42)) : « Paramètres navigation » sur la page de conduite d'une navigation en cours de l'Application web : bateau, destination, personnes à bord, fréquence, personnes alertées avec les cases « Alerte seulement » et « E-mail » ; positions automatiques de la page (RG-WEB-05) à la nouvelle fréquence.

## Critères d'acceptation

changements enregistrés et inscrits dans le journal de la page ; refus du serveur affiché ; bateau déjà en navigation accepté ([D-217](../../07-decisions.md#d-217)) ; fonctionne sans JavaScript (formulaire) ; essais Go ; rendu regardé dans un navigateur Internet d'ordinateur et de téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : « Paramètres navigation » (dépliant de la section « Pendant la navigation » de `server/web/navigation.html`, formulaire sans JavaScript) : bateau parmi ceux du compte, destination (position gardée si le texte ne change pas), personnes à bord en menu de 1 à 100, fréquence (11 valeurs), personnes alertées avec « Alerte seulement » et « E-mail », la case SMS d'un ami gardée ; `POST /navigations/{id}/parametres` passe par `changerParametres` de TODO-4.30 (journal, e-mail de début à un ami ajouté) ; refus affiché sur la page ; positions automatiques de la page à la nouvelle fréquence après l'enregistrement ; TS-WEB-19, essai `TestParametresNavigationWeb` ; serveur 0.2.44. Rendu regardé le 2026-12-02 dans Edge sans interface (ordinateur, environnement `compose.test.yaml`) : carte du choix de position avec ses dalles, page de la navigation (journal après « Amis », « Paramètres navigation » ouvert), page « Position du SOS » ; second e-mail « Position du SOS » constaté dans Mailpit. Reste : rendu regardé dans un navigateur Internet d'ordinateur et de téléphone ; un changement fait ailleurs est repris par la mise à jour en direct de la page (formulaire, informations, fréquence des positions automatiques, [D-220](../../07-decisions.md#d-220), serveur 0.2.45), à constater dans un navigateur Internet ; TODO-4.30 encore à constater sur pi-appliance.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
