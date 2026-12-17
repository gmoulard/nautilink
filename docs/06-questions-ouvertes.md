# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

### <a id="q-111"></a>Q-111 — Polaire : force retenue pour un vent entre deux forces

- Priorité : lancement.
- Question : la polaire des vitesses a une courbe par force de vent de 6, 8, 10, 12, 16, 20 et 25 nœuds ([RG-NAV-52](02-regles-metier.md#rg-nav-52), [D-371](07-decisions.md#d-371)) ; on ne sait pas pour quelle courbe compte un vent de 9 nœuds, ni ce que deviennent les vents de moins de 6 nœuds et de plus de 25 nœuds.
- Proposition (non validée, prise par le serveur 0.2.122 en attendant, TODO-4.53) : la force la plus proche, bornes à mi-chemin entre deux forces (7, 9, 11, 14, 18 et 22,5 nœuds), et d'un demi-écart au-delà des forces extrêmes : les vents de moins de 5 nœuds et de 27,5 nœuds ou plus ne comptent pas.
- Autres choix possibles : la force inférieure (un vent de 9 nœuds compte pour 8) ; tous les vents comptés, ceux de moins de 6 nœuds pour 6 et ceux de plus de 25 nœuds pour 25.

### <a id="q-112"></a>Q-112 — Couverture du réseau mobile dans les alertes

- Priorité : bloquant (pour TODO-4.59).
- Question : demande de l'utilisateur du 2026-12-17 : « dans les messages d'alerte, indiquer quel est le taux de couverture, où trouver l'info et donner les cartes avec le bon [opérateur], pour aider les personnes à savoir s'il y a un risque ». Que met-on dans l'alerte de retard ([RG-NOT-09](02-regles-metier.md#rg-not-09)), et sur quels canaux ? Faut-il aussi une ligne dans l'e-mail SOS ([RG-SOS-17](02-regles-metier.md#rg-sos-17)) ? Voir [l'étude](etudes/couverture-reseau.md#4-alerte-de-retard-renseignée-u1).
- Proposition (non validée) :
  - e-mail : paragraphe « Réseau mobile » après la dernière position connue : opérateur et trimestre de la carte de l'Arcep, niveau au dernier point pour Internet et pour les appels et SMS, part de la zone couverte en Internet dans un rayon égal à la distance parcourue en 1 heure à la vitesse moyenne (entre 2 et 20 km), phrase d'aide selon le niveau, image de la carte, lien vers la carte de couverture de la navigation et vers « Mon réseau mobile », mise en garde « Carte théorique, qui ne garantit rien : suivez la procédure ci-dessus » ;
  - notification push : une phrase (« Réseau Orange au dernier point : limité. ») ;
  - SMS du serveur : une ligne avec le lien, même si elle ajoute un morceau payant ;
  - e-mail SOS : la ligne du niveau au point du SOS, sans phrase d'aide ;
  - textes des phrases d'aide : ceux de l'étude, § 4.1, en cinq langues.
- Autres choix possibles : le niveau au point seul, sans pourcentage ; un rayon fixe (5 km) ; rien dans le SMS, pour son coût ; rien dans l'e-mail SOS.

### <a id="q-113"></a>Q-113 — Opérateur du téléphone

- Priorité : bloquant (pour TODO-4.58 et TODO-5.94).
- Question : les cartes de couverture sont par opérateur. Comment le serveur connaît-il celui du téléphone du navigateur ? Sur iPhone, l'opérateur ne se lit plus (à vérifier) ; les opérateurs virtuels utilisent le réseau d'un autre ([étude, § 3](etudes/couverture-reseau.md#3-lopérateur-du-téléphone)).
- Proposition (non validée) : réglage « Réseau de mon téléphone » dans « Paramètres » (« Orange », « SFR », « Bouygues Telecom », « Free », « Je ne sais pas ») ; valeur détectée proposée sur Android (SIM des SMS, [RG-AND-07](02-regles-metier.md#rg-and-07)), choix du navigateur sur iPhone ; gardé par appareil sur le serveur ; sans opérateur connu, l'alerte donne les quatre opérateurs. Dans l'Application web (navigation démarrée sur le Web), le même réglage, par compte.
- Autre choix possible : demander l'opérateur au démarrage de chaque navigation.

### <a id="q-114"></a>Q-114 — Couverture sur les cartes, avant et après la navigation

- Priorité : lancement.
- Question : où montrer la couverture en dehors des alertes ? Couche « Couverture » sur quelles cartes, active ou non par défaut ; aperçu avant « Démarrer navigation » ; dalles gardées sur le téléphone ; tronçons dont les positions sont arrivées en retard ([étude, § 5 à § 7](etudes/couverture-reseau.md#5-carte-de-couverture-u2)).
- Proposition (non validée) :
  - page Web « couverture » de la navigation (celle des liens des alertes), avec les mêmes droits que la page de la navigation ;
  - couche « Couverture » désactivée par défaut, à activer, sur la page de la navigation et sur les cartes de l'application ; légende et mention « Source : Arcep, Mon réseau mobile, <trimestre> » ;
  - au démarrage, dalles de couverture de l'opérateur gardées sur le téléphone dans un rayon de 30 km autour du départ ;
  - positions reçues avec plus de 10 minutes de retard marquées par le serveur, tronçons en pointillé sur toutes les cartes, légende « Positions arrivées en retard (pas de réseau ?) » ;
  - pas d'avertissement au démarrage.
- Autres choix possibles : couche active par défaut ; avertissement au démarrage quand la zone autour du départ est mal couverte ; pas de cache.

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

### <a id="q-115"></a>Q-115 — Préparation des cartes de couverture de l'Arcep

- Priorité : bloquant (pour TODO-4.57).
- Question : les cartes de l'Arcep sont des GeoPackage en Lambert-93, publiés chaque trimestre ([étude, § 2 et § 8.1](etudes/couverture-reseau.md#81-préparation-des-données-q-115)). Où les convertir en grille et en dalles, où les garder, pour quelles zones et quelles technologies ?
- Proposition (non validée) : workflow GitHub mensuel avec GDAL, qui ne travaille que si `last/` a changé et publie la grille et les dalles dans une archive que le serveur télécharge ; grille de 100 m, dalles PNG aux zooms 5 à 13 ; Internet 4G et appels et SMS (2G, 2G3G) ; métropole (Corse comprise) puis Antilles, sous réserve des tailles mesurées (TODO-2.86) ; pas de PostGIS.
- Autres choix possibles : service de préparation sur la machine Oracle ; polygones dans PostgreSQL avec PostGIS ; métropole seulement.

## 3. Données, sécurité, conformité

### <a id="q-116"></a>Q-116 — Carte des trous de réseau vécus, partagée entre utilisateurs

- Priorité : plus tard.
- Question : les positions arrivées en retard montrent où le réseau a manqué ([étude, § 7](etudes/couverture-reseau.md#7-trous-de-réseau-mesurés-u4)). Réunies pour tous les utilisateurs, elles feraient une carte de la couverture vécue, utile en mer si l'Arcep n'y dit rien. Ce sont des données de position : consentement, anonymat, durée de conservation.
- Proposition (non validée) : pas pour la première version ; seulement le tracé de chaque navigation (Q-114). Plus tard : cases d'1 km, comptées seulement à partir de 5 navigations de 3 comptes différents, sans heure ni compte, avec un réglage pour refuser d'y contribuer.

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
