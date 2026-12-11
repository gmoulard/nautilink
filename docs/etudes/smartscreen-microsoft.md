# Étude : faire réanalyser nautilink.org et app.nautilink.org par Microsoft Defender SmartScreen

**Statut : formulaires de contestation ouverts et préremplis le 2026-12-10 pour les deux adresses ; envoi (CAPTCHA, « Envoyer ») fait par l'utilisateur ; réponse de Microsoft attendue. Le 2026-12-11, Firefox est bloqué aussi (403, puis `SSL_ERROR_NO_CYPHER_OVERLAP`) sur un poste d'entreprise, très probablement par McAfee Web Control : voir §7.**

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

**Cause probable : McAfee (Trellix) Endpoint Security.** Les politiques Firefox de l'entreprise installent d'office son module **Web Control**. Il ne filtre que les navigateurs. Il bloque les domaines récents ou sans catégorie, tantôt par une réponse 403, tantôt en coupant la poignée de main TLS (d'où `SSL_ERROR_NO_CYPHER_OVERLAP`). Cela explique les deux erreurs et le blocage d'Edge. La cause de fond est la même qu'au §2 : le domaine est récent et n'a encore ni réputation ni catégorie.

**Vérifier.**

- Sur le poste : console McAfee/Trellix (icône de la barre des tâches), journal des événements de Web Control, rechercher `nautilink.org`.
- Hors de l'entreprise : ouvrir `https://nautilink.org/` depuis un téléphone en 4G, sans wifi.

**Faire lever le blocage.**

| Démarche | Où | Effet |
|----------|----|-------|
| Demander une catégorie (« Travel » ou « Recreation/Hobbies ») pour `nautilink.org` et `app.nautilink.org` | E-mail à `sites@trellix.com`. L'ancien portail `trustedsource.org` ne prend plus de demandes depuis le 2026-11-17 ; son remplaçant, `https://urlfeedback.skyhigh.cloud/`, est réservé aux clients Trellix et Skyhigh, avec connexion. Le support informatique d'une entreprise cliente peut aussi y déposer la demande | Débloque tous les postes équipés de McAfee/Trellix, dans toutes les entreprises |
| Même demande, au cas où un filtre Symantec/Blue Coat serait aussi en place | `https://sitereview.bluecoat.com/` (vérification humaine Cloudflare à faire soi-même) | Débloque les postes derrière ces filtres |
| Exception pour les deux adresses | Support informatique de l'entreprise | Débloque le poste tout de suite |
