# TODO-7.8 — Demande du 2026-12-02 (boîte de réception, D-213, RG-ADM-12) : page de détail d'un utilisateur, ouverte depuis « Utilisateurs » …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-35
- **Dépend de** : TODO-7.7

## Références

Citées dans le texte de l'action : D-213, RG-ADM-03, RG-ADM-10, RG-ADM-12, RG-WEB-04.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-213](../../07-decisions.md#d-213), [RG-ADM-12](../../02-regles-metier.md#rg-adm-12)) : page de détail d'un utilisateur, ouverte depuis « Utilisateurs » : graphe du nombre de hits par semaine sur un an, graphe du nombre de navigations par semaine sur un an, historique des actions des 30 derniers jours (date, action, support).

## Critères d'acceptation

graphes lisibles (valeur au survol, comme RG-ADM-10), en thème clair et sombre, sur ordinateur et téléphone (RG-WEB-04) ; accès réservé aux administrateurs ; consultation tracée (RG-ADM-03) ; scénario `TS-ADM-…` ; essais Go ; page regardée dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : page « Activité » (`/admin/utilisateurs/{id}/activite`), liée depuis la liste et la fiche du compte : dernière connexion et dernière activité, graphes en barres SVG rendus par le serveur (53 semaines du lundi au dimanche, heure de Paris, bulle au survol : semaine et nombre) des hits et des navigations du compte ; actions des 30 derniers jours (date, action, support) ; réservée aux administrateurs, consultation tracée (ressource « activite ») ; TS-ADM-11 ; essais Go `TestActiviteDesComptes`, `TestGrapheSemaines` ; regardée en thème clair sur ordinateur et en thème sombre en largeur étroite (Edge sans interface). Reste : la regarder sur un vrai téléphone (la capture étroite d'Edge sans interface coupe le bord droit).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
