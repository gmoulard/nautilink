# TODO-4.21 — Demande du 2026-11-30 (boîte de réception, D-202, point 2) : dans les paramètres, chacun peut poser sa propre image de fond d'écran …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-29
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-202, RG-PRM-08.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-202](../../07-decisions.md#d-202), point 2) : dans les paramètres, chacun peut poser sa propre image de fond d'écran, qui remplace `canette-mer.jpg` dans toutes les applications (Application web, Android, iPhone) ; l'écran explique le format de l'image à utiliser ; l'image garde toujours la largeur de l'écran, avec un fond bleu clair derrière ; `canette-mer.jpg` reste l'image par défaut.

## Critères d'acceptation

règle RG-PRM écrite (format, taille, retrait) ; image gardée par le serveur pour le compte, donnée par l'API ; « Paramètres » de l'Application web et de l'application mobile : poser, remplacer, retirer, explication du format ; essais Go et Flutter ; rendu regardé dans un navigateur Internet et sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.31, API 0.2.9 ; serveur et Application web) : [RG-PRM-08](../../02-regles-metier.md#rg-prm-08) écrite, « fond d'écran » ajouté au glossaire ; image gardée par le serveur pour le compte (migration 21, table `fonds_ecran`, `server/fond_ecran.go`) : JPEG ou PNG vérifié en le décodant, 5 Mo au plus, 600 pixels de large au moins ; API `GET`, `PUT` et `DELETE /v1/fond-ecran` (ETag, 304), `fondEcranVersion` dans les paramètres ; Application web : section « Fond d'écran » de « Paramètres » (explication du format, « Choisir une image » ou « Remplacer l'image », « Revenir à l'image par défaut », refus affiché sur la page), `body.fond-perso` sur toutes les pages du compte, image servie par `<chemin>/fond-ecran` (renvoi vers `canette-mer.jpg` sans image) à la largeur de la page sur fond bleu clair `#CFE8F8` ; scénario TS-PRM-11 ; essais Go `TestFormatFond`, `TestFondEcran` (PostgreSQL 16) ; page « Paramètres » regardée dans Edge sans interface à 1280 px avec une image d'essai. Reste : application mobile (commit suivant) ; rendu regardé dans un vrai navigateur Internet après déploiement.
- Fait (2026-11-30, application 0.5.18 ; application mobile) : « Fond d'écran » en bas de « Paramètres » (`FondEcranReglage` de `app/lib/screens/compte.dart`) : explication du format, « Choisir une image » (galerie du téléphone, réduite à 2000 pixels de large, `choisirImageDansGalerie` de `app/lib/reel/medias.dart`) ou « Remplacer l'image », « Revenir à l'image par défaut », refus du serveur affiché ; image relue du serveur seulement quand `fondEcranVersion` change (`DepotReel`), derrière tous les écrans et dans le bandeau (`FondEau`, `BandeauPhoto` de `app/lib/theme.dart`), à la largeur de l'écran sur fond bleu clair ; image par défaut à la déconnexion et au lancement hors connexion (l'image n'est pas gardée sur le téléphone) ; textes en français et en anglais ; essais Flutter `app/test/fond_ecran_test.dart` ; `flutter analyze` et `flutter test` réussis (sauf `memo_test`, fins de ligne CRLF de la copie Windows, comme avant). Reste : écrans regardés sur un vrai téléphone Android et un iPhone (choix dans la galerie compris) ; relecture par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
