# TODO-4.46 — Relecture du 2026-12-16 : **priorité haute** : le navigateur n'est pas prévenu de l'épuisement du quota ni de la clôture automatique (RG-ECO-05) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-44
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : RG-ECO-05, RG-ECO-12.

## Objectif

Relecture du 2026-12-16 : **priorité haute** : le navigateur n'est pas prévenu de l'épuisement du quota ni de la clôture automatique ([RG-ECO-05](../../02-regles-metier.md#rg-eco-05), [RG-ECO-12](../../02-regles-metier.md#rg-eco-12)).

## Critères d'acceptation

à l'épuisement puis 1 heure avant la clôture : message à l'écran de navigation et notification du téléphone (Android, iPhone) ; essais Go et Flutter ; scénario.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté : `server/quota.go` note seulement l'action dans l'historique du compte, sans notification ; l'application mobile ne lit pas `clotureAutomatiqueLe`. Seule la page « Quota et abonnement » du Web l'affiche. TODO-4.6 est pourtant close.
- Fait (2026-12-16) : serveur : `avisDeCloture` (`server/quota.go`), notification push `quota` aux téléphones du navigateur, dans la langue de son compte, à l'épuisement puis 1 heure avant la clôture, une seule fois chacune (migration 44, `avis_epuise_le`, `avis_cloture_le`) ; après un arrêt du serveur, l'avis part à la reprise, aucun après l'heure de la clôture. Application : message sur l'écran de navigation d'après `clotureAutomatiqueLe` de `GET /v1/quota`, relu toutes les 5 minutes et gardé hors connexion ; clôture dite au navigateur sur l'accueil et l'écran de navigation ; sur iPhone, autorisation des notifications demandée au démarrage d'une navigation. Serveur 0.2.106, API 0.2.33, application 0.6.15 ; TS-ECO-16. `go test` passé avec PostgreSQL (`avis_cloture_test.go`). Reste : `flutter analyze` et `flutter test`, jamais lancés (Flutter impossible à installer sur le poste ; à constater dans la CI) ; notifications constatées sur un vrai téléphone Android et un iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
