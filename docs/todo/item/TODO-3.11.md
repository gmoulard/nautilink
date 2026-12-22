# TODO-3.11 — **Priorité haute** : sauvegarde de la base sur un autre Pi, non chiffrée, et restauration vérifiée (D-352, RG-DON-02)

- **Section du TODO** : 3. Préparation du développement
- **Lot** : LOT-6
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-352, RG-DON-02.

## Objectif

**Priorité haute** : sauvegarde de la base sur un autre Pi, non chiffrée, et restauration vérifiée ([D-352](../../07-decisions.md#d-352), [RG-DON-02](../../02-regles-metier.md#rg-don-02)).

## Critères d'acceptation

TS-DON-04 sur les deux vrais Pi ; nombres du journal d'accord avec l'espace administrateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Relecture du 2026-12-16 : le service est en production et aucune sauvegarde n'est constatée, alors que la politique de confidentialité en annonce une par jour.
- Fait (2026-12-16) : `server/compose.sauvegarde.yaml` (copie de la nuit, restauration d'essai, 30 jours) et [guide](../../etudes/restauration-base.md) ; essayé avec Docker et PostgreSQL 16 : copie, panne, effacement, remise en service sur une base neuve sans mot de passe. Reste, par l'utilisateur : mot de passe de la base et `NAUTILINK_BASE_ADRESSE_VPN` posés sur le Pi de NautiLink ; installation sur l'autre Pi ; double du `.env` ; sauvegardes de pi-appliance réglées à 30 jours, 0 semaine, 0 mois.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
