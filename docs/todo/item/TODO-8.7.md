# TODO-8.7 — Domaine `nautilink.org` acheté le 2026-12-01 (D-203) : site à `https://nautilink.org`, Application web à `https://app.nautilink.org`

- **Section du TODO** : 8. Lancement
- **Lot** : LOT-15
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-203, D-204.

## Objectif

Domaine `nautilink.org` acheté le 2026-12-01 ([D-203](../../07-decisions.md#d-203)) : site à `https://nautilink.org`, Application web à `https://app.nautilink.org`.

## Critères d'acceptation

`https://nautilink.org/` et `https://www.nautilink.org/` montrent le site en HTTPS ; `https://app.nautilink.org/` ouvre l'Application web ; liens du site, de l'application et des pages du serveur vers `nautilink.org` vérifiés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- À faire par l'utilisateur, avant de pousser sur `main` : chez le registraire, `@` en A `185.199.108.153`, `185.199.109.153`, `185.199.110.153`, `185.199.111.153` et en AAAA `2606:50c0:8000::153` à `2606:50c0:8003::153` ; `www` en CNAME `gmoulard.github.io.` ; `app` en CNAME `vdl.moulard.org.` ; `@` en TXT `v=spf1 -all` et `_dmarc` en TXT `v=DMARC1; p=reject` tant qu'aucun e-mail ne part de `nautilink.org` ; facultatif : `@` en CAA `0 issue "letsencrypt.org"`. Dans GitHub : Settings → Pages → Custom domain `nautilink.org`, puis « Enforce HTTPS » ; vérification du domaine (enregistrement TXT `_github-pages-challenge-gmoulard`). Dans la console pi-appliance : `app.nautilink.org` dans « Domaines renvoyés vers le service ».
- Remarque du 2026-12-01 ([D-204](../../07-decisions.md#d-204)) : `app.nautilink.org` ne doit pas basculer sur `vdl.moulard.org`. Fait : labels Traefik dans `server/compose.yaml`, `NAUTILINK_ADRESSE_PUBLIQUE` à `https://app.nautilink.org/nautilink`, guide et vérification mis à jour. `vdl.moulard.org/nautilink/` (API de l'application mobile) publié aussi par un label, après la réinstallation où la case du chemin `/nautilink/` avait été oubliée (404 constaté). Reste (utilisateur) : installer le nouveau `compose.yaml` dans la console pi-appliance ; adresses de retour Google et Apple si ces connexions sont réglées.
- Guide et vérification : [domaine-nautilink.md](../../etudes/domaine-nautilink.md) ; workflow « Vérifier le domaine » (`outils/verifier-domaine.sh`).
- Fait (2026-12-01) : adresses du site passées à `nautilink.org` (serveur 0.2.32, application 0.5.19, site 0.0.14, `README.md`, documents), boutons « Ouvrir l'Application web » du site vers `app.nautilink.org`. Vérifié le 2026-12-01 par le workflow « Vérifier le domaine » : DNS (A, AAAA, `www`, `app`, SPF, DMARC, CAA) en ordre, `https://nautilink.org/` répond (200), `www` renvoie vers `https://nautilink.org/`, `app` vers `https://vdl.moulard.org/nautilink/`, certificats valides. Fait par l'utilisateur (2026-12-01) : « Website » du dépôt GitHub à `https://nautilink.org` (constaté), « Enforce HTTPS » ; serveur redémarré, 0.2.32 build 97 constaté. Reste : liens du site, de l'application et de l'Application web regardés par l'utilisateur ; plus tard, expéditeur `@nautilink.org` avec SPF, DKIM et DMARC du relais.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
