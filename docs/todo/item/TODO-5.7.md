# TODO-5.7 — Contacts, paramètres généraux, historique des alertes SOS, assistance (cahier des charges 5.5)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-11
- **Dépend de** : TODO-4.3, TODO-4.4

## Références

Citées dans le texte de l'action : D-136, D-137, D-138, D-99, RG-COM-04, RG-COM-06, RG-CPT-07, RG-CPT-09, RG-CTC-01, RG-CTC-02, RG-CTC-03, RG-CTC-04, RG-CTC-05, RG-DON-03, RG-IOS-02, RG-PAR-02, RG-PAR-03, RG-PAR-04, RG-PAR-05, RG-PAR-06, RG-PAR-08, RG-PRM-01, RG-PRM-02, RG-PRM-03, RG-SMS-02, RG-SOS-12, RG-SOS-13, RG-SOS-22.

## Objectif

Contacts, paramètres généraux, historique des alertes SOS, assistance (cahier des charges 5.5).

## Critères d'acceptation

modifications vues sur le Web ; liste des contacts utilisable hors connexion pour le SOS.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) (`app/`, mode réel, branché sur le serveur) : menu de l'accueil ; « Contacts » (TODO-4.3) : liste unique avec les cases « Suiveur » et « Contact SOS » (RG-CTC-01, RG-CTC-05), ajout, modification champ par champ et suppression (RG-CTC-02, RG-COM-04), choix du périmètre *navigateur* ou *navigation* en cochant « Suiveur » (RG-CTC-04, RG-PAR-02), invitation par e-mail ou par téléphone, lien affiché avec « Envoyer par SMS » prérempli sur Android et « Copier le lien » (RG-PAR-03, RG-PAR-04, D-137), annulation d'une invitation (RG-PAR-05), changement de périmètre et retrait d'un suiveur de toutes les navigations (RG-PAR-06), suiveur refusé tant que l'adresse n'est pas confirmée, contact SOS permis (RG-CPT-09) ; copie locale, modifications gardées hors connexion et envoyées au retour, liste utilisable pour le SOS (RG-CTC-03, RG-COM-06, D-136) ; « Paramètres » (TODO-4.4) : fréquence par défaut, interrupteur des SMS, préférence par type, photo jointe en MMS, modifiés champ par champ et gardés hors connexion (RG-PRM-01, RG-PRM-02, RG-SMS-02, RG-COM-04, D-99), mention sur iPhone (RG-IOS-02, D-137) ; bateaux : pas d'écran mobile, ni dans le cahier des charges (§5.5 ; la fiche se gère sur le Web, §6.3) ni dans la démonstration, rien ajouté ; « Alertes SOS » : historique des bateaux du compte, position transmise, statut de chaque SMS, e-mails envoyés, alertes du téléphone encore en file hors connexion (RG-SOS-12, RG-SOS-13, RG-COM-06) ; « Assistance » : « Écrire à l'équipe NautiLink » (D-138), avertissement bêta intégré (RG-CPT-07), mémo sécurité en mer (RG-SOS-22) ; « Quota et abonnement » vérifié en mode réel, « Souscrire l'abonnement » dit que l'achat Google Play ou App Store n'est pas encore ouvert (TODO-5.8, TODO-10.6) ; mêmes écrans que la démonstration, qui reste inchangée ; essais avec un faux serveur (`app/test/compte_test.dart`).
- Reste : constat des critères avec le serveur et un vrai téléphone (modification vue sur le Web ; liste des contacts hors connexion utilisée par le SOS, TODO-5.5) ; retrait d'un ami d'une seule navigation et liste des amis d'une navigation (RG-PAR-06, RG-PAR-08) ; choix de la langue dans les paramètres (RG-PRM-03, maquette) ; « Conditions d'utilisation et confidentialité » et date d'acceptation de l'avertissement dans l'assistance (maquette, RG-DON-03 : textes pas encore rédigés).
- Fait (2026-11-26) : choix de la langue dans « Paramètres » (RG-PRM-03).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
