# TODO-5.14 — Demandes du 2026-11-27 (atelier du look, D-178) sur les écrans de l'application mobile (`app/lib/screens/`, vraie application) : accueil : « Démarrer navigation » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-21
- **Dépend de** : TODO-3.21

## Références

Citées dans le texte de l'action : D-178, D-180, D-185, RG-NAV-29.

## Objectif

Demandes du 2026-11-27 (atelier du look, [D-178](../../07-decisions.md#d-178)) sur les écrans de l'application mobile (`app/lib/screens/`, vraie application) : accueil : « Démarrer navigation », « Reprendre la dernière navigation » et « Navigations enregistrées » de la même couleur (SOS à part) ; menu ⋮ aux angles arrondis, sur la couleur de fond des pages ; démarrage : bouton « Début de navigation » au-dessus des personnes alertées, lien « Paramètres de cette navigation » sous le bouton et au-dessus de la liste, personnes dans un tableau sans bordure (colonnes nom, « E-mail », « SMS ») ; navigation en cours : libellés « NOTE », « Photo » et « Vocal » jamais coupés (constaté : « Phot / o » sur un téléphone de 390 px) ; cartes sur fond OpenStreetMap et OpenSeaMap avec la mention ([D-180](../../07-decisions.md#d-180)).

## Critères d'acceptation

rendus vérifiés à 360 et 390 px de large ; `flutter analyze` et `flutter test` réussis ; essai sur le téléphone de l'utilisateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-27, vraie application) : accueil : « Démarrer navigation », « Reprendre la dernière navigation » et « Navigations enregistrées » en boutons pleins turquoise ; menu ⋮ arrondi (18 px) sur la couleur de fond des pages (thème, avec TODO-3.21) ; démarrage : « Début de navigation », puis « Paramètres de cette navigation », puis « Personnes alertées » en tableau sans bordure (nom, « E-mail », « SMS », cases à cocher) ; navigation en cours : « NOTE », « Photo » et « Vocal » en boutons à icône au-dessus du libellé, réduit au besoin sans jamais être coupé (`BoutonCompact`) ; cartes (destination, navigation suivie) avec la mention « Fond de carte © les contributeurs d'OpenStreetMap · balisage © OpenSeaMap » (`MentionCarte`, RG-NAV-29). Essais du démarrage mis à jour (ordre des éléments, tableau). Constaté dans Chromium à 360 et 390 px. Reste : essai sur le téléphone de l'utilisateur.
- Fait (2026-11-27) : « Terminer la navigation » en bouton turquoise ([D-185](../../07-decisions.md#d-185), `app/lib/screens/navigation_reel.dart`) ; `flutter test` réussi.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
