# TODO-6.13 — Exigence de l'utilisateur du 2026-11-26 : Application web et espace administrateur utilisables sur l'écran d'un téléphone, sans l'application mobile (RG-WEB-04, D-162)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-82
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-162, RG-WEB-04.

## Objectif

Exigence de l'utilisateur du 2026-11-26 : Application web et espace administrateur utilisables sur l'écran d'un téléphone, sans l'application mobile (RG-WEB-04, [D-162](../../07-decisions.md#d-162)).

## Critères d'acceptation

TS-WEB-04 constaté à 375 px dans un navigateur Internet sur la connexion, le tableau de bord, la page d'une navigation (carte, journal), la gestion du compte (bateaux, contacts, paramètres, quota, alertes SOS, corbeille, assistance), la vue du suiveur et l'espace administrateur ; essais de rendu.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : `server/web/static/style.css` (bloc « Application web sur l'écran d'un téléphone ») : en dessous de 720 px, menu replié derrière un bouton « Menu » (`server/web/static/menu.js`, `aria-expanded` ; sans JavaScript, menu affiché en entier), liens du menu et liens de page de 44 px, tableaux empilés avec l'intitulé de chaque colonne (`data-label` dans `bateaux.html`, `contacts.html`, `corbeille.html` et les tableaux de l'espace administrateur), listes de définitions sur une colonne, mots longs coupés, images et cartes à la largeur de l'écran ; même en-tête replié dans l'espace administrateur ; écrans d'accès faits pour le téléphone (TODO-6.12) ; essai `TestRenduTelephone`. Vérifié dans le navigateur intégré à 375 px (aucun défilement horizontal) : connexion et création du compte (servies par le serveur local), tableau de bord avec le menu ouvert, page d'une navigation en cours (informations, carte, alertes, journal), contacts, quota et abonnement (gabarits rendus avec des données d'essai) ; contacts aussi en largeur d'ordinateur. Reste : pages non regardées dans un navigateur (bateaux, fiche du bateau, paramètres, alertes SOS, corbeille, assistance, compte, SOS, vue du suiveur, espace administrateur) ; essai sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
