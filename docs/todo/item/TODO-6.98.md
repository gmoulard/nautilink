# TODO-6.98 — Application web qui attend et réessaie quand le serveur est chargé (étude, pistes d'optimisation) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-69
- **Dépend de** : TODO-4.84, TODO-5.121

## Références

Citées dans le texte de l'action : D-456.

## Objectif

Application web qui attend et réessaie quand le serveur est chargé ([étude, pistes d'optimisation](../../etudes/banc-essai-charge.md#pistes-doptimisation-pour-résister-à-une-forte-montée-en-charge), § 2) : mêmes règles que TODO-5.121 pour les envois de la page de la navigation (positions, notes, fin) et la mise à jour en direct (`static/navigation.js`) ; page d'attente « Serveur très chargé, nouvel essai dans <durée> » (cinq langues) servie avec le `503`, qui se recharge seule ; mêmes boutons que sur mobile (CLAUDE.md, « Boutons de l'interface »). Valeurs de l'étude proposées, non décidées : les fixer dans une décision `D-nn` du même commit.

## Critères d'acceptation

essais Go de la page d'attente ; envois de la page rejoués après le délai, rien de perdu ; rendu regardé dans un navigateur Internet pendant l'essai à débit constant.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-19, [D-456](../../07-decisions.md#d-456)) : côté page seulement : `navigation.js` et `conduite.js` respectent `503`/`429` + `Retry-After` (borné à 5 min, hasard 0 à 25 %), position automatique renvoyée après le délai, message « Serveur très chargé, nouvel essai dans <durée> » (français, anglais). Reste : page d'attente avec le `503` (cinq langues, rechargement seul) et essais Go, après TODO-4.84 ; envois de notes et de fin (formulaires) ; constat pendant l'essai à débit constant.
- Fait (2026-12-21, serveur 0.2.197) : page d'attente servie avec le `503` de la file (`pageAttente`, `server/charge.go`) à toute requête qui accepte `text/html` : langue de la page sans lire la base, styles dans la page ; page demandée : rechargement seul après `Retry-After` plus 0 à 25 % de hasard, « Réessayer maintenant » ; formulaire (note, fin) : « Votre envoi n'est pas parti : revenez à la page et renvoyez-le dans quelques secondes. », « Revenir à la page » (retour arrière, le formulaire garde sa saisie dans la plupart des navigateurs) ; applications : texte court inchangé. Essais `TestPageAttente` (4 langues, GET et POST, délai) et `TestRefusPageOuTexte`. Reste : renvoi automatique des formulaires (rien ne repart seul) ; constat pendant l'essai à débit constant.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
