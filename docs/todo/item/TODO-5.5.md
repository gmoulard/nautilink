# TODO-5.5 — Alerte SOS (RG-SOS-01 à RG-SOS-15)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-10
- **Dépend de** : TODO-5.1, TODO-2.1, TODO-1.10

## Références

Citées dans le texte de l'action : D-142, Q-12, RG-AND-02, RG-AND-04, RG-COM-05, RG-IOS-03, RG-SMS-07, RG-SMS-08, RG-SOS-01, RG-SOS-02, RG-SOS-03, RG-SOS-06, RG-SOS-07, RG-SOS-08, RG-SOS-09, RG-SOS-11, RG-SOS-12, RG-SOS-14, RG-SOS-15, RG-SOS-16, RG-SOS-23.

## Objectif

Alerte SOS (RG-SOS-01 à RG-SOS-15).

## Critères d'acceptation

essai en mode avion sauf réseau mobile : SMS reçus ; les trois cas de position (RG-SOS-09 à RG-SOS-11) essayés ; SMS partis même avec l'interrupteur SMS coupé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) : vraie application (`app/lib/reel/conduite.dart`, `app/lib/screens/navigation_reel.dart`) : « Envoyer un SOS » de l'accueil et de l'écran de navigation (RG-SOS-01, RG-SOS-15) ; boîte de confirmation de la démonstration avec « Problème rencontré » (RG-SOS-02) ; hors navigation, bateau du téléphone, choisi s'il y en a plusieurs (D-142) ; position actuelle, sinon dernière position connue avec la mention qu'elle n'est pas nécessairement actuelle, sinon « aucune position connue » (RG-SOS-09 à RG-SOS-11) ; alerte envoyée au serveur avant tout le reste, sans attendre la file, gardée et renvoyée hors connexion (RG-COM-05), quel que soit le quota (RG-SOS-03) — le serveur l'inscrit au journal et envoie les e-mails (RG-SOS-06) ; SMS SOS prérempli (RG-SOS-07 : bateau, type, longueur, immatriculation, personnes à bord, problème, position et heure, lien Google Maps) ouvert dans l'application SMS du téléphone pour les contacts SOS cochés ayant un numéro, indépendamment des réglages des SMS (RG-SOS-14, comportement de RG-AND-04, D-142) ; écran de résultat de chaque étape, avec le rappel du canal 16 et du 196 ; essais avec le faux serveur. Reste : **envoi automatique des SMS SOS** sans passer par l'application SMS (RG-SOS-16, autorisation `SEND_SMS` soumise à Google Play, Q-12), nouvel essai chaque minute (RG-SMS-07), statuts d'envoi et accusés de réception (RG-SOS-12, `PUT /v1/alertes-sos/{id}/sms`), second SMS (RG-SOS-08), copie au navigateur (RG-SMS-08) ; iPhone sans Internet (RG-IOS-03, TODO-10.3) ; essai en mode avion sur un vrai téléphone.
- Fait (2026-11-26) : **envoi automatique des SMS SOS** avec la permission `SEND_SMS` (RG-SOS-16) : premier et second SMS (RG-SOS-07, RG-SOS-08, fiche du bateau complète), aux contacts SOS cochés ayant un numéro et en copie au navigateur (RG-SMS-08), indépendamment des réglages SMS (RG-SOS-14) ; état de chaque SMS (accepté pour envoi, livraison confirmée par l'accusé de réception, échec) affiché et envoyé au serveur (`statuts_sms`, RG-SOS-12) ; nouvel essai chaque minute jusqu'à la réussite ou « Arrêter les nouveaux essais des SMS » (RG-SMS-07) ; sans permission, les deux SMS s'ouvrent préremplis (RG-AND-04, RG-SOS-23) ; permission demandée au démarrage d'une navigation après une explication, pas pendant le SOS (RG-AND-02). Reste : essai en mode avion sur un vrai téléphone ; exception « urgence » de Google Play à obtenir (Q-12) ; nouveaux essais gardés seulement tant que l'application tourne.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
