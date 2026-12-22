# TODO-8.17 — Application mobile sur `https://app.nautilink.org/nautilink/api` au lieu de `vdl.moulard.org` (`app/lib/config.dart`, D-362)

- **Section du TODO** : 8. Lancement
- **Lot** : LOT-90
- **Dépend de** : TODO-8.16

## Références

Citées dans le texte de l'action : D-362, D-364.

## Objectif

Application mobile sur `https://app.nautilink.org/nautilink/api` au lieu de `vdl.moulard.org` (`app/lib/config.dart`, [D-362](../../07-decisions.md#d-362)).

## Critères d'acceptation

nouvelle version Android et iPhone connectée au serveur d'Oracle ; anciennes versions toujours servies par `vdl.moulard.org`, qui mène aussi à Oracle ([D-364](../../07-decisions.md#d-364)).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16) : adresse par défaut de l'API `https://app.nautilink.org/nautilink/api` (`app/lib/config.dart`, test, commentaires, `app/README.md` dont l'adresse de retour de la connexion par Apple sur Android), application 0.6.20. Reste : nouvelle version Android et iPhone publiée et constatée connectée à Oracle.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
