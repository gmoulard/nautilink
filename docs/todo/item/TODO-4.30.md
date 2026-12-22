# TODO-4.30 — Demande du 2026-12-02 (conversation, D-216, RG-NAV-42) : serveur de « Paramètres navigation » …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-32
- **Dépend de** : TODO-4.26

## Références

Citées dans le texte de l'action : D-216, D-217, D-218, RG-JRN-06, RG-NAV-03, RG-NAV-22, RG-NAV-27, RG-NAV-33, RG-NAV-34, RG-NAV-40, RG-NAV-42, RG-SOS-23.

## Objectif

Demande du 2026-12-02 (conversation, [D-216](../../07-decisions.md#d-216), [RG-NAV-42](../../02-regles-metier.md#rg-nav-42)) : serveur de « Paramètres navigation » : changement en cours de navigation du bateau (RG-NAV-22 modifiée), de la destination, des personnes à bord, de la fréquence et des personnes alertées avec leurs cases ; chaque changement inscrit dans le journal de bord (ancienne et nouvelle valeur), sans e-mail ni SMS, et paramètres initiaux inscrits au démarrage ; message de début (e-mail, avec la position actuelle) à un ami ajouté aux personnes alertées ; fréquence en vigueur pour l'alerte de retard (TODO-4.27) ; changement de bateau accepté même si le nouveau bateau a une navigation en cours (RG-NAV-03), sans changer le bateau du téléphone ; événements « paramètres » modifiables et supprimables ; plafond de 100 personnes à bord vérifié par le serveur (RG-NAV-27) ([D-217](../../07-decisions.md#d-217)).

## Critères d'acceptation

API (`docs/api/openapi.yaml`) pour lire et changer ces paramètres, reprise par les autres téléphones à la relecture ; nouveau bateau accepté même s'il a déjà une navigation en cours (RG-NAV-03), numéro suivant du nouveau bateau (RG-NAV-40), bateau du téléphone inchangé (RG-NAV-34) ; bateau à deux navigations en cours : SOS depuis l'accueil et reprise prennent celle du téléphone, sinon la plus récente (RG-SOS-23, RG-NAV-33, [D-218](../../07-decisions.md#d-218)) ; événements « paramètres » modifiables et supprimables (RG-JRN-06) ; plus de 100 personnes à bord refusé ; événements du journal visibles sur la page de la navigation, le PDF, le CSV et le YAML ; scénario TS-NAV-42 (refus du changement de bateau en cours) réécrit, nouveaux scénarios `TS-NAV-…` ; essais Go (avec PostgreSQL).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02, serveur 0.2.39, API 0.2.13) : `server/parametres_navigation.go` : `PATCH /v1/navigations/{id}/parametres` (navigateur, navigation en cours, sinon `navigation_terminee`) : bateau (parmi les siens, accepté même s'il a une navigation en cours, numéro suivant du nouveau bateau, bateau du téléphone inchangé), destination, personnes à bord (1 à 100, plafond vérifié aussi au démarrage), fréquence (valable pour l'alerte de retard, qui lit la fréquence de la navigation), personnes alertées (`casesAmis`, `personnesAlertees`) ; un événement `parametres` par valeur changée (« ancienne → nouvelle », langue du navigateur), sans e-mail ni SMS ; paramètres initiaux inscrits au démarrage ; événements `parametres` modifiables et supprimables (RG-JRN-06), libellé « Paramètres navigation » sur la page de la navigation, le PDF, le CSV et le YAML (même liste de libellés) et dans le récapitulatif de la trace ; ami entré dans les destinataires de l'e-mail de début : e-mail de début avec la position actuelle, copie au navigateur. Index unique « une navigation en cours par bateau » retiré (migration 25), vérifié au démarrage sur la ligne verrouillée du bateau. Bateau à deux navigations en cours (RG-SOS-23, RG-NAV-33) : le serveur n'en choisit pas, le téléphone envoie l'identifiant de la navigation ; `GET /v1/navigations` donne les navigations en cours de la plus récente à la plus ancienne, avec `appareilId` et `telephonesRejoints`. Essai `TestParametresNavigation` ; `TestNavigationComplete` ajusté (paramètres initiaux dans le journal) ; essais Go avec PostgreSQL passés en local ; TS-NAV-42 réécrit, [TS-NAV-44 et TS-NAV-45](../../tests/scenarios-fonctionnels.md). Reste : essai réel (reprise par un autre téléphone, page de la navigation, PDF) ; écrans de l'Application web (TODO-6.33) et de l'application mobile (TODO-5.26).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
