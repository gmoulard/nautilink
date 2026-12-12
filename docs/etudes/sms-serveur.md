# Étude — SMS envoyés par le serveur

Statut : tranché le 2026-12-11 ([D-313](../07-decisions.md#d-313)) : le serveur envoie par Octopush le SOS, l'alerte de retard, le début et la fin quand le téléphone ne l'a pas fait ([RG-SMS-11](../02-regles-metier.md#rg-sms-11) à [RG-SMS-14](../02-regles-metier.md#rg-sms-14)) ; réglage du serveur au §6. Avant cette décision, les SMS ne partaient que de la carte SIM du téléphone Android ([RG-COM-01](../02-regles-metier.md#rg-com-01)), et pas de l'iPhone ([RG-IOS-02](../02-regles-metier.md#rg-ios-02)).

Rédigée le 2026-12-07.

## 1. Pourquoi

Un circuit SMS partant du serveur permettrait de prévenir les amis par SMS d'un SOS déclenché depuis un iPhone ou l'Application web. Il ne remplace pas le SMS du téléphone Android : il suppose que l'alerte soit d'abord arrivée au serveur par Internet, ce qui n'est pas le cas en mer sans données mobiles.

## 2. Prestataire retenu par le porteur du projet

Si le serveur envoie un jour des SMS, il passera par **Octopush** (choix du porteur du projet du 2026-12-07) : <https://www.octopush.com/tarifs/tarifs-sms-france/>.

Ce qui a pu être lu le 2026-12-07 :

- offre prépayée sans frais mensuels, et les crédits prépayés n'expirent pas ;
- 0,045 € HT par SMS vers la France en offre de bienvenue ; prix prépayé hors offre non lu, à vérifier sur la page ci-dessus ;
- expéditeur au choix (« NautiLink ») ;
- réception des réponses seulement avec un numéro virtuel : 12 € de mise en service, puis 12 € par mois.

## 3. Autres options étudiées

| Option | Coût | Remarques |
|---|---|---|
| AWS End User Messaging | 0,074 $ par SMS vers la France | Pas de frais mensuels ; compte à sortir du « bac à sable ». |
| Twilio | 0,0798 $ par SMS vers la France | Expéditeur alphanumérique gratuit, sans réponses. |
| OVH, smsmode, Brevo, Vonage | Prix non lus | smsmode : packs à partir de 1 000 SMS ou abonnement à partir de 9 € HT par mois. |
| Gammu SMSD et modem 4G sur le Pi | Forfait mobile | Pas de MMS ; débit de quelques SMS par minute ; les forfaits grand public interdisent souvent l'envoi automatisé ; modem 4G obligatoire (arrêt de la 2G et de la 3G). |
| Vieux téléphone Android en passerelle SMS | Forfait mobile | API HTTP locale ; mêmes limites de forfait que Gammu. |
| Notifications push, e-mail, bot Telegram | Gratuit | Ce ne sont pas des SMS : l'ami doit avoir l'application, lire ses e-mails ou utiliser Telegram. |

## 4. Coût

Un SMS compte 160 caractères (153 par morceau d'un message plus long, 70 si le texte contient un caractère hors de l'alphabet GSM, comme « ê » ou « ç »). Au tarif d'Octopush, un SOS de 2 SMS envoyé à 3 amis coûte environ 0,27 € HT. Les positions automatiques par SMS envoyées par le serveur coûteraient trop cher pour un abonnement de 15 € pour 10 ans ([D-94](../07-decisions.md#d-94)) : une navigation de 8 heures, une position toutes les 15 minutes, 2 amis, fait 64 SMS.

## 5. Données personnelles

Les numéros des amis et le texte des SMS (position, SOS) passeraient par Octopush : à mentionner dans la politique de confidentialité.

## 6. Réglage du serveur (D-313)

Module `server/sms_serveur.go`. Les identifiants se posent sur l'écran « Réglages » de l'espace administrateur, qui donne aussi l'adresse des accusés de réception et envoie un SMS d'essai ([D-314](../07-decisions.md#d-314), [RG-ADM-14](../02-regles-metier.md#rg-adm-14)) ; posés, ils l'emportent sur les variables du serveur (`server/compose.yaml`), qui servent de secours :

| Variable | Rôle |
|---|---|
| `NAUTILINK_OCTOPUSH_LOGIN` | Adresse e-mail du compte Octopush (en-tête `api-login`). |
| `NAUTILINK_OCTOPUSH_CLE` | Clé de l'API (en-tête `api-key`). Sans elle ou sans l'identifiant, aucun SMS ne part (statut « non réglé »). |
| `NAUTILINK_OCTOPUSH_EXPEDITEUR` | Expéditeur, 3 à 11 lettres ou chiffres ; « NautiLink » par défaut (à faire accepter par Octopush). |
| `NAUTILINK_OCTOPUSH_SIMULATION` | `1` : `simulation_mode` d'Octopush, rien n'est envoyé ni facturé. |
| `NAUTILINK_OCTOPUSH_JETON` | Secret de l'adresse des accusés de réception : dans l'interface d'Octopush, menu « Callbacks », accusés de réception vers `https://app.nautilink.org/nautilink/api/v1/octopush/livraison/<jeton>`. Vide : accusés refusés. |

Envoi : `POST https://api.octopush.com/v1/public/sms-campaign/send`, un destinataire par requête, `type` `sms_premium` (seul type avec accusé de réception), `purpose` `alert`, `request_id` égal à l'identifiant du SMS (Octopush refuse un doublon pendant 24 heures, code 182 : le serveur le tient pour envoyé). Tâche de chaque minute : SOS, début et fin non déclarés par le téléphone, puis file d'envoi (SOS d'abord).

Un navigateur dont le compte n'est pas validé ne déclenche que des SMS SOS ([D-315](../07-decisions.md#d-315)).

À vérifier avec Octopush avant la mise en service : la mention « STOP » (code 121) est-elle exigée pour un SMS d'alerte ? La documentation ne le dit pas.
