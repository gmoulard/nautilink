# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

### <a id="q-124"></a>Q-124 — iPhone : autorisation « Toujours » et reprise après un redémarrage

- Priorité : lancement.
- Décidé le 2026-12-18 ([D-455](07-decisions.md#d-455)) : viser, comme sur Android ([RG-NAV-12](02-regles-metier.md#rg-nav-12)), la relance de l'application par le système après un redémarrage du téléphone ou une fermeture, avec une notification qui invite à la rouvrir ; l'application iPhone demande « Pendant l'utilisation », puis « Toujours » ([RG-IOS-08](02-regles-metier.md#rg-ios-08)).
- Reste à trancher : quand et comment demander « Toujours » (iOS ne le propose qu'après « Pendant l'utilisation », dans une seconde fenêtre du système) ; ce que fait l'application s'il est refusé ou retiré ; le texte qui l'explique avant la demande ; le texte de la notification de reprise.
- À voir : par essai sur un iPhone réel, si la relance par changement de position important (500 mètres environ) a lieu assez tôt pour une navigation à la voile, après une fermeture par balayage, un redémarrage et une terminaison par le système ([étude](etudes/localisation-arriere-plan-iphone.md), § 4 et § 5) ; ce qu'en pense la relecture de l'App Store ([guide](etudes/app-store.md), § 9).
- Proposition (non validée) : demander « Toujours » au premier « Démarrer navigation » réussi sur l'iPhone, après un écran qui explique en une phrase que c'est pour prévenir si l'application est fermée pendant la navigation ; en cas de refus, rien ne bloque : la navigation continue avec « Pendant l'utilisation », sans relance ni notification, et « Paramètres » porte une ligne qui renvoie vers les réglages du téléphone.

### <a id="q-21dec26-08:57-47"></a>Q-21dec26-08:57-47 — Carte « Couverture réseau » par opérateurs : trous de réseau, style de Roadlink, couleurs

- Priorité : avant de développer [TODO-21dec26-08:57-702](todo/TODO.md#todo-21dec26-08:57-702).
- Demande du 2026-12-21 : sur la carte publique « Couverture réseau » ([RG-NAV-64](02-regles-metier.md#rg-nav-64)), ne choisir que l'opérateur, plusieurs à la fois, un calque hachuré par opérateur (`\` Internet, `/` appels et SMS, croisé pour les deux), choix par pastilles ; ouverte depuis Roadlink, la page suit le style de Roadlink.
- À trancher :
  1. la case « Trous de réseau vécus » ([RG-NAV-60](02-regles-metier.md#rg-nav-60)), cochée au départ aujourd'hui : gardée, retirée, ou devenue une pastille de plus ;
  2. les opérateurs choisis à l'ouverture (aujourd'hui Orange, [D-391](07-decisions.md#d-391)) : Orange, l'opérateur du téléphone quand il est connu, ou aucun ;
  3. les couleurs des calques : couleur de marque de chaque opérateur (Orange orange, SFR rouge, Bouygues Telecom bleu), et celle de Free, dont la couleur de marque, rouge, se confond avec SFR ; les réseaux d'outre-mer ;
  4. comment la page sait qu'elle est ouverte depuis Roadlink (aujourd'hui les deux applications ouvrent la même adresse `/couverture`, `app/lib/screens/home.dart`), et où est décrit le style de Roadlink (dépôt `gmoulard/roadlink`) ;
  5. si la page « couverture » d'une navigation (`/navigations/{id}/couverture`, [RG-NAV-58](02-regles-metier.md#rg-nav-58)) change de la même façon.
- Proposition (non validée) : 1) une pastille « Trous de réseau » de plus, après les opérateurs, choisie au départ ; 2) l'opérateur du téléphone quand il est connu, sinon Orange ; 3) couleurs de marque, Free en violet `#5B2A86` comme dans la maquette ; 4) un paramètre d'adresse `?app=roadlink` ajouté par le menu de Roadlink, qui charge une feuille de style de Roadlink ; 5) oui, même choix et même dessin sur les deux pages.

### <a id="q-20dec26-13:31-318"></a>Q-20dec26-13:31-318 — Quel écran demande le GPS toutes les 20 secondes ?

- Priorité : avant de développer [TODO-20dec26-13:31-317](todo/TODO.md#todo-20dec26-13:31-317).
- Demande du 2026-12-20 : une alarme de batterie (30, 20, 10, 5 %) sur « l'écran qui demande la position GPS toutes les 20 secondes ». Aucun écran décrit dans `docs/` n'a cet intervalle : « Vitesse & cap » lit le GPS chaque seconde, « Polaire en direct » prend un point toutes les 5 secondes ([RG-NAV-63](02-regles-metier.md#rg-nav-63)).
- À trancher : quel est cet écran (nouveau, ou l'un des deux existants), s'il existe aussi sur l'Application web, et si l'alarme revient à chaque seuil ou une seule fois par navigation.
- Proposition (non validée) : l'alarme vaut pour tout écran dont le GPS est lu plus souvent que la navigation, une fois par seuil franchi en descendant.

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
