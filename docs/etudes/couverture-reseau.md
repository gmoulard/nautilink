# Couverture du réseau mobile : alertes, cartes et applications

Étude des demandes de l'utilisateur du 2026-12-17, pour NautiLink et Roadlink (ancien nom : Fil de Route, [D-386](../07-decisions.md#d-386)), qui partagent le serveur :

- « Comment prévoir les zones où le téléphone n'aura pas de réseau ? »
- « Tu peux intégrer la couverture réseau dans l'application ? » (NautiLink et Roadlink)
- « Dans les messages d'alerte, peux-tu indiquer quel est le taux de couverture, où trouver l'info et, par exemple, donner les cartes avec le bon [opérateur], pour aider les personnes à savoir s'il y a un risque ? »

L'utilisateur a demandé de ne pas modifier le code : cette étude dit ce qu'il faut faire. Le contenu des alertes est tranché ([D-378](../07-decisions.md#d-378), [RG-NOT-11](../02-regles-metier.md#rg-not-11)) ; l'opérateur aussi ([D-379](../07-decisions.md#d-379), [RG-PRM-10](../02-regles-metier.md#rg-prm-10)) ; les cartes aussi ([D-380](../07-decisions.md#d-380), [RG-NAV-58](../02-regles-metier.md#rg-nav-58), [RG-NAV-59](../02-regles-metier.md#rg-nav-59)) ; la préparation des données aussi ([D-381](../07-decisions.md#d-381)) ; la carte des trous de réseau partagée aussi ([D-382](../07-decisions.md#d-382)) ; le travail est dans le [TODO](../todo/TODO.md) (LOT-53, LOT-54). La partie propre à Roadlink est dans son dépôt (`docs/etudes/couverture-reseau.md`).

> **État** : rédigé le 2026-12-17 à partir de la documentation des données de l'Arcep (`documentation_couverture.md`, mise à jour le 2026-06-01), des pages de l'Arcep sur « Mon réseau mobile » et du code de NautiLink (serveur 0.2.124, application 0.6.27). **Rien n'est codé.** Les points marqués **à vérifier** sont listés au § 9 (TODO-2.86).

## 1. Le besoin

Aujourd'hui, quand le serveur ne reçoit plus de position pendant 1 heure, il envoie l'alerte de retard « PAN PAN PAN » à tous les amis ([RG-NOT-09](../02-regles-metier.md#rg-not-09)). Cette alerte ne dit pas si le navigateur est dans une zone où son téléphone capte. Or un silence dans une zone sans réseau est banal, et un silence dans une zone bien couverte l'est beaucoup moins. Les amis n'ont aujourd'hui aucun moyen d'en juger.

Quatre usages en découlent, du plus utile au moins urgent :

| Usage | Pour qui | Ce qu'il apporte |
|-------|----------|------------------|
| **U1. Alerte de retard renseignée** | Amis | Niveau de couverture au dernier point connu, part de la zone couverte autour, phrase d'aide, lien vers la carte du bon opérateur. Demande explicite de l'utilisateur. |
| **U2. Carte de couverture** | Amis, navigateur | Page Web avec le tracé, le dernier point et la couverture de l'opérateur du navigateur ; couche « Couverture » sur les cartes. |
| **U3. Avant et pendant la navigation** | Navigateur | Voir où le téléphone captera, prévenir ses amis d'un silence prévisible. |
| **U4. Trous de réseau sur le tracé** | Tous | Après coup, les tronçons dont les positions sont arrivées en retard : la couverture réellement vécue. |

## 2. Les données de l'Arcep

### 2.1 Ce qui est publié

L'Arcep publie en données ouvertes les cartes de couverture **théoriques** des opérateurs, celles qu'affiche le site « Mon réseau mobile » (<https://monreseaumobile.arcep.fr>).

- **Adresse** : `https://data.arcep.fr/mobile/couvertures_theoriques/` ; un dossier par trimestre (`2018_T1` à `2026_T3` le 2026-12-17, `last/` = `2026_T3`) et un dossier `last/`, lien permanent vers la dernière publication. Les fichiers sont servis depuis un stockage OVH (`arcep.s3.rbx.io.cloud.ovh.net`, redirection 302). Documentation : `https://data.arcep.fr/mobile/couvertures_theoriques/documentation_couverture.md` (à la racine du dossier, pas dans `last/`).
- **Licence** : Licence Ouverte / Open Licence 2.0 d'Etalab. Réutilisation libre, y compris commerciale, avec mention de la source : « Source : Arcep, Mon réseau mobile, <trimestre> ».
- **Nom des fichiers** : `<année>_T<n>_couv_<zone>_<opérateur>_<techno>_<usage>.gpkg.7z`, par exemple `2026_T3_couv_Metropole_OF_4G_data.gpkg.7z`. Zone `Metropole` (Corse comprise) ou un département d'outre-mer (`971_Guadeloupe`…`976`).
- **Format** : GeoPackage compressé en 7z depuis 2022 T3 (Shapefile avant).
- **Rythme** (constaté le 2026-12-17 dans les listes de fichiers) : 4G `data` dans `2026_T3` (`last/`) ; voix (`2G3G_voix`, `2G_voix`) et `3G_data` dans `2026_T2`, absentes de `last/`. La documentation dit que les cartes 5G « ne sont pas mises à disposition », mais `2026_T2` contient des `5G_data` à La Réunion (`OF`, `ZEOP`) : sans effet, la 4G suffit. La carte 2G de Free n'est plus publiée depuis 2024 T4.
- **Champs** : `operateur` (MCC+MNC sur 5 chiffres), `date` (fin du trimestre), `techno` (`2G`, `2G3G`, `3G`, `4G`), `usage` (`voix` pour 2G et 2G3G, `data` pour 3G et 4G), `niveau`, `dept`, `operateur_infra`, `operateur_commercial` (itinérance).
- **Projection** : Lambert-93 (EPSG:2154) en métropole ; EPSG:5490 aux Antilles, 2972 en Guyane, 2975 à La Réunion, 4471 à Mayotte. Les cartes de NautiLink sont en Web Mercator (EPSG:3857) : il faut reprojeter.

### 2.2 Opérateurs

| Code Arcep | Opérateur | MCC+MNC |
|------------|-----------|---------|
| `OF` | Orange | 20801 (métropole), 64700 (Réunion, Mayotte) |
| `SFR0` | SFR | 20810 |
| `FREE` | Free Mobile | 20815 |
| `BOUY` | Bouygues Telecom | 20820 |
| `ORCA`, `OMT`, `FRCA`, `DAUPH`, `UTS`, `DIGIC` | Opérateurs des Antilles et de la Guyane | 34001, 34002, 34004, 34008, 34012, 34020 |
| `SRR`, `TELC`, `MAOR`, `ZEOP` | Opérateurs de La Réunion et de Mayotte | 64710 ; 64703 (Réunion) et 64702 (Mayotte) ; 64701 ; **64704** (`ZEOP`, Zeop mobile, lu dans le champ `operateur` du fichier `2026_T3_couv_974_ZEOP_4G_data`, absent du tableau de la documentation) |

Source des codes : `documentation_couverture.md` (<https://data.arcep.fr/mobile/couvertures_theoriques/documentation_couverture.md>, lue le 2026-12-17). `OF` vaut 20801 en métropole et 64700 à La Réunion et Mayotte. **Opérateurs virtuels (MVNO)** : aucun code dans les fichiers, seuls les opérateurs de réseau sont cartographiés ; un MVNO prend la couverture de son réseau hôte (ex. 20801 Orange, 20810 SFR, 20820 Bouygues, 20815 Free) : la liste des MCC+MNC des MVNO n'est pas publiée par l'Arcep, à confirmer ailleurs. Le serveur (`reseauDe`, `server/couverture.go`) connaît depuis le 2026-12-17 tous les réseaux publiés par l'Arcep, outre-mer et `ZEOP` compris (64710 = `SRR`) ; un opérateur virtuel reste « Je ne sais pas » : [D-395](../07-decisions.md#d-395).

### 2.3 Niveaux de couverture

| Niveau | Code | Sens donné par l'Arcep |
|--------|------|------------------------|
| Très bonne couverture | `TBC` | Service disponible dehors et, le plus souvent, à l'intérieur des bâtiments. |
| Bonne couverture | `BC` | Service disponible dehors le plus souvent, parfois à l'intérieur. |
| Couverture limitée | `CL` | Service disponible dehors le plus souvent, probablement pas à l'intérieur. |
| Pas de couverture | (aucun polygone) | Aucun service prévu. |

Les mêmes trois niveaux valent pour les appels et SMS (2G, 2G3G) et pour l'Internet mobile (4G). La 3G « data » n'a pas de niveau (couvert ou non). Le communiqué de l'Arcep de juillet 2025 parle de « quatre niveaux » pour la 4G : ce sont, selon le rapport 2024 de l'Arcep, très bonne, bonne, limitée et absence de couverture. **Constaté le 2026-12-17** dans `2026_T3_couv_977_ORCA_4G_data.gpkg` et `2026_T3_couv_974_ZEOP_4G_data.gpkg` : champ `niveau` = `TBC`, `BC` ou `CL`, un polygone (multipolygone) par niveau, 3 entités par fichier ; l'absence de couverture est l'absence de polygone. La documentation dit que la 4G d'outre-mer n'a pas de niveau : c'est périmé pour ces deux fichiers (niveaux présents en `2026_T3`). Autres fichiers non ouverts.

Pour NautiLink, deux usages comptent : **les positions et les e-mails passent par l'Internet mobile** (4G), **les SMS par la voix** (2G, 2G3G). Un lieu peut avoir des SMS sans Internet ([RG-COM-06](../02-regles-metier.md#rg-com-06)) : il faut donner les deux.

### 2.4 Limites des cartes

- **Théoriques** : calculées par les opérateurs à partir de leurs antennes et du relief, vérifiées par des campagnes de mesure de l'Arcep. Ce sont des estimations, pas des mesures.
- **Dehors et dedans seulement** : rien n'est dit de la couverture en voiture, en train ou sur l'eau.
- **En mer** : la documentation ne dit pas si les polygones s'étendent au-dessus de la mer, près des côtes. **Constaté le 2026-12-17** sur `2026_T3_couv_977_ORCA_4G_data.gpkg` (Saint-Barthélemy, un seul fichier ouvert) : les polygones s'arrêtent à la côte. Le quai de Gustavia est à 81 m du polygone le plus proche, un point à 500 m à l'ouest en rade à 134 m, un point à 2 km au sud à 1 km, un point à 5 km au nord à 887 m : tous hors couverture. NautiLink ne peut donc rien dire au large ni souvent en rade ; à confirmer sur la métropole (rade de Toulon, îles d'Hyères), non ouverte (fichiers de 120 à 348 Mo). Conséquence : « zone inconnue de l'Arcep », [D-396](../07-decisions.md#d-396).
- **Hors de France** : aucune donnée. Italie, Espagne, Baléares, etc. : rien à afficher.
- **Pas de 5G** : sans effet pour NautiLink, la 4G suffit aux envois.
- **Opérateur inconnu** : la couverture dépend de l'opérateur ; sans lui, il faut donner les quatre (§ 3).

## 3. L'opérateur du téléphone

Les cartes sont par opérateur de réseau. Le serveur, qui écrit l'alerte, doit connaître celui du téléphone du navigateur.

- **Android** : `TelephonyManager.getSimOperator()` donne le MCC+MNC de la carte SIM, `getNetworkOperator()` celui du réseau utilisé (vide sans réseau). Sur un téléphone à deux SIM, prendre celle des SMS ([RG-AND-07](../02-regles-metier.md#rg-and-07)), par `SubscriptionManager`. **À vérifier** : autorisation nécessaire (`READ_PHONE_STATE` pour la liste des SIM ?) et comportement sur Android 8 à 16.
- **iPhone** : `CTCarrier` est déprécié depuis iOS 16 et ne renvoie plus de valeur utile (**à vérifier**). Il faut demander l'opérateur au navigateur.
- **Opérateurs virtuels** (MVNO : La Poste Mobile, Prixtel, Lebara, etc.) : ils utilisent le réseau d'Orange, de SFR ou de Bouygues Telecom. Le code de leur SIM n'est pas toujours celui du réseau : il faut une table « code SIM → réseau » ou laisser le navigateur choisir. **À vérifier** : codes des principaux MVNO.
- **Itinérance** : en métropole, Free peut passer par le réseau d'Orange en 2G et 3G ; le champ `operateur_commercial` des fichiers l'indique.

**Tranché le 2026-12-17** ([D-379](../07-decisions.md#d-379), [RG-PRM-10](../02-regles-metier.md#rg-prm-10)), proposition retenue telle quelle : un réglage « Réseau de mon téléphone » dans « Paramètres » : « Orange », « SFR », « Bouygues Telecom », « Free », « Je ne sais pas ». Sur Android, la valeur détectée est proposée ; sur iPhone, le navigateur choisit. Le choix est gardé **par appareil** sur le serveur (nouveau champ `operateur` de l'appareil, MCC+MNC), car c'est la SIM du téléphone qui compte. « Je ne sais pas » ou rien de connu : l'alerte donne la couverture des quatre opérateurs.

## 4. Alerte de retard renseignée (U1)

> **Tranché le 2026-12-17** ([D-378](../07-decisions.md#d-378), règle [RG-NOT-11](../02-regles-metier.md#rg-not-11)) : e-mail avec les points 1, 2, 3, 5 et 6 ci-dessous, rayon d'1 heure ; **pas de phrase d'aide** (point 4 écarté) ; notification push : une phrase ; SMS du serveur : rien ; e-mail SOS : le niveau au point du SOS. La règle fait foi ; la suite garde les propositions d'origine.

### 4.1 Ce que l'alerte ajoute

Après la dernière position connue, l'alerte de retard ([RG-NOT-09](../02-regles-metier.md#rg-not-09)) ajouterait un paragraphe « Réseau mobile » :

1. **L'opérateur et la source** : « Orange, d'après la carte théorique de l'Arcep (2026 T2) ».
2. **Le niveau au dernier point**, pour l'Internet mobile (positions) et pour les SMS : « Internet : couverture limitée ; appels et SMS : bonne couverture ».
3. **Le « taux de couverture » autour** : part de la zone couverte en 4G dans un rayon autour du dernier point. Le navigateur a pu bouger depuis : le niveau au point seul ne suffit pas. Proposition de rayon : la distance parcourue en 1 heure à la vitesse moyenne de la navigation, entre 2 et 20 km. Exemple : « Dans un rayon de 9 km, 35 % de la zone est couverte ».
4. ~~**Une phrase d'aide**, selon le niveau au point~~ (écartée, [D-378](../07-decisions.md#d-378)) :
   - pas de couverture : « D'après l'Arcep, Orange ne capte pas à cet endroit : l'absence de positions s'explique souvent par le manque de réseau. » ;
   - couverture limitée : « La couverture est faible à cet endroit : les positions peuvent arriver en retard. » ;
   - bonne ou très bonne couverture : « Cet endroit est couvert : une absence de positions y est moins habituelle. » ;
   - pas de données (hors de France, en mer si les cartes s'arrêtent à la côte) : « Aucune carte de couverture n'existe pour cet endroit. »
5. **Où trouver l'information** : un lien vers la carte de couverture de la navigation (§ 5), centrée sur le dernier point, avec l'opérateur du navigateur déjà choisi, et un lien vers « Mon réseau mobile » de l'Arcep pour vérifier soi-même.
6. **Une mise en garde**, toujours : « Carte théorique, qui ne garantit rien : suivez la procédure ci-dessus. » La procédure en gras de [RG-SOS-07](../02-regles-metier.md#rg-sos-07) reste en tête. Le paragraphe aide à juger ; il ne rassure pas et n'annule jamais l'alerte.

### 4.2 Par canal

| Canal | Contenu proposé (non validé) | Point d'attention |
|-------|------------------------------|-------------------|
| E-mail | Tout le paragraphe ; image de la carte de couverture autour du dernier point (le serveur assemble déjà des dalles pour le PDF, `dalles.go`) ; les deux liens. | Image jointe au message (comme le logo de [RG-NOT-10](../02-regles-metier.md#rg-not-10)), pas de SVG, mal lu par les messageries. |
| Notification push | Une phrase : « Réseau Orange au dernier point : limité. » | Longueur. |
| SMS du serveur ([RG-SMS-11](../02-regles-metier.md#rg-sms-11), abonnés) | Une ligne : « Réseau Orange au dernier point : limité (Arcep). Carte : <lien> ». | Chaque morceau de 153 caractères est payé ([étude SMS](sms-serveur.md)) : la ligne peut ajouter un morceau. |
| Copie au navigateur | Comme l'e-mail. | |

Exemple d'e-mail, d'après [RG-NOT-11](../02-regles-metier.md#rg-not-11) (français ; les cinq langues sont à écrire) :

```text
Réseau mobile au dernier point connu
Orange, d'après la carte théorique de l'Arcep (2026 T2) :
- Internet (positions) : couverture limitée
- Appels et SMS : bonne couverture
- Dans un rayon de 9 km : 35 % de la zone couverte en Internet
Carte de couverture : https://app.nautilink.org/navigations/<id>/couverture
Vérifier sur le site de l'Arcep : https://monreseaumobile.arcep.fr
Carte théorique, qui ne garantit rien : suivez la procédure ci-dessus.
```

Opérateur inconnu : une ligne par opérateur (« Orange : limitée ; SFR : aucune ; Bouygues Telecom : bonne ; Free : aucune »), retenu ([D-379](../07-decisions.md#d-379)).

### 4.3 Autres messages

- **Fin d'alerte de retard** : rien à ajouter.
- **SOS** ([RG-SOS-17](../02-regles-metier.md#rg-sos-17)) : la couverture au point du SOS aide les amis à savoir si un appel a des chances de passer. Tranché : une ligne dans l'e-mail SOS seulement ([RG-NOT-11](../02-regles-metier.md#rg-not-11)).
- **Roadlink** : son alerte « Aucune position de <voyageur> depuis <heure> » dit déjà que c'est fréquent dans une zone sans réseau ([règles de Roadlink](https://github.com/gmoulard/roadlink/blob/main/docs/02-regles-metier.md#rg-vei-05)) ; cette phrase reste, et le paragraphe « Réseau mobile » s'ajoute ([D-378](../07-decisions.md#d-378) : pas de phrase d'aide). Voir l'étude de Roadlink.

## 5. Carte de couverture (U2)

> **Tranché le 2026-12-17** pour les § 5 à § 7 ([D-380](../07-decisions.md#d-380), [RG-NAV-58](../02-regles-metier.md#rg-nav-58), [RG-NAV-59](../02-regles-metier.md#rg-nav-59)) : propositions retenues telles quelles (couche désactivée par défaut, 30 km gardés au démarrage, pointillé au-delà de 10 minutes de retard, pas d'avertissement au démarrage). Les règles font foi.

- **Page Web** `/navigations/<id>/couverture`, avec les mêmes droits que la page de la navigation : tracé, dernier point, couche de couverture de l'opérateur du navigateur (un petit bouton vert, décoché à l'ouverture, sans choix d'un autre opérateur ni d'« Internet » ou « Appels et SMS », [D-21dec26-12:06-873](../07-decisions.md#d-21dec26-12:06-873)), légende des hachures, mention « Source : Arcep, Mon réseau mobile, <trimestre> », lien vers « Mon réseau mobile ». C'est la carte « avec le bon opérateur » des alertes.
- **Couche « Couverture »** sur les autres cartes : page de la navigation (`carte.go`, troisième couche de dalles au-dessus d'OpenStreetMap et d'OpenSeaMap, [RG-NAV-29](../02-regles-metier.md#rg-nav-29)) et cartes de l'application (`flutter_map`, une `TileLayer` de plus, avec opacité). Désactivée par défaut, pour ne pas charger les cartes ; affichée ou masquée par le petit bouton vert, dessinée comme la carte publique (hachures, [RG-NAV-64](../02-regles-metier.md#rg-nav-64), [D-21dec26-12:06-873](../07-decisions.md#d-21dec26-12:06-873)).
- **Couleurs** : quatre teintes semi-transparentes (très bonne, bonne, limitée ; pas de couverture laissée transparente ou hachurée), à choisir avec [05-identite-marque.md](../05-identite-marque.md) et lisibles par les daltoniens.
- **Lien vers « Mon réseau mobile » centré sur le point** : les autres sites de l'Arcep acceptent `?lat=…&lng=…&zoom=…` (« Ma connexion internet », carte de la fibre). Pour « Mon réseau mobile », **à vérifier** : le site ne s'est pas affiché dans le navigateur en nuage le 2026-12-17 (erreur côté client, carte MapLibre). À défaut, lien vers l'accueil du site.

## 6. Avant et pendant la navigation (U3)

- Couche « Couverture » sur la carte de la navigation en cours et sur un aperçu avant « Démarrer navigation ».
- **Le paradoxe** : c'est quand on n'a plus de réseau qu'on voudrait voir où il revient. Proposition : au démarrage, avec du réseau, l'application garde en mémoire les dalles de couverture de son opérateur autour du départ (par exemple 30 km), pour les zooms utiles. Ces dalles sont celles de NautiLink, pas d'OpenStreetMap : leur mise en cache est permise.
- Proposition non retenue d'office : avertir au démarrage quand la destination est dans une zone non couverte. La destination est un texte libre : il faudrait la situer sur la carte.

## 7. Trous de réseau mesurés (U4)

Le serveur a déjà ce qu'il faut : chaque position a son heure d'acquisition ([RG-GPS-02](../02-regles-metier.md#rg-gps-02)) et son heure de réception (`recu_le`). Une position reçue longtemps après son acquisition a été prise sans Internet (essai TS-NAV-61 : 40 minutes de retard).

- Proposition : l'API marque les positions reçues avec plus de 10 minutes de retard ; les cartes dessinent en pointillé les tronçons entre ces positions, avec la légende « Positions arrivées en retard (pas de réseau ?) ».
- Limite : un retard peut aussi venir d'un téléphone éteint, d'une économie de batterie ou d'une application arrêtée ; la légende garde le point d'interrogation.
- Carte de la couverture vécue, partagée entre utilisateurs : **tranché le 2026-12-17, dès la première version** ([D-382](../07-decisions.md#d-382), [RG-NAV-60](../02-regles-metier.md#rg-nav-60), [RG-PRM-11](../02-regles-metier.md#rg-prm-11), [RG-DON-04](../02-regles-metier.md#rg-don-04)) : cases de 100 m, marquées à partir de 5 navigations de 3 comptes, sans heure ni compte, réglage pour refuser. À vérifier avant la mise en service : base légale et politique de confidentialité.

## 8. Architecture proposée

```mermaid
flowchart LR
  A[Arcep<br>data.arcep.fr<br>GeoPackage par opérateur] -->|chaque trimestre| P[Préparation<br>GDAL : reprojection,<br>grille et dalles PNG]
  P --> G[(Grille par opérateur<br>et par usage)]
  P --> T[(Dalles PNG<br>z, x, y)]
  G --> S[Serveur NautiLink]
  T --> S
  S --> R[Alerte de retard<br>e-mail, push, SMS]
  S --> W[Page « couverture »<br>et cartes du Web]
  S --> M[Applications<br>NautiLink, Roadlink]
  M -->|opérateur de l'appareil| S
```

### 8.1 Préparation des données

> **Tranché le 2026-12-17** ([D-381](../07-decisions.md#d-381)) : service à part sur la machine Oracle (point 5, seconde option), métropole et tout l'outre-mer, pas de PostGIS. Les points 1 à 4 restent la méthode.

1. Chaque mois, regarder si `last/` a changé (date des fichiers) ; si oui, télécharger les fichiers 4G `data` et 2G/2G3G `voix` des opérateurs de métropole et de tout l'outre-mer.
2. Décompresser (7z), reprojeter en EPSG:4326 et EPSG:3857 (`ogr2ogr`).
3. **Grille** : rasteriser chaque fichier (`gdal_rasterize`) en une grille, par exemple de 100 m, valeur 0 (rien), 1 (CL), 2 (BC), 3 (TBC). Lue par le serveur Go sans PostGIS : un point = une case. Format à choisir : GeoTIFF découpé (COG) ou fichier binaire propre par département.
4. **Dalles** (dessinées à la demande par le serveur, [D-22dec26-06:14-106](../07-decisions.md#d-22dec26-06:14-106) ; plus préparées à l'avance) : à partir de la grille, dalles PNG transparentes Web Mercator (`gdal2tiles.py` ou un petit programme Go), par opérateur et par usage, zooms 5 à 13 ; au-delà, la carte agrandit la dalle du zoom 13 (`maxNativeZoom`).
5. **Où** : un workflow GitHub (GDAL disponible dans Ubuntu) qui publie le résultat, ou un service à part sur la machine Oracle ([D-362](../07-decisions.md#d-362)). Pas dans le serveur lui-même : GDAL est lourd, l'image du serveur doit rester petite.
6. **Mesuré** le 2026-12-17 (§ 9.1) ; outil : `outils/couverture-arcep.sh` (liste, tailles, téléchargement) puis `outils/couverture-grille.py` (reprojection, grille NLCV1, dalles PNG ; pyogrio, shapely, pyproj, Pillow, GDAL absent de la session d'essai).

Variante écartée pour commencer : charger les polygones dans PostgreSQL avec PostGIS (`ST_Intersects`). Plus précis, mais il faut l'extension PostGIS dans la base de production, des polygones très lourds et des requêtes plus lentes ; la grille de 100 m suffit pour une alerte.

#### Mesures du calcul des grilles

| Fichier | Ancien script | Script actuel |
|---------|---------------|---------------|
| Orange 4G de métropole (924 Mo décompressés), 2026-12-22, `cyprin.eu`, conteneur à 6 cœurs et 10 Go | non terminé après 25 min, 5,4 Go | 57 s, environ 1 Go, grille de 12 483 × 10 907 cases (5,8 Mo) |
| `974_ZEOP_4G_data` (35,9 Mo), 2026-12-24, session de développement | 92 s, 1 071 Mo (avec la grille seule, sans dalles) | 2 s, 226 Mo |

Ensemble (64 grilles, 4G et voix, métropole et outre-mer, « 2026 T3 ») : une vingtaine de minutes, 45 Mo sur disque.

Comparaison sur `974_ZEOP_4G_data` (2026-12-24) : **dessinées dans le même cadre, les deux versions donnent la même grille, case pour case** (235 670 cases couvertes, 0 différente). Le cadre du script actuel est un peu plus large (650 × 577 au lieu de 643 × 573) et son origine est décalée : lues aux mêmes points, les deux grilles publiées diffèrent de plus d'une case sur 0,3 % des cases couvertes, par l'échantillonnage seul.

Mémoire du serveur avec les grilles réelles (« 2026 T3 », relevé du 2026-12-22 sur la machine Oracle) : **1,13 Go**, limite du conteneur passée de 256 Mo à 1,8 Go. Une forme compacte des grilles (60 % de zéros) ou un `mmap` reste à étudier si cela gêne.

**Mise en service d'un nouveau trimestre** ([D-28dec26-11:54-154](../07-decisions.md#d-28dec26-11:54-154)) : le script met les grilles dans un dossier `v-<date>` et déplace d'un bloc le lien `courant` ; le serveur le voit en moins d'une minute, relit les grilles sans redémarrage et l'écrit dans son journal. Essais : `outils/couverture/essai-mensuel.sh`, `server/couverture_relecture_test.go`.

### 8.2 Serveur

- **Couverture au point** : `couvertureAu(lat, lon, operateur)` → niveau Internet, niveau SMS, trimestre ; `partCouverte(lat, lon, rayon, operateur)` → pourcentage des cases couvertes dans le cercle.
- **API** : `GET /v1/couverture?latitude=…&longitude=…&operateur=…` (application, avant le départ) ; champ `operateur` de l'appareil ; dalles `GET /couverture/{operateur}/{usage}/{z}/{x}/{y}.png`, avec un cache HTTP long (elles changent au plus chaque trimestre).
- **Alerte de retard** : `retard.go` (`donneesRetard`, `alerteDeRetard`) ajoute le paragraphe du § 4 ; textes dans `langue_textes.go` et `langue_textes_autres.go`, en cinq langues.
- **Roadlink** : une alerte d'une sortie reçoit les textes à terre ; une requête sans application reste une requête de NautiLink ([règles de Roadlink](https://github.com/gmoulard/roadlink/blob/main/docs/02-regles-metier.md#rg-app-05)).
- **Essais** : un faux jeu de grilles (trois cases) pour vérifier niveau, pourcentage et textes, sans télécharger les données de l'Arcep.

### 8.3 Applications

- « Paramètres » : « Réseau de mon téléphone » (§ 3).
- Cartes : couche « Couverture », légende, source, cache autour du départ (§ 6).
- Tracé : tronçons en pointillé (§ 7).

## 9. À vérifier avant de coder (TODO-2.86)

1. Taille des fichiers `2026_T2_couv_Metropole_*_4G_data.gpkg.7z` et `*_2G3G_voix*`, taille de la grille et des dalles, durée de la préparation.
2. Couverture en mer près des côtes : les polygones s'arrêtent-ils au trait de côte ?
3. Valeurs du champ `niveau` dans un fichier 2026, représentation de l'absence de couverture.
4. Paramètres d'adresse de « Mon réseau mobile » (position, zoom, opérateur), sur un navigateur ordinaire.
5. Android : lecture de l'opérateur de la SIM des SMS, autorisation nécessaire, Android 8 à 16.
6. iPhone : valeur de `CTCarrier` sur iOS 17 et suivants.
7. Codes MCC+MNC des principaux opérateurs virtuels et leur réseau.
8. Débit autorisé par le stockage de l'Arcep (téléchargement trimestriel d'environ 8 à 20 fichiers).

### 9.1 Constats du 2026-12-17

Constats faits le 2026-12-17 sur `https://data.arcep.fr/mobile/couvertures_theoriques/` (listes de fichiers), `https://data.arcep.fr/mobile/couvertures_theoriques/documentation_couverture.md`, `https://data.arcep.fr/mobile/couvertures_theoriques/localisation_donnees.txt` et trois fichiers téléchargés par `arcep.s3.rbx.io.cloud.ovh.net` (redirection de `data.arcep.fr`) : `2026_T3_couv_977_ORCA_4G_data.gpkg.7z` (58 580 octets) et `2026_T3_couv_974_ZEOP_4G_data.gpkg.7z` (5 747 221 octets), ouverts ; `monreseaumobile.arcep.fr` (page 200, 9 612 octets, application Next.js). Aucune métropole téléchargée.

| Point | Constat | Statut |
|-------|---------|--------|
| 1. Tailles, durée | `last/` (4G `data`, `2026_T3`) : métropole 120 Mo (`OF`), 228 Mo (`BOUY`), 322 Mo (`SFR0`), 348 Mo (`FREE`) ; outre-mer de 58 Ko à 5,7 Mo par fichier. Voix (`2G3G_voix`, `2026_T2`) : métropole 107 à 349 Mo. **Ensemble 4G + voix : 64 fichiers, 2 133 Mo, dont 2 049 Mo pour la métropole** (tailles par `HEAD`, `outils/couverture-arcep.sh`). Téléchargement : 5,7 Mo en 2,2 s. Décompression 7z : 5,7 Mo vers 35,9 Mo en 0,4 s (rapport environ 6). Préparation de `974_ZEOP_4G_data` (35,9 Mo, 3 polygones, 643 × 573 cases) : grille de 40 219 octets, 223 dalles PNG (zooms 5 à 13) de 1,3 Mo en 1 min 42 s avec `outils/couverture-grille.py` (Python, pas de GDAL). Les fichiers de métropole sont environ 60 fois plus gros : plusieurs heures et plusieurs Go de mémoire à prévoir, non mesurés. | **Outre-mer mesuré ; métropole estimée, non mesurée** |
| 2. Mer | Les polygones s'arrêtent à la côte (Saint-Barthélemy, § 2.4). | **Constaté sur un fichier**, métropole à confirmer |
| 3. Champ `niveau` | `TBC`, `BC`, `CL`, un polygone par niveau ; documentation périmée sur l'outre-mer (§ 2.3). | **Constaté sur deux fichiers** |
| 4. « Mon réseau mobile » | `https://monreseaumobile.arcep.fr/` est une application Next.js rendue dans le navigateur ; aucun paramètre d'adresse (position, zoom, opérateur) n'apparaît dans la page ni dans les 21 fichiers JavaScript lus. | **Ouvert** : à essayer dans un navigateur ; le lien de NautiLink n'ira qu'à la page d'accueil en attendant |
| 5, 6. Android, iPhone | Exigent un téléphone. | **Ouvert** |
| 7. MCC+MNC | Table complète dans `documentation_couverture.md` (§ 2.2) ; `ZEOP` = 64704 lu dans un fichier. MVNO : absents des cartes, pas de liste Arcep. | **Constaté** ; MVNO : « Je ne sais pas » ([D-395](../07-decisions.md#d-395)) |
| 8. Débit | Un fichier de 5,7 Mo en 2,2 s (environ 21 Mbit/s) ; aucune limite rencontrée avec un seul téléchargement. Le total de 2,1 Go n'a pas été tiré. | **Ouvert** pour le total |

Autres constats :

- **Licence** : `documentation_couverture.md` renvoie au jeu de données « Mon Réseau Mobile » de data.gouv.fr (<https://www.data.gouv.fr/datasets/mon-reseau-mobile>) ; la licence n'y est pas lue ici : **la Licence Ouverte 2.0 du § 2.1 reste à confirmer**.
- **Trimestres** : `2018_T1` à `2026_T3` ; `last/` = `2026_T3`. Dossier `archives/` : `2015_T2`, `2017_T1` à `2017_T4`. `localisation_donnees.txt` : historique avant 2022 T3 sur un serveur interne de l'Arcep.
- **Arborescence** : `<trimestre>/Metropole/00_Metropole/` et `<trimestre>/Outremer/<code>_<nom>/` pour `971_Guadeloupe`, `972_Martinique`, `973_Guyane`, `974_LaReunion`, `976_Mayotte`, `977_SaintBarthelemy`, `978_SaintMartin`. Un fichier par opérateur, zone, techno et usage.
- **`last/` = 2026_T3, 4G seulement** : aucun fichier de voix ; le script prend la voix dans le dernier trimestre qui en a (`2026_T2`).
- **Outre-mer en `last/` (4G data)** : Guadeloupe, Martinique, Guyane : `DIGIC`, `FRCA`, `OMT`, `ORCA` ; La Réunion : `OF`, `SRR`, `TELC`, `ZEOP` ; Mayotte : `OF`, `SRR`, `TELC` ; Saint-Barthélemy : `DAUPH`, `DIGIC`, `FRCA`, `ORCA` ; Saint-Martin : `DAUPH`, `DIGIC`, `FRCA`, `ORCA`, `UTS`. Rien pour Saint-Pierre-et-Miquelon, la Polynésie, la Nouvelle-Calédonie, Wallis.
- **5G** : `5G_data` à La Réunion (`OF`, `ZEOP`) dans `2026_T2`, malgré la documentation (§ 2.1).
- **Voix en `2026_T2`** : `2G_voix` et `2G3G_voix` par opérateur (`3G_data` aussi) ; `FREE` n'a pas de `2G_voix`.
- **cartefibre.arcep.fr** : sans rapport avec le mobile, pas utilisé.

## 10. Travail ([TODO](../todo/TODO.md))

| Action | Contenu | Dépend de |
|--------|---------|-----------|
| TODO-2.86 | Points à vérifier du § 9 | aucune |
| TODO-1.34 | Décisions, toutes prises le 2026-12-17 ([D-378](../07-decisions.md#d-378) à [D-382](../07-decisions.md#d-382)) | aucune |
| TODO-4.57 | Préparation trimestrielle sur la machine Oracle : grille et dalles (§ 8.1) | TODO-2.86 |
| TODO-4.58 | Opérateur de l'appareil, couverture au point, dalles servies (§ 8.2) | TODO-4.57 |
| TODO-4.59 | Alerte de retard et e-mail SOS selon [RG-NOT-11](../02-regles-metier.md#rg-not-11) | TODO-4.58 |
| TODO-4.60 | Positions arrivées en retard marquées dans l'API (§ 7) | aucune |
| TODO-5.94 | « Réseau de mon téléphone » dans « Paramètres » (§ 3) | TODO-4.58 |
| TODO-5.95 | Couche « Couverture », cache autour du départ, trous de réseau (§ 6, § 7) | TODO-4.58, TODO-4.60, TODO-5.94 |
| TODO-6.61 | Page « couverture » et couche sur les cartes du Web (§ 5, § 7) | TODO-4.58, TODO-4.60 |
| TODO-4.61 | Carte des trous de réseau vécus : comptage par case de 100 m, seuil, dalles (§ 7) | TODO-4.60 |
| TODO-5.96 | Réglage « Contribuer à la carte des trous de réseau », cases sur la couche « Couverture » de l'application | TODO-4.61, TODO-5.95 |
| TODO-6.62 | Même réglage et mêmes cases sur le Web ; politique de confidentialité | TODO-4.61, TODO-6.61 |
