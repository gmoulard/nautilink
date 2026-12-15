# Étude : faire réanalyser nautilink.org et app.nautilink.org par Microsoft Defender SmartScreen

**Statut : formulaires de contestation ouverts et préremplis le 2026-12-10 pour les deux adresses ; envoi (CAPTCHA, « Envoyer ») fait par l'utilisateur ; réponse de Microsoft attendue. Le 2026-12-11, Firefox est bloqué aussi (403, puis `SSL_ERROR_NO_CYPHER_OVERLAP`) sur un poste d'entreprise, par la protection du réseau de Microsoft Defender (événement 1126) : voir §7. Le 2026-12-14, `app.nautilink.org` est toujours bloqué sur ce poste et au Crédit Agricole, alors que `https://nautilink.org` ne l'est plus : la cause tient surtout à `app.nautilink.org` (adresse IP d'une box Free, page de connexion) : voir §8 et §9.**

## 1. Le problème

Microsoft Defender SmartScreen (Edge, Windows) peut afficher une page rouge d'avertissement sur :

| Adresse | Rôle | Voir |
|---------|------|------|
| `https://nautilink.org/` | Site de présentation (GitHub Pages) | [domaine-nautilink.md](domaine-nautilink.md) |
| `https://app.nautilink.org/` | Application web (serveur NautiLink sur le Pi) | [domaine-nautilink.md](domaine-nautilink.md) |

Un visiteur bloqué par cet avertissement n'installe pas l'application et ne se connecte pas à l'Application web.

## 2. Causes probables

