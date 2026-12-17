# Étude — Compte par défaut, sans mot de passe

Statut : tranché le 2026-12-08 par [D-265](../07-decisions.md#d-265) (règles [RG-CPT-18](../02-regles-metier.md#rg-cpt-18) à [RG-CPT-25](../02-regles-metier.md#rg-cpt-25)) , puis [D-266](../07-decisions.md#d-266) (SOS sans nom, premier lancement sans Internet). Les règles font foi sur cette étude.

Rédigée le 2026-12-08, à la demande du porteur du projet.

## 1. La demande

> Une version de l'application mobile et de l'Application web où il ne serait pas nécessaire de créer un compte. Le navigateur, sans être réellement authentifié, pourrait envoyer des e-mails et des SMS ; son identifiant serait `anonyme_<numéro aléatoire>`, gardé dans l'application mobile et dans l'Application web. Quand il déciderait de créer un compte avec un mot de passe, il suffirait d'y associer cet identifiant. Pour envoyer le premier e-mail, il faudrait avoir le nom et le téléphone, mais pas forcément de mot de passe.

Précision du porteur du projet (2026-12-08) : ce n'est pas un mode « sans compte » à part, mais **un compte créé par défaut, sans mot de passe**. Au premier lancement, l'application (ou l'Application web) crée le compte d'office, sans écran de choix ; le mot de passe (ou Google, Apple) s'ajoute plus tard, s'il le veut. « Se connecter » ne sert qu'à celui qui a déjà un compte avec mot de passe.

Dans la suite, on appelle **compte par défaut** ce compte créé d'office, sans e-mail ni mot de passe (terme proposé, à ajouter au glossaire s'il est retenu), et **compte complet** un compte qui a un e-mail et un mot de passe, ou Google, ou Apple ([RG-CPT-02](../02-regles-metier.md#rg-cpt-02)). Ce sont deux états du même compte, pas deux types ([RG-CPT-01](../02-regles-metier.md#rg-cpt-01) reste vraie).

## 2. Ce que la spécification dit aujourd'hui

| Sujet | Règle actuelle | Ce que le compte par défaut change |
|---|---|---|
| Connexion | E-mail ou nom et mot de passe, Google, Apple ([RG-CPT-02](../02-regles-metier.md#rg-cpt-02), [RG-CPT-16](../02-regles-metier.md#rg-cpt-16)) | Une quatrième façon d'avoir une session, sans rien saisir. |
| Adresse confirmée | Sans adresse confirmée, ni démarrage de navigation ni invitation ; le SOS n'est jamais bloqué ([RG-CPT-09](../02-regles-metier.md#rg-cpt-09), [D-105](../07-decisions.md#d-105)) | À lever ou à remplacer par une autre garantie : c'est le garde-fou actuel contre l'envoi d'e-mails par des inconnus. |
| Avertissement bêta | Accepté à la création du compte ([RG-CPT-06](../02-regles-metier.md#rg-cpt-06)) | Toujours nécessaire : accepté au premier lancement. |
| Session | 90 jours sur mobile, 1 heure ou cookie « Rester connecté » sur le Web ([RG-CPT-08](../02-regles-metier.md#rg-cpt-08)) | Une session d'un compte par défaut qui expire, c'est le compte perdu : elle ne doit pas expirer, ou se renouveler sans mot de passe. |
| Changement de compte sur un téléphone | Les copies locales du compte précédent sont effacées ([RG-CPT-13](../02-regles-metier.md#rg-cpt-13)) | Se connecter à un compte complet sur un téléphone qui a un compte par défaut : fusionner, rattacher ou effacer ? |
| Suppression du compte | Confirmée par le mot de passe ou par Google ou Apple ([RG-CPT-14](../02-regles-metier.md#rg-cpt-14)) | Pas de mot de passe : confirmation simple dans l'application. |
| E-mail unique | Une adresse désigne une seule personne ; un ami ayant l'adresse d'un compte y est rattaché ([RG-CTC-06](../02-regles-metier.md#rg-ctc-06)) | Le compte par défaut n'a pas d'adresse ; à la conversion, l'adresse peut déjà appartenir à un compte. |
| Copies au navigateur | Copie des e-mails et e-mail de trace à l'adresse du compte ([RG-NOT-03](../02-regles-metier.md#rg-not-03), [RG-NOT-06](../02-regles-metier.md#rg-not-06)) | Aucune adresse : pas de copie, pas de trace par e-mail. La copie SMS au téléphone du profil reste possible ([RG-SMS-08](../02-regles-metier.md#rg-sms-08)). |
| Quota | 24 heures sur 7 jours glissants, par compte ([RG-ECO-01](../02-regles-metier.md#rg-eco-01)) | Réinstaller l'application donne un nouveau compte, donc un quota neuf. |
| Abonnement | Un état par compte, quel que soit le canal ([RG-ECO-07](../02-regles-metier.md#rg-eco-07)) | Un achat sur un compte par défaut perdu est perdu, sauf restauration par le Store. |
| Plusieurs supports | Le même compte sur le Web et sur le téléphone, synchronisé ([RG-WEB-01](../02-regles-metier.md#rg-web-01), [RG-COM-04](../02-regles-metier.md#rg-com-04)) | Deux comptes par défaut différents, sauf mécanisme d'appairage. |
| Bateau | Seul le propriétaire navigue avec son bateau ; sans bateau, l'écran de démarrage invite à créer la fiche ([RG-CPT-05](../02-regles-metier.md#rg-cpt-05), [RG-BAT-05](../02-regles-metier.md#rg-bat-05)) | Fiche bateau à créer quand même, ou bateau créé d'office. |
| Amis qui suivent | L'ami suit avec son compte ([RG-CTC-04](../02-regles-metier.md#rg-ctc-04)), ou sans compte par le lien public ([RG-PAR-15](../02-regles-metier.md#rg-par-15)) | Le lien public suffit déjà à suivre sans compte. |
| Conservation | Navigations gardées sans limite ([RG-DON-01](../02-regles-metier.md#rg-don-01)) | Des comptes par défaut abandonnés s'accumulent : purge à prévoir. |
| Administration | Gestion des utilisateurs par e-mail ([RG-ADM-02](../02-regles-metier.md#rg-adm-02)) | Lister, chercher et supprimer des comptes sans e-mail. |

## 3. Impacts fonctionnels

### 3.1 Ce qui marche sans difficulté

- **SMS depuis Android** : ils partent de la carte SIM du navigateur ([RG-COM-01](../02-regles-metier.md#rg-com-01)), le serveur n'y est pour rien ; le risque d'abus est celui du forfait du navigateur. Ils ne demandent que le téléphone des amis.
- **SOS** : déjà jamais bloqué ([RG-SOS-03](../02-regles-metier.md#rg-sos-03)) ; le compte par défaut le rend disponible dès la première minute.
- **Suivi par les amis** : le lien public ([RG-PAR-15](../02-regles-metier.md#rg-par-15)) ouvre la navigation sans compte ; aucun changement côté ami.
- **App Store** : Apple demande de ne pas exiger de compte pour les fonctions qui n'en ont pas besoin (règle 5.1.1 des « App Review Guidelines ») ; le compte par défaut va dans ce sens. La suppression du compte dans l'application reste obligatoire, compte par défaut compris.

### 3.2 Ce qui pose problème

1. **E-mails envoyés par le serveur au nom d'un inconnu.** Aujourd'hui, l'adresse confirmée ([RG-CPT-09](../02-regles-metier.md#rg-cpt-09)) garantit qu'une personne réelle répond de chaque e-mail parti de `nautilink@nautilink.org`. Avec un compte par défaut, n'importe qui (ou un robot, surtout sur l'Application web) peut faire envoyer des e-mails à des adresses quelconques : invitations, début de navigation, SOS. Conséquences : plaintes pour spam, domaine `nautilink.org` mis sur liste noire, et alors plus aucun e-mail ne passe, SOS compris. Il faut un garde-fou de remplacement (§5).
2. **Le nom et le téléphone ne prouvent rien.** Saisis sans vérification, ils peuvent être faux ou ceux d'un autre. Les amis recevront « <nom> a démarré une navigation » sans garantie que ce soit lui. Vérifier le téléphone demande un code par SMS envoyé par le serveur, donc un prestataire payant ([D-313](../07-decisions.md#d-313), Octopush, environ 0,045 € par code).
3. **Perte du compte.** L'identifiant n'existe que sur l'appareil : téléphone perdu, application désinstallée, données effacées, navigateur Internet vidé, et le compte est perdu (navigations, journaux, amis, abonnement). Sur iPhone, Safari efface les données d'un site non visité depuis 7 jours ; l'Application web en compte par défaut est donc très fragile. Il faut le dire clairement au navigateur et lui proposer régulièrement de créer un compte complet.
4. **Quota contourné** (sans objet depuis [D-367](../07-decisions.md#d-367) : plus de quota). Le quota gratuit ([RG-ECO-01](../02-regles-metier.md#rg-eco-01)) est par compte ; réinstaller l'application ou vider le navigateur Internet en donne un neuf. Une parade par appareil (identifiant de l'appareil, App Attest, Play Integrity) est partielle et impossible sur le Web.
5. **Deux supports, deux comptes.** Le navigateur qui commence sur le téléphone puis ouvre l'Application web aura deux comptes par défaut sans lien. Sans appairage (code ou QR code affiché sur l'un, saisi sur l'autre), le Web et le mobile ne partagent rien.
6. **Conversion avec une adresse déjà connue.** Le navigateur crée son compte complet avec une adresse qui a déjà un compte (créé sur un autre téléphone, ou par Google). Il faut alors fusionner deux comptes : bateaux, navigations (et leurs numéros, [RG-NAV-40](../02-regles-metier.md#rg-nav-40)), amis en double, quotas, deux abonnements possibles.
7. **L'ami « anonyme ».** Un ami qui reçoit « anonyme_48213 a démarré une navigation » ne sait pas qui c'est. Le nom saisi doit être affiché partout ; l'identifiant `anonyme_…` ne doit apparaître que dans l'application, l'espace administrateur et l'assistance.
8. **Confidentialité.** Avec un nom et un téléphone, le compte n'est pas anonyme au sens du RGPD : c'est un compte pseudonyme, soumis aux mêmes obligations. La politique de confidentialité doit le décrire, et la durée de conservation des comptes par défaut abandonnés doit être fixée.
9. **Comptes vides.** Chaque installation crée un compte sur le serveur, même si l'application n'est jamais utilisée, et chaque nouveau téléphone d'un navigateur qui a déjà un compte complet en crée un, abandonné dès qu'il se connecte. Il faut effacer sans bruit un compte par défaut resté vide (sans bateau, ni ami, ni navigation) quand on se connecte à un autre compte sur le même appareil, et purger les autres après une durée sans activité.
10. **Amis invités.** Un ami qui installe l'application en suivant une invitation reçoit lui aussi un compte par défaut : l'invitation doit pouvoir être acceptée par ce compte ([RG-PAR-12](../02-regles-metier.md#rg-par-12), [RG-PAR-14](../02-regles-metier.md#rg-par-14)), le lien d'invitation tenant lieu de preuve.
11. **Assistance.** Un navigateur qui a perdu son compte par défaut et écrit à l'équipe ne peut pas prouver qu'il en est le propriétaire : rien ne peut être restauré.

## 4. Impacts techniques

### 4.1 Identifiant

L'identifiant `anonyme_<numéro aléatoire>` ne doit **jamais** servir de preuve d'identité : un numéro court se devine, et quiconque le connaît (il est affiché, il peut figurer dans une capture d'écran envoyée à l'assistance) prendrait le compte. Proposition (non validée) :

- le serveur crée le compte à la demande de l'appareil et rend, comme pour une connexion, la paire de jetons d'accès et de renouvellement ([RG-CPT-12](../02-regles-metier.md#rg-cpt-12)) ; c'est le jeton de renouvellement, secret et long, qui prouve l'identité ;
- l'identifiant affiché `anonyme_<6 chiffres>` n'est qu'un libellé, unique, tiré par le serveur ;
- l'identifiant interne du compte reste l'UUID actuel : à la conversion, la ligne du compte est **complétée** (e-mail, mot de passe), pas recréée, et aucune donnée ne bouge.

### 4.2 Base de données

- `utilisateurs.email` est `NOT NULL UNIQUE` (`server/migrations.go`) : le rendre facultatif, l'index d'unicité sur `lower(email)` ignorant les valeurs vides ;
- `utilisateurs.nom` est `NOT NULL` : rempli avec le libellé `anonyme_…` tant que le nom n'est pas saisi, ou rendu facultatif ;
- nouvelles colonnes : `libelle` (unique), `converti_le`, `derniere_activite` (pour la purge) ;
- les requêtes qui supposent un e-mail (connexion par nom [RG-CPT-16](../02-regles-metier.md#rg-cpt-16), copies [RG-NOT-03](../02-regles-metier.md#rg-not-03), rattachement d'un ami par e-mail [RG-CTC-06](../02-regles-metier.md#rg-ctc-06), administration) doivent ignorer les comptes sans e-mail.

### 4.3 API

- `POST /api/v1/comptes/par-defaut` : crée le compte (avertissement bêta accepté, langue), rend les jetons et le libellé ; limité en nombre par adresse IP, avec preuve d'appareil sur mobile (App Attest, Play Integrity) et défi anti-robot sur le Web ;
- `POST /api/v1/compte/conversion` : ajoute e-mail et mot de passe, ou un jeton Google ou Apple ; envoie le lien de confirmation ([RG-CPT-09](../02-regles-metier.md#rg-cpt-09)) ; refuse ou propose la fusion si l'adresse existe (§3.2, point 6) ;
- `POST /api/v1/compte/appairage` et `…/appairage/{code}` si l'appairage mobile ↔ Web est retenu ;
- le contrôle « adresse confirmée » des démarrages et des invitations (`contacts.go`) devient « adresse confirmée, ou compte par défaut avec nom et téléphone » ;
- mise à jour de `docs/api/openapi.yaml` et de [08-architecture.md](../08-architecture.md) §4.

### 4.4 Application mobile

- premier lancement : avertissement bêta, puis compte créé d'office (il faut Internet ; hors connexion, l'application crée le compte au retour du réseau et le SOS par SMS reste possible sur Android, la liste d'amis étant locale) ; un lien discret « J'ai déjà un compte » mène à la connexion actuelle ;
- jetons gardés comme aujourd'hui ([RG-CPT-12](../02-regles-metier.md#rg-cpt-12)) ; sur iPhone, le trousseau (Keychain) survit à la désinstallation, ce qui permettrait de retrouver le compte après réinstallation ; sur Android, la sauvegarde automatique de Google peut restaurer les préférences, sans garantie ;
- rappel régulier « Créer un compte pour ne pas perdre vos navigations » (au premier envoi, après chaque navigation terminée ?) ;
- se connecter à un compte complet sur un téléphone qui porte un compte par défaut : aujourd'hui, effacement des copies locales ([RG-CPT-13](../02-regles-metier.md#rg-cpt-13)) ; à décider : fusion ou perte du compte par défaut, après avertissement.

### 4.5 Application web

- compte créé d'office à la première visite ? (beaucoup de visiteurs du site ne font que regarder : créer le compte seulement au premier geste utile, « Démarrer navigation », « Ajouter un ami », « SOS ») ; jeton de renouvellement dans un cookie persistant `HttpOnly`, la session d'un compte par défaut n'ayant pas de case « Rester connecté » ([RG-CPT-08](../02-regles-metier.md#rg-cpt-08)) ;
- fragilité du stockage (Safari, navigation privée, nettoyage) : avertissement visible en permanence ;
- défi anti-robot à la création (Cloudflare Turnstile, hCaptcha… : un service externe de plus, [08-architecture.md](../08-architecture.md) §3.6).

### 4.6 Serveur : abus et purge

- plafonds par compte par défaut : e-mails par jour, invitations, amis, destinataires distincts ;
- plafond global des créations de comptes par défaut par heure, alerte à l'administrateur au dépassement ;
- purge des comptes par défaut sans activité depuis une durée à fixer, avec ou sans navigation ;
- espace administrateur : filtre « sans mot de passe », libellé, téléphone, nombre d'e-mails envoyés, blocage.

### 4.7 Tests et documents touchés

- tests du serveur (création, conversion, fusion, plafonds, purge), de l'application (premier lancement, conversion, changement de compte) ;
- scénarios `TS-CPT-…` de [scenarios-fonctionnels.md](../tests/scenarios-fonctionnels.md) ;
- documents : [00-glossaire.md](../00-glossaire.md) (*Utilisateur* : « personne possédant un compte »), [01-cahier-des-charges.md](../01-cahier-des-charges.md), [02-regles-metier.md](../02-regles-metier.md) §1, §8, §11, §12, §14, [03-parcours-utilisateur.md](../03-parcours-utilisateur.md), [04-modele-economique.md](../04-modele-economique.md), politique de confidentialité, site de présentation (FAQ).

## 5. Garde-fous possibles pour les e-mails

| Option | Protège contre | Coût, inconvénients |
|---|---|---|
| A. Pas d'e-mail aux amis tant que le compte n'a pas de mot de passe ; seulement les SMS du téléphone Android et le lien public | Tout abus du serveur | iPhone et Web n'alertent personne (aucun SMS, [RG-IOS-02](../02-regles-metier.md#rg-ios-02)), sauf en partageant le lien à la main. |
| B. Téléphone vérifié par un code envoyé par SMS par le serveur | Faux numéros, robots | Prestataire SMS ([D-313](../07-decisions.md#d-313)), environ 0,05 € par code ; un numéro peut servir pour plusieurs comptes. |
| C. Plafonds stricts (par exemple 5 destinataires e-mail, 20 e-mails par jour) et défi anti-robot | Envois massifs | Un petit abus reste possible ; réglages à surveiller. |
| D. Les e-mails sont des invitations : l'ami doit cliquer une fois pour accepter de recevoir les e-mails de ce navigateur ; seul le SOS part sans accord | Spam répété | Un e-mail de début n'arrive pas tant que l'ami n'a pas accepté. |

Proposition (non validée) : C pour tous, plus A ou D selon la réponse du porteur du projet ; B seulement si le prestataire SMS de [D-313](../07-decisions.md#d-313) est mis en place pour une autre raison.

## 5 bis. Réponses du porteur du projet (2026-12-08)

| Question | Réponse | Remarque |
|---|---|---|
| Garde-fou des envois (§5, questions 5 et 7) | Compte sans mot de passe : 2 amis au plus ; 20 e-mails par jour envoyés par le serveur (les SMS partis de la carte SIM d'Android ne sont pas limités) ; créations de comptes sans mot de passe limitées par adresse IP et par jour | Pas de limite stricte d'un compte par IP : une même adresse est souvent partagée (Wi-Fi d'un port, opérateurs mobiles). Nombre de créations par IP et par jour à fixer (proposition : 5). |
| SOS (question 6) | Au plus 5 SOS envoyés par e-mail par jour | Compteur à part des 20 e-mails ; le SOS par SMS d'Android n'est pas limité. |
| Mobile et Web (question 11) | Mot de passe obligatoire pour retrouver le compte sur un second support | Pas d'appairage par code. |
| Adresse déjà prise (question 14) | Le navigateur choisit (fusion ou ancien compte seul), après validation par un lien envoyé à cette adresse | Le lien prouve qu'il possède le compte existant. |
| Quota (question 17) | Même quota que les autres comptes | Contournement par réinstallation accepté. |
| Application web (question 1) | Le compte par défaut existe aussi sur l'Application web | Avertissement sur l'effacement par le navigateur Internet. |
| Bateau (question 3) | Bateau créé d'office | Nom proposé : « Mon bateau », renommable ; il devient le bateau du téléphone ([RG-BAT-05](../02-regles-metier.md#rg-bat-05)). |
| Purge (question 19) | Compte sans mot de passe vide (sans ami ni navigation ; le bateau créé d'office ne compte pas) : supprimé après 30 jours ; les autres après 1 an sans activité | Prévenir avant ? Pas d'e-mail : par SMS au téléphone du profil, ou par notification push. |
| Abonnement (question 18) | Mot de passe exigé avant « S'abonner » | |
| Rappel (question 13) | Quand une limite est atteinte (3e ami, 21e e-mail du jour, 6e SOS par e-mail du jour) et bandeau permanent sur l'accueil et dans « Paramètres » | Jamais imposé, sauf pour un second support, pour l'abonnement et au-delà des limites. |
| Fonctions (question 2) | Tout, dans les limites ci-dessus | Journal, photos, notes vocales, exports, log de nav, paramètres. |
| Téléphone du navigateur (question 4) | Facultatif : seul le nom est obligatoire pour le premier envoi aux amis | Le téléphone est proposé (rappel par les amis, copie des SMS sur Android, [RG-SMS-08](../02-regles-metier.md#rg-sms-08)), sans être exigé. |
| Invitations (question 7) | Permises, dans la limite des 2 amis ; l'e-mail d'invitation compte dans les 20 e-mails par jour | |
| Code SMS (question 8) | Non | Pas de prestataire SMS pour cela ([D-313](../07-decisions.md#d-313)). |
| Nom vu par l'ami (question 9) | Le nom saisi seul | Comme pour un compte avec mot de passe. |
| Identifiant `anonyme_…` (question 10) | Montré dans « Paramètres » (« Mon compte ») seulement | Pour le citer à l'assistance ; jamais envoyé aux amis ; ne permet pas de se connecter. |
| Trousseau de l'iPhone (question 12) | Oui | Réinstaller l'application sur le même iPhone retrouve le compte. |
| Connexion à un compte existant sur un appareil qui a un compte par défaut (questions 15 et 23) | Compte par défaut vide : effacé sans question ; sinon, le navigateur choisit de le fusionner dans le compte existant ou de l'abandonner après avertissement | |
| Google ou Apple (question 16) | Permis pour protéger le compte, comme à la connexion | |
| Suivre et accepter une invitation (questions 20 et 24) | Oui aux deux : sans mot de passe, on peut suivre un ami dans l'application et accepter une invitation, le lien d'invitation servant de preuve | |
| Prévenir avant la purge (question 19) | Notification push, 30 jours puis 7 jours avant | Aucun avis pour un compte vide ([D-349](../07-decisions.md#d-349)). |
| Libellés (question 21) | « Protéger mon compte » ; au premier lancement, lien « Se connecter » | |
| Bandeau (question 22) | « Compte sans mot de passe : perdu si vous changez de téléphone. Protéger mon compte » | Sur l'accueil et dans « Paramètres ». |
| Application web (question 1, suite) | Compte créé au premier geste utile (« Démarrer navigation », « Ajouter un ami », SOS), avec défi anti-robot | Les simples visiteurs ne créent rien. |

## 6. Parcours proposé (non validé)

```mermaid
flowchart TD
    A[Premier lancement] --> B[Avertissement bêta accepté]
    B --> D[Compte par défaut créé d'office par le serveur<br/>libellé anonyme_123456]
    B -. « Se connecter » .-> L[Connexion : parcours actuel]
    D --> E[Accueil : SOS disponible]
    E --> F[« Démarrer navigation »]
    F --> G{Nom connu ?}
    G -- non --> H[Saisie du nom, téléphone facultatif]
    H --> I
    G -- oui --> I{Bateau ?}
    I -- non --> J[« Mon bateau » créé d'office]
    J --> K
    I -- oui --> K[Amis à alerter, démarrage]
    E -. bandeau permanent, limite atteinte,<br/>second support, abonnement .-> O[« Ajouter un mot de passe » :<br/>e-mail et mot de passe, ou Google, ou Apple]
    O --> P{Adresse déjà connue ?}
    P -- non --> Q[Compte complété, même identifiant, lien de confirmation]
    P -- oui --> R[Lien envoyé à l'adresse, puis choix :<br/>fusionner ou garder l'ancien compte seul]
```

## 7. Questions à trancher

Les réponses sont au §5 bis et dans [D-265](../07-decisions.md#d-265).

**Périmètre**

1. (répondu, §5 bis) Le compte par défaut est-il créé aussi sur l'Application web (où les robots et l'effacement du stockage sont les plus probables), et alors à la première visite ou au premier geste utile ?
2. (répondu, §5 bis) Que peut faire un compte par défaut : tout (navigations, journal, photos, notes vocales, export, amis, abonnement) ou une partie ?
3. (répondu, §5 bis) Pour démarrer une navigation, nom et téléphone obligatoires ; faut-il aussi une fiche bateau, ou un bateau créé d'office (« Mon bateau ») ?
4. (répondu, §5 bis) Le téléphone du navigateur est-il obligatoire même sur iPhone et sur le Web, où il ne sert qu'à l'afficher aux amis ?

**E-mails et SMS**

5. (répondu, §5 bis) Quel garde-fou pour les e-mails envoyés par le serveur (§5 : A, B, C, D, ou une combinaison) ?
6. (répondu, §5 bis) Le SOS par e-mail part-il toujours, quel que soit le garde-fou ?
7. (répondu, §5 bis) Les invitations (« Ajouter un ami » qui envoie un e-mail ou un SMS) sont-elles permises au compte par défaut ?
8. (répondu, §5 bis) Faut-il vérifier le téléphone par un code SMS (prestataire payant, [D-313](../07-decisions.md#d-313)) ?
9. (répondu, §5 bis) Quel nom l'ami voit-il dans les SMS et les e-mails : le nom saisi seul, ou le nom suivi d'une mention « (compte non vérifié) » ?

**Identifiant et supports**

10. (répondu, §5 bis) L'identifiant `anonyme_<numéro>` est-il montré au navigateur (et où), ou seulement interne ?
11. (répondu, §5 bis) Le même navigateur sur le téléphone et sur le Web : deux comptes séparés, ou appairage par un code ou un QR code ?
12. (répondu, §5 bis) Sur iPhone, garder le compte par défaut dans le trousseau pour le retrouver après une réinstallation ?

**Conversion**

13. (répondu, §5 bis) À quel moment proposer d'ajouter un mot de passe : jamais imposée, après la première navigation, après N navigations, au bout de N jours, à l'abonnement ?
14. (répondu, §5 bis) Si l'adresse choisie appartient déjà à un compte : fusion des deux comptes, refus (« Cette adresse a déjà un compte »), ou choix laissé au navigateur ?
15. (répondu, §5 bis) Se connecter à un compte complet sur un téléphone qui porte un compte par défaut : fusionner, ou perdre le compte par défaut après avertissement ?
16. (répondu, §5 bis) La conversion par Google ou Apple est-elle permise comme par e-mail ?

**Quota, abonnement, données**

17. (répondu, §5 bis) Le quota gratuit (24 h sur 7 jours) s'applique-t-il tel quel, ou un quota plus petit pour le compte par défaut ?
18. (répondu, §5 bis) Un compte par défaut peut-il s'abonner (15 € pour 10 ans), au risque de perdre l'abonnement avec le téléphone ?
19. (répondu, §5 bis) Au bout de combien de temps sans activité un compte par défaut est-il supprimé, et le navigateur est-il prévenu (il n'a pas d'e-mail : SMS ? notification ?) ?
20. (répondu, §5 bis) Le compte par défaut peut-il être ami d'un autre navigateur et suivre ses navigations dans l'application, ou seulement par le lien public ?

**Parcours et textes**

21. (répondu, §5 bis) Libellés : « Protéger mon compte », « Ajouter un mot de passe », « Créer mon accès » pour la conversion ; « J'ai déjà un compte » pour la connexion ?
22. (répondu, §5 bis) Quel avertissement afficher sur le risque de perte, et où (accueil, « Paramètres », pied de page) ?
23. (répondu, §5 bis) Un compte par défaut resté vide est-il effacé sans question quand on se connecte à un compte existant sur le même appareil ?
24. (répondu, §5 bis) L'ami qui installe l'application depuis une invitation accepte-t-il l'invitation avec son compte par défaut, sans mot de passe ?
