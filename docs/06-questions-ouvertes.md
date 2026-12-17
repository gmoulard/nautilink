# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

Aucune question ouverte.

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

### <a id="q-112"></a>Q-112 — Fichier météo GRIB2 : taille, point de grille, heures, recouvrement

- Priorité : lancement.
- Question : pour le fichier météo importé ([RG-NAV-57](02-regles-metier.md#rg-nav-57), [D-377](07-decisions.md#d-377)), l'utilisateur n'a pas fixé la taille admise, la distance au point de grille, l'écart admis entre deux heures du fichier, ni le fichier retenu quand plusieurs couvrent une position. Les fichiers GRIB2 lus sont ceux en compression simple ou CCSDS (Météo-France) ; ceux en JPEG 2000 (GFS de la NOAA) ou en GRIB1 sont refusés.
- Constat du 2026-12-17 : un fichier AROME 0,025° de Météo-France tel que publié (« SP1 », France entière, 6 heures) pèse 57 Mo ; il est refusé à 20 Mo. Les logiciels de routage (qtVlm, OpenCPN, XyGrib) téléchargent des fichiers découpés sur une zone, de quelques Mo.
- Proposition (non validée, appliquée en attendant) : 20 Mo au plus ; point de grille à moins d'un pas de grille, sinon pas de vent ; heures du fichier à 6 heures au plus l'une de l'autre ; la prévision la plus récente l'emporte ; fichiers gardés jusqu'à « Supprimer » ou la suppression du bateau.

## 5. Évolutions futures

### <a id="q-113"></a>Q-113 — Écran de polaire en direct pendant la navigation

- Priorité : plus tard.
- Demande de l'utilisateur du 2026-12-17 (messages), sans décision : « Peut-être que ça vaut le coup d'avoir un écran aussi avec la polaire de vitesse complètement dynamique comme la vitesse et le cap je ne sais pas bien » ; « Probablement il faut faire des nav pour avoir une bonne vision » ; « Après si la polaire calculée dans la loge est bonne ça vraiment intéressant ». Il note aussi qu'à vélo il a préféré « Réactif » à « Stable » sur « Vitesse & cap » ([RG-NAV-44](02-regles-metier.md#rg-nav-44)).
- À voir : ce que l'écran montre (la polaire du bateau [RG-NAV-52](02-regles-metier.md#rg-nav-52) avec le point du moment, angle du vent réel et vitesse ; ou la polaire de la navigation en cours, recalculée à chaque position) ; d'où vient le vent du moment (vent saisi, fichier météo [RG-NAV-58](02-regles-metier.md#rg-nav-58), Météo-France) ; sans réseau ; si « Réactif » doit devenir le choix par défaut de « Vitesse & cap ».
- Proposition (non validée) : attendre quelques navigations pour juger la polaire du log de nav ; puis un bouton « Polaire » à côté de « Vitesse & cap », qui montre la polaire du bateau (gardée sur le téléphone) et, par-dessus, le point du moment (vitesse filtrée « Réactif » et angle du vent réel), pour voir si le bateau va plus ou moins vite que d'habitude ; « Vitesse & cap » inchangé.

### <a id="q-109"></a>Q-109 — Polaire théorique en comparaison

- Priorité : plus tard.
- Reste de la question sur la polaire des vitesses, sans réponse le 2026-12-17 ([D-371](07-decisions.md#d-371)) : montrer, à côté de la polaire mesurée du bateau ([RG-NAV-52](02-regles-metier.md#rg-nav-52)), la polaire théorique de son modèle (constructeur, certificat ORC).
- À voir : d'où viennent ces polaires (fichier donné par le navigateur, base publique), et leurs droits d'usage.
- Proposition (non validée) : plus tard ; le navigateur pourrait joindre un fichier de polaire à la fiche du bateau.
