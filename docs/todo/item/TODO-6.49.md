# TODO-6.49 — Demandes du 2026-12-13 (conversation, D-317) : « a la webapp ajoute un mini forum », « limité le nombre de messages 10 par heures par utilisateur et par IP » …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-84
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-317, RG-WEB-21.

## Objectif

Demandes du 2026-12-13 (conversation, [D-317](../../07-decisions.md#d-317)) : « a la webapp ajoute un mini forum », « limité le nombre de messages 10 par heures par utilisateur et par IP », « propose dans le forum de note l'applications et des faire des retoure d'experience », « envois moi tout jours un copie des messages : nautilink.admin@gmail.com », « ajoute au message la possiblité de telechargé des photos » ([RG-WEB-21](../../02-regles-metier.md#rg-web-21)).

## Critères d'acceptation

sur pi-appliance, l'entrée « Forum » ouvre la liste ; un sujet « Retour d'expérience » et une réponse se publient sous le nom du compte, et leur copie arrive à `nautilink.admin@gmail.com` ; le 11e message de l'heure est refusé ; l'auteur supprime son message ; un administrateur masque puis réaffiche un sujet ; la note s'enregistre et la moyenne s'affiche ; une photo prise au téléphone se publie droite, en vignette, et le fichier téléchargé n'a plus de position GPS ; la page est lisible en anglais et sur téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-13) : serveur 0.2.89 (`server/forum.go`, pages `web/forum.html` et `web/forum-sujet.html`, migration 38, `NAUTILINK_COPIE_FORUM` dans `server/config.go`, fusion des comptes, textes anglais, essais `TestRenduForum` et `TestForum`) ; photos : serveur 0.2.92 (`server/forum_photos.go`, `web/forum-photos.html`, migration 39, essais `TestPreparerPhotoForum` et `TestForumPhotos`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
