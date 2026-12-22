# TODO-6.73 — La polaire doit retracer ce que l'on voit dans le log de nav (demande de l'utilisateur du 2026-12-17, après la navigation « Canettedetest » du 2026-12-17 : 37 positions) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-85
- **Dépend de** : aucune. Fait (2026-12-17) : décision validée, [D-393](../../07-decisions.md#d-393), RG-NAV-52 mise à jour ; seuil à 1 point dans `server/polaire.go` (`pointsMinParCase`) et `app/lib/reel/polaire_calcul.dart` (`_pointsMinParCase`), essais adaptés (Go passés ; Flutter non lancé, absent). Reste : regarder la polaire de la navigation « Canettedetest »

## Références

Citées dans le texte de l'action : D-371, D-393, RG-NAV-52, RG-NAV-63.

## Objectif

La polaire doit retracer ce que l'on voit dans le log de nav (demande de l'utilisateur du 2026-12-17, après la navigation « Canettedetest » du 2026-12-17 : 37 positions, presque aucune case de 10° n'atteint 3 points, la seule dessinée est faite de points à quai). Aucune vitesse n'est écartée (choix de l'utilisateur). Proposition à valider avant le code : chaque position du log compte et se voit, une case est dessinée dès 1 point (au lieu de 3, RG-NAV-52, D-371), valeur = 90e centile, ou la vitesse seule s'il n'y a qu'un point ; question ouverte si un nuage de points est souhaité (refusé par D-371).

## Critères d'acceptation

sur la navigation « Canettedetest », chaque position du log apparaît en point sur la polaire, sur le Web, le PDF et l'application mobile ; cases dessinées dès 1 point ; RG-NAV-52, RG-NAV-63 et D-371 mis à jour ; essais Go et Flutter ; polaire validée par l'utilisateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Ajout de l'utilisateur (2026-12-17) : **afficher tous les points captés par le GPS** sur la polaire (un point par position, en plus des courbes ; remplace le « ni nuage de points » de D-371), puis **faire valider la polaire** par l'utilisateur sur de vraies navigations.
- Les deux calculs sont touchés : serveur (`server/polaire.go`, `pointsMinParCase = 3` ; Web, PDF, polaire du bateau) et application mobile (`app/lib/reel/polaire_calcul.dart`, `_pointsMinParCase = 3` ; « Polaire en direct », « Rejouer », écran de détail), qui doivent rester identiques. L'application ne montre aujourd'hui aucun point.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
