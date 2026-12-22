# TODO-8.18 — Sauvegarde de la nuit (D-352) depuis la base de la machine Oracle (D-362)

- **Section du TODO** : 8. Lancement
- **Lot** : LOT-90
- **Dépend de** : TODO-8.16, TODO-3.11

## Références

Citées dans le texte de l'action : D-352, D-362.

## Objectif

Sauvegarde de la nuit ([D-352](../../07-decisions.md#d-352)) depuis la base de la machine Oracle ([D-362](../../07-decisions.md#d-362)).

## Critères d'acceptation

copie de la nuit et restauration d'essai constatées depuis Oracle, sans port 5432 ouvert sur internet (tunnel SSH ou VPN).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16, 18 h 12) : service « nautilink-sauvegarde » installé sur le Pi de la maison, tunnel SSH vers Oracle avec une clé limitée au port 5432 ; première copie « RÉUSSI : nautilink-2026-12-16.dump restaurée et relue (64 comptes, 51 navigations, 397 positions et notes, 8 photos et notes vocales) ». Demande du même jour : 7 jours de copies gardés aussi sur Oracle (service `sauvegarde` de `compose.oracle.yaml`), première copie réussie. Demande du même jour : copie aussi sur le Pi d'Issy (`issy.pi-appliance.com`), même installation, première copie « RÉUSSI » (64 comptes, 52 navigations). Reste : copies de la nuit suivante constatées (Pi de la maison, Issy, Oracle) ; double du `.env` d'Oracle ; ancien service « pi-vpn » d'Issy retiré.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
