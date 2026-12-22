# TODO-6.27 — Demande du 2026-11-30 (boîte de réception) : l'Application web n'a pas le logo NautiLink dans son onglet du navigateur Internet

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-29
- **Dépend de** : aucune

## Objectif

Demande du 2026-11-30 (boîte de réception) : l'Application web n'a pas le logo NautiLink dans son onglet du navigateur Internet.

## Critères d'acceptation

icône de l'onglet sur toutes les pages (Application web et espace administrateur) ; essai Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.24) : logo NautiLink (`server/web/static/logo-nautilink.png`, 96 × 96 px) en icône de l'onglet (`<link rel="icon">`, et `apple-touch-icon` pour l'écran d'accueil d'un iPhone) dans l'en-tête de toutes les pages de l'Application web (`server/web/cadre.html`, écrans d'accès compris) et de l'espace administrateur (`server/web/admin/admin-cadre.html`) ; essai Go `TestIconeOnglet`. Reste : onglet regardé dans un navigateur Internet après déploiement.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
