# Sauvegarde de la base et restauration sur un autre Pi

Date : 2026-12-16. Décision : [D-352](../07-decisions.md#d-352). Règle : [RG-DON-02](../02-regles-metier.md#rg-don-02). Action : TODO-3.11.

## 1. Principe

Le service « nautilink-sauvegarde » ([`server/compose.sauvegarde.yaml`](../../server/compose.sauvegarde.yaml)) s'installe sur un **autre** Raspberry Pi. Chaque nuit, après 2 h UTC :

1. il copie toute la base par le réseau, sans arrêter NautiLink : comptes, navigations, positions, photos, notes vocales ([D-86](../07-decisions.md#d-86)) et réglages de l'espace administrateur ;
2. il restaure aussitôt cette copie dans une base provisoire, sans réseau, compte ce qu'elle contient, puis efface cette base. Aucun serveur NautiLink n'est lancé : aucun SMS, e-mail ni notification ne part ;
3. il garde la copie seulement si la restauration a réussi, et efface celles de plus de 30 jours. En cas d'échec, il réessaie toutes les 30 minutes (5 minutes tant qu'aucune copie n'existe) et n'efface rien.

**Les copies ne sont pas chiffrées** : elles se relisent et se restaurent sans aucun mot de passe. Qui accède à cet autre Pi ou à son disque lit donc les données de tous les comptes (adresses, numéros, positions, photos, réglages d'envoi des e-mails et des SMS). Il doit appartenir à l'éditeur et rester dans un lieu sûr. Le transport, lui, reste dans le réseau de la maison ou dans le VPN.

Non compris dans la copie : le fichier `.env` de NautiLink (clés d'Apple, de Google, de Stripe et des notifications). En garder un double avec les copies.

## 2. Installation

Sur le Pi de NautiLink :

1. remplacer le mot de passe par défaut de la base et poser `NAUTILINK_BASE_ADRESSE_VPN` : [`server/README.md`](../../server/README.md), « Consulter la base sur le Pi » (déjà fait si pgAdmin marche depuis un autre Pi) ;
2. si l'autre Pi est dans une autre maison : dans la fiche du service « VPN WireGuard », « Appareils », ajouter un appareil réservé à la sauvegarde. Ne pas reprendre celui de pgAdmin : deux services ne peuvent pas partager la même configuration.

Sur l'autre Pi :

1. Marketplace, « Docker Compose libre », « Lire le fichier à une adresse web » : <https://github.com/gmoulard/nautilink/blob/main/server/compose.sauvegarde.yaml> ; nom du service : `nautilink-sauvegarde` ; conteneur `vpn`, port 80 ;
2. dans `.env` :

   ```
   NAUTILINK_SOURCE=192.168.1.20
   NAUTILINK_BASE_MOT_DE_PASSE=<mot de passe de la base>
   ```

   et, pour une autre maison seulement, les valeurs de l'appareil du VPN : `VPN_ADRESSE`, `VPN_CLE_PRIVEE`, `VPN_CLE_PUBLIQUE`, `VPN_CLE_PARTAGEE`, `VPN_POINT_ACCES`, `VPN_RESEAUX` ;
3. la première copie part tout de suite. Son résultat est dans le journal :

   ```bash
   docker logs --tail 20 pi-nautilink-sauvegarde-copie-1
   ```

   « RÉUSSI : nautilink-2026-12-16.dump restaurée et relue (… comptes, … navigations…) ». Comparer ces nombres avec l'espace administrateur.

Le service n'a pas de page : « Service indisponible » à son adresse est normal. Après 3 heures d'échecs, et sans copie de moins de 26 heures, il est en mauvaise santé.

### 2.1 Base sur la machine Oracle (D-362, TODO-8.18)

Installé le 2026-12-16 sur le Pi de la maison (`vdl.pi-appliance.com`), dans `~/nautilink-sauvegarde` de l'utilisateur `admin`, hors de la console : `docker compose -p nautilink-sauvegarde -f compose.sauvegarde.yaml up -d`. La base d'Oracle n'écoute que sur `127.0.0.1:5432` de cette machine : le service la joint par un tunnel SSH.

- `.env` : `NAUTILINK_SOURCE=127.0.0.1` et `SSH_SOURCE=ubuntu@141.253.109.22` ;
- `ssh/id_ed25519` : clé réservée à la sauvegarde, autorisée dans `~/.ssh/authorized_keys` d'Oracle avec `restrict,port-forwarding,permitopen="127.0.0.1:5432",command="/bin/false"` : elle n'ouvre ni console ni autre port ;
- `ssh/known_hosts` : empreinte de la machine Oracle, vérifiée à l'installation.

Installé ainsi, hors de la console, le conteneur s'appelle `nautilink-sauvegarde-copie-1` (sans le préfixe `pi-` de la §2) et les commandes `docker` demandent `sudo` :

```bash
sudo docker logs --tail 20 nautilink-sauvegarde-copie-1
```

Installé de même le 2026-12-16 sur le Pi d'Issy (`issy.pi-appliance.com`, utilisateur `pia-gmoulard`, `~/nautilink-sauvegarde`), avec sa propre clé (`nautilink-sauvegarde-issy`) : deux copies de 30 jours dans deux lieux. L'ancien service « pi-vpn » d'Issy, installé par la console, vise encore l'ancien Pi (`192.168.1.20`) et échoue : à retirer dans la console.

Sur Oracle même, le service `sauvegarde` de [`compose.oracle.yaml`](../../server/compose.oracle.yaml) garde en plus une copie par nuit pendant 7 jours (volume `nautilink-sauvegardes`), relue par `pg_restore -l` : de quoi remettre la base en état sans le Pi. Toutes les copies laissent vide la table `cache_meteo`, que le serveur remplit de nouveau ([D-27dec26-21:31-254](../07-decisions.md#d-27dec26-21:31-254)). Une panne du disque d'Oracle les emporte avec la base : celles du Pi restent la sauvegarde de référence.

## 3. Remettre NautiLink en service à partir d'une copie

**Ne jamais laisser deux NautiLink en service en même temps** : les amis recevraient deux fois les alertes, les SMS et les e-mails. L'ancien Pi doit être éteint.

1. Sur l'autre Pi, sortir les copies du service :

   ```bash
   sudo docker cp nautilink-sauvegarde-copie-1:/var/lib/postgresql/data/sauvegardes .
   ```

   (Service installé par la console : conteneur `pi-nautilink-sauvegarde-copie-1`.)

2. Copier la plus récente sur le nouveau Pi, où NautiLink est installé comme d'habitude (`server/compose.yaml`, avec le double du `.env`).
3. Sur le nouveau Pi :

   ```bash
   docker stop pi-nautilink-nautilink-1
   docker exec -i pi-nautilink-base-1 sh -c 'dropdb -U nautilink --force nautilink && createdb -U nautilink nautilink && pg_restore -U nautilink -d nautilink --no-owner --no-privileges --exit-on-error' < nautilink-2026-12-16.dump
   docker start pi-nautilink-nautilink-1
   ```

   La deuxième commande **remplace** toute la base de ce Pi.

Le serveur met lui-même le schéma à jour à son démarrage. Le nouveau Pi peut être l'autre Pi lui-même.

## 4. Sauvegardes de pi-appliance

pi-appliance a ses propres sauvegardes, pour tous les services d'un Pi. Elles sont chiffrées, et illisibles ailleurs sans le mot de passe de l'administrateur du Pi : elles ne remplacent pas celles-ci. Lu dans son code le 2026-12-16 : elles arrêtent NautiLink pendant la copie, à 3 h par défaut, et gardent 7 jours, 4 semaines et 6 mois.

Tant qu'elles comprennent NautiLink, les régler à 30 jours, 0 semaine, 0 mois (« Sauvegardes », « Réglages des sauvegardes »), pour tenir la promesse de [RG-DON-02](../02-regles-metier.md#rg-don-02). Les copies du service « nautilink-sauvegarde » en sont exclues (étiquette `pi-appliance.backup`).

## 5. Essais

Faits le 2026-12-16 avec Docker, PostgreSQL 16 et de vraies tables NautiLink, l'image `postgres:16.6-alpine` et celle du VPN étant remplacées par une image locale (téléchargement impossible) :

| Essai | Résultat |
|-------|----------|
| Copie, restauration, comptage | réussi |
| Copie de 29 jours gardée, de 31 jours effacée | réussi |
| Pi de NautiLink éteint | échec dit, aucune copie effacée, mauvaise santé ; reprise seule au retour |
| Remise en service sur une base neuve, sans mot de passe | photos identiques à l'octet près ; le serveur démarre et sert ses pages |
| Copie coupée au milieu | refusée |

Reste à constater sur les vrais Pi : image officielle (ARM), VPN, durée d'une copie.
