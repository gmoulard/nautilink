# TODO-6.1 — Tableau de bord (cahier des charges 6.1, D-23)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-12
- **Dépend de** : TODO-4.5, TODO-3.3

## Références

Citées dans le texte de l'action : D-151, D-23, RG-NAV-16, RG-PRM-07.

## Objectif

Tableau de bord (cahier des charges 6.1, D-23).

## Critères d'acceptation

navigations en cours en haut, historique trié et filtrable, prévisualisation au survol et au toucher ; après la connexion, l'Application web ouvre directement ce tableau de bord, liste des navigations (journal de bord) comprise (demande du 2026-11-26, boîte de réception ; D-23).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : tableau de bord servi par le serveur à `<chemin>/` dès la connexion (`server/web_navigations.go`, `server/web/tableau.html`, `server/web/carte.html`) : « Navigations en cours » (les miennes et celles que je suis) puis « Historique » des navigations terminées, de la plus récente à la plus ancienne, filtres « Toutes », « Comme navigateur », « Comme suiveur », 50 par page avec « Navigations plus anciennes » ; pour chacune nom (lien vers sa page), bateau, départ (heure et lieu), arrivée, durée, distance en km et en milles (RG-NAV-16) ; « Aperçu » au survol sur ordinateur et au toucher sur mobile, en CSS seul : tracé sans fond de carte et dernière position ; menu « Tableau de bord » ; heures au format de RG-PRM-07 (D-151) ; essais Go sans base (calcul de la carte, textes, rendu) et avec PostgreSQL (réussis le 2026-11-26 avec PostgreSQL 16). Reste : maquette Web non validée (TODO-3.3) ; essai avec PostgreSQL et dans un vrai navigateur ; relecture par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
