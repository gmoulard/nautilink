# TODO-6.7 — Quota et abonnement Web (RG-ECO-07, RG-ECO-09)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-13
- **Dépend de** : TODO-4.6, TODO-1.13, TODO-1.14

## Références

Citées dans le texte de l'action : RG-ECO-06, RG-ECO-07, RG-ECO-09, RG-ECO-10, RG-ECO-11.

## Objectif

Quota et abonnement Web (RG-ECO-07, RG-ECO-09).

## Critères d'acceptation

abonnement souscrit sur le Web reconnu sur Android.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : page « Quota et abonnement » (`<chemin>/quota`, menu) : temps consommé et disponible, prochaines minutes récupérables, quota épuisé, clôture automatique annoncée, abonnement actif avec son canal et sa fin (RG-ECO-07, RG-ECO-09), lien vers la page d'information du site (RG-ECO-10) ; résumé « Version gratuite : … disponibles » ou « Version abonné » sur le tableau de bord (RG-ECO-09) ; « Souscrire l'abonnement » par Stripe Checkout, 15 € pour 10 ans (RG-ECO-06, RG-ECO-11) : `POST /v1/abonnement/stripe` et le formulaire Web ouvrent la page de paiement, l'abonnement ne s'ouvre qu'une fois le paiement confirmé, au retour (session relue auprès de Stripe : payée, ce compte, 15 €) ou par l'avis signé `POST /v1/rappels/stripe` ; sans `NAUTILINK_STRIPE_CLE`, achat refusé (`achat_non_configure`) comme Google Play et l'App Store (`server/stripe.go`, `server/web_quota.go`, `server/web/quota.html`) ; aucune clé versionnée (`.env` du Pi) ; essais Go : signature, confirmation, et avec PostgreSQL un faux Stripe (réussis le 2026-11-26 avec PostgreSQL 16) : sans clé, non payé, payé au retour, avis signé et mal signé, abonnement lu par `GET /v1/quota` comme sur Android. Reste : compte Stripe et clés à créer, avis à déclarer dans le tableau de bord Stripe ; vrai paiement en mode test puis réel ; constat sur un vrai téléphone Android que l'abonnement Web est reconnu ; essai dans un vrai navigateur Internet.
- Fait (2026-11-29) : premier vrai paiement Stripe réussi sur l'Application web du Pi : abonnement pris par le compte de l'administrateur (`gmoulard@gmail.com`), abonnement ouvert sur le serveur (compte Stripe, clés et paiement réel en place). Reste : constat sur un vrai téléphone Android que cet abonnement Web y est reconnu (« Version abonné », critère d'acceptation).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
