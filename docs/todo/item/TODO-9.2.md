# TODO-9.2 — Autres langues : espagnol, italien et allemand (D-356)

- **Section du TODO** : 9. Évolutions futures
- **Lot** : LOT-46
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-356, D-90, D-93, RG-PRM-03, RG-PRM-04.

## Objectif

Autres langues : espagnol, italien et allemand ([D-356](../../07-decisions.md#d-356)).

## Critères d'acceptation

textes des interfaces séparés du code dès le départ ; une deuxième langue essayée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait dans le prototype : textes des écrans en fichiers ARB (`app/lib/l10n/`), essai en anglais, test associé. Tranché le 2026-11-25 (D-90) : français et anglais, langue du téléphone par défaut et réglable, messages dans la langue du navigateur (RG-PRM-03, RG-PRM-04). Langue par défaut sur le Web tranchée (D-93). Fait le 2026-11-25 : textes de `app/lib/data.dart` (types d'événements, fréquences, dates, durées, préférences SMS, lieux) et SMS SOS (RG-PRM-04) passés dans les fichiers ARB, test en anglais ; seules les données d'exemple (bateaux, lieux, notes, météo simulée) restent en français. Reste : relecture de la traduction anglaise par l'utilisateur.
- Tranché le 2026-12-16 ([D-356](../../07-decisions.md#d-356)) : réalisation par TODO-5.86, TODO-6.55 et TODO-8.15 (LOT-46). À faire d'abord : vocabulaire marin et de sécurité des trois langues (SOS, PAN PAN, canal 16, secours à appeler selon le pays) ; langue par défaut du téléphone et du Web ([RG-PRM-03](../../02-regles-metier.md#rg-prm-03)).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
