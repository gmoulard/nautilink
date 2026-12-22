# TODO-4.81 — Jetons et secrets gardés en base (note de sécurité du 2026-12-18, privée, constat NL-12)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-68
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-437.

## Objectif

Jetons et secrets gardés en base (note de sécurité du 2026-12-18, privée, constat NL-12).

## Critères d'acceptation

jetons d'invitation et de lien public gardés chiffrés ([D-437](../../07-decisions.md#d-437) ; migration, liens existants toujours valables et toujours remontrés) ; mot de passe SMTP, clé Octopush et identifiant Météo-France des réglages chiffrés avec une clé fournie par l'environnement ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `server/secrets.go` (AES-256-GCM, clé `NAUTILINK_CLE_SECRETS`), jetons cherchés par empreinte SHA-256 (migration 69), valeurs en clair chiffrées au démarrage, liens toujours remontrés ; essais Go `TestChiffrer`, `TestSecretsEnBase` passés avec PostgreSQL ; serveur 0.2.164. Reste : poser `NAUTILINK_CLE_SECRETS` dans le `.env` de la machine Oracle (clé gardée aussi hors de la machine), puis constater le chiffrement en production.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
