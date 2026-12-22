# TODO-6.89 — Suppression d'un bateau sur l'Application web comme sur l'iPhone (DIF-70, RG-BAT-07) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-61
- **Dépend de** : TODO-1.40

## Références

Citées dans le texte de l'action : DIF-70, RG-BAT-07.

## Objectif

Suppression d'un bateau sur l'Application web comme sur l'iPhone ([DIF-70](../../etudes/differences-web-iphone-android.md#dif-70), [RG-BAT-07](../../02-regles-metier.md#rg-bat-07)) : boîte « Supprimer ce bateau ? », puis une seconde boîte si le serveur répond `confirmation_requise`, à la place de la case « Je confirme la suppression du bateau ».

## Critères d'acceptation

deux boîtes avec JavaScript ; sans JavaScript, pages de confirmation équivalentes ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : case « Je confirme la suppression du bateau » retirée de `server/web/bateau.html` ; `server/web/static/bateau.js` : boîte « Supprimer ce bateau ? », puis « Supprimer aussi ses navigations ? » avec le nombre de navigations quand le bateau en a (cas où le serveur répond `confirmation_requise`) ; sans JavaScript, `POST /bateaux/{id}/suppression` affiche les mêmes questions en pages (`server/web_bateaux.go`) ; essai `TestPageWebSupprimerBateau` réussi avec PostgreSQL 16. Reste : les deux boîtes constatées dans un vrai navigateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
