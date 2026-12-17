# Guide : régler et vérifier le domaine nautilink.org

**Statut : domaine acheté le 2026-12-01 ; découpage validé ([D-203](../07-decisions.md#d-203)), `app.nautilink.org` servi sans quitter le domaine ([D-204](../07-decisions.md#d-204)) ; réglages à faire par l'utilisateur ([TODO-8.7](../todo/TODO.md)).**

## 1. Ce que fait chaque adresse

| Adresse | Mène à | Qui répond |
|---------|--------|------------|
| `https://nautilink.org` | Site de présentation | GitHub Pages |
| `https://www.nautilink.org` | Même site (renvoi vers `nautilink.org`) | GitHub Pages |
| `https://app.nautilink.org` | Application web, à `https://app.nautilink.org/nautilink/` (même domaine) ; liens des e-mails | Traefik, sur le Raspberry Pi (pi-appliance), par les labels de `server/compose.yaml` |
| `https://vdl.moulard.org/nautilink/` | Même Application web ; API de l'application mobile (`…/api`) | Serveur NautiLink sur le Pi (inchangé) |

```mermaid
flowchart LR
  U[Navigateur Internet] -->|nautilink.org| GH[GitHub Pages<br/>site de présentation]
  U -->|www.nautilink.org| GH
  U -->|app.nautilink.org| T[Traefik du Pi]
  T --> S[Serveur NautiLink<br/>Application web, API]
  M[Application mobile] -->|API| S
```

`app.nautilink.org` n'est pas un « domaine renvoyé » de pi-appliance, qui ferait une redirection 301 vers `vdl.moulard.org` (l'adresse affichée changerait) : il est servi directement par des labels Traefik de `server/compose.yaml` (D-204). Le chemin `/nautilink/` reste visible dans l'adresse. L'API de l'application mobile reste sur `vdl.moulard.org/nautilink/`, publié lui aussi par ces labels : la case « Ce service marche sous le chemin /nautilink/ » de la console n'est plus nécessaire.

## 2. Les enregistrements DNS

Dans la zone DNS de `nautilink.org`, chez le registraire. « @ » (ou un nom vide) désigne le domaine lui-même.

**Avant tout : supprimer** les enregistrements que le registraire a mis d'office sur `@` et `www` (page « parking », redirection Web, A ou AAAA vers ses propres serveurs). Ils se mélangeraient aux nôtres.

| # | Nom | Type | Valeur | Pourquoi | Obligatoire |
|---|-----|------|--------|----------|-------------|
| 1 | `@` | A | `185.199.108.153` | site sur GitHub Pages (IPv4) | oui |
| 2 | `@` | A | `185.199.109.153` | idem | oui |
| 3 | `@` | A | `185.199.110.153` | idem | oui |
| 4 | `@` | A | `185.199.111.153` | idem | oui |
| 5 | `@` | AAAA | `2606:50c0:8000::153` | site sur GitHub Pages (IPv6) | oui |
| 6 | `@` | AAAA | `2606:50c0:8001::153` | idem | oui |
| 7 | `@` | AAAA | `2606:50c0:8002::153` | idem | oui |
| 8 | `@` | AAAA | `2606:50c0:8003::153` | idem | oui |
| 9 | `www` | CNAME | `gmoulard.github.io.` | `www` mène au site | oui |
| 10 | `app` | CNAME | `vdl.moulard.org.` | `app` mène au Pi, qui suit son adresse s'il en change | oui |
| 11 | `@` | TXT | `v=spf1 -all` | aucun serveur n'a le droit d'envoyer des e-mails « @nautilink.org » | oui, tant qu'aucun e-mail ne part du domaine |
| 12 | `_dmarc` | TXT | `v=DMARC1; p=reject` | les boîtes aux lettres rejettent les faux e-mails « @nautilink.org » | idem |
| 13 | `@` | CAA | `0 issue "letsencrypt.org"` | seul Let's Encrypt (utilisé par GitHub et Traefik) émet des certificats | non |

Pièges courants :

- certaines interfaces veulent la valeur d'un CNAME **sans** le point final (`gmoulard.github.io`), d'autres l'ajoutent seules ;
- un nom ne peut pas avoir à la fois un CNAME et un autre enregistrement : `www` et `app` n'ont **que** leur CNAME ;
- certaines interfaces ajoutent le domaine au nom : écrire `www`, pas `www.nautilink.org` (sinon on obtient `www.nautilink.org.nautilink.org`) ;
- durée de vie (TTL) : celle proposée par défaut convient.

Quand NautiLink enverra ses e-mails depuis `@nautilink.org`, les enregistrements 11 et 12 seront remplacés par le SPF et le DKIM du relais d'envoi, puis par un DMARC adapté ([08-architecture.md](../08-architecture.md) § 3.5).

## 3. Les réglages hors DNS

1. **GitHub** : dépôt NautiLink → Settings → Pages → « Custom domain » : `nautilink.org` → « Save ». Attendre « DNS check successful », puis cocher « Enforce HTTPS » (case grisée jusqu'à une heure, le temps du certificat).
2. **GitHub, conseillé** : réglages du compte → Pages → « Add a domain » : `nautilink.org` ; GitHub donne un enregistrement TXT `_github-pages-challenge-gmoulard` à ajouter au DNS, qui empêche un autre compte de prendre le domaine sur GitHub Pages.
3. **pi-appliance** : console → NautiLink → « Hébergement » → « Domaines renvoyés vers le service » : **vide** ; puis remplacer le fichier Docker Compose du service par `server/compose.yaml` du dépôt (labels Traefik de `app.nautilink.org`) et redémarrer le service.
4. **Google et Apple** (si « Continuer avec Google » ou « Continuer avec Apple » sont réglés sur l'Application web) : ajouter les adresses de retour en `https://app.nautilink.org/nautilink/connexion/…/retour` ([server/README.md](../../server/README.md)).
5. **GitHub, description du dépôt** : roue dentée à côté de « About » → « Website » : `https://nautilink.org`.

## 4. Vérifier

Les changements DNS se propagent en quelques minutes, parfois quelques heures. Trois façons de vérifier, de la plus simple à la plus détaillée.

### 4.1 D'un clic, dans GitHub (conseillé)

Dépôt NautiLink → onglet « Actions » → « Vérifier le domaine » → « Run workflow ». Une à deux minutes plus tard, ouvrir l'exécution : son résumé montre un tableau avec, pour chaque contrôle, ✅, ❌ ou ⚠️, ce qui a été constaté et ce qu'il faut faire. Le workflow (`.github/workflows/domaine.yml`) lance le script du § 4.2 depuis les serveurs de GitHub : le résultat ne dépend ni de la box ni du cache DNS de l'ordinateur.

### 4.2 Avec le script, sur un ordinateur

Sur Linux ou macOS (`dig` et `curl` sont souvent déjà là ; sinon paquet `dnsutils` ou `bind-utils`) :

```bash
bash outils/verifier-domaine.sh
```

Le script interroge le résolveur public de Google (`8.8.8.8` ; `RESOLVEUR=1.1.1.1 bash outils/verifier-domaine.sh` pour un autre) et contrôle les 13 enregistrements, les certificats et les renvois.

### 4.3 À la main

| Contrôle | Commande ou site | Réponse attendue |
|----------|------------------|------------------|
| Site, IPv4 | `nslookup -type=A nautilink.org 8.8.8.8` | les 4 adresses `185.199.10x.153`, rien d'autre |
| Site, IPv6 | `nslookup -type=AAAA nautilink.org 8.8.8.8` | les 4 adresses `2606:50c0:800x::153` |
| `www` | `nslookup -type=CNAME www.nautilink.org 8.8.8.8` | `gmoulard.github.io` |
| `app` | `nslookup -type=CNAME app.nautilink.org 8.8.8.8` | `vdl.moulard.org` |
| SPF | `nslookup -type=TXT nautilink.org 8.8.8.8` | `v=spf1 -all` |
| DMARC | `nslookup -type=TXT _dmarc.nautilink.org 8.8.8.8` | `v=DMARC1; p=reject` |
| Depuis plusieurs pays | <https://dnschecker.org> (type A, puis CNAME) | les mêmes réponses partout, coches vertes |
| Site en HTTPS | ouvrir `https://nautilink.org` | le site, cadenas fermé |
| `www` | ouvrir `https://www.nautilink.org` | l'adresse devient `https://nautilink.org` |
| Application web | ouvrir `https://app.nautilink.org` | l'adresse devient `https://app.nautilink.org/nautilink/`, page d'accueil de l'Application web |
| GitHub | Settings → Pages | « DNS check successful », « Enforce HTTPS » cochée |

`nslookup` existe aussi sous Windows (invite de commandes).

## 5. Si un contrôle échoue

| Constat | Cause probable | Remède |
|---------|----------------|--------|
| Aucune réponse pour un nom | enregistrement pas encore propagé, ou faute de frappe dans le nom | attendre une heure ; relire le nom (`www`, pas `www.nautilink.org`) |
| Adresses en plus des 4 de GitHub | enregistrements « parking » du registraire | les supprimer |
| `www.nautilink.org.nautilink.org` | domaine ajouté deux fois au nom | écrire seulement `www` |
| GitHub : « DNS check unsuccessful » | A, AAAA ou `www` faux ou pas encore propagés | corriger, puis « Save » de nouveau dans Settings → Pages |
| « Enforce HTTPS » grisée | certificat pas encore émis | attendre jusqu'à une heure ; vérifier le CAA (n° 13) |
| `https://nautilink.org` : erreur 404 de GitHub | domaine personnalisé pas saisi dans Settings → Pages | le saisir (§ 3, étape 1) |
| `https://app.nautilink.org` : erreur de certificat ou 404 | ancien fichier Docker Compose sur le Pi (sans les labels de `app.nautilink.org`), ou DNS pas encore propagé | installer `server/compose.yaml` du dépôt dans la console pi-appliance ; Traefik demande le certificat quand le DNS mène au Pi |
| `https://app.nautilink.org` devient `vdl.moulard.org` | `app.nautilink.org` encore dans « Domaines renvoyés vers le service », ou ancien fichier Docker Compose | vider ce champ ; installer `server/compose.yaml` du dépôt |

## 6. Envoyer les e-mails depuis `nautilink@nautilink.org`

Les e-mails de NautiLink (invitations, vérification des adresses, alertes SOS) partent d'une boîte e-mail OVH au lieu du relais de pi-appliance ([D-205](../07-decisions.md#d-205)) : plus besoin de la case « Envoi d'e-mails » de la console, plus de limite de 60 e-mails par heure.

1. **OVH** : Web Cloud → E-mails → `nautilink.org` → créer la boîte `nautilink@nautilink.org` (offre gratuite du domaine, ou payante), avec un mot de passe long, gardé dans un gestionnaire de mots de passe.
2. **OVH, DKIM** : même page → onglet « DKIM » (ou « Sécurité ») → activer. OVH ajoute lui-même les enregistrements à la zone DNS. Le SPF (`include:mx.ovh.com`) et le DMARC sont déjà posés.
3. **NautiLink** : espace administrateur (`/nautilink-admin/`, [RG-WEB-03](../02-regles-metier.md#rg-web-03), [D-404](../07-decisions.md#d-404)) → « Réglages » → « Envoi des e-mails » : serveur `ssl0.ovh.net`, port `465`, utilisateur `nautilink@nautilink.org`, mot de passe de la boîte, expéditeur vide (= l'utilisateur) → « Vérifier et enregistrer ». Le mot de passe est vérifié avant l'enregistrement.
4. « M'envoyer un e-mail d'essai » : l'e-mail doit arriver dans la boîte de l'administrateur, pas dans les indésirables.

Le réglage est gardé dans la base de NautiLink : il reste après une réinstallation qui garde les données.

## 7. Après la vérification

Quand tout est ✅ : mettre la branche de travail sur `main`, ce qui publie le site, le serveur et l'application avec les liens vers `nautilink.org` (TODO-8.7). L'ancienne adresse `nautilink.moulard.org` ne sert plus le site dès que le domaine de GitHub Pages a changé.
