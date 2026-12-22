# TODO-3.38 — Durcissement du déploiement et de l'intégration continue (note de sécurité du 2026-12-18, privée, constat NL-15)

- **Section du TODO** : 3. Préparation du développement
- **Lot** : LOT-68
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-292, D-436.

## Objectif

Durcissement du déploiement et de l'intégration continue (note de sécurité du 2026-12-18, privée, constat NL-15).

## Critères d'acceptation

en-tête `Strict-Transport-Security` posé par Caddy ; plus de valeur par défaut pour le mot de passe de la base ni pour le jeton de la mise à jour automatique dans `server/compose.oracle.yaml` (démarrage refusé sans elles) ; actions des workflows épinglées par commit ; `govulncheck` lancé par `.github/workflows/webSite.yml` ; mise à jour automatique de l'image `:latest` ([D-292](../../07-decisions.md#d-292)) rediscutée avec l'utilisateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `Strict-Transport-Security` (un an) posé par `server/Caddyfile.oracle` ; `server/compose.oracle.yaml` sans valeur par défaut pour `NAUTILINK_BASE_MOT_DE_PASSE` et `NAUTILINK_MISE_A_JOUR_JETON` (`:?`) ; actions des workflows épinglées par commit (étiquette en commentaire) ; `govulncheck` v1.11.0 lancé par `webSite.yml` (pas joignable depuis la session : à constater sur GitHub). Mise à jour automatique de `:latest` gardée ([D-436](../../07-decisions.md#d-436)). Reste : vérifier que le `.env` de la machine Oracle porte les deux variables avant le prochain `docker compose up`.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
