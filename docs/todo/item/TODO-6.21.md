# TODO-6.21 — Demande du 2026-11-30 (note sur l'Application web, serveur 0.0.1, captures du 2026-11-28) : modifier le look de l'Application web

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-27
- **Dépend de** : aucune

## Objectif

Demande du 2026-11-30 (note sur l'Application web, serveur 0.0.1, captures du 2026-11-28) : modifier le look de l'Application web. Toute l'application : image de bateaux en fond, boutons bleus et non verts, en-tête et image de bateaux à la largeur de la page, fond blanc avec l'image de radar. « Mot de passe oublié » : image de bateaux ; sur ordinateur, en-tête et image à la largeur de la page. « Log de nav » : fenêtre d'aperçu d'une navigation bien à droite, en haut ou en bas selon la place sur la page et le défilement.

## Critères d'acceptation

images de bateaux et de radar trouvées dans le dépôt (sinon demandées à l'utilisateur) ; identité ([05-identite-marque.md](../../05-identite-marque.md)) mise à jour si les couleurs changent ; politique de sécurité du contenu respectée ; rendu regardé à 375 px et en largeur d'ordinateur, thèmes clair et sombre ; essais de rendu Go ; relecture par l'utilisateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30) : photo `site/assets/mer-voilier.jpg` (choisie par l'utilisateur) copiée dans `server/web/static/` ; `server/web/static/style.css` : en-tête à la largeur de la page sur la photo (menu en pilules blanches, page ouverte en bleu foncé), fond d'eau sur toute la page (`docs/etudes/fondEau.png`, choisi par l'utilisateur le 2026-11-30 à la place du radar, copie réduite `server/web/static/fond-eau.jpg` de 114 Ko) sous un panneau blanc qui porte le contenu, boutons bleus `#1565C0` au lieu de turquoise ; écrans d'accès (`server/web/acces.html`) : photo à la place du dessin, sur ordinateur sous un en-tête blanc et à la largeur de la page, carte du formulaire centrée ; log de nav : fenêtre d'aperçu à droite de la ligne, au-dessus quand la place manque en bas de l'écran (`server/web/static/log.js`, recalculé au défilement) ; identité mise à jour ; serveur 0.2.7. Vérifié : `gofmt`, `go vet`, `go test` (Docker, Go 1.24) ; log de nav et connexion à 1280 px (avec le fond d'eau), log de nav et mot de passe oublié à 390 px dans Chromium sans interface (gabarits rendus avec des données d'essai, thème clair). Reste : thème sombre et survol de la fenêtre regardés dans un vrai navigateur Internet ; relecture par l'utilisateur ; déploiement sur le Pi.
- Fait (2026-11-30, demande de l'utilisateur : fond d'eau « partout ») : même fond d'eau sur le site vitrine (`site/style.css`, voile clair ou sombre, site 0.0.10, rendu regardé dans Chromium à 1280 px) et derrière tous les écrans de la vraie application mobile (`FondEau` dans `app/lib/theme.dart`, fond des pages translucide à 82 %, application 0.5.8). Reste : écrans regardés sur un vrai téléphone (transitions entre écrans comprises, thème sombre).
- Fait (2026-11-30, demande de l'utilisateur) : une seule image pour le bandeau et le fond de page, `docs/assets/canetteMer.png`, à la largeur de la page et sur la longueur nécessaire, dans l'Application web, le site vitrine et l'application mobile (copies `canette-mer.jpg` ; `mer-voilier.jpg`, `fond-eau.jpg` et `bandeau-bateau.jpg` retirées des applications) ; rendus regardés dans Chromium : log de nav et connexion à 1280 et 390 px, site à 1280 et 390 px ; serveur 0.2.9, site 0.0.12, application 0.5.10. Puis `canette-mer.jpg` recadrée par l'utilisateur (application mobile), appliquée à l'Application web (panneau et formulaire d'accès remontés sous le voilier ; rendus regardés à 1280 et 390 px) : serveur 0.2.10, application 0.5.11.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
