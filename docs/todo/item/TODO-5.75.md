# TODO-5.75 — Demande du 2026-12-14 (conversation, capture d'écran, D-331, RG-NAV-04) : champ de la destination un peu raccourci …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-79
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-331, D-333, D-96, RG-NAV-04, RG-NAV-44.

## Objectif

Demande du 2026-12-14 (conversation, capture d'écran, [D-331](../../07-decisions.md#d-331), [RG-NAV-04](../../02-regles-metier.md#rg-nav-04)) : champ de la destination un peu raccourci, avec une petite cible à sa droite qui ouvre une carte, sur Android, iPhone et l'Application web ; le nom de l'endroit choisi remplit le champ, jamais les coordonnées.

## Critères d'acceptation

sur un vrai téléphone Android, un iPhone et l'Application web, dans « Démarrer navigation » et « Paramètres navigation », la cible ouvre la carte ; un toucher près d'un port affiche son nom, « Valider » le met dans le champ ; en pleine mer, un message et « Valider » grisé ; la destination enregistrée ne porte que le nom.
sur un vrai téléphone Android et un iPhone en mouvement, en portrait et en paysage : boussole centrée, pointe sur la route et chiffre lisible au centre ; graphe qui se remplit chaque seconde, courbe lisse, heures rondes en hh:mm ; mode nuit tout en rouge ; au-delà de 2 h, seules les 2 dernières heures restent.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-14) : serveur 0.2.93 (API 0.2.28), `GET /v1/lieu` et `GET <chemin>/lieu` dans `server/lieux.go` (Nominatim, cache de D-96, une requête par seconde partagée avec la tâche de fond), essai `server/lieux_test.go` ; Application web : `cible-destination` et fenêtre `choix-destination` dans `server/web/position-sos.html`, `server/web/static/destination.js`, styles `.champ-cible` ; application 0.6.5 : `ChampDestination` et `DestinationCarteScreen` (rend le nom) dans `app/lib/screens/navigation_reel.dart`, `DepotReel.nomDuLieu`, essais dans `app/test/navigation_reel_widget_test.dart`. Reste à constater sur les téléphones et sur `app.nautilink.org` (Nominatim configuré par `NAUTILINK_NOMINATIM`).- [~] **TODO-5.76**: Demande du 2026-12-15 (conversation, [D-333](../../07-decisions.md#d-333), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : dans « Vitesse & cap », route au centre d'une boussole fixe avec une pointe sur la route (couleurs de jour, rouge de nuit) ; graphe de la vitesse derrière son chiffre, depuis l'ouverture de l'écran (2 h au plus), heures en hh:mm, courbe lisse .
- Fait (2026-12-15) : application 0.6.6 (`app/lib/screens/vitesse_cap.dart`, `app/lib/screens/vitesse_cap_dessins.dart` : `Boussole`, `GrapheVitesse` ; `app/lib/reel/historique_vitesse.dart` ; essais `app/test/historique_vitesse_test.dart`, `app/test/vitesse_cap_test.dart`). `flutter analyze` et `flutter test` pas lancés sur le poste (Flutter absent) : constatés par la génération de l'APK.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
