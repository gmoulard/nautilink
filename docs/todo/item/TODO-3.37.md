# TODO-3.37 — Configuration du Pi retirée, le Pi n'étant plus utilisé (note de sécurité du 2026-12-18, privée, constat NL-08)

- **Section du TODO** : 3. Préparation du développement
- **Lot** : LOT-68
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-362, D-363, D-427.

## Objectif

Configuration du Pi retirée, le Pi n'étant plus utilisé (note de sécurité du 2026-12-18, privée, constat NL-08).

## Critères d'acceptation

`server/Caddyfile.oracle` sans le bloc du relais (`https://{$NAUTILINK_IP_RELAIS}`), sans `default_sni` et sans renvoi vers le Pi ; bloc de l'ancien nom gardé tant que d'anciennes applications et l'onglet « Versions » de NautiLink-techDoc (`pages/js/versions.js`) l'appellent ; `server/compose.yaml`, `server/compose.relais.yaml` et `server/Caddyfile.relais` supprimés ou rangés à part ; `CLAUDE.md`, `README.md`, `README.en.md` et `docs/08-architecture.md` à jour ; décision tracée en `D-nn` (suite de [D-362](../../07-decisions.md#d-362) et [D-363](../../07-decisions.md#d-363)).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18, [D-427](../../07-decisions.md#d-427)) : `server/compose.yaml`, `server/compose.relais.yaml` et `server/Caddyfile.relais` supprimés ; `server/Caddyfile.oracle` sans `default_sni` ni bloc du relais, ancien nom gardé, ses autres adresses renvoyées sous `/nautilink/` ; `compose.oracle.yaml` sans `NAUTILINK_IP_RELAIS` ni `NAUTILINK_NOM_PI` ; `CLAUDE.md`, `README.md`, `README.en.md`, `docs/08-architecture.md` à jour. Reste : Caddy redémarré sur la machine Oracle.
- Fait (2026-12-21) : `server/README.md` réécrit pour la machine Oracle : « Consulter la base » (tunnel SSH vers `ubuntu@app.nautilink.org`, plus de VPN), « E-mails qui ne partent pas » (serveur d'envoi des « Réglages », lignes du relais de pi-appliance retirées), « Image et déploiement » (`compose.oracle.yaml`, Caddy, `secrets/`), réglages sans `PI_SMTP_*` ; en-tête de `compose.oracle.yaml` à jour.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
