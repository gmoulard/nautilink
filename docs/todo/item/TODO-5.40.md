# TODO-5.40 — Demande du 2026-12-05 (capture du menu de l'accueil, D-234) : menu « Contacts » renommé « Mes amis » (application mobile et Application web, français et anglais) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-75
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-234.

## Objectif

Demande du 2026-12-05 (capture du menu de l'accueil, [D-234](../../07-decisions.md#d-234)) : menu « Contacts » renommé « Mes amis » (application mobile et Application web, français et anglais) ; menu « Mes amis en mer » retiré, navigations des amis dans « Navigations enregistrées » avec les filtres « Toutes », « Comme navigateur », « Mes amis en mer ».

## Critères d'acceptation

le menu ⋮ de l'accueil montre « Mes amis » et plus « Contacts » ni « Mes amis en mer » ; « Navigations enregistrées » montre une navigation d'ami, qui s'ouvre sur sa page avec la carte ; menu « Mes amis » sur l'Application web.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-05) : `lib/screens/home.dart` (`SavedVoyagesScreen` avec filtres et navigations des amis relues du serveur, `role=ami`), tableau de bord `SuiviReelScreen` retiré de `lib/screens/suivi_reel.dart`, libellés `menuContacts` ; serveur : `web/cadre.html`, `web/contacts.html`, `web_contacts.go`, `langue_textes.go` ; site : liste des fonctions. Essais : `test/suivi_reel_test.dart`, `test/reel_widget_test.dart`, `test/compte_test.dart`. À valider sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
