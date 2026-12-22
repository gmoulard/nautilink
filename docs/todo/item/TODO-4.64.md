# TODO-4.64 — SMS du serveur pour les navigations de l'Application web (DIF-38, DIF-39) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-58
- **Dépend de** : TODO-1.38

## Références

Citées dans le texte de l'action : D-388, DIF-38, DIF-39, DIF-44, DIF-48, DIF-49, RG-ECO-15, RG-SMS-12, RG-SMS-13.

## Objectif

SMS du serveur pour les navigations de l'Application web ([DIF-38](../../etudes/differences-web-iphone-android.md#dif-38), [DIF-39](../../etudes/differences-web-iphone-android.md#dif-39), [DIF-44](../../etudes/differences-web-iphone-android.md#dif-44), [DIF-48](../../etudes/differences-web-iphone-android.md#dif-48), [DIF-49](../../etudes/differences-web-iphone-android.md#dif-49)) : pour un navigateur abonné, tous les types que l'iPhone envoie (position envoyée à la main, note, photo et note vocale avec leur lien, incident ou avarie, invitation, en plus du SOS, du début et de la fin), selon l'interrupteur SMS et les préférences par type ; déclaration des SMS ouverts préremplis par la page (lien `sms:`) et envoi aux numéros non déclarés après le délai, comme pour l'iPhone ([RG-SMS-12](../../02-regles-metier.md#rg-sms-12)) ; jamais de MMS ([D-388](../../07-decisions.md#d-388)).

## Critères d'acceptation

chaque type part par Octopush pour une navigation de l'Application web d'un navigateur abonné, aucun sans abonnement ([RG-ECO-15](../../02-regles-metier.md#rg-eco-15)) ; un SMS déclaré par la page n'est pas renvoyé par le serveur ; limite de SMS par navigation respectée ([RG-SMS-13](../../02-regles-metier.md#rg-sms-13)) ; `openapi.yaml` à jour si l'API change ; `gofmt -l .` vide, `go vet ./...` et `go test ./...` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : `smsEvenementsNonEnvoyes`, `smsOrdinaire` et `texteSmsEvenement` (`server/sms_serveur.go`) : position à la main, note, photo, note vocale, incident ou avarie envoyés par Octopush pour un abonné, selon l'interrupteur et les préférences par type (positions, notes, photos et notes vocales désactivées par défaut), 10 minutes après la réception aux numéros non déclarés, sans attendre pour une page qui n'ouvre pas de SMS (démarrage sans `declareSms`, champ `declareSms` du formulaire de démarrage du Web) ; déclaration par événement (`evenementId`, migration 61) ; plafond de 20 commun ; `openapi.yaml` à jour. Constaté : `TestSmsEvenementsDuServeur` (`server/sms_evenements_test.go`) réussi avec PostgreSQL jetable local (sans abonnement rien ; page sans téléphone tout de suite ; déclaré exclu, autres après 10 minutes). Fait (invitation, 2026-12-18, serveur 0.2.154) : invitation par téléphone faite sur l'Application web : SMS d'invitation envoyé par le serveur (Octopush) pour un abonné, sans attendre (la page n'ouvre pas encore de SMS prérempli), selon l'interrupteur SMS (`smsInvitationWeb`, `server/contacts.go`) ; sans abonnement, ligne « sans abonnement » ; rien pour une invitation de l'API (les applications mobiles l'envoient elles-mêmes). Constaté : `TestSmsInvitationWeb` (`server/sms_invitation_test.go`) réussi avec PostgreSQL jetable local. Reste : SMS d'invitation du serveur aux numéros non déclarés par l'iPhone ou par la page qui ouvre les SMS (déclaration d'une invitation à ajouter, avec TODO-6.80) ; essais de la photo, de la note vocale et de l'incident ; page du Web qui ouvre et déclare les SMS (TODO-6.80).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
