# Étude — SMS envoyés par le serveur

Statut : étude, rien de décidé ; question ouverte [Q-94](../06-questions-ouvertes.md#q-94). Aujourd'hui, les SMS ne partent que de la carte SIM du téléphone Android ([RG-COM-01](../02-regles-metier.md#rg-com-01)), et pas de l'iPhone ([RG-IOS-02](../02-regles-metier.md#rg-ios-02)).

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
