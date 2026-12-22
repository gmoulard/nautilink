# TODO-7.7 — Demande du 2026-12-02 (boîte de réception, D-213, RG-ADM-12) : dans « Utilisateurs » de l'espace administrateur …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-35
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-213, D-217, RG-ADM-12, RG-DON-02.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-213](../../07-decisions.md#d-213), [RG-ADM-12](../../02-regles-metier.md#rg-adm-12)) : dans « Utilisateurs » de l'espace administrateur, colonnes « Dernière connexion » (ouverture de session) et « Dernière activité » (dernier hit, [D-217](../../07-decisions.md#d-217)) ; le serveur compte les hits de chaque compte par jour (gardés un an) et garde l'historique des actions métier de chaque compte 30 jours (RG-DON-02), avec le support (Application web, Android, iPhone).

## Critères d'acceptation

compteurs et historique remplis par toutes les requêtes et actions listées par RG-ADM-12, sans détail des requêtes gardé ; purge au-delà d'un an et de 30 jours ; essais Go (avec PostgreSQL) ; liste regardée dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : `server/activite.go` : hits comptés en mémoire par compte et par jour (heure de Paris), écrits chaque minute dans `hits_jour` (un ajout par compte actif, pas de ligne par requête, aucun détail) et à l'arrêt ; « Dernière connexion » à chaque ouverture de session, « Dernière activité » au dernier hit ; actions métier dans `actions_compte` (connexions et déconnexions, navigations démarrées et terminées, SOS, notes, photos, notes vocales, incidents-avaries et ajouts, journal modifié, amis, invitations et accès, paramètres, compte, fond d'écran, « Paramètres navigation », bateaux, abonnement), notées à la réussite, avec le support (Application web, Android, iPhone : plateforme du téléphone de la session) ; purge à un an et à 30 jours ; colonnes de la liste « Utilisateurs » ; essai Go `TestActiviteDesComptes` ; liste regardée (Edge sans interface). Reste : constater les supports Android et iPhone avec les vrais téléphones.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
