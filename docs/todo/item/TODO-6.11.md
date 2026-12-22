# TODO-6.11 — Demande du 2026-11-26 : case à cocher « Rester connecté » sur la page de connexion de l'Application web, pour garder la session active

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-82
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-160, RG-ADM-07, RG-CPT-08.

## Objectif

Demande du 2026-11-26 : case à cocher « Rester connecté » sur la page de connexion de l'Application web, pour garder la session active. Précision de l'utilisateur du 2026-11-26 : sans la case, une session sans usage se coupe au bout d'une heure. Décision prise le 2026-11-26 : [D-160](../../07-decisions.md#d-160) (RG-CPT-08, RG-ADM-07).

## Critères d'acceptation

case présente sur la page de connexion Web ; cochée, la session survit à la fermeture du navigateur Internet pendant la durée décidée ; décochée, elle se ferme après une heure sans usage ; essais du serveur.

## Notes de l'ancien format

- Fait (2026-11-26) : décision [D-160](../../07-decisions.md#d-160) (RG-CPT-08, RG-ADM-07) ; serveur : case « Rester connecté », cochée par défaut, sur la page de connexion Web et sur celle de l'espace administrateur ; sessions Web et administrateur coupées après 1 heure sans usage, sessions mobiles inchangées (90 jours) ; cookie persistant (`Max-Age` d'une heure, prolongé à chaque page) si la case est cochée, cookie de session sinon ; migration 9 (colonne `persistante` de `sessions` et `sessions_admin`) ; essais avec PostgreSQL (`server/rester_connecte_test.go`).
- Reste : essai sur le Pi (fermeture et réouverture du navigateur Internet, case cochée puis décochée, Web et administration).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
