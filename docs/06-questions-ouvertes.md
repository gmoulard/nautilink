# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

### <a id="q-108"></a>Q-108 — Polaire des vitesses dans le log de nav

- Priorité : bloquant (à trancher avant de développer la polaire).
- Demande de l'utilisateur du 2026-12-17 : « mettre les polaire des vitesses dans la log de nav ».
- Besoin : la polaire du bateau, c'est-à-dire sa vitesse selon l'angle du vent réel (0° à 180°, bâbord et tribord confondus) et la force du vent, mesurée sur ses navigations enregistrées, pour connaître ses performances, régler le bateau et comparer les navigations. Un graphique en demi-cercle (angle en tour, vitesse en rayon, une courbe par force de vent), sous chaque « Log de nav de <navigateur> sur <bateau> » ([RG-WEB-14](02-regles-metier.md#rg-web-14), [RG-NAV-43](02-regles-metier.md#rg-nav-43)).
- Données disponibles aujourd'hui : une position horodatée toutes les 5 minutes ([RG-NAV-05](02-regles-metier.md#rg-nav-05)), sans vitesse ni route : l'écran « Vitesse & cap » n'enregistre rien ([RG-NAV-44](02-regles-metier.md#rg-nav-44)) ; vent seulement au départ et à l'arrivée ([RG-NAV-28](02-regles-metier.md#rg-nav-28)) ; aucun capteur de vent ; rien ne dit si le bateau est à la voile ou au moteur.
- Points à trancher :
  1. **Où** : sous chaque log de nav d'un bateau (toutes ses navigations) ; aussi sur la page et l'écran de détail d'une navigation (cette navigation seule) ; sur l'Application web et sur l'application mobile ; visible des amis qui suivent le bateau, avec les droits du log de nav.
  2. **Vitesse du bateau** : vitesse fond calculée entre deux positions (moyenne sur 5 minutes, faussée par les virements et le courant), ou vitesse et route données par le GPS enregistrées avec chaque position automatique (plus juste, petit changement de l'application et de l'API).
  3. **Vent** : relevé par le serveur auprès de Météo-France pour chaque heure de la navigation, au point où était le bateau (vent du modèle AROME, sinon ARPEGE, comme [RG-NAV-28](02-regles-metier.md#rg-nav-28) : prévu, pas mesuré) ; saisi par le navigateur ; ou les deux, la saisie l'emportant.
  4. **Moteur** : écarter les moments au moteur par un bouton « Moteur » marche/arrêt sur l'écran de navigation (inscrit au journal de bord), par un filtre automatique, ou ne rien écarter.
  5. **Calcul** : cases de 10° d'angle et forces de vent retenues (par exemple 6, 8, 10, 12, 16, 20 et 25 nœuds) ; valeur d'une case (meilleure vitesse, moyenne, ou 90e centile pour écarter les erreurs) ; nombre de points minimal avant d'afficher une case ; positions « GPS non disponible », positions choisies sur la carte et événements masqués écartés.
  6. **Affichage** : courbes seules, ou courbes et nuage de points ; tableau des valeurs ; choix des navigations prises en compte ; vitesse en nœuds ou dans l'unité de [RG-NAV-47](02-regles-metier.md#rg-nav-47).
  7. **Export** : la polaire au format texte des logiciels de routage (tableau angle × force de vent, séparé par des tabulations, lu par qtVlm ou OpenCPN), ajouté à « Export : » du log de nav ([D-369](07-decisions.md#d-369)).
  8. **Plus tard ?** : polaire théorique du modèle de bateau (constructeur, ORC) en comparaison.
- Limites à dire à l'écran : vent prévu par un modèle et non mesuré à bord, vitesse fond (le courant compte), virements lissés par l'intervalle de 5 minutes.
- Proposition (non validée) : 1. sous chaque log de nav, Web et application, mêmes droits que le log de nav, pas sur la page d'une navigation ; 2. vitesse et route du GPS enregistrées avec chaque position automatique, vitesse fond calculée pour les navigations déjà enregistrées ; 3. vent relevé par le serveur chaque heure de la navigation, au point du bateau, avec saisie possible par le navigateur qui l'emporte ; 4. bouton « Moteur » marche/arrêt, moments au moteur écartés ; 5. cases de 10°, forces 6, 8, 10, 12, 16, 20 et 25 nœuds, 90e centile, 3 points au moins ; 6. courbes et nuage de points, toutes les navigations du bateau, nœuds ; 7. export « Polaire » ; 8. plus tard.
- Étude à faire avant de trancher le point 3 : nombre d'appels à Météo-France par navigation et limites de son service (un relevé par heure de navigation), relevé possible après coup pour les navigations passées.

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

Aucune question ouverte.
