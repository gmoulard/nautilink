# TODO-4.19 — Demande du 2026-11-30 (boîte de réception, D-197, point 1, RG-NAV-05 réécrite) : fréquence d'envoi automatique de 1 minute, au serveur et en SMS ; le défaut reste 1 heure …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-26
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-197, D-63, RG-ECO-02, RG-IOS-06, RG-NAV-05, RG-PRM-06.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-197](../../07-decisions.md#d-197), point 1, RG-NAV-05 réécrite) : fréquence d'envoi automatique de 1 minute, au serveur et en SMS ; le défaut reste 1 heure (RG-PRM-06).

## Critères d'acceptation

valeur acceptée par le serveur (API, Application web, paramètres) et proposée par l'application mobile (démarrage, paramètres généraux) ; file d'attente et renvois corrects à cette cadence (`app/lib/reel/file_attente.dart`) ; quota (RG-ECO) relu pour cette cadence ; scénarios de tests ; essais Go et Flutter ; essai de batterie sur un vrai téléphone à 1 minute.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30) : serveur 0.2.14 : `frequences` de `server/parametres.go` (API, démarrage et paramètres de l'Application web) ; API 0.2.3 (`FrequenceMinutes`) ; application 0.5.13 : `frequencies` de `app/lib/data.dart` (démarrage, paramètres généraux), tolérance et fraîcheur des positions automatiques ramenées à 15 secondes et 1 minute pour la fréquence de 1 minute (`app/lib/reel/conduite.dart`), sans quoi chaque vérification aurait donné une position ; file d'attente relue : lots de 200, ordre d'acquisition, délais de renvoi sans lien avec la fréquence, inchangée ; quota relu : décompté en temps de navigation (RG-ECO-02), sans lien avec la cadence ; site 0.0.13 (« de 1 minute à 10 jours ») ; [D-63](../../07-decisions.md#d-63) annotée, TS-NAV-40 ; essais `TestFrequenceUneMinute` (PostgreSQL 16) et « fréquence de 1 minute » de `app/test/navigation_reel_test.dart`, réussis. À noter : à 1 minute, une position en retard est notifiée après 2 minutes sans position (RG-IOS-06), et chaque ami coché reçoit 60 SMS de position par heure. Reste : essai de batterie et de réception des SMS sur un vrai téléphone Android à 1 minute.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
