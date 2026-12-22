# TODO-5.111 — Plus de SMS météo du début sur Android (DIF-40, RG-SMS-10) : la météo du départ part par l'e-mail du serveur …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-66
- **Dépend de** : TODO-1.38, TODO-4.66

## Références

Citées dans le texte de l'action : DIF-40, RG-SMS-10.

## Objectif

Plus de SMS météo du début sur Android ([DIF-40](../../etudes/differences-web-iphone-android.md#dif-40), [RG-SMS-10](../../02-regles-metier.md#rg-sms-10)) : la météo du départ part par l'e-mail du serveur, comme sur l'iPhone et le Web.

## Critères d'acceptation

aucun SMS météo au début d'une navigation sur Android ; e-mail météo reçu par les amis ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait : SMS météo du début retirés de l'application (`lib/reel/sms_meteo.dart`, `SmsNavigation.meteoDebut` et `texteMeteo`, textes « smsWeather… » des cinq langues, essai `test/sms_meteo_test.dart`) ; la météo du départ part par l'e-mail du serveur (TODO-4.66) ; essai `test/navigation_reel_widget_test.dart` : aucun SMS météo après le début ; `flutter analyze` et `flutter test` sans erreur. Reste : constater l'e-mail météo reçu par les amis d'une navigation démarrée sur Android.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
