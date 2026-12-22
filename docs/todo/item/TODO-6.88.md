# TODO-6.88 — Pied de page et logo de l'Application web (DIF-06, DIF-07) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-61
- **Dépend de** : TODO-1.40

## Références

Citées dans le texte de l'action : DIF-06, DIF-07, RG-CPT-26, RG-WEB-11, RG-WEB-23.

## Objectif

Pied de page et logo de l'Application web ([DIF-06](../../etudes/differences-web-iphone-android.md#dif-06), [DIF-07](../../etudes/differences-web-iphone-android.md#dif-07), [RG-WEB-11](../../02-regles-metier.md#rg-web-11), [RG-WEB-23](../../02-regles-metier.md#rg-web-23)) : « NautiLink · Version bêta · Mémo sécurité en mer · Confidentialité · Tous droits réservés · V<version>-<build>-<commit> », liens compris, nom de l'utilisateur connecté en dessous ; « Application iPhone » retiré ; logo vers `https://nautilink.org` (`server/web/cadre.html`).

## Critères d'acceptation

même ligne que l'application mobile (TODO-5.109) ; version vers les Releases GitHub, build vers l'exécution du workflow (TODO-1.40) ; essais de rendu Go ; page regardée en français et en anglais.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `server/web/cadre.html` : ligne « NautiLink · Version bêta · Mémo sécurité en mer · Confidentialité · Tous droits réservés · V<version>-<build>-<commit> », version vers les Releases, build vers l'exécution du workflow (`main.execution` posé par `github.run_id` dans `.github/workflows/webSite.yml` et `server/Dockerfile`, sinon la liste des exécutions de « webSite »), commit vers le commit ; « Navigateur : <nom> » dessous ([RG-CPT-26](../../02-regles-metier.md#rg-cpt-26)), plus d'adresse ni de « Application iPhone » ; même ligne en bas du PDF (`server/web_pdf.go`) ; logo déjà vers `https://nautilink.org/en/` pour une page anglaise ; essais `TestPiedUtilisateur`, `TestPiedDePage`. Reste : page regardée en français et en anglais dans un navigateur, comparée à l'application mobile (TODO-5.109).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
