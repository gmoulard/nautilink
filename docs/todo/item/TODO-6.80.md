# TODO-6.80 — SMS de l'Application web (DIF-33, DIF-38) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-59
- **Dépend de** : TODO-4.64, TODO-4.65

## Références

Citées dans le texte de l'action : DIF-33, DIF-34, DIF-38, DIF-39, DIF-44, DIF-48, DIF-49.

## Objectif

SMS de l'Application web ([DIF-33](../../etudes/differences-web-iphone-android.md#dif-33), [DIF-38](../../etudes/differences-web-iphone-android.md#dif-38), [DIF-39](../../etudes/differences-web-iphone-android.md#dif-39), [DIF-44](../../etudes/differences-web-iphone-android.md#dif-44), [DIF-48](../../etudes/differences-web-iphone-android.md#dif-48), [DIF-49](../../etudes/differences-web-iphone-android.md#dif-49)) : cases « E-mail » et « SMS » des amis au démarrage ; sur un téléphone, chaque SMS de l'iPhone (SOS avec copie au navigateur, début, position, note, photo, note vocale, incident, fin, invitation) s'ouvre prérempli par un lien `sms:`, avec le lien vers la navigation (TODO-1.38), et est déclaré au serveur ; pour un navigateur abonné, le serveur envoie les SMS non déclarés (TODO-4.64, TODO-4.65) ; réglages SMS de « Paramètres » tous valables ; avertissements du démarrage mis à jour ([DIF-34](../../etudes/differences-web-iphone-android.md#dif-34)).

## Critères d'acceptation

lien `sms:` essayé sur un iPhone et sur un téléphone Android (destinataires et texte préremplis) ; sur un ordinateur, pas de lien `sms:`, le serveur envoie seul ; navigateur non abonné : SMS préremplis seulement ; textes dans les cinq langues ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : cases « E-mail » et « SMS » au démarrage (`demarrer.html`, `demarrageWeb`) ; `static/conduite.js` ajoute `declareSms` aux formulaires sur un téléphone ; page « Envoyer les SMS » (`server/web_sms.go`, `sms-telephone.html`, `static/sms.js`) après le début, la fin, la position envoyée à la main, la note, la photo, la note vocale, l'incident et le SOS (copie au navigateur), un lien `sms:` par ami, texte du serveur avec le lien vers la navigation (`smsOrdinairePrevu`, `texteSmsSos`), lien touché déclaré (`accepte_pour_envoi`) ; navigation démarrée sur un ordinateur : pas de page, le serveur envoie seul ; avertissement du démarrage mis à jour ; textes dans les cinq langues. Constaté : `TestSmsPreremplisWeb`, `TestCasesSmsDemarrageWeb`, `TestLienSms` réussis avec PostgreSQL jetable local. Reste : liens `sms:` essayés sur un vrai iPhone et un vrai téléphone Android ; SMS d'invitation (prérempli et du serveur, TODO-4.64).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
