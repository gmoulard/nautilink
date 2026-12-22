# TODO-5.39 — Application mobile, lien public des navigations (demande du 2026-12-05, D-233, RG-PAR-15) ; questions tranchées le 2026-12-05 …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-42
- **Dépend de** : TODO-4.32

## Références

Citées dans le texte de l'action : D-233, D-236, RG-PAR-15, RG-SMS-09.

## Objectif

Application mobile, lien public des navigations (demande du 2026-12-05, [D-233](../../07-decisions.md#d-233), [RG-PAR-15](../../02-regles-metier.md#rg-par-15)) ; questions tranchées le 2026-12-05 ([D-236](../../07-decisions.md#d-236)) : case dans « Paramètres », lien public dans les SMS de photo, de note vocale et d'incident.

## Critères d'acceptation

SMS de photo avec le lien public quand il existe, sinon le lien avec connexion ; case du compte enregistrée ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- À faire : relire `lienPublic` du détail de la navigation (`GET /v1/navigations/{id}`, navigateur) et l'utiliser comme lien des SMS de photo, de note vocale et d'incident quand le téléphone le connaît (RG-SMS-09) ; case « Lien public pour mes nouvelles navigations » dans « Mon compte » (champ `lienPublic` du profil) ; sur l'écran de détail d'une navigation du navigateur, le lien avec « Copier le lien ».
- Fait (2026-12-05, application 0.5.27) : `lienPublic` relu du détail (reprise et relecture de la navigation en cours, `NavigationLocale.lienPublic`, gardé sur le téléphone) et utilisé par les SMS de photo, de note vocale et d'incident (`#evenement-<id>`), sinon la page avec connexion ; case « Lien public pour mes nouvelles navigations » dans « Paramètres » de l'application (pas d'écran « Mon compte » sur mobile), envoyée par `PATCH /v1/compte` ; section « Lien public » avec « Copier le lien » sur l'écran de détail du navigateur ; essais `sms_test`, `detail_reel_test`, `compte_test` ; `flutter analyze` et `flutter test` réussis. Reste : SMS de photo constaté sur un téléphone avec le serveur en production (TODO-4.32).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
