# TODO-6.23 — Demandes du 2026-11-30 (note sur l'Application web) sur la page d'une navigation en cours : liens vers Météo-France (RG-NAV-37) et vers AROME ; heures affichées en heure locale seulement …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-27
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-201, RG-NAV-37, RG-PRM-07, RG-WEB-07, RG-WEB-08.

## Objectif

Demandes du 2026-11-30 (note sur l'Application web) sur la page d'une navigation en cours : liens vers Météo-France (RG-NAV-37) et vers AROME ; heures affichées en heure locale seulement, sans le préciser (RG-WEB-07) ; dans les SMS, heure locale puis UTC (déjà RG-PRM-07, TODO-5.9 : à vérifier).

## Critères d'acceptation

adresse publique de la prévision AROME vérifiée ; RG-NAV-37 et règles RG-WEB complétées ; essais Go ; page regardée dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Vérifié (2026-11-30) : le lien « Météo marine » vers Météo-France est déjà sur la page d'une navigation en cours (RG-NAV-37, RG-WEB-08) ; les SMS de la vraie application donnent l'heure locale puis UTC (`heureEnvoyee` de `app/lib/reel/sms_navigation.dart`, en-tête de chaque SMS et positions du SOS ; essai « heures envoyées » de `app/test/sms_test.dart`), conformes à RG-PRM-07.
- Débloqué (2026-11-30, [D-201](../../07-decisions.md#d-201), RG-NAV-37, RG-PRM-07) : bouton « Prévision AROME » vers Windy (modèle AROME, centré sur la dernière position, la France entière sans position) ; heure locale seule sur toute l'Application web (« UTC » gardé sans fuseau connu) ; PDF, SMS, e-mails et notifications inchangés (heure locale puis UTC).
- Fait (2026-11-30, serveur 0.2.21) : bouton « Prévision AROME » sous « Météo marine » sur la page d'une navigation en cours, avec la mention « (modèle AROME de Météo-France, sur Windy) » (`lienPrevisionArome` de `server/web_alertes.go`, `server/web/navigation.html`) : <https://www.windy.com/?arome,<latitude>,<longitude>,9> sur la dernière position connue, <https://www.windy.com/?arome,46.6,2.4,6> sans position ; heures de l'Application web en heure locale seule (`heureWeb` de `server/web_navigations.go` : log de nav, page de la navigation et page « Modification », journal, carte, météo, alertes SOS, corbeille), « UTC » gardé sans fuseau connu ; le PDF garde l'heure locale puis UTC (`heurePDF`, `donneesDeLaNavigationAvec`) ; texte de la page « Alertes SOS » sans « puis UTC » ; colonne « Heure » de l'export CSV en heure locale seule, à côté de sa colonne « Heure UTC » ; scénarios TS-PRM-10 et TS-WEB-13 ; essais Go `TestPrevisionArome`, `TestTextesWeb`, `TestPDFWeb` (PostgreSQL 16) ; page d'une navigation en cours regardée dans Edge sans interface à 390 et 1280 px (gabarits rendus avec des données d'essai, fuseau inconnu). Reste : adresse Windy ouverte dans un vrai navigateur Internet depuis la page déployée ; relecture par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
