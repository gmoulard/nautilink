# TODO-7.5 — Demande du 2026-11-30 (boîte de réception) : logo NautiLink dans l'en-tête de l'espace administrateur et bouton vers le log de nav de l'Application web

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-29
- **Dépend de** : aucune

## Objectif

Demande du 2026-11-30 (boîte de réception) : logo NautiLink dans l'en-tête de l'espace administrateur et bouton vers le log de nav de l'Application web.

## Critères d'acceptation

en-tête de toutes les pages de l'espace administrateur ; essai Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.25) : en-tête de toutes les pages de l'espace administrateur (`server/web/admin/admin-cadre.html`) : logo NautiLink devant « NautiLink · Administration », comme l'Application web ; une fois connecté, bouton bleu « Log de nav » dans le menu, vers le log de nav de l'Application web (`<chemin>/`, `a.vers-log` de `server/web/static/style.css`) ; essai Go `TestEnteteAdministration`. Reste : en-tête regardé dans un navigateur Internet après déploiement.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
