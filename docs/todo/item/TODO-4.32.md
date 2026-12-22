# TODO-4.32 — Demande du 2026-12-05 (conversation) : « Quelqu'un qui a le liens doit pouvoir voir la page de la navigation sans s'authentifier. » ; « Le liens public est par navigation. »

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-42
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-233, RG-PAR-01, RG-PAR-05, RG-PAR-15, RG-SMS-09.

## Objectif

Demande du 2026-12-05 (conversation) : « Quelqu'un qui a le liens doit pouvoir voir la page de la navigation sans s'authentifier. » ; « Le liens public est par navigation. »

## Critères d'acceptation

page, mise à jour en direct, photos, notes vocales, photo du bateau et exports PDF, CSV et YAML ouverts sans compte par `/public/<jeton>`, sans amis ni menu, non indexés ; section « Lien public » pour le navigateur seul (copier, « Créer un nouveau lien », « Désactiver le lien public ») ; lien refusé après désactivation, renouvellement, trois mois après la fin ou dans la corbeille ; réglage dans « Mon compte » et l'API (`lienPublic`) ; lien public dans les e-mails aux amis ; essais Go (TS-PAR-19 à TS-PAR-23).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Tranché le 2026-12-05 ([D-233](../../07-decisions.md#d-233)) : lien secret propre à chaque navigation ; réglage du compte « Lien public pour mes nouvelles navigations », coché par défaut ; tout en lecture seule sans la liste des amis ; valable trois mois après la fin ; porté par les e-mails et SMS aux amis ([RG-PAR-15](../../02-regles-metier.md#rg-par-15), RG-PAR-01, RG-PAR-05, RG-SMS-09).
- Fait (2026-12-05, serveur 0.2.53, API 0.2.15) : migration 29 (`utilisateurs.lien_public`, `navigations.jeton_public`, liens créés pour les navigations existantes) ; `server/public.go` (routes `/public/<jeton>`, validité, désactivation et renouvellement) ; gabarit `navigation.html` (vue publique, section « Lien public ») ; « Mon compte » ; `lienPublic` dans le profil et le détail d'une navigation (navigateur seul) ; e-mails de début, météo, SOS, incident et retard avec le lien public ; essais `server/public_test.go`. À vérifier en production.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
