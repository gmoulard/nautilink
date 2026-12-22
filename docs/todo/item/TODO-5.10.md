# TODO-5.10 — Demande du 2026-11-26 (boîte de réception) : chef de bord dans les applications mobiles, par défaut le navigateur de l'application (RG-NAV-35, D-153 : réglage de l'écran de démarrage) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-18
- **Dépend de** : serveur (champ de la navigation) et Application web (page de la navigation, export PDF)

## Références

Citées dans le texte de l'action : D-153, D-164, RG-NAV-35, RG-NAV-36.

## Objectif

Demande du 2026-11-26 (boîte de réception) : chef de bord dans les applications mobiles, par défaut le navigateur de l'application (RG-NAV-35, D-153 : réglage de l'écran de démarrage, prérempli avec le nom du navigateur, modifiable). Décision : [D-164](../../07-decisions.md#d-164) (RG-NAV-36 : texte libre, modifiable après le démarrage, affiché sur la page de la navigation, dans le PDF, le SMS SOS et l'e-mail SOS).

## Critères d'acceptation

chef de bord prérempli avec le navigateur au démarrage, modifiable selon la décision, visible là où la décision le dit ; essais de l'application et du serveur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : serveur et Application web : migration 12 (colonne `chef_de_bord`), champ `chefDeBord` au démarrage (`PUT /v1/navigations/{id}`, texte de 200 caractères au plus, vide : le navigateur ; empreinte de renvoi inchangée sans le champ), dans la navigation rendue et modifiable à tout moment par `PATCH` (`server/navigations.go`) ; page de la navigation : « Chef de bord » dans les informations et champ « Chef de bord » de « Modifier la navigation » (`server/web/navigation.html`, `server/web_journal.go`) ; export PDF (`server/web_pdf.go`) ; ligne « Chef de bord » de l'e-mail SOS pendant une navigation (`server/sos.go`) ; `docs/api/openapi.yaml` ; TS-NAV-35 ; essais `server/chef_de_bord_test.go` sans base (texte, champs modifiés, rendu, e-mail SOS) et avec PostgreSQL (`TestChefDeBordAPI`, CI). Reste : applications mobiles (champ de l'écran de démarrage, envoi de `chefDeBord`, modification, ligne « Chef de bord » du SMS SOS préparé par le téléphone) ; essai dans un vrai navigateur Internet.
- Fait (2026-12-17) : application mobile : champ « Chef de bord » de l'écran de démarrage, sous le nombre de personnes à bord, prérempli avec le nom du navigateur, 200 caractères au plus, envoyé en `chefDeBord` au démarrage (vide : non envoyé, le serveur prend le navigateur) et gardé par la navigation locale pour le SMS SOS (`app/lib/screens/navigation_reel.dart`, `app/lib/reel/conduite.dart`, `app/lib/reel/depot_reel.dart`) ; modification (`detail_reel.dart`), affichage et ligne « Chef de bord » du SMS SOS étaient déjà faits. Reste : essais Flutter (absent de ce poste, aucun essai du nouveau champ écrit), essai sur un vrai téléphone et dans un vrai navigateur Internet.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
