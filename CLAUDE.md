# CLAUDE.md — NautiLink

Dépôt de spécification fonctionnelle de NautiLink (Android + iPhone + Web + serveur), avec le site de présentation (site vitrine), le serveur et l'application Flutter (`app/` : vraie application branchée sur le serveur ; la démonstration V0, figée, D-144). Tout est rédigé en français. La spécification fait foi sur le code.

## Où trouver quoi

| Besoin | Fichier |
|--------|---------|
| Présentation du dépôt | `README.md` (français, fait foi) et `README.en.md` (traduction anglaise, à modifier en même temps, D-276) |
| Sens d'un mot | `docs/00-glossaire.md` |
| Périmètre, écrans, architecture | `docs/01-cahier-des-charges.md` |
| Comportement exact, cas limites | `docs/02-regles-metier.md` (`RG-<DOMAINE>-<nn>`) |
| Enchaînement des écrans | `docs/03-parcours-utilisateur.md` |
| Offre gratuite, abonnement | `docs/04-modele-economique.md` |
| Couleurs, polices, ton, logo | `docs/05-identite-marque.md` |
| Ce qui n'est pas décidé | `docs/06-questions-ouvertes.md` (`Q-nn`) |
| Pourquoi une règle est ainsi | `docs/07-decisions.md` (`D-nn`) |
| Architecture technique : serveur, base, fichiers, e-mails, push | `docs/08-architecture.md` |
| Versions des composants, numéros de build, matrice de compatibilité, licence | `docs/09-versions.md`, `LICENSE` |
| API du serveur (OpenAPI), formats de données, synchronisation | `docs/api/openapi.yaml`, `docs/08-architecture.md` §4 |
| Scénarios de tests fonctionnels | `docs/tests/scenarios-fonctionnels.md` (`TS-<DOMAINE>-<nn>`) |
| Ce qu'il reste à faire, dans quel ordre | `docs/todo/TODO.md` (`TODO-x.y`), `docs/todo/Todo-a-valider.md`, `docs/todo/Todo-done.md` |
| Fiche d'une action (objectif, périmètre, critères d'acceptation, compte rendu) | `docs/todo/item/<identifiant>.md` (`h` à la place de `:`) |
| Demandes en vrac de l'utilisateur | `docs/todo/Todo-ithem-for-todo.md` |
| Textes affichés aux utilisateurs (avertissement bêta, conduite à tenir après un SOS) | `docs/textes/` |
| Application mobile (Flutter : Android, iPhone ; vraie application avec `--dart-define=NAUTILINK_MODE=reel`) | `app/` (`lib/`, `test/`), voir `app/README.md` ; Flutter 3.47.9 |
| Serveur central (Go, hébergé sur pi-appliance, D-62, puis sur une machine Oracle Cloud après la bascule, D-362) | `server/`, voir `server/README.md` ; image publiée par `.github/workflows/webSite.yml` ; Oracle : `server/compose.oracle.yaml`, `server/Caddyfile.oracle` ; Pi plus utilisé, sa configuration retirée (D-427) |
| Site de présentation (GitHub Pages) | `site/index.html` (français), `site/en/index.html` (anglais), `site/es/`, `site/it/`, `site/de/index.html` (espagnol, italien, allemand) : mêmes sections, à modifier ensemble, cinq drapeaux dans l'en-tête (RG-PRM-09, D-231, D-356), page unique à sections (`#installer`, `#tarifs`, `#securite`, `#faq`, `#a-propos`, `#avertissement`, D-192), `style.css`, `memo.css` (styles du mémo sécurité) ; `memo.html`, page du mémo pour les applications, fabriquée par `app/outils/copier-memo.sh` avec la copie hors ligne de l'application (D-193), et `en/memo.html`, `es/memo.html`, `it/memo.html`, `de/memo.html` dans les autres langues ; anciennes pages (`telecharger.html`, `abonnement.html`, `securite.html`, `faq.html`, `a-propos.html`, `avertissement.html`) en renvois vers leur section (`securite.html` vers `memo.html`) ; `app-store.txt`, adresse de l'application sur l'App Store (D-194, D-259) ; publié par `.github/workflows/vitrine.yml` (APK et IPA : `AppAndroidAPK.yml`, `AppIphoneIPA.yml`, D-214) |
| Envoi de SMS et MMS sur Android (Google Play, API, MMS) | `docs/etudes/sms-mms-android.md` |
| SMS envoyés par le serveur (Octopush, quand le téléphone ne l'a pas fait) : prestataire, réglage, coût, suivi | `docs/etudes/sms-serveur.md`, D-313, `server/sms_serveur.go` |
| GPS en arrière-plan sur Android, batterie, reprise | `docs/etudes/gps-arriere-plan-android.md` |
| Autorisations Android, versions visées, Google Play | `docs/etudes/autorisations-android.md` |
| Localisation en arrière-plan sur iPhone, App Store | `docs/etudes/localisation-arriere-plan-iphone.md` |
| Notes vocales : format audio, transcription | `docs/etudes/notes-vocales.md` |
| Compte et codes d'accès de l'API Météo-France (météo des navigations) | `docs/etudes/meteofrance-connexion.md` |
| Disponibilité du nom NautiLink : marques, domaines, réseaux sociaux | `docs/etudes/nom-nautilink.md` |
| Offre bêta (20 abonnements offerts) : parcours, messages d'annonce, traitement des demandes | `docs/etudes/offre-beta.md` |
| Domaine `nautilink.org` : enregistrements DNS, réglages, vérification | `docs/etudes/domaine-nautilink.md`, `outils/verifier-domaine.sh`, workflow `.github/workflows/domaine.yml` |
| Adresses e-mail de `nautilink.org` : rôle de chacune (`contact@` public, `nautilink@` expéditeur du serveur), réglages OVH | `docs/etudes/adresses-email.md` |
| Blocage par Microsoft Defender SmartScreen de `nautilink.org` ou `app.nautilink.org` : formulaire de contestation, démarche du 2026-12-10 | `docs/etudes/smartscreen-microsoft.md` |
| Sauvegarde de la base, non chiffrée, sur un autre Pi, vérifiée par une restauration ; remise en service à partir d'une copie | `docs/etudes/restauration-base.md`, `server/compose.sauvegarde.yaml` (D-352) |
| Cartes et données du SHOM sur la carte du Web : licences, WMTS | `docs/etudes/shom-cartes.md` |
| Plusieurs versions de l'Application web : déploiement, compatibilité | `docs/etudes/versions-web.md` |
| Couverture du réseau mobile : cartes de l'Arcep, alerte de retard renseignée, carte de couverture, opérateur du téléphone (D-378 à D-382, RG-NOT-11, RG-PRM-10, RG-PRM-11, RG-NAV-58 à RG-NAV-60, RG-DON-04) | `docs/etudes/couverture-reseau.md` |
| Étude du look de l'application mobile de décembre 2026 : diagnostic de la 0.5.23, 10 propositions, atelier interactif | `docs/etudes/etudeLook2dec/` (`index.html`, `atelier.html`, `evolution-0.5.23.md`, `atelier.md`), D-232 (thème clair annulé, D-243) |
| Compte créé par défaut, sans mot de passe : impacts, garde-fous, questions | `docs/etudes/compte-par-defaut.md`, D-265, D-266 |
| Publier l'application sur l'App Store (iPhone : identifiant, secrets du workflow, fiche, relecture, soumission du dernier build par un lancement manuel : `AppStoreSoumission.yml`, D-269, D-275, D-278) et sur Google Play (Android, envoi du dernier AAB par un lancement manuel : `GooglePlaySoumission.yml`, D-274, D-277, D-278 ; compte, clé, AAB, déclarations, achat, essais) | `docs/etudes/app-store.md` |
| Bancs d'essai de charge du serveur en production : machine, méthode (k6 par Docker), scénarios `NAV_TYPE<n>`, résultats datés, estimation de la capacité | `docs/etudes/banc-essai-charge.md`, scripts et photos d'essai dans `outils/bench/` |
| Mignons qui se baladent sur l'écran (NautiLink et Roadlink) : planche des dessins proposés et choisis, repris par `app/assets/mignons/` et `server/web/static/mignons/` | `docs/etudes/mignons.html`, RG-NAV-77, D-21dec26-09:24-38 |
| Différences entre l'Application web, l'application iPhone et l'application Android : tableaux numérotés `DIF-<nn>` (identifiants stables, jamais renumérotés), écarts relevés en les préparant (D-410) | `docs/etudes/differences-web-iphone-android.md` |

## Ordre de priorité en cas d'écart

1. `02-regles-metier.md`
2. `07-decisions.md` (la plus récente l'emporte)
3. `01-cahier-des-charges.md`
4. `03-parcours-utilisateur.md`, `04-modele-economique.md`
5. `05-identite-marque.md` pour l'apparence uniquement

Un écart entre documents est un défaut : le signaler et le corriger, ne pas choisir silencieusement.

## Règles de rédaction

- **Une information, un seul endroit.** Une règle est écrite dans `02-regles-metier.md` ; les autres documents la citent par son identifiant (`RG-NAV-05`) au lieu de la recopier.
- **Ne rien inventer.** Un comportement non décidé va dans `06-questions-ouvertes.md` (avec une proposition marquée non validée), jamais directement dans les règles. Pour trancher, demander à l'utilisateur (skill `clarify-request`).
- **Identifiants stables.** `RG-…`, `Q-nn`, `D-nn` ne sont jamais renumérotés ni réutilisés. Nouvelle règle : numéro suivant du domaine. Règle abandonnée : la barrer avec un renvoi vers la décision.
- **Nouveaux `D-`, `Q-` et `TODO-` : horodatage, plus de numéro** (demande de l'utilisateur du 2026-12-19, pour ne plus avoir de conflit de numéro entre sessions et agents qui travaillent en parallèle). Forme `<jour><mois><année>-<heure:minute>-<aléa>`, par exemple `D-6may26-22:12-583` : jour sans zéro, mois en trois lettres anglaises minuscules (`jan feb mar apr may jun jul aug sep oct nov dec`), année sur deux chiffres, heure UTC, aléa de 0 à 999. Pris à la création avec `echo "$(LC_ALL=C date -u +%-d%b%y | tr A-Z a-z)-$(date -u +%H:%M)-$((RANDOM%1000))"` (exemple : `D-19dec26-16:31-810`, `Q-…`, `TODO-…`). Le TODO se range sous la section de son sujet : l'identifiant ne porte plus le numéro de section. Les identifiants numérotés existants (`D-453`, `Q-137`, `TODO-4.88`) restent tels quels, ne sont ni renumérotés ni convertis. `RG-<DOMAINE>-<nn>` et `TS-<DOMAINE>-<nn>` restent numérotés par domaine.
- **Ancres** : chaque identifiant porte une ancre HTML minuscule (`<a id="rg-nav-05"></a>`, `<a id="q-12"></a>`, `<a id="d-07"></a>`, `<a id="d-19dec26-16:31-810"></a>`) pour les liens entre fichiers.
- **Vocabulaire** du glossaire uniquement : *navigateur*, *ami* (qui remplace *suiveur* et *contact SOS*, D-176), *navigation*, *accès* de périmètre *navigation* ou *navigateur*, etc. Nouveau terme : l'ajouter au glossaire.
- **Libellés d'interface** entre guillemets français, tels qu'affichés : « Démarrer navigation », « Envoyer un SOS ».
- Noms de fichiers : minuscules, sans accents ni espaces, préfixe numérique pour l'ordre de lecture ; exception : `TODO.md`, `Todo-done.md` et `Todo-ithem-for-todo.md`, noms imposés par le skill `todo`, rangés dans `docs/todo/`.
- Markdown GitHub ; schémas en Mermaid.

## Boutons de l'interface

- **Même organisation des boutons** sur l'Application web et sur les applications mobiles (Android, iPhone) : mêmes boutons, même ordre, mêmes regroupements, au même endroit. Toute modification d'un côté se fait aussi de l'autre (demande de l'utilisateur du 2026-12-17, TODO-6.69).
- **Boutons d'une même ligne : même largeur**, sur le Web comme sur mobile.

## Feuille de route

Skill `todo` ; les actions sont groupées en lots (`LOT-n`) réalisés par l'agent `todo`. Lire `docs/todo/Todo-ithem-for-todo.md` avant de travailler : chaque demande devient une action du TODO (ou une question `Q-nn` si c'est une décision à prendre), puis est retirée du fichier. Une action tient sur une ligne du TODO ; son détail et ses critères d'acceptation sont dans sa fiche `docs/todo/item/<identifiant>.md` (`h` à la place de `:` dans le nom ; une nouvelle action = une ligne et une fiche, modèle `todo/template/item.md` du dépôt `claude_skills`, note technique `docs/note-technique-gestion_fr.md` §5). Mettre le TODO et la fiche à jour dans le même commit que le travail : `[~]` en cours, `[?]` quand toutes les vérifications automatisables sont passées et qu'il ne reste qu'un constat humain (section « Validation humaine attendue » de la fiche : la ligne passe dans `docs/todo/Todo-a-valider.md`, puis dans `Todo-done.md` en `[x]` une fois le constat fait), `[x]` et déplacement dans `Todo-done.md` quand les critères d'acceptation sont constatés. Une question tranchée débloque l'action `[!]` correspondante de la section 1.

## Trancher une question

Dans un même commit :

1. ajouter une ligne `D-<horodatage>` datée dans `07-decisions.md` (problème, choix, règles touchées) ;
2. écrire ou modifier les règles dans `02-regles-metier.md` ;
3. mettre à jour les autres documents qui citent le sujet (`grep -rn "Q-nn\|<mot-clé>" docs README.md`) ;
4. supprimer la question de `06-questions-ouvertes.md` ;
5. cocher l'action correspondante du TODO et la déplacer dans `docs/todo/Todo-done.md`.

## Versions

Version continue (note technique de gestion de `claude_skills`, §8, skill `release`) : tout commit qui change un composant déployé change sa version, sans question ; correctif par défaut, mineur pour une fonction visible, majeur seulement après accord de l'utilisateur.

Serveur (`server/VERSION`), application (`version:` de `app/pubspec.yaml`) et site (`site/VERSION`) ont chacun leur version (D-128). Changer une version : dans le même commit, ajouter une ligne à la matrice de `docs/09-versions.md` et mettre à jour le tableau « Versions » du `README.md` (version et modifications majeures du composant) et celui de `README.en.md` (version et dernière modification, traduite). Le serveur est déployé par l'image `:latest` de `server/compose.oracle.yaml` (D-173) : aucune étiquette à changer.

## Vérifications avant commit

Prototype (`app/`) : `flutter analyze` et `flutter test` sans erreur.

Serveur (`server/`) : `gofmt -l .` vide, `go vet ./...` et `go test ./...` sans erreur. Les essais avec PostgreSQL demandent `NAUTILINK_BASE_TEST` sur une base jetable (voir `server/README.md`).


```bash
# identifiants cités mais non définis (doit être vide)
grep -rhoE '\b(RG-[A-Z]+-[0-9]{2}|Q-[0-9]{2,3}|D-[0-9]{2,3}|(Q|D|TODO)-[0-9]{1,2}[a-z]{3}[0-9]{2}-[0-9]{2}:[0-9]{2}-[0-9]{1,3})\b' docs README.md | tr A-Z a-z | sort -u > /tmp/cites
grep -rhoE 'id="(rg-[a-z]+-[0-9]{2}|q-[0-9]{2,3}|d-[0-9]{2,3}|(q|d|todo)-[0-9]{1,2}[a-z]{3}[0-9]{2}-[0-9]{2}:[0-9]{2}-[0-9]{1,3})"' docs | sed -E 's/id="(.*)"/\1/' | tr A-Z a-z | sort -u > /tmp/definis
comm -23 /tmp/cites /tmp/definis
```

## Paramètres des skills

- **`spec-sync`** :
  - spécification de référence : `docs/02-regles-metier.md` (français), complétée par `docs/01-cahier-des-charges.md` ;
  - traductions : aucune ;
  - évolutions futures : `docs/01-cahier-des-charges.md` §9 et `docs/06-questions-ouvertes.md` §5 ;
  - schémas : `docs/01-cahier-des-charges.md` §4 (Mermaid) ;
  - arborescence du dépôt : `README.md` (tableau « Documents ») et `CLAUDE.md` ;
  - avancement : `docs/todo/TODO.md` ;
  - historique : `docs/07-decisions.md`.
- **`todo`** :
  - TODO : `docs/todo/TODO.md` ; fiches d'action : `docs/todo/item/` ; actions à valider : `docs/todo/Todo-a-valider.md` ; actions réalisées : `docs/todo/Todo-done.md` ; boîte de réception : `docs/todo/Todo-ithem-for-todo.md` ;
  - spécification : `docs/02-regles-metier.md` et `docs/01-cahier-des-charges.md` ;
  - filtres : non (pas de site publié) ;
  - lots : tableau « Lots » en tête de `docs/todo/TODO.md`.
- **Agent `todo`** :
  - branche de push : `main`, une action = un commit poussé ;
  - effort de raisonnement : faible (`effort: low` au lancement de l'agent), demandé par l'utilisateur le 2026-12-17 ;
  - vérification après chaque action : commandes de la section « Vérifications avant commit » ;
  - lancement depuis la session principale : « Réalise LOT-n avec l'agent todo » (un lot) ou « Réalise le TODO avec l'agent todo » (tous les lots réalisables, à la suite) ; les questions qu'il rend sont posées à l'utilisateur par la session principale.
  - génération des applications (fin du TODO, si le composant a changé) : application web et serveur `webSite.yml` (`server/`), Android `AppAndroidAPK.yml` (`app/`), iPhone `AppIphoneIPA.yml` (`app/`) ; jamais `AppStoreSoumission.yml`, `GooglePlaySoumission.yml` ni `vitrine.yml` sans demande expresse ;
- **`clarify-request`** : toute question fonctionnelle sans réponse dans `docs/` se pose à l'utilisateur, puis se trace en `D-nn`.
