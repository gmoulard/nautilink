# TODO-6.29 — Demande du 2026-12-02 (boîte de réception, D-212, RG-WEB-05) : quand le navigateur Internet ne donne pas de position …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-33
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-212, D-217, D-218, RG-NAV-29, RG-WEB-04, RG-WEB-05.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-212](../../07-decisions.md#d-212), [RG-WEB-05](../../02-regles-metier.md#rg-web-05)) : quand le navigateur Internet ne donne pas de position (« Position indisponible », `server/web_conduite.go`), la page de la navigation dit la cause réelle (localisation refusée pour ce site, localisation du système coupée, délai dépassé, page en `http` non sécurisé) et propose de choisir la position sur une carte pour « Envoyer position », le début de la navigation et le SOS (l'alerte part d'abord sans position, la position choisie suit, avec un second e-mail « Position du SOS » aux amis alertés, [D-217](../../07-decisions.md#d-217), [D-218](../../07-decisions.md#d-218)) ; position marquée « choisie sur la carte » dans le journal, les e-mails et le SOS.

## Critères d'acceptation

chaque cause donne son message (essais avec la localisation refusée, coupée, en délai dépassé, en `http`) ; carte sur le fond de RG-NAV-29, utilisable au doigt (RG-WEB-04) ; marque gardée par le serveur et donnée par l'API, le PDF, le CSV et le YAML ; essais Go ; scénario TS-WEB-05 et suivants à jour ; rendu regardé dans un navigateur Internet d'ordinateur et de téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : cause réelle donnée par `static/conduite.js` (`refusee`, `systeme`, `delai`, `http`, `absente`, textes aussi dans `messageCause` de `server/web_conduite.go`) ; carte du choix (gabarit `choix-carte`, fond OpenStreetMap et OpenSeaMap, glisser, « + » et « − », toucher pour poser la marque, latitude et longitude saisissables sans JavaScript) : « Choisir la position sur la carte » sous « Envoyer position », « Démarrer avec cette position » ou « Démarrer sans position » au début, page « Position du SOS » après un SOS parti sans position (`/alertes-sos/{id}/position`) avec second e-mail « Position du SOS » aux amis alertés et copie au navigateur ; marque `position_choisie` (migration 26) sur les événements et les alertes, `choisieSurCarte` de l'API 0.2.14, « (position choisie sur la carte) » sur la page, dans le PDF et la colonne « Lieu » du CSV, `positionChoisieSurCarte: true` du YAML, e-mails de trace, SOS, retard et début ; TS-WEB-16, TS-WEB-17, essai `TestPositionChoisieSurCarte` ; serveur 0.2.40. Rendu regardé le 2026-12-02 dans Edge sans interface (ordinateur, environnement `compose.test.yaml`) : carte du choix de position avec ses dalles, page de la navigation (journal après « Amis », « Paramètres navigation » ouvert), page « Position du SOS » ; second e-mail « Position du SOS » constaté dans Mailpit. Reste : essais réels des quatre causes dans un navigateur Internet d'ordinateur et de téléphone (seules les causes données par l'API de géolocalisation sont distinguées : une localisation coupée sur le système peut apparaître comme refusée selon le navigateur Internet), rendu de la carte regardé sur téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
