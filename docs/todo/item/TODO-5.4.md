# TODO-5.4 — Position manuelle, NOTE, Photo, Vocal (RG-COM-03, RG-SMS-01 à RG-SMS-06, RG-JRN-04)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-11
- **Dépend de** : TODO-5.2, TODO-2.4, TODO-2.5

## Références

Citées dans le texte de l'action : D-158, D-159, D-351, D-388, D-49, Q-12, RG-AND-03, RG-AND-06, RG-COM-03, RG-JRN-04, RG-JRN-06, RG-JRN-08, RG-NAV-10, RG-SMS-01, RG-SMS-02, RG-SMS-03, RG-SMS-04, RG-SMS-05, RG-SMS-06, RG-SMS-08, RG-SMS-09.

## Objectif

Position manuelle, NOTE, Photo, Vocal (RG-COM-03, RG-SMS-01 à RG-SMS-06, RG-JRN-04).

## Critères d'acceptation

chaque action envoie au serveur et par SMS selon les paramètres, et affiche le résultat de chaque circuit.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) : vraie application (`app/lib/reel/conduite.dart`, `app/lib/reel/medias.dart`, `app/lib/screens/navigation_reel.dart`) : boutons de l'écran de navigation repris de la démonstration ; « Envoyer information position » (autorisation redemandée à l'écran, RG-AND-03), « NOTE », « Photo » (appareil photo du téléphone par le paquet `image_picker`, sans autorisation `CAMERA`, RG-AND-06 ; photo réduite à 2048 pixels, qualité 80, pour approcher 1 Mo, RG-JRN-08) et « Vocal » (paquet `record`, AAC `.m4a` mono à 32 kbit/s, arrêt automatique à 1 minute, sans transcription, RG-JRN-04 ; micro demandé au premier enregistrement) : événement enregistré dans le journal du téléphone et envoyé au serveur par la file d'attente, fichier JPEG ou AAC déposé après son événement (`PUT /v1/fichiers/{id}`), copie locale effacée après le dépôt ; résultat de chaque circuit dans la fenêtre « OK » (RG-COM-03 : serveur envoyé, en attente hors connexion, ou refus avec le message du serveur, par exemple au-delà de 20 photos) ; chronomètre du dernier envoi remis à zéro à chaque envoi reçu (RG-NAV-10) ; essais avec un faux appareil photo, un faux micro et le faux serveur. Reste : **circuit SMS** (RG-SMS-01 à RG-SMS-09 : SMS préremplis dans l'application SMS du téléphone, SMS automatiques des positions, MMS de photo, copie au navigateur) — la fenêtre de résultat affiche pour l'instant « SMS : pas encore envoyés par cette version de l'application » ; écoute de la note vocale et photo en grand depuis l'écran de navigation ; modification et suppression des notes, photos et notes vocales (RG-JRN-06) ; essai sur un vrai téléphone (appareil photo, micro, taille des photos).
- Fait (2026-11-26) : **circuit SMS** (`app/lib/reel/sms.dart`, `app/lib/reel/sms_navigation.dart`) : SMS de début, de position manuelle, de note, de photo et de note vocale, et de fin, ouverts préremplis dans l'application SMS, adressés aux suiveurs de la navigation avec un numéro qui n'ont pas refusé les SMS (« Recevoir les SMS » rendu par le serveur dans la fiche du contact, `recevoirSms`) et cochés au démarrage, avec la copie au navigateur (RG-SMS-01 à RG-SMS-03, RG-SMS-08) ; réglages de la navigation respectés (RG-SMS-02) ; « GPS NON DISPONIBLE » (RG-SMS-04) ; photo en MMS prérempli si prévu, sinon SMS avec le lien (RG-SMS-05, D-49 ; MMS abandonnés, D-388, TODO-5.99) ; « Note vocale » et lien (RG-SMS-06, RG-SMS-09) ; résultat du circuit SMS dans la fenêtre « OK » (RG-COM-03) ; texte des SMS ordinaires en proposition ([D-351](../../07-decisions.md#d-351)) ; essais `app/test/sms_test.dart`. Reste : écoute de la note vocale et photo en grand, modification et suppression depuis le téléphone (RG-JRN-06) ; essai sur un vrai téléphone (MMS abandonnés, D-388).
- Fait (2026-11-26) : note, photo et note vocale du journal modifiées ou supprimées depuis l'écran de navigation (RG-JRN-06, avec Internet) ; photo et note vocale vues et écoutées dans le journal complet de la navigation.
- Fait (2026-11-26, D-158) : avec la permission d'envoi de SMS, tous les SMS partent automatiquement (début, position manuelle, note, photo avec le lien et MMS prérempli en plus si prévu, note vocale, fin, invitations par SMS), avec la copie au navigateur et 3 essais puis « Réessayer » ; sans la permission, préremplis comme avant ; essais `app/test/sms_test.dart` et `navigation_reel_widget_test.dart`. Reste : demande de la permission à Google Play couvrant tous les SMS (Q-12).
- Fait (2026-11-26, D-159) : trace au navigateur par SMS : chaque début, position automatique ou manuelle, note, photo, note vocale, fin et SOS part à son numéro, même sans suiveur et même si les SMS sont désactivés pour les suiveurs (RG-SMS-08).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
