# NautiLink — Questions ouvertes et études

Tout ce qui n'est pas encore décidé est ici, et seulement ici. Chaque question a un identifiant `Q-nn` stable, cité par les autres documents.

- **Priorité** : *bloquant* (à trancher avant de développer la fonction concernée), *lancement* (avant la mise en service), *plus tard*.
- **Proposition** : choix par défaut suggéré, **non validé**. Ne pas l'implémenter tant que le porteur du projet ne l'a pas confirmé.
- Quand une question est tranchée : ajouter une décision dans [07-decisions.md](07-decisions.md), reporter la règle dans [02-regles-metier.md](02-regles-metier.md) et les autres documents, puis supprimer la question d'ici (son identifiant n'est pas réutilisé). Le travail correspondant est suivi dans le [TODO](todo/TODO.md).

## 1. Questions fonctionnelles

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

### <a id="q-121"></a>Q-121 — Valeurs de la montée en charge du serveur et des applications

- Priorité : avant la prochaine campagne d'essais de charge.
- Les actions TODO-4.84 à TODO-4.88, TODO-5.121 et TODO-6.98 demandent de fixer des valeurs que l'[étude](etudes/banc-essai-charge.md#pistes-doptimisation-pour-résister-à-une-forte-montée-en-charge) ne fait que proposer : requêtes simultanées, taille et durée de la file, `Retry-After`, classes de priorité et réserves, PDF simultanés, `GOMEMLIMIT`, délais HTTP, connexions, `pool_max_conns`, attente croissante des applications.
- Proposition (non validée) : valeurs de l'étude : 32 requêtes simultanées, file de 500 places et 20 s, `Retry-After` 30 s ; 4 classes (SOS, alertes et positions ; démarrage et fin ; consultation ; PDF, exports et compte par défaut) ; 2 PDF simultanés ; `GOMEMLIMIT` à 80 % de `mem_limit` ; nouvel essai des applications à 5 s, 15 s, 45 s, au plus 5 minutes, avec une part de hasard.

### <a id="q-120"></a>Q-120 — Épaves du SHOM : autorisation d'usage

- Priorité : plus tard.
- Le service WMTS du SHOM est « soumis à abonnement » et sous restrictions (constat du 2026-12-17, [étude](etudes/shom-cartes.md)) : la couche « Épaves et obstructions » n'est donc pas ajoutée à l'Application web ([D-354](07-decisions.md#d-354)).
- Proposition (non validée) : écrire à `data-support@shom.fr` pour demander la licence et le coût d'un usage dans une application publique ; n'ajouter la couche qu'avec une licence ouverte ou un accord écrit.

### <a id="q-109"></a>Q-109 — Polaire théorique en comparaison

- Priorité : plus tard.
- Reste de la question sur la polaire des vitesses, sans réponse le 2026-12-17 ([D-371](07-decisions.md#d-371)) : montrer, à côté de la polaire mesurée du bateau ([RG-NAV-52](02-regles-metier.md#rg-nav-52)), la polaire théorique de son modèle (constructeur, certificat ORC).
- À voir : d'où viennent ces polaires (fichier donné par le navigateur, base publique), et leurs droits d'usage.
- Proposition (non validée) : plus tard ; le navigateur pourrait joindre un fichier de polaire à la fiche du bateau.
