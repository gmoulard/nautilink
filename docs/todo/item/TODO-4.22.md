# TODO-4.22 — Demande du 2026-11-30 (boîte de réception) : les invitations par e-mail vers les amis ne partent pas

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-32
- **Dépend de** : journaux du Pi, TODO-4.25 (ancienne question 104, tranchée le 2026-12-02 : [D-209](../../07-decisions.md#d-209), option A, relance des e-mails refusés)

## Références

Citées dans le texte de l'action : D-209, RG-NOT-06.

## Objectif

Demande du 2026-11-30 (boîte de réception) : les invitations par e-mail vers les amis ne partent pas.

## Critères d'acceptation

cause trouvée et corrigée ; e-mail d'invitation reçu (Mailpit de l'environnement d'essai, puis vraie boîte sur le Pi) depuis l'Application web et l'application mobile ; essai Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.23) : code relu (`server/contacts.go` : `creerContact`, `nouvelleInvitation`, `renvoyerInvitation`, `inviter` ; `server/app.go`, `courriel` ; `server/mail.go`), avec les changements de TODO-4.16 à TODO-4.18 : l'e-mail d'invitation est bien demandé après la validation de la transaction, depuis l'Application web comme depuis l'API, ami rattaché à un compte compris ; essai `server/mail_test.go` (`TestEnvoiMailParLeRelais`) : l'e-mail d'invitation passe par un relais SMTP comme celui de pi-appliance (sans STARTTLS ni mot de passe), sujet accentué et texte intacts. Aucune cause trouvée dans le code. Relais de pi-appliance relu (`internal/relay/relay.go`, `internal/mail/smtp.go`) : il refuse un service dont la case « Envoi d'e-mails » n'est pas cochée (554) ou qu'il ne trouve pas sur le réseau `pi-appliance`, et tout le Pi au-delà de 60 e-mails par heure (451) ; or la trace au navigateur envoie un e-mail par position automatique (RG-NOT-06), 60 par heure à la fréquence de 1 minute (TODO-4.19) ; un e-mail refusé n'est jamais renvoyé (sauf SOS) : ancienne question 104 ([D-209](../../07-decisions.md#d-209)). Chaque envoi est maintenant inscrit dans les journaux, réussi (« remis au relais ») ou refusé avec la réponse du relais, sans l'adresse entière (`courriel`, essai `TestCourrielJournalise`) ; vérifications à faire sur le Pi : [server/README.md](../../../server/README.md), « E-mails qui ne partent pas ». Reste : lire les journaux du Pi après une invitation (cause), trancher la question 104 (fait : D-209), puis invitation reçue dans une vraie boîte depuis l'Application web et l'application mobile.
- Fait (2026-12-02, pi-appliance, demande de l'utilisateur) : exception sur le relais d'e-mails de pi-appliance : le service `nautilink` a sa propre limite de 10 e-mails par minute, hors de la limite commune de 60 par heure du Pi (`serviceLimits` de `internal/mail/smtp.go`, essai `TestSMTPServiceLimit`) ; `server/compose.yaml`, `server/README.md` et la question 104 à jour. Reste : pi-appliance déployé sur le Pi, puis les points ci-dessus.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
