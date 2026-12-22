# TODO-6.5 — Gestion du compte : bateaux, contacts, paramètres, corbeille, alertes SOS, assistance (cahier des charges 6.3)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-13
- **Dépend de** : TODO-4.2, TODO-4.3, TODO-4.4, TODO-4.8

## Références

Citées dans le texte de l'action : RG-COM-09, RG-CPT-07, RG-DON-02, RG-DON-03, RG-PRM-07, RG-SOS-09, RG-SOS-11, RG-SOS-12, RG-SOS-13, RG-SOS-20, RG-SOS-22.

## Objectif

Gestion du compte : bateaux, contacts, paramètres, corbeille, alertes SOS, assistance (cahier des charges 6.3).

## Critères d'acceptation

chaque écran conforme à sa maquette ; modifications vues sur Android.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : écrans déjà là (« Bateaux » avec téléphone associé, « Contacts » avec invitations, périmètre et retrait, « Paramètres », « Corbeille », « Mon compte ») complétés par « Alertes SOS » (`<chemin>/alertes-sos` : alertes du navigateur et celles qu'il voit comme suiveur, RG-SOS-12, RG-SOS-13, RG-SOS-20 ; bateau, navigateur, lien vers la navigation ou « hors navigation », position transmise et sa nature RG-SOS-09 à RG-SOS-11, problème, personnes à bord, statut de chaque SMS, e-mails envoyés ; heures selon RG-PRM-07 dans le fuseau du déclenchement) et « Assistance » (`<chemin>/assistance` : « Écrire à l'équipe NautiLink » RG-COM-09, avertissement bêta avec la version et la date d'acceptation RG-CPT-07, « Mémo sécurité en mer » du site RG-SOS-22), dans le menu (`server/web_alertes.go`, `server/web/alertes.html`, `server/web/assistance.html`) ; essais Go sans base (rendu) et avec PostgreSQL (navigateur, suiveur de périmètre navigateur, autre compte ; non exécuté sur ce poste). Reste : « Quota et abonnement » (TODO-6.7) ; maquette Web non validée (TODO-3.3) ; constat des modifications vues sur Android ; conditions d'utilisation et politique de confidentialité (RG-DON-03, textes non rédigés) ; export JSON et GPX du compte (RG-DON-02, pas encore fait) ; essai dans un vrai navigateur Internet.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
