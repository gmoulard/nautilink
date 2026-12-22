# TODO-10.14 — Copie du SMS SOS au navigateur sur l'iPhone (DIF-41, RG-SMS-08, D-303) …

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-66
- **Dépend de** : TODO-1.38

## Références

Citées dans le texte de l'action : D-303, DIF-41, RG-SMS-08.

## Objectif

Copie du SMS SOS au navigateur sur l'iPhone ([DIF-41](../../etudes/differences-web-iphone-android.md#dif-41), [RG-SMS-08](../../02-regles-metier.md#rg-sms-08), [D-303](../../07-decisions.md#d-303)) : le numéro du profil du navigateur est toujours ajouté aux destinataires du SMS SOS prérempli.

## Critères d'acceptation

SMS SOS prérempli adressé aux amis et au navigateur ; sans ami avec un numéro, la fenêtre s'ouvre quand même pour la copie ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : le SMS SOS (prérempli sur l'iPhone, et automatique ou prérempli sur Android) part toujours aussi au numéro du profil du navigateur ; sans ami qui a un numéro, la fenêtre s'ouvre quand même pour la copie (`SmsNavigation.sos`) ; essai `test/navigation_reel_widget_test.dart`. Reste : constater sur un iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
