# TODO-5.46 — Demande du 2026-12-06 (captures de la fiche Google Play, application 0.5.37 build 528) : trois anomalies

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-75
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : RG-ECO-09, RG-NAV-10, RG-NAV-25, RG-NAV-42.

## Objectif

Demande du 2026-12-06 (captures de la fiche Google Play, application 0.5.37 build 528) : trois anomalies.

## Critères d'acceptation

sur le téléphone, journal du démarrage avec les cases cochées, récapitulatif avec « Paramètres navigation » et l'icône des réglages, quota avec l'heure locale et deux durées au même format ; `flutter analyze` et `flutter test` sans erreur (essais `app/test/captures_play_test.dart`).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- 1. Journal, « Paramètres navigation » du démarrage : « personnes alertées : <ami> (aucune case) » alors que les trois cases étaient cochées ([RG-NAV-25](../../02-regles-metier.md#rg-nav-25), [RG-NAV-42](../../02-regles-metier.md#rg-nav-42)). Texte fabriqué par le serveur (`texteAlertees`, `server/parametres_navigation.go`) d'après les `casesAmis` du démarrage ; « aucune case » veut dire que les trois cases sont arrivées décochées. Le code de l'écran de démarrage (`NavigationLocale.cases`) et du serveur (`normaliserCases`) et leurs essais donnent pourtant les cases cochées : cause pas encore trouvée. Serveur déployé le 2026-12-06 : 0.2.49 (commit f58a59e), mais `cases_amis.go` et `parametres_navigation.go` n'ont pas changé depuis : redéployer ne corrige pas ce point. Reste à lire sur le pi `cases_amis` de la navigation en base, pour savoir si le téléphone a bien envoyé les cases décochées.
- 2. Récapitulatif d'une navigation terminée : titre brut « parametres » et icône en cercle vide. Fait (application 0.5.38) : icône et titre des événements du journal en un seul endroit (`iconeTitreEvenement`, `suivi_reel.dart`), les mêmes sur l'écran de navigation en cours et sur le récapitulatif (« Paramètres navigation », icône des réglages ; « Incident - avarie » aussi) ; l'Application web affichait déjà « Paramètres navigation ».
- 3. « Quota et abonnement » ([RG-ECO-09](../../02-regles-metier.md#rg-eco-09)) : « État du … » en UTC et « Consommé : 01:00 » (minutes:secondes) à côté de « Disponible : 23 h 59 min ». Fait (application 0.5.38) : heure des copies reçues du serveur rendue en heure locale du téléphone (`BaseSqlite.lireCopie`, comme les heures de [RG-NAV-10](../../02-regles-metier.md#rg-nav-10) ; corrige aussi « Enregistré hors connexion le … » de l'accueil), consommé et disponible au même format « 0 h 01 min » (`fmtHeuresMinutes`).
- Reste : point 1 ; lancer `flutter analyze` et `flutter test` (pas de Flutter sur le poste de cette session : la CI de `AppAndroidAPK.yml` les lance au push). Dépend de : aucune.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
