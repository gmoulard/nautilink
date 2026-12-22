# TODO-6.4 — Export PDF (RG-NAV-19)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-12
- **Dépend de** : TODO-6.2

## Références

Citées dans le texte de l'action : RG-NAV-16, RG-NAV-19, RG-NAV-27, RG-NAV-31, RG-PAR-08.

## Objectif

Export PDF (RG-NAV-19).

## Critères d'acceptation

PDF avec informations, carte et journal, téléchargeable par le navigateur et ses suiveurs.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : « Exporter en PDF » sur la page de la navigation, `<chemin>/navigations/{id}/pdf` pour le navigateur et ses suiveurs, refusé sans accès (`server/pdf.go`, `server/web_pdf.go`, rédacteur de PDF sans bibliothèque, [08-architecture.md §7](../../08-architecture.md#7-application-web--carte-mise-à-jour-en-direct-pdf)) : informations (RG-NAV-16, RG-NAV-27), fiche du bateau, suiveurs et contacts SOS (RG-PAR-08), tracé avec départ, arrivée, événements et alertes SOS sur un fond uni (RG-NAV-31), alertes SOS, journal chronologique avec ses photos, notes vocales signalées ; TS-NAV-20 complété (accès) ; essais Go sans base (codage, coupure des lignes, dimensions des JPEG, structure du PDF et son texte, relu aussi par `pdftotext`) et avec PostgreSQL (réussis le 2026-11-26 avec PostgreSQL 16). Reste : fond de carte absent du PDF (dalles non téléchargées par le serveur : à valider par l'utilisateur) ; ouverture du PDF dans un vrai lecteur et essai avec PostgreSQL.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
