# TODO-5.105 — Détail d'une navigation sur l'iPhone et Android aussi complet que la page du Web (DIF-63, RG-WEB-12) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-64
- **Dépend de** : TODO-1.41

## Références

Citées dans le texte de l'action : DIF-63, RG-WEB-12.

## Objectif

Détail d'une navigation sur l'iPhone et Android aussi complet que la page du Web ([DIF-63](../../etudes/differences-web-iphone-android.md#dif-63), [RG-WEB-12](../../02-regles-metier.md#rg-web-12)) : informations en gras, carte, alertes SOS, journal de bord, bateau, amis, exports.

## Critères d'acceptation

mêmes rubriques, dans le même ordre, que la page du Web ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone, mode nuit compris.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : écran de détail dans l'ordre de la page du Web : exports, « Informations », « Carte », alertes SOS, polaire et « Rejouer la polaire », « Bateau » (fiche), « Lien public », « Amis », « Journal de bord », « Modification » ; rubriques partagées avec l'écran d'un ami (`FicheBateauSuivi`, `AmisSuivi`, `AlertesSosSuivi`) ; essai `test/detail_reel_test.dart`. Fait aussi : rubrique « SMS envoyés par NautiLink » après les alertes SOS, comme sur le Web (`SmsServeurDetail`, `GET /v1/navigations/{id}/sms-serveur`) : type, heure, ami et numéro, statut, libellés du serveur dans les cinq langues ; rien sans SMS ; essai `test/detail_reel_test.dart`. Reste : écran regardé sur un téléphone, mode nuit compris.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
