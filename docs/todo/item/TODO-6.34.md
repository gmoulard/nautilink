# TODO-6.34 — Demande du 2026-12-03 (conversation) : sur la page de conduite de l'Application web, l'incident devient un bouton rouge « PAN - Incident » à côté du bouton SOS, renommé « SOS - Mayday » …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-37
- **Dépend de** : TODO-5.32 (mêmes choix et mêmes règles)

## Références

Citées dans le texte de l'action : D-225, D-226, RG-JRN-11, RG-SOS-24.

## Objectif

Demande du 2026-12-03 (conversation) : sur la page de conduite de l'Application web, l'incident devient un bouton rouge « PAN - Incident » à côté du bouton SOS, renommé « SOS - Mayday », comme sur l'application mobile (TODO-5.32). Aujourd'hui l'incident se crée dans le formulaire de note (RG-JRN-11).

## Critères d'acceptation

bouton « PAN - Incident » rouge qui ouvre le formulaire de l'incident (texte prérempli) ; fonctionne sans JavaScript ; libellés français et anglais (sans objet : l'Application web n'existe qu'en français, constat du 2026-12-03) ; essais Go ; rendu regardé dans un navigateur Internet d'ordinateur et de téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Tranché le 2026-12-03 ([D-225](../../07-decisions.md#d-225)) : mêmes choix que TODO-5.32 (choix « Incident - avarie » retiré du formulaire de note, « PAN - Incident » seulement pendant une navigation, « SOS - Mayday » sur tous les boutons, confirmation « Envoyer un SOS - Mayday ? ») ; la page de résultat du SOS donne aussi la conduite à tenir (RG-SOS-24, [D-226](../../07-decisions.md#d-226)). Scénarios à revoir : TS-WEB-02, TS-WEB-12, TS-WEB-18.
- Fait (2026-12-03, serveur 0.2.48) : page de conduite : « SOS - Mayday » (aussi sur le tableau de bord) et bouton rouge (`#D94343`) « PAN - Incident » à côté, pendant la navigation seulement, vers la page `/navigations/{id}/incident` (`server/web/incident.html`), sans JavaScript nécessaire : texte prérempli « Avarie sur <bateau> : », photo ou note vocale, erreur montrée sur la même page ; choix « Incident - avarie » retiré du formulaire de note ; boîte « Envoyer un SOS - Mayday ? » ; page de résultat du SOS « Que faire maintenant » (`/alertes-sos/{id}/que-faire`, `server/web/que-faire.html`) avec le texte de `conduite-apres-sos.md`, le nom du bateau et « J'ai compris » vers la navigation, sinon le tableau de bord, aussi après la position choisie sur la carte (RG-SOS-24, D-226) ; essais Go `TestDemarrageWeb`, `TestTextesModeles`, `TestPositionChoisieSurCarte` (PostgreSQL 16, réussis) ; TS-WEB-02, TS-WEB-12, TS-WEB-18 revus. Reste : libellés anglais (l'Application web n'a que le français) ; rendu regardé dans un navigateur Internet d'ordinateur et de téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
