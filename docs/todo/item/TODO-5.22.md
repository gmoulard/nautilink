# TODO-5.22 — Demande du 2026-12-02 (boîte de réception, D-210, point 1, RG-NAV-25, RG-SMS-01) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : TODO-4.26

## Références

Citées dans le texte de l'action : D-210, RG-NAV-25, RG-SMS-01, RG-SMS-08.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-210](../../07-decisions.md#d-210), point 1, [RG-NAV-25](../../02-regles-metier.md#rg-nav-25), [RG-SMS-01](../../02-regles-metier.md#rg-sms-01)) : écran de démarrage de l'application mobile : trois cases « Alerte seulement », « E-mail » et « SMS » par ami, cochées par défaut ; plus de SMS de position automatique aux amis cochés « Alerte seulement » (la copie au navigateur reste, RG-SMS-08).

## Critères d'acceptation

cases envoyées au serveur avec le démarrage et relues à la reprise ; SMS de positions automatiques filtrés, autres SMS et SMS SOS inchangés ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone, en thème clair et sombre.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : colonne « Alerte seulement » avant « E-mail » et « SMS » sur l'écran de démarrage (`lib/screens/navigation_reel.dart`), cochée par défaut, aussi pour une personne ajoutée ; `casesAmis` envoyées avec le démarrage, cases gardées avec la navigation du téléphone (`alerteSeulement`, `lib/reel/conduite.dart`) et relues du serveur à « Reprendre la dernière navigation » (`lib/reel/depot_reel.dart`) ; SMS de position automatique sans les amis cochés « Alerte seulement », copie au navigateur gardée, autres SMS et SMS SOS inchangés (`lib/reel/sms_navigation.dart`) ; textes français et anglais ; TS-NAV-27 ; essais Flutter (`sms_test.dart`, `navigation_reel_widget_test.dart`) ; `flutter analyze` et `flutter test` sans erreur. Reste : écran regardé sur un téléphone, en thème clair et sombre (largeur des trois colonnes) ; SMS de positions automatiques constatés sur un vrai téléphone Android.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
