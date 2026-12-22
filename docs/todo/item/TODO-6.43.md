# TODO-6.43 — Demande du 2026-12-11 (conversation, D-307) : se connecter sans compte depuis l'accueil de l'Application web

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-84
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-307.

## Objectif

Demande du 2026-12-11 (conversation, [D-307](../../07-decisions.md#d-307)) : se connecter sans compte depuis l'accueil de l'Application web.

## Critères d'acceptation

hors session, « Démarrer navigation » ouvre « Avant de commencer » ; la case cochée, « Continuer sans compte » ouvre le démarrage avec un compte par défaut, sur pi-appliance.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-11) : serveur 0.2.84 (`server/web.go`, `server/web_comptes_par_defaut.go`, `server/web/sans-compte.html`, textes anglais, essai `TestPagesWebCompteParDefaut`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
