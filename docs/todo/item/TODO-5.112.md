# TODO-5.112 — SOS de l'application mobile sans attendre le GPS, comme l'Application web (DIF-52, RG-SOS-23) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-63
- **Dépend de** : TODO-1.38, TODO-4.68

## Références

Citées dans le texte de l'action : DIF-52, RG-COM-05, RG-SOS-10, RG-SOS-23.

## Objectif

SOS de l'application mobile sans attendre le GPS, comme l'Application web ([DIF-52](../../etudes/differences-web-iphone-android.md#dif-52), [RG-SOS-23](../../02-regles-metier.md#rg-sos-23), [RG-SOS-10](../../02-regles-metier.md#rg-sos-10)) : l'alerte part tout de suite avec la dernière position connue (plus d'attente de 20 secondes), puis, dès que le GPS donne une position, une seconde alerte « Position du SOS » part (TODO-4.68).

## Critères d'acceptation

SOS parti sans délai, avec la dernière position connue présentée comme telle ([RG-SOS-10](../../02-regles-metier.md#rg-sos-10)) ; seconde alerte envoyée une seule fois, à la première position du GPS ; hors connexion, gardée dans la file d'attente, après le SOS ([RG-COM-05](../../02-regles-metier.md#rg-com-05)) ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un téléphone Android et un iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : plus d'attente de 20 secondes (`positionSos` de `lib/reel/conduite.dart`) : l'alerte part avec la dernière position connue, présentée comme telle ; puis `positionGpsApresSos` envoie la première position du GPS par `PUT /v1/alertes-sos/{alerteId}/position`, élément `position_sos` de la file d'attente, après son alerte, une seule fois ; sur Android avec la permission, SMS « Position du SOS » aux amis du SOS et copie au navigateur (sans la permission et sur l'iPhone, rien ne s'ouvre : le serveur l'envoie pour un abonné) ; écran de résultat « Position du SOS envoyée » ; textes dans les cinq langues ; essais `test/navigation_reel_test.dart` et `test/navigation_reel_widget_test.dart`. Reste : constater sur un téléphone Android et un iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
