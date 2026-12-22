# TODO-4.31 — Demande du 2026-12-03 (conversation) : présentation et titres de tous les e-mails du serveur

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-37
- **Dépend de** : TODO-4.29 (e-mails en HTML avec le logo)

## Références

Citées dans le texte de l'action : D-224, D-227, RG-CPT-07, RG-JRN-11, RG-NOT-02, RG-NOT-03, RG-NOT-05, RG-NOT-06, RG-NOT-09, RG-NOT-10, RG-PRM-07, RG-SOS-17.

## Objectif

Demande du 2026-12-03 (conversation) : présentation et titres de tous les e-mails du serveur.

## Critères d'acceptation

`D-nn` et règles écrites (RG-SOS-17, RG-NOT-02, RG-NOT-05 à RG-NOT-09 modifiées, nouvelle règle pour la présentation commune) ; texte brut toujours joint ; essais Go des titres (navigation, SOS depuis l'accueil, incident, retard, copie, sans bateau) et du HTML (fond, gras, tableau, liens) ; page de désabonnement ; scénarios `TS-NOT-…` ; e-mails regardés dans Gmail, Outlook et une application e-mail de téléphone, hors des indésirables.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Demande : tous les e-mails en HTML, avec en tête le logo NautiLink et en pied le pied de page de l'application (RG-CPT-07 : mention bêta, « Mémo sécurité en mer », lien NautiLink). Fond bleu pour les messages, fond rouge pour les SOS et les incidents. Corps : texte du message en gras, puis les informations sur le bateau dans un tableau sans bordures, puis le lien vers la navigation dans NautiLink, puis un lien vers une page qui explique comment se désabonner.
- Titres (sujets) :
- SOS : « Nautilink - <nom du bateau> - <date de début de la navigation> - SOS SOS SOS » ;
- incident : « Nautilink - <nom du bateau> - <date de début de la navigation> - PAN PAN PAN » ;
- autres messages : « Nautilink - <nom du bateau> - <date de début de la navigation> » ;
- copie au navigateur (RG-NOT-03) : « COPIE » après « Nautilink » (« Nautilink COPIE - … »).
- Choix de l'utilisateur (2026-12-03), tracés en [D-224](../../07-decisions.md#d-224) :
- e-mail sans navigation : SOS depuis l'accueil « Nautilink - <bateau> - SOS SOS SOS » (sans date) ; sans bateau (invitation, nouvel accès, confirmation d'adresse, mot de passe oublié) « Nautilink - <objet> », par exemple « Nautilink - Invitation de Marc » ;
- alerte de retard (RG-NOT-09) : fond rouge et « PAN PAN PAN », comme un incident ;
- date au format « 2 décembre 2026 - 14:20 », dans le fuseau du navigateur (RG-PRM-07) ; en anglais « 2 December 2026 - 14:20 » ;
- page « Comment se désabonner » dans l'Application web (serveur) ; elle dit aussi que les e-mails SOS et de retard ne se coupent pas (RG-NOT-02, RG-NOT-09).
- Tranché le 2026-12-03 ([D-224](../../07-decisions.md#d-224)) : un incident part aussi par e-mail aux amis selon leur case « E-mail », « Alerte seulement » ne le coupant pas, titre « PAN PAN PAN » et fond rouge (RG-JRN-11) ; tableau du bateau avec les champs des SMS SOS (nom, type, longueur, immatriculation, personnes à bord, chef de bord, dernière position avec son heure et son lien Google Maps) ; lien « Comment se désabonner » sur tous les e-mails, la page disant lesquels ne se coupent pas (SOS, retard, confirmation d'adresse, mot de passe oublié) ; e-mails de trace au navigateur (RG-NOT-06) avec « COPIE » dans le titre. Règles écrites : nouvelle [RG-NOT-10](../../02-regles-metier.md#rg-not-10) (présentation commune et titres) ; RG-SOS-17, RG-JRN-11, RG-NOT-02, RG-NOT-03, RG-NOT-05 à RG-NOT-09, RG-PRM-07 modifiées. Scénarios à revoir : TS-NOT-07 (titre de l'alerte de retard), TS-JRN-11 (e-mail de l'incident), scénarios de l'e-mail SOS ; nouveaux `TS-NOT-…`.
- Fait (2026-12-03, serveur 0.2.47, [D-227](../../07-decisions.md#d-227)) : présentation commune (`server/mail_html.go`) : HTML avec texte brut joint, fond bleu ou rouge, logo, texte en gras (procédure en gras après le texte pour le SOS et le retard), tableau du bateau sans bordures avec les champs des SMS SOS et le lien Google Maps, bouton « Voir la navigation dans NautiLink », lien « Comment se désabonner », pied de page « Version bêta » et « Mémo sécurité en mer » ; HTML gardé dans la file des e-mails (migration 28) ; titres de RG-NOT-10 avec la date dans le fuseau du navigateur, « COPIE » ou « COPY », objets traduits ; langue du compte du destinataire, sinon celle du navigateur ; e-mail d'incident aux amis (sans procédure ni pièce jointe) et copie au navigateur à la place de la trace ; phrase « demandez à … de vous décocher » retirée ; page publique `/desabonnement` (et `?langue=en`, `server/web/desabonnement.html`) ; essais Go `TestTitresMails`, `TestPresentationMail`, `TestPageDesabonnement`, `TestEmailIncident` (PostgreSQL 16, réussis) ; scénarios TS-NOT-09 à TS-NOT-12, TS-NOT-07, TS-JRN-11 et TS-SOS-22 revus ; e-mail SOS regardé dans Mailpit (rendu Edge). Reste : e-mails regardés dans Gmail, Outlook et une application e-mail de téléphone, hors des indésirables.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
