# TODO-5.121 — Application mobile (Android et iPhone) qui attend et réessaie quand le serveur est chargé ([étude, pistes) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-69
- **Dépend de** : TODO-4.84

## Références

Citées dans le texte de l'action : RG-SOS-04, RG-SOS-05.

## Objectif

Application mobile (Android et iPhone) qui attend et réessaie quand le serveur est chargé ([étude, pistes d'optimisation](../../etudes/banc-essai-charge.md#pistes-doptimisation-pour-résister-à-une-forte-montée-en-charge), § 2) : `503` et `429` avec `Retry-After` respectés, puis attente croissante avec une part de hasard (bornée) ; positions, notes, photos et fin de navigation gardées dans la file d'envoi après un refus temporaire, sans erreur bloquante ; message « Serveur très chargé, nouvel essai dans <durée> » (cinq langues) pour les actions faites à la main (PDF, export, création du compte) ; SOS inchangé, SMS du téléphone ([RG-SOS-04](../../02-regles-metier.md#rg-sos-04), [RG-SOS-05](../../02-regles-metier.md#rg-sos-05)). Valeurs de l'étude proposées, non décidées : les fixer dans une décision `D-nn` du même commit.

## Critères d'acceptation

essais Flutter (réponse `503` avec `Retry-After` : nouvel essai après le délai, attente croissante ensuite, rien de perdu dans la file) ; `flutter analyze` et `flutter test` sans erreur ; constat sur un téléphone pendant l'essai à débit constant.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
