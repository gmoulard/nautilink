# TODO-10.6 — Abonnement par achat intégré de l'App Store (RG-IOS-07)

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-16
- **Dépend de** : TODO-4.6, TODO-1.14

## Références

Citées dans le texte de l'action : D-191, RG-ECO-07, RG-IOS-07.

## Objectif

Abonnement par achat intégré de l'App Store (RG-IOS-07).

## Critères d'acceptation

abonnement souscrit sur l'iPhone reconnu sur Android et le Web.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : achat unique de l'App Store par StoreKit 2 (`in_app_purchase`), transaction signée vérifiée par le serveur auprès de l'App Store Server API (`POST /v1/abonnement/app-store`), reconnue sur tous les supports (RG-ECO-07). Reste : produit dans App Store Connect, clé de l'App Store Server API (`NAUTILINK_APP_STORE_*`), essai sur un vrai iPhone.
- Fait (2026-11-28, D-191) : relu, code inchangé (`app/lib/reel/achats.dart`, paquet `in_app_purchase` par Swift Package Manager). Reste : compte Apple Developer payant et App Store Connect (produit d'achat unique, accord des applications payantes, coordonnées bancaires et fiscales), clé de l'App Store Server API, produit créé sous l'identifiant attendu par l'application (`nautilink_abonnement_10_ans`, `NAUTILINK_PRODUIT`) ; essai en bac à sable sur un vrai iPhone (impossible avec un identifiant Apple gratuit).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
