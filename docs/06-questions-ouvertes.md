# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

### <a id="q-122"></a>Q-122 — iPhone : autorisation « Toujours » et reprise après un redémarrage

- Priorité : lancement.
- Décidé le 2026-12-18 ([D-415](07-decisions.md#d-415)) : viser, comme sur Android ([RG-NAV-12](02-regles-metier.md#rg-nav-12)), la relance de l'application par le système après un redémarrage du téléphone ou une fermeture, avec une notification qui invite à la rouvrir ; l'application iPhone demande « Pendant l'utilisation », puis « Toujours » ([RG-IOS-08](02-regles-metier.md#rg-ios-08)).
- Reste à trancher : quand et comment demander « Toujours » (iOS ne le propose qu'après « Pendant l'utilisation », dans une seconde fenêtre du système) ; ce que fait l'application s'il est refusé ou retiré ; le texte qui l'explique avant la demande ; le texte de la notification de reprise.
- À voir : par essai sur un iPhone réel, si la relance par changement de position important (500 mètres environ) a lieu assez tôt pour une navigation à la voile, après une fermeture par balayage, un redémarrage et une terminaison par le système ([étude](etudes/localisation-arriere-plan-iphone.md), § 4 et § 5) ; ce qu'en pense la relecture de l'App Store ([guide](etudes/app-store.md), § 9).
- Proposition (non validée) : demander « Toujours » au premier « Démarrer navigation » réussi sur l'iPhone, après un écran qui explique en une phrase que c'est pour prévenir si l'application est fermée pendant la navigation ; en cas de refus, rien ne bloque : la navigation continue avec « Pendant l'utilisation », sans relance ni notification, et « Paramètres » porte une ligne qui renvoie vers les réglages du téléphone.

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

### <a id="q-117"></a>Q-117 — Fichier météo GRIB2 : point de grille, heures, recouvrement

- Priorité : lancement.
- Question : pour le fichier météo importé ([RG-NAV-61](02-regles-metier.md#rg-nav-61), [D-383](07-decisions.md#d-383)), l'utilisateur n'a pas fixé la distance au point de grille, l'écart admis entre deux heures du fichier, ni le fichier retenu quand plusieurs couvrent une position. Les fichiers GRIB2 lus sont ceux en compression simple ou CCSDS (Météo-France) ; ceux en JPEG 2000 (GFS de la NOAA) ou en GRIB1 sont refusés.
- Constat du 2026-12-17 : un fichier AROME 0,025° de Météo-France tel que publié (« SP1 », France entière, 6 heures) pèse 57 Mo ; la taille admise est passée à 80 Mo ([D-385](07-decisions.md#d-385)). Les logiciels de routage (qtVlm, OpenCPN, XyGrib) téléchargent des fichiers découpés sur une zone, de quelques Mo.
- Proposition (non validée, appliquée en attendant) : point de grille à moins d'un pas de grille, sinon pas de vent ; heures du fichier à 6 heures au plus l'une de l'autre ; la prévision la plus récente l'emporte ; fichiers gardés jusqu'à « Supprimer » ou la suppression du bateau.

## 5. Évolutions futures

### <a id="q-120"></a>Q-120 — Épaves du SHOM : autorisation d'usage

- Priorité : plus tard.
- Le service WMTS du SHOM est « soumis à abonnement » et sous restrictions (constat du 2026-12-17, [étude](etudes/shom-cartes.md)) : la couche « Épaves et obstructions » n'est donc pas ajoutée à l'Application web ([D-354](07-decisions.md#d-354)).
- Proposition (non validée) : écrire à `data-support@shom.fr` pour demander la licence et le coût d'un usage dans une application publique ; n'ajouter la couche qu'avec une licence ouverte ou un accord écrit.

### <a id="q-109"></a>Q-109 — Polaire théorique en comparaison

- Priorité : plus tard.
- Reste de la question sur la polaire des vitesses, sans réponse le 2026-12-17 ([D-371](07-decisions.md#d-371)) : montrer, à côté de la polaire mesurée du bateau ([RG-NAV-52](02-regles-metier.md#rg-nav-52)), la polaire théorique de son modèle (constructeur, certificat ORC).
- À voir : d'où viennent ces polaires (fichier donné par le navigateur, base publique), et leurs droits d'usage.
- Proposition (non validée) : plus tard ; le navigateur pourrait joindre un fichier de polaire à la fiche du bateau.
