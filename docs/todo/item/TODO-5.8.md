# TODO-5.8 — Quota et abonnement Google Play (RG-ECO-07, RG-ECO-09)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-11
- **Dépend de** : TODO-4.6, TODO-1.13, TODO-1.14

## Références

Citées dans le texte de l'action : RG-ECO-07, RG-ECO-09.

## Objectif

Quota et abonnement Google Play (RG-ECO-07, RG-ECO-09).

## Critères d'acceptation

abonnement souscrit sur Google Play reconnu sur le Web.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : application : « Souscrire l'abonnement » par achat unique Google Play (`in_app_purchase`, produit `NAUTILINK_PRODUIT`), prix du magasin affiché, achat vérifié par le serveur avant d'ouvrir l'abonnement, achat payé hors connexion repris au lancement suivant (`app/lib/reel/achats.dart`, essais `app/test/achats_test.dart`) ; serveur : `POST /v1/abonnement/google-play` (Google Play Developer API par un compte de service, achat acquitté, refusé s'il sert déjà à un autre compte ; `server/achats.go`, essai avec un faux Google). Reste : produit à créer dans la Google Play Console, compte de service (`NAUTILINK_GOOGLE_PLAY_COMPTE`), essai d'un vrai achat ; abonnement Web par Stripe (TODO-6.7).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
