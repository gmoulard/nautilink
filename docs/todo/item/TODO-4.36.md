# TODO-4.36 — Demande du 2026-12-08 (conversation, D-264, RG-CPT-17) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-74
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-264, RG-CPT-17.

## Objectif

Demande du 2026-12-08 (conversation, [D-264](../../07-decisions.md#d-264), [RG-CPT-17](../../02-regles-metier.md#rg-cpt-17)) : « quand il y a 3 d'essais de mot de passe infructueux bloquer le compte 1 minute ».

## Critères d'acceptation

3 mots de passe faux pour un compte le bloquent 1 minute (429 `trop_d_essais`, « Trop d'essais. Réessayez dans 1 minute. », « Too many attempts. Try again in 1 minute. » en anglais) ; après la minute, les essais repartent de zéro ; Application web et application mobile affichent le message ; TS-CPT-16.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : `nouveauLimiteurBlocage` (`server/securite.go`), `limConnexionEmail` à 3 essais et 1 minute (`server/app.go`), message au singulier (`errTropDEssais`, `server/langue_textes.go`) ; essais `TestLimiteurBlocage`, `TestEssaisRepetes`. `gofmt`, `go vet` et `go test` réussis, avec PostgreSQL (2026-12-17). Reste : constater sur l'Application web et le téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
