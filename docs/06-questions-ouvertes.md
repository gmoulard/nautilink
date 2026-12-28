# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

### <a id="q-28dec26-14:54-798"></a>Q-28dec26-14:54-798 — Plusieurs comptes par téléphone : compte sans session sur le téléphone

- Contexte : [RG-BAT-08](02-regles-metier.md#rg-bat-08). Le compte « d'avant » n'a en général plus de session sur le téléphone (on s'en est déconnecté pour changer de compte), et une session peut aussi expirer ou être fermée par un changement de mot de passe, sans « Se déconnecter » ; une déconnexion faite hors connexion n'arrive pas au serveur. Ce compte doit-il recevoir les notifications ?
- **Proposition** (non validée) : oui, tant qu'aucun autre compte ne se connecte sur le téléphone (comportement actuel du serveur).

### <a id="q-28dec26-14:54-151"></a>Q-28dec26-14:54-151 — Plusieurs comptes par téléphone : alerte SOS hors navigation

- Contexte : [D-28dec26-11:54-872](07-decisions.md#d-28dec26-11:54-872). Une alerte SOS envoyée sans navigation n'a pas de fin. Aujourd'hui, seule une navigation en cours garde un compte notifié après la connexion d'un autre.
- **Proposition** (non validée) : compter l'alerte SOS hors navigation comme « en cours » pendant 24 heures.

### <a id="q-28dec26-14:54-421"></a>Q-28dec26-14:54-421 — Plusieurs comptes par navigateur Internet : navigation en cours

- Contexte : [RG-BAT-08](02-regles-metier.md#rg-bat-08). Le serveur ne sait pas sur quel navigateur Internet une navigation est menée.
- **Proposition** (non validée) : (appliquée par le serveur 0.21.0, à confirmer) un compte qui a une navigation en cours reste notifié sur tous les navigateurs Internet où il est abonné.

### <a id="q-28dec26-08:47-121"></a>Q-28dec26-08:47-121 — Température de l'eau : licence d'Open-Meteo

- Priorité : lancement (avant de poser `NAUTILINK_OPENMETEO` en production).
- Contexte : [D-28dec26-08:47-216](07-decisions.md#d-28dec26-08:47-216). L'accès gratuit est réservé à un usage non commercial ; NautiLink propose un abonnement. La position arrondie à 0,05° serait envoyée à Open-Meteo : la page de confidentialité du site devra le citer.
- **Proposition** (non validée) : offre payante d'Open-Meteo avant la mise en production ; d'ici là, service éteint.

### <a id="q-28dec26-08:47-884"></a>Q-28dec26-08:47-884 — Température de l'eau : HTMNET (seuils, jeu de données, conditions)

- Priorité : lancement.
- Contexte : [D-28dec26-08:47-216](07-decisions.md#d-28dec26-08:47-216). Valeurs codées, réglables, qui sont des hypothèses : mesure retenue à 5 km au plus du capteur et de moins de 3 heures. Le jeu de données ERDDAP, ses colonnes, son format et ses conditions d'utilisation n'ont pas été vérifiés (serveur injoignable) : `NAUTILINK_HTMNET` reste vide.
- **Proposition** (non validée) : garder 5 km et 3 heures ; relever la demande tabledap réelle et demander à l'OSU Pytheas les conditions d'utilisation.

## 2. Études techniques

### <a id="q-09"></a>Q-09 — GPS en arrière-plan et batterie

- Priorité : bloquant.
- Étude : enregistrement GPS application en arrière-plan ou écran éteint, consommation de batterie, comportement selon les marques et versions d'Android, et sur iPhone (localisation en arrière-plan, règles de l'App Store).
- Étude documentaire Android : [gps-arriere-plan-android.md](etudes/gps-arriere-plan-android.md).
- Étude documentaire iPhone : [localisation-arriere-plan-iphone.md](etudes/localisation-arriere-plan-iphone.md).

### <a id="q-12"></a>Q-12 — Restrictions Android sur l'envoi de SMS

- Priorité : bloquant, à étudier en premier.
- Décidé (D-48) : exception « urgence » de Google Play pour les SMS SOS.
- Décidé (D-342) : plus aucun SMS de position automatique ; la demande de permission n'a plus à couvrir ce cas (D-82 et D-91 remplacées sur ce point).
- Décidé (D-158) : avec la permission, tous les SMS de l'application partent automatiquement, invitations comprises ; la demande auprès de Google Play doit couvrir cet usage, hors de la seule exception « urgence ».
- Reste : lire la page officielle de Google Play et vérifier que l'exception existe et couvre NautiLink. Si elle est refusée, revenir vers l'utilisateur.
- Étude documentaire : [sms-mms-android.md](etudes/sms-mms-android.md) (voies possibles §3).

## 3. Données, sécurité, conformité

Aucune question ouverte.

## 4. Marque et interface

### <a id="q-26"></a>Q-26 — Nom et présence en ligne

- Priorité : lancement.
- À vérifier : disponibilité juridique du nom NautiLink, noms de domaine, comptes sur les réseaux sociaux.
- Étude : [nom NautiLink](etudes/nom-nautilink.md) (2026-11-25) : pas d'homonyme exact repéré parmi les applications ; quasi-homonyme Nauti-Link (conseil en cession d'entreprises du nautisme, France) ; bases de marques, domaines et comptes non consultés.
- Décidé (D-87) : le nom NautiLink est gardé, sous réserve des vérifications ci-dessous.
- Reste : consulter les bases de marques INPI, EUIPO et OMPI ; obtenir un avis juridique (cas Nauti-Link) ; puis réserver les domaines et les comptes libres.

## 5. Évolutions futures

### <a id="q-27dec26-23:36-787"></a>Q-27dec26-23:36-787 — Route à la voile : valeurs choisies sans décision

- Priorité : avant de s'y fier à bord ([TODO-27dec26-22:55-649](todo/item/TODO-27dec26-22h55-649.md)).
- Mises en œuvre ([RG-NAV-89](02-regles-metier.md#rg-nav-89)), non décidées : polaire type à 12 nœuds (40° : 4,6 nœuds ; 60° : 5,7 ; 90° : 6,1 ; 120° : 6,1 ; 150° : 4,9 ; 180° : 4,0), multipliée par 0,62 à 6 nœuds de vent, 0,78 à 8, 1,1 à 16, 1,15 à 20, 1,18 à 25 ; jamais à moins de 30° du vent ; polaire du bateau retenue à partir de 100 points à la force du vent, 6 cases de 10°, dont une à 65° ou moins et une à 120° ou plus ; côtes tenues à 0,1 mille, sauf à 0,3 mille du bateau et de la destination ; pas de route sous 2 nœuds de vent ni au-delà de 30 milles ; vent de Météo-France à la position, au moment du calcul.
- À voir aussi : les digues et pontons qui ne sont pas tracés comme côte ne sont pas évités en ligne ; hors ligne, les lignes dessinées sur l'eau (liaisons maritimes) sont prises pour de la terre.
- Service des côtes : l'instance publique `overpass-api.de` convient à un usage faible (une requête à la fois, côtes gardées 30 jours, 2 000 requêtes par jour au plus) ; au-delà, il faudrait une instance à soi ou le fichier des côtes d'osmdata.openstreetmap.de.
- Proposition (non validée) : garder ces valeurs et ce service pendant la bêta.

### <a id="q-137"></a>Q-137 — Valeurs de l'attente et du nouvel essai quand le serveur est chargé

- Priorité : avant la montée en charge ([TODO-5.121](todo/TODO.md), [étude](etudes/banc-essai-charge.md#2-applications--attendre-et-réessayer)).
- Mis en œuvre dans l'application mobile (0.6.68) avec les valeurs de l'étude, non décidées : `Retry-After` respecté, sinon 5 s, 15 s, 45 s, 2 min 15 s, 5 min au plus, plus 0 à 25 % de hasard ; actions faites à la main : 3 nouveaux essais puis message « Serveur très chargé, nouvel essai dans <durée> » ; file d'envoi : refus gardés en file, prochain essai selon la même attente.
- Écart à régler avec [D-456](07-decisions.md#d-456) (Web : 10 s sans en-tête, 5 min au plus) ; à fixer : ces valeurs, le nombre d'essais manuels, l'affichage du message pendant l'attente (aujourd'hui rendu seulement quand l'erreur remonte).
- Proposition (non validée) : garder ces valeurs.

### <a id="q-120"></a>Q-120 — Épaves du SHOM : autorisation d'usage

- Priorité : plus tard.
- Le service WMTS du SHOM est « soumis à abonnement » et sous restrictions (constat du 2026-12-17, [étude](etudes/shom-cartes.md)) : la couche « Épaves et obstructions » n'est donc pas ajoutée à l'Application web ([D-354](07-decisions.md#d-354)).
- Proposition (non validée) : écrire à `data-support@shom.fr` pour demander la licence et le coût d'un usage dans une application publique ; n'ajouter la couche qu'avec une licence ouverte ou un accord écrit.

### <a id="q-109"></a>Q-109 — Polaire théorique en comparaison

- Priorité : plus tard.
- Reste de la question sur la polaire des vitesses, sans réponse le 2026-12-17 ([D-371](07-decisions.md#d-371)) : montrer, à côté de la polaire mesurée du bateau ([RG-NAV-52](02-regles-metier.md#rg-nav-52)), la polaire théorique de son modèle (constructeur, certificat ORC).
- À voir : d'où viennent ces polaires (fichier donné par le navigateur, base publique), et leurs droits d'usage.
- Proposition (non validée) : plus tard ; le navigateur pourrait joindre un fichier de polaire à la fiche du bateau.
