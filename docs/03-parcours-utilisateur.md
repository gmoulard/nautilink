# NautiLink — Parcours utilisateur

Ce document décrit les parcours pas à pas. Il applique les règles de [02-regles-metier.md](02-regles-metier.md) sans les redéfinir : en cas d'écart, les règles métier font foi.

## 1. Rejoindre NautiLink sur invitation

1. Le navigateur invite une personne par e-mail ou par téléphone et choisit le périmètre : cette navigation ou toutes ses navigations (RG-PAR-02, RG-PAR-03).
2. La personne reçoit l'invitation par e-mail (envoyé par le serveur) ou par SMS (envoyé par le téléphone du navigateur). Une invitation par téléphone lancée depuis le Web affiche le lien, que le navigateur transmet lui-même (RG-PAR-04).
3. Elle ouvre le lien et arrive sur l'Application web.
4. Elle se connecte ou crée son compte (e-mail, Google ou Apple) (RG-CPT-02) ; dans l'application mobile, elle peut aussi accepter avec son compte par défaut, sans mot de passe (RG-CPT-21).
5. Elle suit les navigations avec le périmètre choisi par le navigateur (RG-PAR-05).
6. Elle voit la navigation partagée sur son tableau de bord.

## 2. Créer son compte et son bateau

0. Sans rien saisir : au premier lancement de l'application mobile (ou au premier « Démarrer navigation », « Ajouter un ami » ou SOS sur l'Application web), après l'avertissement bêta, un compte par défaut et le bateau « Mon bateau » sont créés d'office ; le nom est demandé avant le premier envoi aux amis ; « Protéger mon compte » ajoute plus tard un mot de passe, Google ou Apple au même compte (RG-CPT-18 à RG-CPT-22). Un lien « Se connecter » mène au parcours ci-dessous.
1. L'utilisateur crée son compte sur le Web ou sur l'application mobile.
2. Il crée la fiche de son bateau (RG-BAT-01).
3. Il se connecte sur son téléphone (Android ou iPhone), qui devient le téléphone associé au bateau (RG-BAT-02).
4. Il renseigne ses contacts, sur le Web ou sur l'application mobile : chacun est un ami (D-176) : une invitation part, et il est alerté des messages et du SOS, sans case de rôle (RG-CTC-01, RG-CTC-04).
5. Il règle ses paramètres généraux (RG-PRM-01).

## 3. Navigateur sur l'application mobile

Le parcours est décrit pour Android. Sur iPhone, il est identique, avec des SMS préremplis que l'utilisateur envoie lui-même (§3.8).

### 3.1 Démarrer une navigation

1. Accueil → « Démarrer navigation ».
2. Choix du bateau, si le téléphone en sert plusieurs (RG-NAV-02).
3. Destination facultative, en texte ou sur une carte (RG-NAV-04).
4. Chef de bord prérempli (RG-NAV-35) ; « Amis alertés » avec leurs cases « E-mail » et « SMS » (RG-NAV-25).
5. Facultatif : « Paramètres » pour adapter les réglages à cette navigation (RG-NAV-06).
6. « Début de navigation » (RG-NAV-08) : position, envoi au serveur, SMS de début si prévu, positions automatiques activées.
7. L'écran de navigation en cours s'affiche.

### 3.2 Pendant la navigation

L'écran affiche le temps depuis le début, puis l'heure de la dernière position reçue par le serveur et celle de la prochaine position automatique : « Envois position hh:mm ok, prochain hh:mm » (RG-NAV-10).

**Envoyer une position** : « Position » → position acquise → SMS aux destinataires si prévu → envoi au serveur → résultat affiché, par exemple « Position envoyée » (RG-COM-03).

**Instruments** : « Instruments » → dernier instrument regardé (« Rose & courbes » la première fois) → flèches de la ligne du haut, glissement ou toucher (sur « Rose & courbes », toucher la rose ou les courbes les met en pleine page) pour passer à « Vitesse & cap », « Polaire en direct », « Carte », « Tangage & roulis », puis de nouveau « Rose & courbes » → sur les courbes et sur « Carte », glissement depuis le bord seulement ; sur les courbes, glisser et pincer pour régler la durée et l'échelle, double toucher pour la vue de départ, « Direct » → flèche retour (RG-NAV-73 à RG-NAV-75).

