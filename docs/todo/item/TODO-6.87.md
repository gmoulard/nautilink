# TODO-6.87 — Drapeaux des langues sur l'Application web, comme sur l'iPhone (DIF-05, RG-PRM-03) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-61
- **Dépend de** : TODO-1.40

## Références

Citées dans le texte de l'action : DIF-05, RG-PRM-03, RG-PRM-04, RG-PRM-05.

## Objectif

Drapeaux des langues sur l'Application web, comme sur l'iPhone ([DIF-05](../../etudes/differences-web-iphone-android.md#dif-05), [RG-PRM-03](../../02-regles-metier.md#rg-prm-03), [RG-PRM-04](../../02-regles-metier.md#rg-prm-04)) : petits drapeaux dans « Paramètres » et sur la page de connexion.

## Critères d'acceptation

cinq drapeaux ; un toucher change la langue des pages, et celle du compte une fois connecté ; utilisables au clavier et au lecteur d'écran ([RG-PRM-05](../../02-regles-metier.md#rg-prm-05)) ; essais de rendu Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : gabarit « drapeaux » (`server/web/parametres.html`) : cinq drapeaux (🇫🇷 🇬🇧 🇪🇸 🇮🇹 🇩🇪), boutons de 44 px nommés pour le lecteur d'écran (`aria-label`, `aria-pressed`), celui de la langue affichée entouré ; dans la rubrique « Langue » de « Paramètres » (à la place de la liste) et sur la page de connexion ; `POST /langue` : langue des pages gardée dans un cookie `nautilink_langue` (`langueDePage` de `server/langue.go`), et celle du compte une fois connecté, retour à la page d'origine ; essais `TestPagesAnglaises`, `TestDrapeaux` (PostgreSQL 16). Reste : drapeaux regardés et utilisés au clavier et au lecteur d'écran dans un vrai navigateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
