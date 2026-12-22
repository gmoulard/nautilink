# TODO-5.3 — Positions automatiques en arrière-plan, stockage local et envoi différé (RG-GPS-01 à RG-GPS-04)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-10
- **Dépend de** : TODO-5.2, TODO-2.2, TODO-2.7

## Références

Citées dans le texte de l'action : D-139, D-51, D-85, D-91, RG-AND-05, RG-COM-05, RG-ECO-12, RG-GPS-01, RG-GPS-02, RG-GPS-03, RG-GPS-04, RG-GPS-05, RG-GPS-06, RG-IOS-08, RG-NAV-12, RG-NAV-24, RG-SMS-03, RG-SMS-07.

## Objectif

Positions automatiques en arrière-plan, stockage local et envoi différé (RG-GPS-01 à RG-GPS-04).

## Critères d'acceptation

8 heures de navigation écran éteint, avec une coupure Internet de 2 heures, sans position perdue.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) : vraie application (`app/lib/reel/conduite.dart`, `app/lib/reel/gps.dart`) : GPS du téléphone par le paquet `geolocator` (sans Internet ni réseau mobile, RG-GPS-01 ; heure d'acquisition de chaque position, RG-GPS-02) ; positions automatiques lancées au démarrage, à la fréquence de la navigation, enregistrées sur le téléphone puis envoyées par la file d'attente dans l'ordre d'acquisition, sans doublon (RG-GPS-03, RG-GPS-04, RG-COM-05) ; sur Android, suivi par le service de premier plan de type `location` de `geolocator`, notification permanente et verrou de réveil, sans alarme exacte (RG-AND-05 ; autorisations `FOREGROUND_SERVICE`, `FOREGROUND_SERVICE_LOCATION`, `WAKE_LOCK` déclarées) ; reprise des positions à la réouverture de l'application (RG-NAV-12) ; GPS sans réponse : position « GPS non disponible » (D-139) ; clôture automatique : envois refusés, positions arrêtées, message affiché (RG-ECO-12) ; prochaine position affichée sur l'écran de navigation ; essais avec un faux GPS et le faux serveur (heures simulées, coupure, réouverture). Reste : essai de 8 heures écran éteint avec une coupure Internet de 2 heures sur un vrai téléphone (TODO-2.7), consommation de la batterie (RG-GPS-06 : le service de localisation garde un suivi à la fréquence demandée) ; autorisation des notifications (Android 13 et plus : sans elle, la notification du service n'apparaît pas) ; exclusion de l'optimisation de la batterie et réglages par marque (RG-GPS-05) ; notification après un redémarrage du téléphone (RG-NAV-12, D-51) ; SMS de positions automatiques (RG-SMS-03, TODO-5.4) ; proposition de fin après 2 heures sans éloignement (RG-NAV-24) ; iPhone en arrière-plan (RG-IOS-08, TODO-10.3).
- Fait (2026-11-26) : SMS de positions automatiques envoyés automatiquement aux suiveurs de la navigation et en copie au navigateur, avec la permission `SEND_SMS` (canal natif `fr.nautilink/sms`, `SmsManager`, RG-SMS-03), 3 essais puis « Réessayer » sur l'écran de navigation (RG-SMS-07) ; sans permission, positions au serveur seulement, dit à l'écran de démarrage (D-91) ; autorisation des notifications demandée au démarrage (Android 13 et plus) ; exclusion de l'optimisation de la batterie au premier démarrage, avec les réglages Samsung et Xiaomi (RG-GPS-05) ; notification après un redémarrage pendant une navigation (`RedemarrageRecepteur.kt`, `RECEIVE_BOOT_COMPLETED`, RG-NAV-12, D-51) ; APK de la vraie application construit ici. Reste : essai de 8 heures écran éteint avec une coupure de 2 heures sur un vrai téléphone, batterie (RG-GPS-06).
- Fait (2026-11-26) : proposition « Terminer la navigation » ou « Continuer » après 2 heures sans éloignement de plus de 20 mètres, de nouveau 2 heures après « Continuer », jamais de fin automatique (RG-NAV-24, D-85).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
