# TODO-6.59 — Vent affiché pendant la navigation sur l'Application web (D-373, RG-NAV-56)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-51
- **Dépend de** : TODO-1.33 (tranché), TODO-4.54

## Références

Citées dans le texte de l'action : D-373, D-377, D-394, RG-NAV-56, RG-WEB-22.

## Objectif

Vent affiché pendant la navigation sur l'Application web ([D-373](../../07-decisions.md#d-373), [RG-NAV-56](../../02-regles-metier.md#rg-nav-56)).

## Critères d'acceptation

dernier vent reçu sur la page de la navigation en cours, pour le navigateur et ses amis, mis à jour en direct avec la page (toutes les 30 secondes) ; mêmes données que l'application ; vent dans le journal de bord par les éléments « Météo » de TODO-6.60 ([D-377](../../07-decisions.md#d-377)), plus sur chaque position ; « Vitesse & cap » du Web : angle du vent réel par rapport à la route, même présentation que l'application ; textes dans les cinq langues ; essais Go ; page regardée sur le serveur déployé en largeur ordinateur et téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté en local (2026-12-17) : « Dernier vent reçu : Vent 12 nœuds, 32° (NNE), prévision … — meteofrance » sous le chronomètre à 1280 et 390 px, vent de faux relevés (serveur local 0.2.141) ; pas de vrai Météo-France.
- Fait le 2026-12-17 (serveur 0.2.127) : ligne « Dernier vent reçu : … (OSO), prévision de 10:25 — Météo-France » en tête du journal de la page d'une navigation en cours, pour le navigateur et ses amis, relue en direct avec le journal (`dernierVentDans`, `pointsCardinaux`, `server/web_navigation.go`, `server/web/navigation.html`), textes en, es, it, de ; essai `TestDernierVentDans` ; journal déjà fait par TODO-6.60. `gofmt`, `go vet` et `go test` réussis avec PostgreSQL. « Vitesse & cap » du Web non codé : même maquette que TODO-5.92 (`docs/maquettes/vitesse-cap-angle-vent.html`), en attente de l'accord de l'utilisateur. Reste : code de « Vitesse & cap », page regardée sur le serveur déployé en largeur ordinateur et téléphone.
- Fait le 2026-12-17 (serveur 0.2.138) : « Vitesse & cap » du Web montre l'angle du vent réel, présentation B ([D-394](../../07-decisions.md#d-394)) : rose bateau vers le haut avec flèche, « Vent réel 50° tribord / bâbord » et vent reçu avec source et heure, mode nuit en rouge ; le vent (`ventReelDans`, `data-direction`) est relu avec la page, l'angle calculé par `conduite.js` d'après la route filtrée ; textes en, es, it, de ; boutons et ordre inchangés ([RG-WEB-22](../../02-regles-metier.md#rg-web-22)) ; essai `TestVentReelDans`. `gofmt`, `go vet`, `go test` réussis. Reste : page regardée sur le serveur déployé en largeur ordinateur et téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
