# TODO-5.47 — Demande du 2026-12-06 (conversation, D-246, RG-NAV-43) : logs de nav repliables dans « Navigations enregistrées », premier log ouvert …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-75
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-246, RG-NAV-43.

## Objectif

Demande du 2026-12-06 (conversation, [D-246](../../07-decisions.md#d-246), [RG-NAV-43](../../02-regles-metier.md#rg-nav-43)) : logs de nav repliables dans « Navigations enregistrées », premier log ouvert, bateaux du navigateur d'abord puis par ordre alphabétique.

## Critères d'acceptation

titres en boutons ouvrir/fermer ; seul le log du premier bateau du navigateur ouvert à l'ouverture, ceux des amis fermés même avec « Mes amis en mer » ; bateaux du navigateur avant ceux des amis, par ordre alphabétique ; essais Flutter ; écran constaté sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-06, application 0.5.40) : `app/lib/screens/home.dart` (`logParBateau` trié par nom sans accents, titres `InkWell` avec flèche, état des logs ouverts) ; essais `log_nav_test`, `suivi_reel_test` ; TS-NAV-47. Reste : écran constaté sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
