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
    Le serveur accepte au plus 5 comptes par défaut par adresse IP et par jour (429 `trop_de_comptes`). En production, un poste ne peut donc pas lancer plus de 5 parcours par jour. Une montée en charge demande soit une copie isolée du serveur sur la même machine, soit des comptes créés à l'avance (choix à faire avant la campagne).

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
- Le PDF est la seule étape lourde : environ 3,5 s de calcul sur l'unique cœur, qui est alors presque entièrement occupé. La machine produit au plus un PDF toutes les 3 à 4 secondes ; 10 demandes simultanées feraient attendre la dernière environ 35 s et ralentiraient les autres requêtes pendant ce temps.

## Estimation de la capacité

Estimation tirée de la machine, du code et de NAV_TYPE1, à confirmer par des scénarios à plusieurs navigateurs.

- **Positions** : une toutes les 5 minutes par navigation ([D-409](../07-decisions.md#d-409)), soit environ 7 requêtes par seconde pour 2 000 navigateurs en navigation : supporté (une position coûte environ 25 ms).
- **Météo-France** : 60 appels par minute au plus (`server/meteo.go`). Pour 2 000 navigations, le relevé toutes les 5 minutes en demanderait environ 400 : chaque navigation aurait un relevé environ toutes les 30 minutes, et le vent des positions (`server/vent_positions.go`, 200 positions par passage) prendrait un retard croissant.
- **Noms des lieux** : Nominatim, 1 requête par seconde au plus (règle d'usage d'OpenStreetMap) ; au-delà d'environ 60 nouvelles positions par minute, les noms arrivent en retard.
- **PDF et pages lourdes** (cartes, polaires) : premier point de saturation en cas d'usage simultané, par exemple une régate suivie en direct.
- **Base** : 4 connexions ; au-delà, les requêtes attendent leur tour. Réglable par `pool_max_conns` dans `NAUTILINK_BASE`.

Pistes, non décidées : passer la machine à 4 cœurs et 24 Go (toujours dans l'offre gratuite d'Oracle), augmenter `pool_max_conns`, limiter le nombre de PDF produits en même temps, demander un quota plus élevé à Météo-France.
