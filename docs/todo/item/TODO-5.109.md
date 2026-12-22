# TODO-5.109 — Pied de page et logo de l'application (DIF-06, DIF-07) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-65
- **Dépend de** : TODO-1.40

## Références

Citées dans le texte de l'action : DIF-06, DIF-07, RG-SOS-22.

## Objectif

Pied de page et logo de l'application ([DIF-06](../../etudes/differences-web-iphone-android.md#dif-06), [DIF-07](../../etudes/differences-web-iphone-android.md#dif-07)) : « NautiLink · Version bêta · Mémo sécurité en mer · Confidentialité · Tous droits réservés · V<version>-<build>-<commit> », avec ses liens, nom du navigateur en dessous ; logo vers `https://nautilink.org`, sans `index.html`.

## Critères d'acceptation

même ligne que le Web (TODO-6.88) ; mémo toujours lisible hors connexion ([RG-SOS-22](../../02-regles-metier.md#rg-sos-22)) ; `flutter analyze` et `flutter test` sans erreur ; regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : `LignePied` (`lib/screens/pied.dart`) : « NautiLink · Version bêta · Mémo sécurité en mer · Confidentialité · Tous droits réservés · V<version>-<build>-<commit> », liens vers `https://nautilink.org`, l'avertissement, le mémo (lisible hors connexion), la confidentialité, les Releases, l'exécution du workflow (`NAUTILINK_EXECUTION` ajouté aux workflows « AppAndroidAPK » et « AppIphoneIPA ») et le commit ; nom du navigateur dessous ; logo et « NautiLink » vers `https://nautilink.org`, sans `index.html` ; essais `flutter test`. Reste : regarder sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
