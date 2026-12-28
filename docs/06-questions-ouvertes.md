# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

### <a id="q-28dec26-19:30-195"></a>Q-28dec26-19:30-195 — Cap donné par la boussole du téléphone quand le GPS n'en donne pas

- Priorité : plus tard.
- Demande de l'utilisateur du 2026-12-28 : utiliser la boussole pour améliorer la captation du cap, surtout quand on a peu de temps GPS.
- Maquette, non validée : [« Rose & courbes » avec le cap « Compas »](etudes/maquette-rose-compas.html).
- La boussole donne la direction vers laquelle pointe le téléphone, le GPS la route sur le fond : elle ne vaut que si le téléphone est fixé au bateau, ignore la dérive et le courant, et le métal ou les aimants du bord peuvent la fausser.
- Proposition (non validée) :
  - la route du GPS reste en priorité quand elle est récente (moins de 15 secondes) ; deux seuils, pour ne pas sauter d'une source à l'autre : passage à la boussole sous 1 nœud, retour au GPS au-dessus de 1,5 nœud (valeurs choisies par l'utilisateur le 2026-12-28, à essayer à bord) ; entre les deux, le GPS est gardé tant que sa route est cohérente (demande de l'utilisateur du 2026-12-28) : cohérente avec elle-même (critère proposé : moins de 20° d'écart entre les mesures des 10 dernières secondes) et cohérente avec la boussole, l'une par rapport à l'autre (précision de l'utilisateur ; critère proposé : moins de 30° entre la route du GPS et le cap de la boussole corrigé de l'écart appris ; sans écart appris, les deux doivent avoir tourné du même angle, à 30° près, sur les 10 dernières secondes) ; sinon la boussole prend le relais ;
  - sinon, le cap de la boussole, avec la mention « Compas » ;
  - au-dessus de 3 nœuds et route stable, l'écart avec la boussole est appris (moyenne sur environ 30 secondes) puis appliqué (pose du téléphone, déclinaison, perturbations ; il garde une part de dérive et de courant) ; il est oublié si le téléphone bouge (mention « Compas non recalé ») ;
  - affichage seulement (« Rose & courbes », « Vitesse & cap ») : ni journal de bord, ni polaire, ni courbe de cap.
- À trancher : sens de « peu de temps GPS » (position lente à venir, ou GPS allumé moins souvent pour la batterie, auquel cas la boussole n'aide que pour le cap) ; seuil d'apprentissage de 3 nœuds et moyenne de 30 secondes ; boussole toujours active ou à activer dans « Paramètres » ; allure calculée ou non avec le cap « Compas » ; Application web (autorisation demandée sur iPhone, navigateurs inégaux).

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
