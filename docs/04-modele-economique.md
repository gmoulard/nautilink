# NautiLink — Modèle économique

Statut : validé ; navigation gratuite sans limite, une seule formule payante, 15 € pour 10 ans, sans renouvellement automatique ([D-94](07-decisions.md#d-94), [D-367](07-decisions.md#d-367)).

Les règles opposables sont RG-ECO-06 à RG-ECO-15 dans [02-regles-metier.md](02-regles-metier.md). Ce document en explique l'intention.

## 1. Principe

- **Naviguer** est gratuit, sans limite de temps ni de durée (RG-ECO-13).
- **Suivre** les autres et **consulter son historique** sont gratuits (RG-ECO-08).
- Seul ce qui a un **coût pour la plateforme** est limité sans abonnement : le stockage des photos et des notes vocales, et les SMS envoyés par le serveur.

Les applications sont gratuites et sans publicité, et le site le met en avant (RG-ECO-16).

## 2. Offre gratuite et abonnement

| Fonctionnalité | Offre gratuite | Abonnement |
|----------------|----------------|------------|
| Naviguer, positions GPS, traces, notes écrites | Sans limite | Sans limite |
| Suivre un autre navigateur | Sans limite | Sans limite |
| Photos et notes vocales | Gardées 7 jours au moins, puis effacées si le disque se remplit (RG-ECO-14) | Gardées sans limite de durée |
| SMS envoyés par le serveur (SOS, alerte de retard, début, fin) | Aucun (RG-ECO-15) | Oui, quand le téléphone ne l'a pas fait |
| SMS envoyés par le téléphone | Oui | Oui |
| Déclencher un SOS (e-mail, notification, SMS du téléphone) | Toujours possible (RG-SOS-03) | Toujours possible |

## 3. Abonnement

Une seule formule : 15 € payés une fois, pour 10 ans, sans renouvellement automatique ni période d'essai (RG-ECO-06). Il se souscrit sur Google Play, sur l'App Store ou sur le Web (carte bancaire, Stripe) ; le serveur tient un seul état par compte (RG-ECO-07) ; un compte par défaut doit d'abord être protégé (RG-CPT-22). Un paiement échoué laisse le compte en version gratuite (RG-ECO-11).

## 4. Exigences pour l'application

L'écran « Offre et abonnement » dit ce qui est gratuit, ce que donne l'abonnement et l'état de celui-ci (RG-ECO-09).
