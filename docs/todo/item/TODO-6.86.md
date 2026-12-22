# TODO-6.86 — Menu de l'Application web organisé comme celui des applications (DIF-18, DIF-62) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-61
- **Dépend de** : TODO-1.40

## Références

Citées dans le texte de l'action : D-416, DIF-18, DIF-62, DIF-66, DIF-68, DIF-69, DIF-76.

## Objectif

Menu de l'Application web organisé comme celui des applications ([DIF-18](../../etudes/differences-web-iphone-android.md#dif-18), [DIF-62](../../etudes/differences-web-iphone-android.md#dif-62), [DIF-66](../../etudes/differences-web-iphone-android.md#dif-66), [DIF-68](../../etudes/differences-web-iphone-android.md#dif-68), [DIF-69](../../etudes/differences-web-iphone-android.md#dif-69), [DIF-76](../../etudes/differences-web-iphone-android.md#dif-76), « Boutons de l'interface » de `CLAUDE.md`) : accueil avec « Log de nav » ; menu « Mes amis », « Paramètres », « Offre et abonnement », « Alertes SOS », « Couverture réseau », « Assistance », « Se connecter » ou « Se déconnecter » ; « Paramètres » commence par « Mon compte », « Bateaux », « Corbeille », « Forum » et « Notez NautiLink » ([D-416](../../07-decisions.md#d-416)).

## Critères d'acceptation

mêmes entrées, même ordre et mêmes regroupements que l'application mobile (TODO-5.107, TODO-5.108) ; anciennes adresses des pages toujours valables (liens des e-mails) ; essais de rendu Go ; pages regardées sur un téléphone et sur un ordinateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `server/web/cadre.html` : « Bateaux », « Corbeille », « Mon compte » et « Forum » retirés du menu ; `server/web/parametres.html` : rubriques en tête, « Mon compte », « Bateaux », « Corbeille », « Forum », « Notez NautiLink » (`/forum#note`) ([D-416](../../07-decisions.md#d-416)) ; ces pages marquent « Paramètres » comme page ouverte (`rubriqueDe`, `server/web.go`) ; adresses des pages inchangées ; essais `TestRubriqueDe`, `TestRenduMenu`, `TestRubriquesParametres`, `TestRenduForum`. Reste : pages regardées sur un téléphone et sur un ordinateur, comparées à l'application mobile (TODO-5.107, TODO-5.108).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
