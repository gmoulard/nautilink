# TODO-4.37 — Demande du 2026-12-08 (conversation, D-265, RG-CPT-18 à RG-CPT-25) : serveur du compte par défaut

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-43
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-265, D-266, RG-CPT-18, RG-CPT-20, RG-CPT-24, RG-CPT-25.

## Objectif

Demande du 2026-12-08 (conversation, [D-265](../../07-decisions.md#d-265), [RG-CPT-18](../../02-regles-metier.md#rg-cpt-18) à [RG-CPT-25](../../02-regles-metier.md#rg-cpt-25)) : serveur du compte par défaut.

## Critères d'acceptation

`utilisateurs.email` facultatif (unicité sur les adresses présentes), libellé `anonyme_<6 chiffres>` unique ; création par l'API (avertissement bêta, langue) avec 5 créations par IP et par jour et défi anti-robot pour le Web, bateau « Mon bateau » créé ; session sans expiration ; démarrage et invitation sans adresse confirmée, nom exigé ; plafonds de 2 amis, 20 e-mails et 5 SOS par e-mail par jour civil ; pas de copie ni de trace par e-mail sans adresse ; abonnement refusé ; « Protéger mon compte » (mot de passe, Google, Apple) sur la même ligne, limites levées à la confirmation ; adresse déjà prise : lien puis fusion ou ancien compte seul ; fusion de [RG-CPT-24](../../02-regles-metier.md#rg-cpt-24) ; SOS d'un compte sans nom signé selon [RG-CPT-20](../../02-regles-metier.md#rg-cpt-20) ([D-266](../../07-decisions.md#d-266)) ; création du compte et vidage de la file au retour du réseau après un premier lancement hors connexion ; suppression sans mot de passe ; purge (30 jours vide, 1 an) avec notifications 30 et 7 jours avant ; `docs/api/openapi.yaml` et `docs/08-architecture.md` à jour ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : serveur 0.2.68, API 0.2.19 : migration 32 (adresse vide, `par_defaut`, `libelle`, `envois_par_defaut`, `limite_par_defaut`), `server/comptes_par_defaut.go` (création, limites, protection, lien de fusion, fusion, absorption, purge horaire avec avis push) ; démarrage, invitation, SOS, e-mails de début, d'incident et de retard, abonnement, suppression et sessions adaptés ; essais `TestCompteParDefaut*` ; `docs/api/openapi.yaml`, `docs/08-architecture.md` §4. Défi anti-robot du Web : champ piège et limite par IP, sans service externe ; restent à vérifier en production.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
