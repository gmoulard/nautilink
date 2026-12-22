# TODO-5.26 — Demande du 2026-12-02 (conversation, D-216, RG-NAV-42) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : TODO-4.30, TODO-5.22

## Références

Citées dans le texte de l'action : D-216, D-221, RG-COM-05, RG-NAV-42.

## Objectif

Demande du 2026-12-02 (conversation, [D-216](../../07-decisions.md#d-216), [RG-NAV-42](../../02-regles-metier.md#rg-nav-42)) : « Paramètres navigation » sous le journal de bord de l'écran de navigation en cours de l'application mobile (Android, iPhone) : bateau, destination, personnes à bord, fréquence, personnes alertées avec leurs cases ; changements envoyés au serveur et repris des autres téléphones ; positions automatiques à la nouvelle fréquence ; SMS de début (avec la position actuelle) à un ami ajouté coché « SMS », sur Android.

## Critères d'acceptation

changement gardé sur le téléphone hors connexion et envoyé au retour (RG-COM-05) ; changement fait sur l'Application web ou un autre téléphone repris à la relecture ; minuterie des positions automatiques recalée ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone Android et un iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : « Paramètres navigation » sous le journal de bord de l'écran de navigation en cours (`lib/screens/navigation_reel.dart`, `ParametresNavigationScreen`) : bateau (parmi ceux du compte), destination en texte, personnes à bord (menu de 1 à 100), fréquence (menu des 11 valeurs), personnes alertées avec « Alerte seulement », « E-mail » et « SMS » (Android) ; changements appliqués sur le téléphone, gardés dans la navigation locale (`parametresEnAttente`, fermeture forcée comprise) et envoyés par `PATCH /v1/navigations/{id}/parametres`, hors connexion à la relecture suivante (`lib/reel/depot_reel.dart`) ; refus du serveur affiché ; minuterie des positions automatiques recalée à la nouvelle fréquence ; paramètres relus du serveur à chaque relecture, changés sur l'Application web ou un autre téléphone, sauf changements du téléphone en attente (`lib/reel/conduite.dart`) ; sur Android, SMS de début avec la position actuelle aux amis qui entrent dans les destinataires des SMS, copie au navigateur (`lib/reel/sms_navigation.dart`) ; textes français et anglais ; TS-NAV-46 ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur. Reste : écran regardé sur un téléphone Android et un iPhone ; essai avec le vrai serveur. Limites : le journal du téléphone ne montre pas les événements « paramètres » écrits par le serveur (ils sont sur la page de la navigation) ; une destination choisie sur la carte au démarrage est remplacée par le texte si la destination change. Le 2026-12-02 ([D-221](../../07-decisions.md#d-221)) : copie au navigateur du SMS de début d'un ami ajouté gardée ; journal et destination sur la carte : TODO-5.29, TODO-5.30.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
