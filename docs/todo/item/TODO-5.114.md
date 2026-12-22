# TODO-5.114 — « Vitesse & cap » : flèche « Vent prévu » sur la boussole, boutons sur une ligne (demande du 2026-12-18, D-420, RG-NAV-44) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-80
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-420, RG-NAV-44.

## Objectif

« Vitesse & cap » : flèche « Vent prévu » sur la boussole, boutons sur une ligne (demande du 2026-12-18, [D-420](../../07-decisions.md#d-420), [RG-NAV-44](../../02-regles-metier.md#rg-nav-44)) : plus de rose ni de « Vent réel 118° bâbord » sous les deux moitiés ; grosse flèche du centre vers la graduation d'où vient le vent ; « Vent prévu » dans la légende ; « Réactif » et « Retour » de même largeur, texte sur une ligne ; de même sur l'Application web.

## Critères d'acceptation

flèche tournée vers les graduations, à la direction du dernier vent reçu, deux fois plus grosse que la première ; « Vent prévu » entre « GPS » et « Route », rien sans vent ; « Retour » sur une ligne en grands caractères ; mode nuit en rouge ; `flutter analyze` et `flutter test`, `gofmt`, `go vet` et `go test` sans erreur ; regardé sur un téléphone (Android, iPhone, Web).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18, application 0.6.47, serveur 0.2.156) : `lib/screens/vitesse_cap.dart` (bande du vent réel retirée, légende « Vent prévu », boutons `Expanded` au texte sur une ligne), `lib/screens/vitesse_cap_dessins.dart` (flèche du disque vers les graduations, trait 10 et pointe 36, couleur `vent` du jour et de la nuit, `FlecheVentLegende` ; `RoseVent` retirée), `lib/reel/angle_vent.dart` retiré, textes `forecastWindLegend` dans les cinq langues ; Web : `server/web/navigation.html`, `static/conduite.js`, `static/style.css`, `ventReelDans` réduit à la direction ; essais `test/vitesse_cap_test.dart` (flèche et légende, boutons de même largeur sur une ligne à 160 % des caractères), `TestVentReelDans`. Rendu de l'écran mobile regardé en image. Reste : écran regardé sur un téléphone et sur le Web, mode nuit compris.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
