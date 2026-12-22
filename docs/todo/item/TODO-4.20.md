# TODO-4.20 — Demande du 2026-11-30 (note sur l'Application web, D-197, point 7 ; D-198) : au démarrage d'une navigation …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-26
- **Dépend de** : TODO-4.10

## Références

Citées dans le texte de l'action : D-197, D-198, RG-NAV-28, RG-NOT-07, RG-PRM-07, RG-SMS-10.

## Objectif

Demande du 2026-11-30 (note sur l'Application web, [D-197](../../07-decisions.md#d-197), point 7 ; [D-198](../../07-decisions.md#d-198)) : au démarrage d'une navigation, dès que le téléphone reçoit la météo relevée par le serveur (RG-NAV-28, TODO-4.10), il envoie aux destinataires du SMS de début un deuxième SMS avec la météo (RG-SMS-10) ; sur iPhone et sur l'Application web, le serveur envoie un e-mail avec la météo aux amis de l'e-mail de début (RG-NOT-07).

## Critères d'acceptation

RG-SMS-10 et RG-NOT-07 appliquées (texte du SMS météo, heure du relevé selon RG-PRM-07, aucun SMS ni e-mail sans météo, SMS rattaché au type « Début ») ; essais Go et Flutter ; SMS météo reçu sur un vrai téléphone Android et e-mail météo reçu pour une navigation démarrée sur iPhone ou sur l'Application web.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Débloqué (2026-11-30) : question tranchée par [D-198](../../07-decisions.md#d-198) (type « Début », texte proposé, aucune limite de temps, rien si « Météo indisponible », e-mail sur iPhone et sur l'Application web). Le relevé de la météo n'est pas encore constaté sur une vraie navigation (TODO-4.10).
- Fait (2026-11-30, serveur 0.2.19, API 0.2.6, application 0.5.15) : serveur : e-mail météo du début envoyé à l'écriture de la météo du départ pour une navigation démarrée sur un iPhone ou sur l'Application web (`server/sos.go`, `emailMeteoDebut` ; `server/meteo.go`, `texteMeteoDebut`), champ `modele` de la météo ; application Android : navigation gardée sur le téléphone au démarrage, lue sur le serveur à chaque relecture et toutes les 2 minutes, SMS météo envoyé dès que `meteoDepart` apparaît (`app/lib/reel/sms_meteo.dart`, `SmsNavigation.texteMeteo` et `meteoDebut`) ; essais Go (`server/meteo_debut_test.go`) et Flutter (`app/test/sms_meteo_test.dart`) ; scénarios TS-SMS-11, TS-SMS-12, TS-NOT-05. Reste à constater : SMS météo reçu sur un vrai téléphone Android, e-mail météo reçu pour une navigation démarrée sur iPhone ou sur l'Application web, une fois le relevé de la météo constaté (TODO-4.10).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