**Tangage et roulis** : « Instruments », jusqu'à « Tangage & roulis » → horizon artificiel qui suit les mouvements du téléphone à plat, roulis (gîte) et tangage en degrés avec leur sens, courbe des 2 dernières minutes et gîte maximale récente ; sans capteur, « Capteur de mouvement indisponible sur cet appareil. » → bouton du mode nuit si besoin → flèche retour (RG-NAV-80).

**Vitesse et route** : « Instruments », jusqu'à « Vitesse & cap » → vitesse sur son graphe et route en degrés au centre d'une boussole, en direct → toucher l'une ou l'autre pour la voir en pleine page, toucher de nouveau pour revenir → bouton du mode nuit si besoin (RG-NAV-46) → flèche retour (RG-NAV-44) ; de même, chiffres seuls, sur la page d'une navigation en cours de l'Application web ([D-334](07-decisions.md#d-334)).

**Note écrite** : « Note » → saisie → validation → journal, serveur, SMS si prévu.

**Incident ou avarie** : bouton rouge « PAN - Incident », à côté de « SOS - Mayday » → saisie (texte prérempli, photo ou note vocale facultative) → validation → journal, serveur, SMS et e-mail aux amis (RG-JRN-11).

**Photo** : « Photo » → prise ou sélection → validation → serveur et journal ; SMS avec le lien, sans MMS (RG-SMS-05).

**Note vocale** : « Vocal » → enregistrement de la voix → réécoute possible → validation → l'enregistrement part au serveur et au journal ; le SMS éventuel donne un lien pour l'écouter (RG-JRN-04, RG-SMS-06).

### 3.3 Déclencher un SOS

1. Bouton rouge « SOS - Mayday », sur l'écran de navigation ou sur l'écran d'accueil (RG-SOS-01, RG-SOS-15).
2. Boîte de confirmation « Envoyer un SOS - Mayday ? » (RG-SOS-02).
3. Confirmation.
4. Position acquise (RG-SOS-09 à RG-SOS-11).
5. SMS SOS aux amis, même sans Internet (RG-SOS-05, RG-SOS-07, RG-SOS-08).
6. Alerte envoyée au serveur, qui prévient les amis par e-mail (RG-SOS-06).
7. Événement ajouté au journal.
8. Résultat affiché pour chaque circuit et chaque contact (RG-SOS-12).
9. Écran « Que faire maintenant » : conduite à tenir, jusqu'à ce que le navigateur le ferme (RG-SOS-24).

### 3.4 Terminer la navigation

1. « Terminer la navigation ».
2. Confirmation.
3. SMS de fin si prévu.
4. Envoi des informations de fin au serveur ; clôture côté serveur, même si un SMS échoue (RG-NAV-13, RG-NAV-14).
5. Message d'envoi, puis récapitulatif de la navigation dans l'application (fiche, durée, distance, carte, journal de bord), sans ouvrir l'Application web ; sans Internet, avec les données du téléphone (RG-NAV-13).
6. « Retour à l'accueil » ramène à l'accueil. La navigation terminée reste consultable sur le Web.

Variante : après 2 heures sans éloignement de plus de 10 mètres, l'application, mobile ou Application web, propose « Terminer la navigation » ou « Continuer » ; si « Terminer la navigation », elle demande d'abord « À quelle heure la navigation s'est-elle réellement terminée ? » (RG-NAV-24, [D-454](07-decisions.md#d-454)).

### 3.5 Quota épuisé pendant la navigation

Sans objet : la navigation est sans limite de temps (RG-ECO-13, [D-367](07-decisions.md#d-367)).

### 3.6 Reprendre une navigation

Accueil → « Reprendre la dernière navigation » → écran de la navigation en cours (RG-NAV-12). Après fermeture forcée ou redémarrage du téléphone : [D-51](07-decisions.md#d-51) ; sur iPhone, la même reprise est visée ([D-455](07-decisions.md#d-455), [D-21dec26-12:33-725](07-decisions.md#d-21dec26-12:33-725)).

### 3.7 Consulter ses navigations

Accueil → « Log de nav » → liste du serveur → sélection → écran de détail de la navigation, en lecture seule, dans l'application → « Modification » → écran « Modification » ([RG-NAV-41](02-regles-metier.md#rg-nav-41)).

### 3.8 Sur iPhone

1. Au démarrage, un avertissement rappelle que les SMS ne partent pas tout seuls, SOS compris, et liste les amis sans e-mail (RG-IOS-04).
2. Quand un SMS est prévu, la fenêtre de message d'iOS s'ouvre préremplie et l'utilisateur appuie sur « Envoyer » ; ni MMS ni copie au navigateur (RG-IOS-02).
3. SOS : confirmation, SMS SOS prérempli, alerte au serveur, e-mails et notifications push aux amis ; sans Internet, l'application dit que l'alerte au serveur n'est pas partie et l'envoie dès le retour de la connexion (RG-IOS-03).

## 4. Ami sur le Web

### 4.1 Suivre une navigation en cours

Depuis son tableau de bord (sur l'application mobile : « Log de nav », sous « Mes amis en mer », [D-234](07-decisions.md#d-234), [D-249](07-decisions.md#d-249)), l'ami ouvre la navigation et voit la dernière position, les positions successives, le tracé, les dates et heures, les notes, les photos, les notes vocales, les événements et les alertes SOS (RG-PAR-07). La page se met à jour à mesure que les positions arrivent. Il peut aussi consulter la fiche du bateau, la liste « Amis », et exporter la navigation en PDF (RG-PAR-08). Le suivi est gratuit et sans limite (RG-ECO-08).

### 4.2 Suivre depuis un iPhone

L'ami qui a l'application iPhone voit les mêmes informations que sur le Web, carte comprise, et reçoit une notification push à chaque alerte SOS (RG-IOS-05, RG-IOS-06).

### 4.3 Consulter une navigation terminée

L'ami consulte le journal tant qu'il a l'accès (RG-PAR-06).

## 5. Navigateur sur le Web

### 5.1 Gérer ses contacts

Depuis le Web ou l'application mobile, le navigateur peut :

1. voir sa liste de contacts, avec pour chacun le périmètre (RG-CTC-01) ;
2. inviter une personne par e-mail ou téléphone (RG-PAR-03) ;
3. changer le périmètre d'un ami (RG-PAR-02) ;
4. retirer l'accès d'un ami à une navigation, ou de toutes ses navigations (RG-PAR-06) ;
5. ajouter ou retirer le numéro d'un ami, qui décide des SMS (RG-CTC-05).

### 5.2 Compléter le journal

Après la navigation : ajouter textes, photos, notes vocales, informations ; modifier ou supprimer notes, photos et notes vocales ; les positions, le début, la fin et les SOS ne se modifient pas (RG-JRN-05 à RG-JRN-07).

### 5.3 Supprimer et restaurer une navigation

Page de la navigation → « Modification » (RG-WEB-12) → « Supprimer la navigation » → confirmation → corbeille ; restauration possible pendant 30 jours depuis la corbeille (RG-NAV-20).

### 5.4 Configurer

Paramètres généraux (interrupteur SMS, préférences par type), sur le Web ou l'application mobile, synchronisés (RG-PRM-01, RG-SMS-02). Nom, téléphone, « Recevoir les SMS », langue, lien public, e-mail du début et notifications : dans « Mon compte », sur le Web comme sur l'application mobile (RG-CPT-15).

### 5.5 Offre et abonnement

Le navigateur voit ce qui est gratuit, ce que donne l'abonnement et l'état de l'abonnement (RG-ECO-09). Il peut s'abonner sur le Web, sur Android (Google Play) ou sur iPhone (App Store) (RG-ECO-07).

### 5.6 Supprimer son compte

Application mobile : « Paramètres » ou « Assistance » → « Supprimer mon compte » ([D-252](07-decisions.md#d-252)) ; Application web : « Mon compte » → « Supprimer mon compte ». L'écran dit ce qui sera supprimé, que l'abonnement est perdu sans remboursement et que les sauvegardes s'en vident sous 30 jours ; l'utilisateur coche la case puis saisit son mot de passe (compte sans mot de passe : « Confirmer avec Google » ou « Confirmer avec Apple »). Le compte et toutes ses données sont supprimés tout de suite ; un e-mail le confirme ; l'application revient à l'écran de connexion, données du téléphone effacées (RG-CPT-14).

## 6. Points restant à concevoir

Maquettes, autorisations Android et iPhone, reprise après perte de réseau ou redémarrage, erreurs d'envoi, hors connexion, accessibilité : voir [06-questions-ouvertes.md](06-questions-ouvertes.md).
