# TODO-3.17 — Demande du 2026-11-26 (boîte de réception) : renommer la « plateforme Web » en « Application web » (D-147)

- **Section du TODO** : 3. Préparation du développement
- **Lot** : LOT-18
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-144, D-147, RG-NAV-34.

## Objectif

Demande du 2026-11-26 (boîte de réception) : renommer la « plateforme Web » en « Application web » ([D-147](../../07-decisions.md#d-147)).

## Critères d'acceptation

plus aucun « plateforme Web » affiché dans l'Application web (pages et e-mails du serveur), sur le site et dans l'application mobile (textes `app/lib/l10n/`, dont le message de RG-NAV-34), hors démonstration V0 figée (D-144) ; essais du serveur et de l'application à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : documents renommés (glossaire, cahier des charges, règles, architecture, API, scénarios, README), décisions passées laissées telles quelles. Reste : textes du serveur, du site et de l'application.
- Fait (2026-11-26) : serveur : plus aucun « plateforme Web » affiché ni écrit (`server/`) : message de refus de suppression d'une navigation depuis l'application mobile (« Une navigation se supprime depuis l'Application web. »), e-mail du téléphone repris par un autre compte (« sur l'Application web », en anglais « in the web app »), commentaires du code ; le site a été renommé avec TODO-3.20. Reste : textes de l'application mobile (`app/lib/l10n/`, message de RG-NAV-34), non touchés sur consigne de l'utilisateur (pas de construction des applications mobiles).
- Relecture du 2026-12-03 : à corriger, l'application mobile affiche encore « L'ami, sur la plateforme Web » (`chooseFollowerTitle`) et « web platform » en anglais (`noBoatYet`) ; remplacer par « Application web » / « web app ».
- Fait (2026-12-17) : `chooseFollowerTitle` devient « L'ami, sur l'Application web » / « The friend, in the web app » (`app/lib/l10n/`), commentaires du code renommés ; `noBoatYet` n'existe plus ; plus aucun « plateforme Web » ni « web platform » dans `app/lib/`. Reste : constat par l'utilisateur dans l'application (Flutter absent de ce poste, essais non lancés).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
