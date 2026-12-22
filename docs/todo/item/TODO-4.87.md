# TODO-4.87 — Mémoire et connexions du serveur HTTP (étude, pistes d'optimisation, § 1) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-69
- **Dépend de** : aucune

## Objectif

Mémoire et connexions du serveur HTTP ([étude, pistes d'optimisation](../../etudes/banc-essai-charge.md#pistes-doptimisation-pour-résister-à-une-forte-montée-en-charge), § 1) : `GOMEMLIMIT` à environ 80 % de `mem_limit` dans `server/compose.oracle.yaml` (et `server/compose.yaml`) ; `ReadTimeout`, `WriteTimeout` (plus long pour les fichiers et le PDF), `IdleTimeout`, `MaxHeaderBytes` dans `server/main.go` ; nombre maximal de connexions ouvertes (`netutil.LimitListener`). Valeurs de l'étude proposées, non décidées : les fixer dans une décision `D-nn` du même commit.

## Critères d'acceptation

essais Go des délais (connexion lente coupée) ; essai à débit constant rejoué : mémoire du conteneur sous `mem_limit`, aucun arrêt faute de mémoire (`dmesg`) ; envoi d'une photo de 1 Mo par une liaison lente toujours accepté.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