- **Domaine récent** (acheté le 2026-12-01) : SmartScreen se méfie des adresses qui n'ont pas encore de réputation. Ce risque baisse avec le temps et le trafic.
- **Page de connexion avec les boutons Google et Apple** sur `app.nautilink.org` ([D-306](../07-decisions.md#d-306)) : c'est un motif classique de détection d'hameçonnage.
- **Téléchargement d'un APK** depuis le site de présentation : SmartScreen évalue à part la réputation des fichiers téléchargés (« réputation de téléchargement »), qui est distincte de celle de l'adresse.

## 3. Les formulaires Microsoft : lequel sert à quoi

| Formulaire | Adresse | Usage | Retenu |
|------------|---------|-------|--------|
| Contestation SmartScreen d'un site signalé comme hameçonnage | `https://feedback.smartscreen.microsoft.com/feedback.aspx?t=1&url=<adresse>` | Demander la réanalyse d'une adresse bloquée à tort | **Oui** |
| Signalement SmartScreen d'un site dangereux | `…/feedback.aspx?t=0&url=<adresse>` | Signaler un site d'hameçonnage ou de logiciels malveillants (l'inverse) | Non |
| « Report unsafe site » | `https://www.microsoft.com/en-us/wdsi/support/report-unsafe-site` | Signaler un site dangereux (l'inverse) | Non |
| « Submit a file for malware analysis » | `https://www.microsoft.com/en-us/wdsi/filesubmission` | Fichiers seulement (pas d'adresse) ; profil « Software developer » pour un éditeur | Seulement si l'APK est bloqué |

Le même formulaire de contestation s'ouvre depuis Edge : sur la page rouge, « Plus d'informations », puis « Signaler que ce site ne contient pas de menaces ».

## 4. Ce qui a été fait le 2026-12-10

1. Avec le navigateur intégré de Claude (compte Microsoft de l'utilisateur connecté), le portail « Submit a file for malware analysis » a été ouvert en profil « Software developer ». Il ne demande qu'un fichier et n'a donc pas été utilisé.
2. La page « Report unsafe site » a été écartée, car elle sert à signaler un site dangereux.
3. Le formulaire de contestation SmartScreen (`t=1`) a été ouvert pour chaque adresse, dans deux onglets :
   - `https://feedback.smartscreen.microsoft.com/feedback.aspx?t=1&url=https://nautilink.org/`
   - `https://feedback.smartscreen.microsoft.com/feedback.aspx?t=1&url=https://app.nautilink.org/`

   Le formulaire affiche « Site web signalé comme étant un site d'hameçonnage », l'adresse déjà remplie et la langue (Français).
4. L'utilisateur saisit le CAPTCHA et clique sur « Envoyer » dans chaque onglet. Claude ne remplit pas de CAPTCHA.

## 5. Texte de justification (si un champ libre est demandé)

> NautiLink is a legitimate maritime safety application developed by an independent publisher. `nautilink.org` is the public presentation site (hosted on GitHub Pages) and `app.nautilink.org` is the web application of the same service (account sign-in, including Google and Apple sign-in, trip sharing with friends, SOS alerts). The domain is recently registered, which may explain the reputation flag. No malware, phishing or deceptive content is hosted. Please re-evaluate and remove the block.

## 6. Suite

- **Délai** : Microsoft ne confirme pas toujours la réception du formulaire de contestation. La réévaluation prend en général quelques jours. Pour vérifier, ouvrir les deux adresses dans Edge.
- **APK bloqué au téléchargement** : envoyer l'APK au portail « Submit a file for malware analysis » (profil « Software developer », option « Incorrectly detected as malware/malicious ») avec le texte du §5 ; le suivi se fait sur `https://www.microsoft.com/en-us/wdsi/submissionhistory`.
- **Autres listes à vérifier** : Google Safe Browsing (`https://transparencyreport.google.com/safe-browsing/search`) et VirusTotal.
- **Nouveau blocage** (nouvelle adresse, nouvelle page de connexion) : refaire le §4 pour l'adresse concernée.

## 7. Blocage par le filtrage web d'une entreprise (constat du 2026-12-11)

**Constat.** Sur un poste Orange, Firefox (153.4) ne peut pas ouvrir `nautilink.org`. Deux erreurs ont été vues :

1. « Looks like there's a problem with this site » avec « 403 Forbidden » pour `http://nautilink.org` ;
2. « Warning: Security Risk » pour `https://nautilink.org`, avec dans les outils de développement (onglet « Réseau », « Sécurité ») `SSL_ERROR_NO_CYPHER_OVERLAP` et un transfert `NS_ERROR_GENERATE_…`.

**Le site n'est pas en cause.** Le même jour, depuis le même poste, hors du navigateur :

| Vérification | Résultat |
|--------------|----------|
| `http://nautilink.org/`, `http://www.nautilink.org/`, `https://www.nautilink.org/` | 301 vers `https://nautilink.org/` (serveur GitHub.com) |
| `https://nautilink.org/` | 200, page servie par GitHub Pages |
| `https://app.nautilink.org/` | 307 vers `/nautilink/` |
| Poignée de main TLS 1.3 | Réussie (`TLS_AES_128_GCM_SHA256`) |
| Poignée de main TLS 1.2 | Réussie (`ECDHE-RSA-CHACHA20-POLY1305`) |
| Certificat | Let's Encrypt `YR2`, du 2026-12-01 au 2027-03-01, pour `nautilink.org` et `www.nautilink.org`, chaîne jusqu'à `ISRG Root X1` |

**Firefox n'est pas en cause non plus.** Aucune suite de chiffrement n'est retirée, ni dans le profil ni par les politiques de l'entreprise, qui imposent seulement TLS 1.2 au minimum.

**Le proxy de l'entreprise est écarté.** `about:networking#dns` montre que Firefox résout lui-même `nautilink.org` vers les adresses de GitHub Pages (`185.199.108-111.153`) : la connexion part directement, sans proxy.

**Cause constatée : Microsoft Defender, protection du réseau (« Network Protection »).** Sur le poste, Microsoft Defender for Endpoint est actif (service « Sense ») avec la protection du réseau en mode blocage (`EnableNetworkProtection = 1`). McAfee n'est pas installé. Le journal `Microsoft-Windows-Windows Defender/Operational` contient, pour chaque essai, l'événement **1126** :

> Votre administrateur informatique a fait en sorte que Microsoft Defender exploit Guard bloque une connexion réseau potentiellement dangereuse. Destination : `https://nautilink.org`, nom du processus : `firefox.exe`.

La protection du réseau applique à tous les navigateurs, Firefox compris, le blocage qu'Edge applique avec SmartScreen. Elle répond 403 à une adresse `http://` et coupe la poignée de main TLS d'une adresse `https://` (d'où `SSL_ERROR_NO_CYPHER_OVERLAP`). Elle se fonde sur :

- la **réputation SmartScreen** de l'adresse : c'est le blocage traité aux §1 à §6 ;
- et, selon les réglages de l'entreprise, sur ses **indicateurs** (listes d'adresses bloquées) ou son **filtrage par catégorie** de Defender for Endpoint, qui peut bloquer les domaines sans catégorie.

**Vérifier sur un poste Windows.**

```powershell
Get-WinEvent -LogName 'Microsoft-Windows-Windows Defender/Operational' -MaxEvents 3000 | Where-Object { $_.Id -in 1125,1126 -and $_.Message -match 'nautilink' } | Select-Object -First 5 TimeCreated,Id,Message | Format-List
```

L'événement 1126 signale un blocage, le 1125 un simple audit.

**Faire lever le blocage.**

| Démarche | Où | Effet |
|----------|----|-------|
| Contestation SmartScreen (`t=1`) pour `nautilink.org` et `app.nautilink.org` | §4 | Débloque Edge et la protection du réseau de Defender, sur tous les postes Windows |
| Exception (indicateur « Autoriser ») pour les deux adresses dans Defender for Endpoint | Support informatique de l'entreprise, en citant l'événement 1126 | Débloque les postes de l'entreprise tout de suite, même si le blocage vient de ses propres règles |
| Demande de catégorie Symantec/Blue Coat, faite le 2026-12-11 pour `app.nautilink.org` | `https://sitereview.bluecoat.com/` (vérification humaine Cloudflare à faire soi-même) | Débloque les postes derrière les filtres Symantec, dans d'autres entreprises ; sans effet sur Defender |
| Demande de catégorie Trellix/McAfee, si un visiteur est bloqué par McAfee | E-mail à `sites@trellix.com` (`trustedsource.org` ne prend plus de demandes depuis le 2026-11-17) | Débloque les postes équipés de McAfee/Trellix ; sans effet sur Defender |

## 8. Recherche du 2026-12-14 : catégorie « domaine nouvellement enregistré »

**Constat.** Le 2026-12-14, le poste Orange bloque encore les deux adresses : 59 événements 1126 dans la journée (Chrome), et des blocages presque chaque jour depuis le 2026-12-03, y compris après les contestations du 2026-12-10. Sur ce poste, les seules autres adresses bloquées sont un site pour adultes et deux sites douteux : l'entreprise filtre donc **par catégorie** (filtrage web de Defender for Endpoint), en plus de la réputation SmartScreen.

**Réputation publique du domaine (2026-12-14).**

| Service | `nautilink.org` | `app.nautilink.org` |
|---------|-----------------|---------------------|
| VirusTotal (94 moteurs) | 0 détection | 0 détection |
| Catégorie VirusTotal | BitDefender : `new_domain_1m` ; Forcepoint : « newly registered websites » | — |
| Google Safe Browsing | Aucun contenu suspect | — |

Aucun moteur ne classe le domaine comme dangereux ; plusieurs le classent comme **nouvellement enregistré**.

**Cause possible (à nuancer par le §9).** Le filtrage web de Defender for Endpoint a une catégorie « Uncategorized — Newly registered domains » : les domaines enregistrés depuis moins de 30 jours et pas encore classés ailleurs. Une entreprise qui bloque « Uncategorized » bloque tous les domaines récents. `nautilink.org` a été enregistré le **2026-12-01 à 07:48 UTC** (RDAP) : il sort de cette catégorie au plus tard vers le **2026-12-31**, sans démarche.

**Ce qu'on peut faire.**

| Démarche | Qui | Effet |
|----------|-----|-------|
| Attendre le 2026-12-31, puis relancer `Get-WinEvent` (§7) | Personne | Si le blocage s'arrête, c'était la catégorie ; sinon, c'est la réputation SmartScreen ou une règle de l'entreprise |
| Demander au support informatique d'Orange un indicateur « Autoriser » pour `nautilink.org` et `app.nautilink.org`, ou une contestation de catégorie (« Dispute category », traitée par Microsoft en un jour ouvré) | Administrateur Defender de l'entreprise | Débloque les postes de l'entreprise ; un propriétaire de site ne peut pas demander lui-même un changement de catégorie |
| Ouvrir les deux adresses dans Edge sur un PC personnel | L'utilisateur | Page rouge : la réputation SmartScreen est en cause, refaire le §4 depuis la page rouge et attendre l'e-mail du « SmartScreen Reputation Group » (répondre à cet e-mail pour relancer) ; pas de page rouge : seul le filtrage de l'entreprise est en cause |
| Garder le domaine stable (HTTPS valide, pas de changement d'hébergement ni de DNS) | Projet | Recommandé par Microsoft pour bâtir la réputation |

**Sources.** Microsoft Learn : [Web content filtering](https://learn.microsoft.com/en-us/defender-endpoint/web-content-filtering), [Unexpected block warning](https://learn.microsoft.com/en-us/troubleshoot/microsoft-edge/development/unexpected-block-warning) ; [VirusTotal](https://www.virustotal.com/gui/domain/nautilink.org/details) ; [Google Safe Browsing](https://transparencyreport.google.com/safe-browsing/search?url=nautilink.org).

## 9. `app.nautilink.org` bloqué seul (constat du 2026-12-14)

**Constat.** Au Crédit Agricole, `app.nautilink.org` est bloqué mais pas `nautilink.org` (signalé par l'utilisateur, filtre non identifié). Chrome y affiche `ERR_TUNNEL_CONNECTION_FAILED` : le navigateur passe par le proxy de l'entreprise, qui a refusé d'ouvrir la connexion vers `app.nautilink.org:443`. Pour une adresse `https://`, Chrome n'affiche pas la page de blocage du proxy, seulement ce code ; ouvrir `http://app.nautilink.org/` (en `http`) peut faire apparaître cette page et le nom de l'éditeur du filtre.

**Le Pi n'est pas en cause.** Le 2026-12-14, depuis des serveurs d'hébergeurs de 15 pays (`check-host.net`), la connexion TCP au port 443 réussit partout et `https://app.nautilink.org/nautilink/` répond 200 partout : le Pi ne refuse pas les adresses des hébergeurs, d'où partent les proxys d'entreprise. Le refus vient donc d'une règle du proxy du Crédit Agricole. Sur le poste Orange, le journal de Defender (§7) montre le même écart :

| Adresse | Blocages (événement 1126) | Dernier blocage |
|---------|---------------------------|-----------------|
| `https://app.nautilink.org` | 166 | 2026-12-14 23:07 |
| `http://nautilink.org/` | 19 | 2026-12-14 18:33 |
| `https://nautilink.org` | 55 | 2026-12-11 18:42 |

`https://nautilink.org` n'est plus bloqué depuis le soir du 2026-12-11, peu après la contestation du 2026-12-10 (§4). La catégorie « domaine nouvellement enregistré » (§8) vaut pour tout le domaine : elle n'explique pas l'écart entre les deux adresses.

**Ce qui distingue `app.nautilink.org`.**

| Point | `nautilink.org` | `app.nautilink.org` |
|-------|-----------------|---------------------|
| Hébergement | GitHub Pages (`185.199.108-111.153`, très bonne réputation) | Le Pi, derrière une box Free : `CNAME vdl.moulard.org`, `82.66.246.212`, AS12322 (Free SAS), adresse **résidentielle** |
| Certificat présenté sans nom de site (connexion par l'adresse IP, comme le font les robots d'analyse) | Celui de GitHub | **Certificat autosigné** `O=pi-appliance, CN=pi-vdl.local` ; VirusTotal étiquette l'adresse IP `self-signed` |
| Page d'accueil | Présentation | Redirection directe (307) vers la page de connexion, avec les boutons Google et Apple ([D-306](../07-decisions.md#d-306)) |
| VirusTotal | 0 détection | 0 détection ; adresse IP 0 détection, « Unrated » partout |

Pour les filtres d'entreprise, un domaine récent, hébergé sur une adresse IP résidentielle, qui affiche d'emblée une page de connexion avec Google et Apple, ressemble à un site d'hameçonnage. Beaucoup de filtres (Zscaler, Palo Alto, Netskope, Forcepoint, Defender) bloquent aussi les adresses « non classées » ou « inconnues » : `nautilink.org` est classé (Forcepoint, BitDefender), `app.nautilink.org` peut ne pas l'être.

**Pistes, de la plus simple à la plus lourde.**

| Piste | Effort | Effet attendu |
|-------|--------|---------------|
| Identifier le filtre du Crédit Agricole (nom et logo sur la page de blocage) et demander un classement de `app.nautilink.org` chez cet éditeur (formulaires publics : Zscaler, Palo Alto, Forcepoint, Fortinet, Cisco Talos ; Symantec déjà fait le 2026-12-11 ; vérification humaine à faire soi-même) | Faible | Débloque les entreprises qui utilisent ce filtre, en quelques jours |
| Refaire la contestation SmartScreen de `app.nautilink.org` depuis la page rouge d'Edge, et répondre à l'e-mail du « SmartScreen Reputation Group » s'il arrive | Faible | Débloque Edge et Defender si la réputation SmartScreen est en cause |
| Ne plus présenter de certificat autosigné : servir le certificat Let's Encrypt par défaut, ou refuser les connexions sans nom de site, dans le proxy du Pi (hors de ce dépôt) | Faible | Retire un signal suspect vu par les robots d'analyse |
| Page d'accueil publique sur `app.nautilink.org/` (nom, lien vers `nautilink.org`, contact, confidentialité) au lieu d'une redirection directe vers la connexion | Moyen | Réduit la ressemblance avec une page d'hameçonnage |
| Mettre `app.nautilink.org` derrière un relais à bonne réputation (proxy Cloudflare, ou petit serveur loué relié au Pi) | Élevé, **décision d'architecture** ([D-62](../07-decisions.md#d-62)) ; le relais voit le trafic en clair s'il termine le TLS | Retire l'adresse IP résidentielle, cause la plus probable des blocages durables ; le serveur virtuel dans l'Union européenne prévu après la bêta ([D-96](../07-decisions.md#d-96)) aura le même effet |
