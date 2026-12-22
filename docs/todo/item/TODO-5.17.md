# TODO-5.17 — Demande du 2026-11-30 (boîte de réception) : la log de nav de l'application mobile a le même format que celle de l'Application web (D-156, TODO-6.10 : titre, une ligne par navigation) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-27
- **Dépend de** : TODO-6.19

## Références

Citées dans le texte de l'action : D-156.

## Objectif

Demande du 2026-11-30 (boîte de réception) : la log de nav de l'application mobile a le même format que celle de l'Application web (D-156, TODO-6.10 : titre, une ligne par navigation, numéro de TODO-6.19).

## Critères d'acceptation

mêmes colonnes et même ordre que l'Application web ; essais Flutter ; écran regardé sur un vrai téléphone.

## Notes de l'ancien format

- Fait (2026-11-30, application 0.5.14, serveur 0.2.16, API 0.2.5) : « Navigations enregistrées » (`SavedVoyagesScreen` de `app/lib/screens/home.dart`) : « Log de nav de <bateau> » par bateau, navigations en cours d'abord puis de la plus récente à la plus ancienne, une ligne par navigation au titre de l'Application web (`titreLog` : « n° 3 · 26-nov-26 14:00-18:00 7 milles vers Toulon », heures locales du téléphone, « en cours », « 0,4 mille », « vers » la destination sinon le lieu d'arrivée ; en anglais « No. 3 · 26-Nov-26 … 7 miles to … »), étiquette « En cours », nom de la navigation en sous-titre (la fenêtre de détail au survol n'existe pas sur un téléphone) ; le serveur donne la `destination` dans les listes ; cahier des charges §5 ; essais `app/test/log_nav_test.dart` ; `flutter analyze` et `flutter test` réussis. Reste : écran regardé sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
