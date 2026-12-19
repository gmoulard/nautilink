# Bancs d'essai de charge du serveur

Note technique : mesures de la tenue du serveur en production, scénario par scénario, avec la méthode pour les rejouer. Les scénarios sont nommés `NAV_TYPE<n>` ; chaque campagne ajoute une ligne datée dans la section « Résultats » et ne modifie pas les anciennes.

## Machine mesurée

Serveur de production : machine virtuelle Oracle Cloud (Ampere A1, ARM), installée avec `server/compose.oracle.yaml` ([D-362](../07-decisions.md#d-362)).

| Élément | Valeur relevée le 2026-12-18 |
|---------|------------------------------|
| Processeur | 1 cœur ARM (aarch64), partagé par Caddy, le serveur et PostgreSQL |
| Mémoire | 5,8 Go (5 Go disponibles au repos) |
| Conteneur du serveur | limite de 256 Mo (28 Mo utilisés au repos) |
| PostgreSQL 16 | limite de 2,5 Go, `shared_buffers` 1,5 Go |
| Connexions à la base | 4 au plus : réglage par défaut de `pgxpool` (`server/base.go`), qui suit le nombre de cœurs |
| Charge au repos | 0,1 |

## Méthode

- Outil : [k6](https://grafana.com/docs/k6/), lancé par Docker sur un poste extérieur ; les requêtes passent par Internet, HTTPS et Caddy, comme celles des téléphones.
- Scripts et photos d'essai : `outils/bench/` (un script par scénario, photos JPEG d'environ 1 Mo, `photo1.jpg` à `photo3.jpg`).
- Durée de chaque étape : métriques `etape_<nom>` du résumé de k6, temps du réseau compris.
- Les comptes d'essai sont des comptes par défaut (sans e-mail, [RG-CPT-18](../02-regles-metier.md#rg-cpt-18)) nommés `Banc NAV_TYPE<n> …`, supprimés à la fin de chaque parcours : aucun e-mail n'est envoyé, rien ne reste dans la base.

Lancement, depuis `outils/bench/` :

```bash
docker run --rm -v "$PWD:/bench" -w /bench grafana/k6 run nav_type1.js
# Autre serveur, plusieurs navigateurs en parallèle :
docker run --rm -v "$PWD:/bench" -w /bench -e CIBLE=https://<serveur>/nautilink/api -e VUS=10 -e ITERATIONS=10 grafana/k6 run nav_type1.js
```

!!! warning "Limite de création des comptes"
    Le serveur accepte au plus 5 comptes par défaut par adresse IP et par jour (429 `trop_de_comptes`). Par Internet, un poste ne peut donc pas lancer plus de 5 parcours par jour.

Plusieurs navigateurs : tunnel SSH vers le conteneur du serveur (sans Caddy), et `XFF=1`, qui donne à chaque navigateur simulé sa propre adresse d'origine (`X-Forwarded-For`, lue par `adresseClient` de `server/securite.go`). k6 reste sur le poste ; la machine ne fait que servir. Relevé de la machine pendant l'essai : `docker stats` par SSH.

```bash
docker inspect -f "{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}" nautilink-nautilink-1   # sur la machine
ssh -f -N -L 127.0.0.1:18080:<adresse du conteneur>:8080 ubuntu@<machine>                        # sur le poste
docker run --rm -v "$PWD:/bench" -w /bench -e CIBLE=http://host.docker.internal:18080/nautilink/api -e XFF=1 -e VUS=10 -e ITERATIONS=10 grafana/k6 run nav_type1.js
```

Sans Caddy, les durées ne comptent ni le HTTPS ni le proxy ; le tunnel passe par la liaison montante du poste, qui borne l'envoi des photos.

Arrivées par vagues : `VAGUES`, `PAR_VAGUE` et `INTERVALLE` (secondes) lancent `PAR_VAGUE` navigateurs toutes les `INTERVALLE` secondes, `VAGUES` fois ; `PHOTOS=0` fait le parcours sans photo ; `XFF_RESEAU` (deuxième octet des adresses `10.x.y.z`) sépare les essais lancés en même temps ou le même jour. Exemple, deux essais simultanés :

```bash
docker run --rm -v "$PWD:/bench" -w /bench -e CIBLE=http://host.docker.internal:18080/nautilink/api -e XFF=1 -e XFF_RESEAU=101 -e VAGUES=12 -e PAR_VAGUE=10 -e INTERVALLE=10 grafana/k6 run nav_type1.js &
docker run --rm -v "$PWD:/bench" -w /bench -e CIBLE=http://host.docker.internal:18080/nautilink/api -e XFF=1 -e XFF_RESEAU=102 -e VAGUES=12 -e PAR_VAGUE=100 -e INTERVALLE=10 -e PHOTOS=0 grafana/k6 run nav_type1.js &
```

Plusieurs tunnels : `CIBLES`, adresses séparées par des virgules (une par tunnel, ports différents sur le poste), réparties entre les navigateurs (parcours n vers la n % nombre-ième). `DISPERSER=1` : chaque navigateur navigue à un endroit et dans une direction qui lui sont propres, dans sept zones de mer des côtes de France (golfe du Lion, Provence, ouest de la Corse, golfe de Gascogne, Bretagne sud, Manche ouest, baie de Seine) ; sinon, tous au large de Toulon.

```bash
for p in 18081 18082 18083 18084 18085; do ssh -f -N -L 127.0.0.1:$p:<adresse du conteneur>:8080 ubuntu@<machine>; done
docker run --rm -v "$PWD:/bench" -w /bench -e CIBLES=http://host.docker.internal:18081/nautilink/api,…,http://host.docker.internal:18085/nautilink/api -e XFF=1 -e XFF_RESEAU=103 -e DISPERSER=1 -e VAGUES=12 -e PAR_VAGUE=10 -e INTERVALLE=10 grafana/k6 run nav_type1.js
```

!!! warning "Limite du tunnel SSH"
    Le tunnel ne porte qu'environ 1 000 connexions ouvertes (une par navigateur simulé, gardée ouverte par k6 jusqu'à la fin de l'essai) : au-delà, les nouvelles connexions sont refusées (`EOF` dans k6, HTTP 0), sans que le serveur les voie.

## Scénarios

### NAV_TYPE1 : un navigateur, du compte à sa suppression

Script `outils/bench/nav_type1.js`. Un navigateur :

1. lit la version de l'avertissement (`GET /v1/avertissement`) et crée un compte par défaut (`POST /v1/comptes/par-defaut`) ;
2. donne un nom au compte (`PATCH /v1/compte`), enregistre son téléphone (`PUT /v1/appareils/{id}`) et l'associe à « Mon bateau » (`GET /v1/bateaux`, `PUT /v1/bateaux/{id}/telephone`) ;
3. démarre une navigation de 30 minutes au large de Toulon (`PUT /v1/navigations/{id}`), envoie 5 positions automatiques espacées de 5 minutes et 3 photos (événement puis fichier d'environ 1 Mo, `PUT /v1/fichiers/{id}`), puis la termine (`PUT /v1/navigations/{id}/fin`) ;
4. demande le PDF de la navigation (`GET /v1/navigations/{id}/pdf`) ;
5. supprime son compte (`POST /v1/compte/suppression`, corps vide, [D-412](../07-decisions.md#d-412)).

Soit 21 requêtes et environ 3,1 Mo envoyés.

## Résultats

### 2026-12-18 — NAV_TYPE1, 1 navigateur, serveur 0.2.157

Production, poste en France, 1 parcours : 21 requêtes, 22 vérifications réussies, aucune erreur.

| Étape | Durée |
|-------|-------|
| Version de l'avertissement | 20 ms |
| Création du compte par défaut | 33 ms |
| Nom du compte | 26 ms |
| Enregistrement du téléphone | 24 ms |
| Liste des bateaux | 20 ms |
| Association du téléphone au bateau | 25 ms |
| Démarrage de la navigation | 54 ms |
| Position automatique (5 envois) | 29 ms en moyenne (24 à 41 ms) |
| Événement de photo (3 envois) | 30 ms en moyenne |
| Fichier de photo de 1 Mo (3 envois) | 348 ms en moyenne (249 à 411 ms), surtout le transfert |
| Fin de la navigation | 95 ms |
| **PDF de la navigation (3 photos)** | **3,54 s** |
| Suppression du compte | 35 ms |
| **Parcours complet** | **5,28 s** |

Constats :

- Les requêtes ordinaires (compte, positions, événements, fin) répondent en 20 à 100 ms, réseau compris : marge très large.
- Le PDF est l'étape la plus longue (3,5 s). L'essai à 10 navigateurs ci-dessous montre que ce n'est pas du calcul : le serveur attend surtout les dalles d'OpenStreetMap et d'OpenSeaMap du fond de carte (`server/dalles.go`, 4 téléchargements à la fois, dalles gardées 7 jours en mémoire).

### 2026-12-18 — NAV_TYPE1, 10 navigateurs en parallèle, serveur 0.2.157

Production, par tunnel SSH avec `XFF=1` (voir « Méthode »), 10 parcours lancés en même temps : 210 requêtes, 220 vérifications réussies, aucune erreur ; 10 comptes créés puis supprimés.

| Étape | Moyenne | Médiane | p95 | Max |
|-------|---------|---------|-----|-----|
| Version de l'avertissement | 99 ms | 89 ms | 129 ms | 153 ms |
| Création du compte par défaut | 91 ms | 92 ms | 114 ms | 115 ms |
| Nom du compte | 40 ms | 37 ms | 57 ms | 58 ms |
| Enregistrement du téléphone | 66 ms | 62 ms | 84 ms | 84 ms |
| Liste des bateaux | 28 ms | 25 ms | 47 ms | 62 ms |
| Association du téléphone au bateau | 53 ms | 51 ms | 59 ms | 59 ms |
| Démarrage de la navigation | 204 ms | 198 ms | 233 ms | 239 ms |
| Position automatique (50 envois) | 189 ms | 67 ms | 632 ms | 1,19 s |
| Événement de photo (30 envois) | 145 ms | 88 ms | 378 ms | 716 ms |
| Fichier de photo de 1 Mo (30 envois) | 2,52 s | 2,90 s | 3,30 s | 3,32 s |
| Fin de la navigation | 243 ms | 251 ms | 485 ms | 645 ms |
| **PDF de la navigation (3 photos)** | **4,55 s** | **4,80 s** | **4,90 s** | **4,95 s** |
| Suppression du compte | 172 ms | 70 ms | 397 ms | 409 ms |
| **Parcours complet** | **14,5 s** | 14,8 s | 14,8 s | 14,8 s |

Débit : 14 requêtes par seconde, 2,1 Mo/s reçus et autant envoyés (30 Mo de photos en 15 s).

Machine pendant l'essai (relevés toutes les 3 s) : serveur à 25 % d'un cœur au plus, 73 Mo de mémoire sur 256 ; PostgreSQL à 40 % au plus, 158 Mo ; charge moyenne de 0,2. La machine n'a pas été saturée.

Constats :

- **10 PDF demandés presque en même temps** sont tous rendus en moins de 5 s, sans que le processeur dépasse 25 % : la production du PDF attend les dalles du fond de carte, pas le calcul. Les 10 navigations étant au même endroit, les dalles déjà téléchargées servent aux suivantes ; des navigations dispersées demanderaient plus de dalles.
- **Photos** : 2,5 s en moyenne pour 1 Mo, bornées par la liaison montante du poste d'essai (2,1 Mo/s pour 10 envois simultanés), pas par le serveur.
- **Positions, événements, fin** : la médiane reste sous 100 ms ; les pointes (jusqu'à 1,2 s) tombent pendant l'envoi simultané des photos, qui occupe la liaison.
- À 10 navigateurs simultanés, aucune étape n'approche d'une limite de la machine : il faut monter bien plus haut (50, 100, puis davantage) pour trouver le premier point de saturation.

### 2026-12-18 — NAV_TYPE1 par vagues, 120 navigateurs avec photos et 1 200 sans photo, serveur 0.2.157

Production, par tunnel SSH avec `XFF=1`, deux essais lancés en même temps pendant 120 s :

- **A** : 10 navigateurs avec photos toutes les 10 s (12 vagues, 120 parcours) ;
- **B** : 100 navigateurs sans photo toutes les 10 s (12 vagues, 1 200 parcours).

Vagues 1 à 9 (990 parcours) : toutes réussies. Vagues 10 à 12 : 303 parcours refusés dès leur première requête par le tunnel SSH (voir « Méthode »), pas par le serveur. Bilan : 1 017 parcours complets sur 1 320, 16 098 requêtes (environ 136 par seconde), aucune erreur du serveur ; tous les comptes créés ont été supprimés.

| Étape | A (avec photos) : médiane | A : p95 | B (sans photo) : médiane | B : p95 |
|-------|------|-----|------|-----|
| Version de l'avertissement | 1,63 s | 5,07 s | 977 ms | 3,17 s |
| Création du compte par défaut | 1,01 s | 2,39 s | 1,09 s | 2,57 s |
| Nom du compte | 926 ms | 2,88 s | 980 ms | 3,14 s |
| Enregistrement du téléphone | 712 ms | 1,07 s | 966 ms | 1,39 s |
| Liste des bateaux | 309 ms | 539 ms | 269 ms | 599 ms |
| Association du téléphone au bateau | 782 ms | 1,74 s | 647 ms | 1,71 s |
| Démarrage de la navigation | 3,44 s | 7,91 s | 3,32 s | 7,97 s |
| Position automatique | 979 ms | 2,92 s | 794 ms | 3,18 s |
| Événement de photo | 1,31 s | 3,73 s | — | — |
| Fichier de photo de 1 Mo | 2,76 s | 3,99 s | — | — |
| Fin de la navigation | 2,67 s | 5,73 s | 2,79 s | 6,99 s |
| **PDF de la navigation** | **4,37 s** | **12,45 s** | **4,40 s** | **7,74 s** |
| Suppression du compte | 657 ms | 1,35 s | 984 ms | 2,15 s |
| **Parcours complet** | **30,6 s** | 56,7 s | **18,2 s** | 37,6 s |

Jusqu'à 450 navigateurs en cours en même temps (A : 50, B : 400).

Machine pendant l'essai (relevés toutes les 4 s) : charge moyenne montée de 0,1 à 3,7 ; serveur entre 20 et 55 % du cœur, 169 Mo de mémoire au plus sur 256 ; PostgreSQL entre 25 et 69 %, 311 Mo. Avec Caddy, sshd (le tunnel) et le système, **le cœur unique est saturé** à partir d'environ 100 parcours en cours.

Constats :

- **Premier point de saturation : le processeur.** Les requêtes ordinaires passent de 25 ms (1 navigateur) à environ 1 s en médiane et 3 s au p95 : elles attendent leur tour, sans erreur. Le démarrage et la fin de navigation (3 à 8 s) sont les plus touchés : ce sont les requêtes qui écrivent le plus dans la base (4 connexions au plus).
- **Mémoire** : 169 Mo sur 256 pour le serveur au plus fort de l'essai, PDF compris ; marge correcte, mais à surveiller si les PDF se multiplient.
- **PDF** : médiane de 4,4 s, comme à 10 navigateurs (dalles déjà en mémoire, toutes les navigations au même endroit) ; le p95 monte à 12 s quand les photos se mêlent au calcul.
- **Erreur de fond relevée** : une tâche de fond a voulu écrire un événement pour une navigation déjà supprimée avec son compte (`evenements_navigation_id_fkey`, 16:45:08) ; sans effet pour l'utilisateur, mais la tâche devrait ignorer une navigation disparue.
- Pour dépasser 1 000 navigateurs, il faut lancer k6 depuis une autre machine dans le même réseau, ou plusieurs tunnels, et non un seul tunnel SSH.

### 2026-12-18 — NAV_TYPE1 par vagues, 120 navigateurs avec photos et 1 200 sans photo, 5 tunnels, positions dispersées, serveur 0.2.158

Même essai que le précédent (A : 10 navigateurs avec photos toutes les 10 s ; B : 100 sans photo toutes les 10 s ; 12 vagues, lancés en même temps), avec trois différences : 5 tunnels SSH (`CIBLES`, environ 264 navigateurs chacun), une position et une direction propres à chaque navigateur (`DISPERSER=1`), et le serveur 0.2.158, qui plafonne les téléchargements de dalles ([D-424](../07-decisions.md#d-424)). Durée : 2 min 52 s.

Bilan : 1 255 parcours complets sur 1 320 (A : 110 sur 120 ; B : 1 145 sur 1 200), 19 550 requêtes (environ 115 par seconde), aucune erreur du serveur ; tous les comptes créés ont été supprimés. Les 65 parcours manqués ont attendu 60 s leur première requête (`avertissement`, délai de k6 dépassé, HTTP 0) pendant les dernières vagues, répartis sur les 5 tunnels ; le serveur était alors au repos (0 % du processeur à partir de 17:29:22 UTC) : ces requêtes ne lui sont jamais parvenues (tunnels ou Docker Desktop du poste), elles ne mesurent pas le serveur.

| Étape | A (avec photos) : médiane | A : p95 | B (sans photo) : médiane | B : p95 |
|-------|------|-----|------|-----|
| Version de l'avertissement | 95 ms | 60 s (délai dépassé) | 75 ms | 309 ms |
| Création du compte par défaut | 763 ms | 1,78 s | 829 ms | 1,85 s |
| Nom du compte | 944 ms | 2,31 s | 943 ms | 2,14 s |
| Enregistrement du téléphone | 865 ms | 3,11 s | 1,05 s | 3,13 s |
| Liste des bateaux | 314 ms | 964 ms | 319 ms | 1,22 s |
| Association du téléphone au bateau | 710 ms | 4,40 s | 696 ms | 4,22 s |
| Démarrage de la navigation | 3,78 s | 8,65 s | 3,78 s | 8,66 s |
| Position automatique | 1,17 s | 3,02 s | 1,17 s | 2,98 s |
| Événement de photo | 1,63 s | 3,86 s | — | — |
| Fichier de photo de 1 Mo | 1,55 s | 3,07 s | — | — |
| Fin de la navigation | 3,44 s | 8,16 s | 3,78 s | 10,67 s |
| **PDF de la navigation** | **5,20 s** | **9,97 s** | **5,57 s** | **9,65 s** |
| Suppression du compte | 595 ms | 2,24 s | 929 ms | 2,66 s |
| **Parcours complet** | **40,2 s** | 60 s | **28,3 s** | 46,1 s |

Machine pendant l'essai (relevés toutes les 6 s environ) : charge moyenne montée de 0,2 à 4,9 ; serveur entre 15 et 54 % du cœur, 213 Mo de mémoire au plus sur 256 ; PostgreSQL entre 25 et 68 %, 319 Mo.

Dalles du fond de carte (D-424) : 360 dalles gardées en base à la fin de l'essai (180 d'OpenStreetMap, 180 d'OpenSeaMap, 637 Ko), soit le plafond de 60 téléchargements par minute et par serveur de dalles pendant 3 minutes. Les autres dalles demandées par les 1 255 PDF, à des endroits tous différents, n'ont pas été téléchargées : ces PDF ont eu un fond incomplet ou uni.

Constats :

- **Le processeur reste le premier point de saturation**, comme à l'essai précédent : mêmes durées des requêtes ordinaires (environ 1 s en médiane, 3 s au p95), démarrage et fin de navigation toujours les plus lents (3,8 s en médiane, 8 à 11 s au p95).
- **5 tunnels** : plus de refus en masse (303 parcours refusés avec un seul tunnel, 65 délais dépassés ici), mais le poste d'essai reste une limite ; au-delà, lancer k6 depuis une machine du même réseau.
- **PDF avec des positions dispersées** : médiane de 5,2 à 5,6 s (4,4 s quand toutes les navigations étaient au même endroit), p95 sous 10 s ; le plafond de D-424 borne les téléchargements de dalles, donc la durée du PDF ne grandit pas avec le nombre d'endroits différents, mais les PDF n'ont plus tous leur fond de carte quand ils sont aussi nombreux.
- **Mémoire du serveur** : 213 Mo sur 256 au plus fort (169 Mo à l'essai précédent) : marge réduite, à surveiller.
- **Erreur de fond toujours présente** : écriture d'un événement pour une navigation déjà supprimée avec son compte (`evenements_navigation_id_fkey`, 17:29:02 UTC).

### 2026-12-18 — NAV_TYPE1 à débit constant, 100 navigateurs sans photo toutes les 2 s pendant 400 s, rade de Toulon, 25 tunnels, serveur 0.2.158

Demande : 200 vagues de 100 navigateurs sans photo toutes les 2 s (20 000 parcours), tous dans la rade de Toulon, par 25 tunnels SSH. Pour ne pas créer 20 000 navigateurs simulés à la fois sur le poste, k6 garde le même rythme en réutilisant les navigateurs simulés qui ont fini (`DEBIT=100 PERIODE=2s DUREE=400s MAX_VUS=3000`, exécuteur `constant-arrival-rate`), `DISPERSER=rade` (position et direction propres à chaque navigateur, dans la rade), `XFF_RESEAU=111`. Environ 5 fois la charge qui saturait le processeur aux essais précédents ; lancé en production, service dégradé accepté.

Bilan : **le serveur ne tient pas**. 12 007 parcours lancés sur 20 000 (7 993 non lancés : les 3 000 navigateurs simulés attendaient tous le serveur) ; **371 parcours complets** ; 101 135 requêtes (195 par seconde), 11,5 % en échec.

| Étape | Réussies | Médiane | p95 |
|-------|----------|---------|-----|
| Version de l'avertissement | 98 % | 115 ms | 145 ms |
| Création du compte par défaut | 98 % | 5,49 s | 10,98 s |
| Nom du compte | 96 % | 7,92 s | 13,43 s |
| Enregistrement du téléphone | 94 % | 11,25 s | 15,87 s |
| Liste des bateaux | 97 % | 3,72 s | 5,43 s |
| Association du téléphone au bateau | 92 % | 9,42 s | 13,24 s |
| Démarrage de la navigation | 55 % | 38,54 s | 59,79 s |
| Position automatique | 85 % | 11,26 s | 17,43 s |
| Fin de la navigation | 26 % | 30,31 s | 55,48 s |
| PDF de la navigation | 66 % | 5,83 s | 52,74 s |
| Suppression du compte | 94 % | 2,27 s | 9,55 s |

Machine pendant l'essai (relevés toutes les 2 à 4 s) : charge moyenne jusqu'à 9,5 sur un cœur ; serveur à 250 Mo de mémoire sur 256 ; PostgreSQL entre 34 et 64 %, 341 Mo au plus.

Constats :

- **Premier point de rupture : la mémoire du serveur.** Le conteneur a été arrêté 4 fois par le noyau, faute de mémoire (limite de 256 Mo ; arrêt de 17:54:04 UTC relevé dans `dmesg` : 251 Mo résidents), puis relancé par Docker ; chaque arrêt coupe toutes les connexions en cours (`EOF` dans k6, l'essentiel des 11 636 échecs). Le processeur était saturé aussi, mais c'est la mémoire qui fait tomber le service.
- **Processeur** : les requêtes ordinaires passent de 1 s (essais précédents) à 4 à 11 s en médiane ; démarrage et fin de navigation, les plus lourds en écriture, dépassent le délai de 60 s de k6. 476 requêtes abandonnées par k6 pendant leur traitement (`erreur interne : context canceled` dans le journal du serveur).
- **Tunnels** : 25 tunnels, 120 navigateurs simulés au plus chacun ; aucune perte due aux tunnels.
- **Nettoyage** : les parcours interrompus n'ont pas supprimé leur compte ; 11 410 comptes d'essai (10 915 « Banc NAV_TYPE1 111-… » et 495 sans nom, créés pendant l'essai) et leurs 8 246 navigations ont été supprimés de la base après l'essai.
- **À retenir** : avant de chercher plus de débit, relever la limite de mémoire du conteneur (256 Mo) et passer la machine à plusieurs cœurs ; un serveur arrêté faute de mémoire coupe aussi les vrais navigateurs en cours.

## Pistes d'optimisation pour résister à une forte montée en charge

Propositions **décidées le 2026-12-19** ([D-454](../07-decisions.md#d-454), [RG-DON-05](../02-regles-metier.md#rg-don-05)), en actions du TODO pour les points 1 et 2 : LOT-69, TODO-4.84 à TODO-4.88, TODO-5.121, TODO-6.98, tirées de l'essai à débit constant ci-dessus et du code du serveur 0.2.158. But : sous une charge trop forte, **les utilisateurs attendent ou sont priés de réessayer, le serveur ne tombe pas**. Aujourd'hui, rien ne limite le travail accepté : `server/main.go` crée le serveur HTTP avec le seul `ReadHeaderTimeout`, chaque requête reçue est traitée tout de suite, et la mémoire grimpe jusqu'à l'arrêt du conteneur par le noyau (256 Mo, `mem_limit` de `server/compose.oracle.yaml`).

### 1. Faire attendre au lieu de planter (serveur)

- **File d'attente à l'entrée** : intergiciel qui borne le nombre de requêtes traitées en même temps (par exemple 32 sur un cœur), fait attendre les suivantes dans une file bornée (par exemple 500 places, 20 s au plus), puis répond `503 Service Unavailable` avec `Retry-After` (par exemple 30 s) quand la file est pleine ou l'attente trop longue. La mémoire reste bornée et chaque refus est rapide et propre, au lieu d'un arrêt qui coupe tout le monde.
- **Priorités** : une file par classe, servie dans cet ordre : 1) SOS, alertes et positions (`/v1/alertes-sos`, événements d'une navigation en cours), cœur de la sécurité, jamais refusés tant qu'il reste de la place ; 2) démarrage et fin de navigation ; 3) consultation (pages de l'Application web, log de nav) ; 4) travaux lourds et différables : PDF, exports, création de compte par défaut. Les dernières classes sont refusées les premières (`503`), les premières gardent une réserve de places.
- **PDF et exports à part** : 2 PDF au plus en même temps (sémaphore dans `server/web_pdf.go`, comme les `jetons` des dalles dans `server/dalles.go`) ; le PDF d'une navigation terminée gardé une fois produit (il ne change plus), ce qui évite de recomposer la carte (image `RGBA` de la toile, photos de 1 Mo chargées en mémoire) à chaque demande.
- **Limite de mémoire connue du Go** : `GOMEMLIMIT` à environ 80 % de `mem_limit` (par exemple 200 MiB pour 256 Mo) : le ramasse-miettes travaille plus avant d'atteindre la limite du conteneur au lieu de la dépasser ; à combiner avec la file d'attente, qui borne la mémoire en cours d'usage.
- **Délais du serveur HTTP** : `ReadTimeout`, `WriteTimeout` (plus long pour les routes de fichiers et de PDF), `IdleTimeout`, `MaxHeaderBytes`, et un nombre maximal de connexions ouvertes (`netutil.LimitListener`) : une connexion lente ou abandonnée ne garde pas de mémoire indéfiniment.
- **Base de données** : fixer `pool_max_conns` (aujourd'hui 4, défaut de `pgxpool` sur un cœur) et un délai d'obtention d'une connexion (contexte de quelques secondes) : quand la base est saturée, la requête échoue vite en `503` au lieu d'attendre 60 s.
- **Tâches de fond** : ralentir les tâches non urgentes de `server/taches.go` (météo, vent des positions, purges, comptage) quand la file d'attente est chargée ; corriger au passage l'écriture d'un événement pour une navigation supprimée (`evenements_navigation_id_fkey`).
- **Caddy** : limite de débit par adresse IP (module `rate_limit`) et nombre maximal de requêtes vers le serveur, en premier rempart ; Caddy répond lui-même `503` quand le serveur est indisponible.

### 2. Applications : attendre et réessayer

- **Respect de `503` et `429` avec `Retry-After`** sur Android, iPhone et l'Application web : nouvel essai après le délai indiqué, puis attente croissante avec une part de hasard (par exemple 5 s, 15 s, 45 s, au plus 5 minutes), pour que des milliers d'appareils ne reviennent pas tous à la même seconde.
- **File d'envoi** : positions, notes, photos et fin de navigation déjà gardées sur le téléphone et envoyées plus tard (synchronisation) ; le refus temporaire du serveur doit les laisser dans la file, pas les perdre ni afficher une erreur bloquante.
- **Message à l'utilisateur** : « Serveur très chargé, nouvel essai dans 30 s » au lieu d'une erreur, pour les actions faites à la main (PDF, export, création du compte) ; le SOS garde ses autres voies (SMS du téléphone, même sans Internet, [RG-SOS-04](../02-regles-metier.md#rg-sos-04), [RG-SOS-05](../02-regles-metier.md#rg-sos-05)) si le serveur ne répond pas.

### 3. Machine

- Passer la machine Oracle à 4 cœurs et 24 Go (offre gratuite) et relever `mem_limit` du serveur (par exemple 1 Go) : à 1 cœur, Caddy, sshd, PostgreSQL et le serveur se partagent le même processeur.
- Avec plusieurs cœurs, plusieurs copies du serveur derrière Caddy deviennent possibles (le verrou consultatif de `server/migrations.go` protège déjà les migrations).

### 4. Mesurer l'effet

Rejouer l'essai à débit constant (`DEBIT=100 PERIODE=2s DUREE=400s`) après chaque changement : critères proposés, aucun arrêt du conteneur (`docker inspect`, `RestartCount` inchangé), mémoire sous `mem_limit`, refus en `503` plutôt qu'en `EOF`, positions et SOS acceptés pendant que les PDF sont refusés.

## Estimation de la capacité

Estimation tirée de la machine, du code et de NAV_TYPE1 (1 puis 10 navigateurs), à confirmer par des essais à plus de navigateurs.

- **Positions** : une toutes les 5 minutes par navigation ([D-409](../07-decisions.md#d-409)), soit environ 7 requêtes par seconde pour 2 000 navigateurs en navigation : supporté (une position coûte environ 25 ms).
- **Météo-France** : 60 appels par minute au plus (`server/meteo.go`). Pour 2 000 navigations, le relevé toutes les 5 minutes en demanderait environ 400 : chaque navigation aurait un relevé environ toutes les 30 minutes, et le vent des positions (`server/vent_positions.go`, 200 positions par passage) prendrait un retard croissant.
- **Noms des lieux** : Nominatim, 1 requête par seconde au plus (règle d'usage d'OpenStreetMap) ; au-delà d'environ 60 nouvelles positions par minute, les noms arrivent en retard.
- **PDF** : limité par le téléchargement des dalles du fond de carte plus que par le processeur ; 10 PDF simultanés rendus en moins de 5 s. Depuis [D-424](../07-decisions.md#d-424), au plus 60 dalles par minute et 2 000 par jour par serveur de dalles : quand les PDF demandent plus de 60 dalles nouvelles par minute, les suivants n'ont qu'un fond incomplet ou uni. Les autres pages lourdes (cartes, polaires) restent à mesurer, par exemple une régate suivie en direct.
- **Base** : 4 connexions ; au-delà, les requêtes attendent leur tour. Réglable par `pool_max_conns` dans `NAUTILINK_BASE`.

Pistes, non décidées : relever la limite de mémoire du conteneur du serveur (256 Mo, arrêté faute de mémoire à environ 50 parcours par seconde) ; passer la machine à 4 cœurs et 24 Go (toujours dans l'offre gratuite d'Oracle), augmenter `pool_max_conns`, demander un quota plus élevé à Météo-France.
