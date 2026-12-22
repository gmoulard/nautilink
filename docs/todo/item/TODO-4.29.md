# TODO-4.29 — Demande du 2026-12-02 (boîte de réception, D-215, point 1) : logo NautiLink dans tous les e-mails du serveur, en image jointe au message (`cid`) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-32
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-215.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-215](../../07-decisions.md#d-215), point 1) : logo NautiLink dans tous les e-mails du serveur, en image jointe au message (`cid`), et pied de page avec le lien <https://nautilink.org>.

## Critères d'acceptation

logo affiché sans téléchargement d'image externe dans Gmail, Outlook et une application e-mail de téléphone ; texte brut toujours joint ; essai Go (partie `multipart/related`, `Content-ID`) ; e-mail regardé dans une vraie boîte, hors des indésirables.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02, serveur 0.2.38) : `messageMail` (`server/mail.go`, `server/mail_html.go`) : tout e-mail du serveur est un `multipart/alternative` : texte brut (quoted-printable) avec le pied de page « NautiLink · https://nautilink.org », puis `multipart/related` : HTML (logo et nom en tête, texte avec les adresses en liens, pied de page avec le lien vers <https://nautilink.org>) et logo `web/static/logo-nautilink.png` joint (`Content-ID: <logo@nautilink.org>`, `inline`). Essai `TestEnvoiMailParLeRelais` (trois parties, texte et pied de page, `cid`, logo identique) ; [TS-NOT-08](../../tests/scenarios-fonctionnels.md). Reste : e-mail regardé dans Gmail, Outlook et une application e-mail de téléphone, hors des indésirables.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
