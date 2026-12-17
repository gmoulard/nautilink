# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

### <a id="q-110"></a>Q-110 — Vent à chaque position, affiché pendant la navigation

- Priorité : bloquant (à trancher avant de développer cette fonction).
- Demande de l'utilisateur du 2026-12-17 : « Récupère le vent a chaque mise a jour de la position et affiche le durant la nav ».
- Aujourd'hui : le vent de Météo-France (force et direction à 10 m, modèle AROME, sinon ARPEGE) n'est relevé qu'au départ et à l'arrivée ([RG-NAV-28](02-regles-metier.md#rg-nav-28)), et seulement affiché après coup ; la polaire prévoit un relevé par heure de navigation ([RG-NAV-51](02-regles-metier.md#rg-nav-51)). Une position automatique part toutes les 5 minutes ([RG-NAV-05](02-regles-metier.md#rg-nav-05)). Un relevé du vent coûte 2 appels à Météo-France (deux composantes), davantage quand le dernier calcul n'est pas encore publié ; la prévision est horaire.
- Points à trancher :
  1. **Données** : force et direction du vent ; rafales en plus (autre donnée d'AROME, non relevée aujourd'hui) ?
  2. **Où l'afficher** : écran de navigation de l'application mobile ; page de la navigation en cours de l'Application web ; pour le navigateur seul, ou aussi pour ses amis qui la suivent ; sur « Vitesse & cap » ([RG-NAV-44](02-regles-metier.md#rg-nav-44)), l'angle du vent réel par rapport à la route ?
  3. **Journal et carte** : vent de chaque position automatique dans le journal de bord ; flèches de vent sur la carte ?
  4. **Heure** : vent de l'heure ronde la plus proche (comme [RG-NAV-28](02-regles-metier.md#rg-nav-28) : la valeur ne change qu'à chaque heure ou en changeant de point de la grille), ou valeur calculée entre les deux heures de prévision qui entourent la position (elle change à chaque position) ?
  5. **Hors connexion** : sans réseau, l'écran garde le dernier vent reçu avec son heure ; la position envoyée plus tard reçoit son vent à son arrivée au serveur.
  6. **Polaire** : le vent de chaque position remplace le relevé de chaque heure de [RG-NAV-51](02-regles-metier.md#rg-nav-51) ?
  7. **Messages** : SMS et e-mails inchangés (seule la météo du départ part aux amis, [RG-SMS-10](02-regles-metier.md#rg-sms-10), [RG-NOT-07](02-regles-metier.md#rg-not-07)) ?
  8. **Abonnement** : pour tous, abonnés ou non (les appels à Météo-France ne sont pas des frais de plateforme, [D-367](07-decisions.md#d-367)) ?
- Proposition (non validée) : 1. force, direction et rafales ; 2. écran de navigation de l'application et page de la navigation en cours du Web, pour le navigateur et ses amis, avec l'heure de la prévision et « Météo-France » ; angle du vent sur « Vitesse & cap » plus tard ; 3. vent dans le journal de bord à chaque position automatique, pas de flèches sur la carte ; 4. valeur calculée entre les deux heures de prévision ; 5. comme décrit ; 6. oui ; 7. inchangés ; 8. pour tous.
- Étude à faire avant de trancher : nombre d'appels à Météo-France (2 à 4 par position, 12 positions par heure et par navigation en cours) et limites de son service ; prévisions gardées par le serveur par heure et par point de la grille pour ne pas redemander la même valeur.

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

### <a id="q-13"></a>Q-13 — MMS

- Priorité : lancement.
- Décidé (D-49) : en cas d'échec, SMS avec le lien vers la photo.
- Reste : taille maximale des pièces jointes et compatibilité des opérateurs, à mesurer.
- Étude documentaire : [sms-mms-android.md](etudes/sms-mms-android.md#5-mms-todo-24).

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

### <a id="q-109"></a>Q-109 — Polaire théorique en comparaison

- Priorité : plus tard.
- Reste de la question sur la polaire des vitesses, sans réponse le 2026-12-17 ([D-371](07-decisions.md#d-371)) : montrer, à côté de la polaire mesurée du bateau ([RG-NAV-52](02-regles-metier.md#rg-nav-52)), la polaire théorique de son modèle (constructeur, certificat ORC).
- À voir : d'où viennent ces polaires (fichier donné par le navigateur, base publique), et leurs droits d'usage.
- Proposition (non validée) : plus tard ; le navigateur pourrait joindre un fichier de polaire à la fiche du bateau.
