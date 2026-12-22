# TODO-10.15 — Téléphone à deux cartes SIM sur l'iPhone, comme sur Android (DIF-45, RG-AND-07) …

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-66
- **Dépend de** : TODO-1.38

## Références

Citées dans le texte de l'action : D-411, DIF-45, RG-AND-07, RG-IOS-12.

## Objectif

Téléphone à deux cartes SIM sur l'iPhone, comme sur Android ([DIF-45](../../etudes/differences-web-iphone-android.md#dif-45), [RG-AND-07](../../02-regles-metier.md#rg-and-07)) : vérifier ce que permet iOS pour la ligne d'envoi d'un SMS prérempli (fenêtre de message d'iOS), et faire comme Android dans cette limite.

## Critères d'acceptation

comportement constaté sur un iPhone à deux lignes (SIM et eSIM) et écrit dans une règle RG-IOS ; limite d'iOS dite dans [DIF-45](../../etudes/differences-web-iphone-android.md#dif-45) si l'application ne peut pas choisir la ligne.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (étude, sans iPhone) : limite d'iOS écrite dans [DIF-45](../../etudes/differences-web-iphone-android.md#dif-45) : aucune API de `MFMessageComposeViewController` pour choisir la ligne ; iOS choisit la ligne par défaut des messages (ou la dernière utilisée avec le contact), modifiable par l'utilisateur dans la fenêtre ; aucun code à changer, l'application laisse iOS faire. Règle [RG-IOS-12](../../02-regles-metier.md#rg-ios-12) écrite (2026-12-18) d'après [D-411](../../07-decisions.md#d-411) et l'étude. Reste : essai sur un iPhone à deux lignes (SIM et eSIM), puis confirmer ou corriger RG-IOS-12.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
