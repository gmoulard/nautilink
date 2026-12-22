# TODO-7.1 — Espace administrateur (RG-ADM-01 à RG-ADM-04, RG-ADM-06, RG-ADM-07, RG-ADM-09)

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-14
- **Dépend de** : TODO-4.1, TODO-1.15

## Références

Citées dans le texte de l'action : D-113, D-196, D-367, RG-ADM-01, RG-ADM-02, RG-ADM-03, RG-ADM-04, RG-ADM-06, RG-ADM-07, RG-ADM-09, RG-ADM-19.

## Objectif

Espace administrateur (RG-ADM-01 à RG-ADM-04, RG-ADM-06, RG-ADM-07, RG-ADM-09).

## Critères d'acceptation

chaque fonction de RG-ADM-02 disponible ; chaque action tracée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (`server/admin*.go`, `server/web_admin.go`, `server/web/admin/`, migration 5) : espace `<chemin>/admin/` distinct (cookie `nautilink_admin`, session propre) ; administrateurs désignés par `NAUTILINK_ADMINS` (RG-ADM-07, D-113) ; utilisateurs (recherche, fiche, modification, suppression), leurs contacts (consultation, suppression), bateaux (fiche, rattachement à un autre compte, suppression), annonces en bandeau du tableau de bord Web avec fermeture (`GET /v1/annonces`, RG-ADM-06), statistiques générales, supervision (version, base, sessions), journal de chaque action (consultations comprises) gardé 3 ans ; API `/v1/admin/{ressource}` pour ces ressources ; essai avec PostgreSQL.
- Fait (2026-11-29, [D-196](../../07-decisions.md#d-196)) : gestion des abonnements dans « Utilisateurs » ([RG-ADM-09](../../02-regles-metier.md#rg-adm-09)) : colonne « Abonnement » et filtre « Tous », « Abonnés », « Version gratuite » (aussi `?abonnement=` de l'API) ; carte « Abonnement » de la fiche : état, canal, début, fin, référence du paiement ; « Offrir un abonnement » (10 ans, canal « administration ») ; modification de toutes les informations (heures de Paris) ; « Mettre fin à l'abonnement » avec confirmation ; chaque action tracée (`server/web_admin_abonnements.go`, `server/web/admin/admin-comptes.html`, essai `TestAbonnementsAdmin` réussi avec PostgreSQL 16) ; serveur 0.2.6. Reste : constat sur le Pi.
- Fait (2026-12-21, serveur 0.2.202) : navigations, journaux de bord, positions, alertes SOS et corbeille ([RG-ADM-19](../../02-regles-metier.md#rg-adm-19), TS-ADM-17) : entrée « Navigations » du menu (toutes les navigations, recherche), « Navigations et alertes SOS » depuis la fiche d'un compte, page d'une navigation (journal complet avec les positions, alertes SOS), mise dans la corbeille, restauration, suppression définitive avec confirmation, chaque consultation et action tracée (`server/web_admin_navigations.go`, `server/web/admin/admin-navigations.html`, essai `TestAdminNavigations` réussi avec PostgreSQL 16). Le quota n'existe plus depuis [D-367](../../07-decisions.md#d-367) : rien à faire.
- Reste : modification d'une ligne du journal ou d'une position par l'administrateur (RG-ADM-03) ; erreurs, incidents et synchronisations dans la supervision ; bandeau des annonces dans l'application mobile ; essai sur le Pi.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
