# Étude : offre bêta — 20 abonnements de 10 ans offerts

Action : [TODO-8.8](../todo/TODO.md) · Décision : [D-206](../07-decisions.md#d-206) · Annonce sur le site : section [`#offre-beta`](https://nautilink.org/#offre-beta) de `site/index.html` (site 0.0.15).

**Statut : offre décidée et annoncée sur le site le 2026-12-01 ; messages prêts, non encore publiés ; boîte `contact@nautilink.org` qui reçoit les demandes ([D-230](../07-decisions.md#d-230)), à essayer avant toute publication.** Les éléments marqués « proposition (non validée) » restent à confirmer par l'utilisateur.

## 1. Objectif

Faire tester NautiLink en conditions réelles par des plaisanciers pendant la bêta : trouver les problèmes que les essais automatiques ne voient pas (GPS en mer, réseau intermittent, batterie, SOS, partage avec les proches), et recueillir des idées. En retour, récompenser les premiers testeurs.

## 2. L'offre (décidée, D-206)

| Point | Choix de l'utilisateur (2026-12-01) |
|-------|--------------------------------------|
| Bénéficiaires | Les **20 premiers navigateurs**, dans l'ordre d'arrivée des e-mails ; une offre par compte. |
| Ce qui est offert | L'**abonnement de 10 ans** ([RG-ECO-06](../02-regles-metier.md#rg-eco-06), 15 € d'ordinaire) : photos et notes vocales gardées, SMS du serveur ([D-367](../07-decisions.md#d-367)), valable après la bêta. |
| Inscription | Créer son compte dans l'application (adresse confirmée), puis écrire à **`contact@nautilink.org`**, objet « Offre bêta », avec l'adresse e-mail du compte. |
| Contrepartie | Naviguer avec l'**application mobile** (Android ou iPhone) et **signaler les problèmes** et idées (e-mail ou [GitHub](https://github.com/gmoulard/NautiLink/issues)) ; pas d'engagement de durée, pas de paiement. |
| Mise en œuvre | À la main, par un administrateur : « Offrir un abonnement » ([RG-ADM-09](../02-regles-metier.md#rg-adm-09)). Aucune nouvelle règle, aucun code. |

Pendant la bêta, aucun paiement n'est demandé à personne, mais les limites de l'offre gratuite ([RG-ECO-13](../02-regles-metier.md#rg-eco-13)) s'appliquent : l'offre les lève dès maintenant, et pour 10 ans.

## 3. Parcours du participant

```mermaid
flowchart TD
  A[Voit l'annonce<br/>réseaux, forum, club, site] --> B[nautilink.org/#offre-beta]
  B --> C[Installe l'application<br/>Releases GitHub]
  C --> D[Crée son compte<br/>et confirme son adresse]
  D --> E[Écrit à contact@nautilink.org<br/>objet « Offre bêta »]
  E --> F{Places restantes ?}
  F -- oui --> G[Administrateur : « Offrir un abonnement »]
  G --> H[Réponse « abonnement activé »]
  H --> I[Navigue et signale<br/>problèmes et idées]
  F -- non --> J[Réponse « places prises »<br/>version gratuite]
```

## 4. Annonce sur le site (fait, site 0.0.15)

- **Ruban** sur l'accueil : « Offre bêta : 10 ans d'abonnement offerts aux 20 premiers navigateurs », lien vers la section.
- **Section `#offre-beta`**, avant les tarifs : trois cartes « Ce que vous recevez », « Comment participer », « En échange », et le rappel de l'avertissement bêta.
- **Rappel** dans `#tarifs`, sous « Pendant la bêta, aucun paiement n'est demandé ».

Rendu vérifié sur téléphone (Pixel 7) et ordinateur (1280 px), sans débordement horizontal.

## 5. Où publier les messages

Proposition (non validée) : l'utilisateur choisit les canaux ; quelques idées, par ordre de proximité avec le public visé :

| Canal | Message | Remarque |
|-------|---------|----------|
| Club nautique, port d'attache, école de voile | long (§ 8.2), affiche ou lettre | public qui navigue régulièrement, retours en personne |
| Groupes de voile sur les réseaux sociaux | court (§ 8.1) | vérifier que le groupe accepte les annonces |
| Forums de plaisance | long (§ 8.2) | rubrique « annonces » ou « matériel électronique » |
| Proches et équipiers | très court (§ 8.3) | les premiers testeurs les plus simples à suivre |

## 6. Traitement d'une demande (administrateur)

1. Vérifier, dans l'espace administrateur, « Utilisateurs », que le compte de l'adresse donnée existe et que son adresse est confirmée ; sinon, répondre en demandant de créer le compte ou de confirmer l'adresse.
2. Vérifier qu'il reste des places (§ 7).
3. Fiche du compte → « Offrir un abonnement » : 10 ans, canal « administration » ([RG-ADM-09](../02-regles-metier.md#rg-adm-09)) ; l'action est tracée dans le journal des actions ([RG-ADM-03](../02-regles-metier.md#rg-adm-03)).
4. Répondre avec le modèle « abonnement activé » (§ 8.4).

## 7. Suivi des 20 places

Le dépôt est public : **aucune adresse de participant n'y est écrite**. Le décompte se lit dans l'espace administrateur : « Utilisateurs », filtre « Abonnés », canal « administration » (abonnements offerts). Proposition (non validée) : noter à côté, hors du dépôt, l'ordre d'arrivée des e-mails, pour départager deux demandes proches.

## 8. Messages

### 8.1 Message court (réseaux sociaux, groupes de voile)

> ⛵ **NautiLink cherche 20 navigateurs pour sa bêta !**
>
> NautiLink, c'est l'application du plaisancier : vos proches suivent votre navigation en direct, votre log de nav se tient tout seul (trace, photos, notes, météo) et une alerte SOS part en un geste.
>
> ✅ **Gratuit (free)** : naviguez sans limite de temps.
>
> 🎁 Les **20 premiers** testeurs reçoivent l'**abonnement de 10 ans offert** (valeur 15 €), gardé après la bêta.
>
> En échange : naviguer avec l'application et nous dire ce qui coince.
>
> 👉 Tout est expliqué ici : https://nautilink.org/#offre-beta

### 8.2 Message long (forums, e-mail, lettre de club)

**Objet : NautiLink, 20 places de bêta-testeurs, abonnement de 10 ans offert**

Bonjour,

Je développe **NautiLink**, une application pour les plaisanciers, et je cherche **20 navigateurs** pour la tester en conditions réelles pendant sa phase bêta.

**Ce que fait NautiLink**

- **Partage avec vos proches** : ils suivent votre navigation en direct sur une carte, depuis leur téléphone ou le Web, gratuitement.
- **Log de nav** : trace GPS, photos, notes vocales et écrites, météo du départ et de l'arrivée, à consulter et exporter.
- **Alerte SOS** : en un geste, vos proches reçoivent votre position.
- **Hors connexion** : tout est gardé sur le téléphone et envoyé dès que le réseau revient.

**Gratuit (free)** : naviguer et suivre ses proches ne coûtent rien, sans limite de temps.

**Ce que vous recevez**

Les 20 premiers participants reçoivent l'**abonnement NautiLink de 10 ans offert** (15 € d'ordinaire) : photos et notes vocales gardées sans limite, SMS envoyés par NautiLink quand votre téléphone ne l'a pas fait. Il reste valable après la bêta.

**Ce que je vous demande**

- naviguer avec l'application mobile (Android ou iPhone) ;
- me signaler les problèmes rencontrés et vos idées.

Pas d'engagement de durée, pas de paiement.

**Comment participer**

1. Installez l'application depuis https://github.com/gmoulard/nautilink/releases/latest
2. Créez votre compte dans l'application et confirmez votre adresse e-mail.
3. Écrivez à **contact@nautilink.org**, objet « Offre bêta », avec l'adresse e-mail de votre compte.

Les places sont attribuées dans l'ordre d'arrivée des e-mails.

NautiLink est en version bêta et ne remplace ni le matériel de sécurité obligatoire, ni les procédures officielles d'alerte (VHF, CROSS) : https://nautilink.org/#avertissement

Bon vent,

*[votre prénom]*, pour NautiLink
https://nautilink.org

### 8.3 Message très court (commentaire, SMS)

> NautiLink, l'appli qui partage votre navigation avec vos proches, gratuite (free) et sans limite de temps, cherche 20 bêta-testeurs : abonnement de 10 ans offert. https://nautilink.org/#offre-beta

### 8.4 Réponse à un participant

**Objet : NautiLink, votre abonnement bêta est activé**

Bonjour,

Merci de rejoindre la bêta de NautiLink ! Votre abonnement de 10 ans est activé sur le compte *[adresse du compte]* : vos photos et vos notes vocales sont gardées sans limite, et NautiLink envoie par SMS ce que votre téléphone n'a pas envoyé.

Pour signaler un problème ou proposer une idée, répondez simplement à cet e-mail, ou ouvrez une demande sur https://github.com/gmoulard/NautiLink/issues

Bon vent,

L'équipe NautiLink

**Si les 20 places sont prises :**

Bonjour,

Merci de votre intérêt pour NautiLink ! Les 20 places de l'offre bêta sont malheureusement déjà prises. Vous pouvez bien sûr utiliser NautiLink librement avec la version gratuite (navigation sans limite de temps), et nous serons ravis de lire vos retours.

Bon vent,

L'équipe NautiLink

## 9. Fermer l'offre

À la 20e place :

1. `site/index.html` : titre de la section `#offre-beta` remplacé par « Offre bêta : complète », cartes « Comment participer » et « En échange » retirées ou remplacées par un remerciement ; ruban de l'accueil retiré ; rappel de `#tarifs` retiré (commentaire en tête de la section) ; nouvelle version du site.
2. Répondre aux demandes suivantes avec le modèle « places prises » (§ 8.4).
3. Cocher TODO-8.8 et le déplacer dans `Todo-done.md`.

## 10. Prérequis et risques

| Point | Risque | Parade |
|-------|--------|--------|
| Boîte `contact@nautilink.org` | ne reçoit pas : les demandes seraient perdues | envoyer un e-mail d'essai depuis une autre boîte avant de publier ([adresses-email.md](adresses-email.md), [D-230](../07-decisions.md#d-230)) |
| Installation sur iPhone | sans l'App Store, à refaire tous les 7 jours avec un identifiant Apple gratuit (`README.md` du dépôt, D-228) ; testeurs iPhone découragés | prévenir dans la réponse ; publication sur l'App Store ([app-store.md](app-store.md)) |
| Installation sur Android | fichier APK hors Google Play, autorisation « sources inconnues » | le `README.md` du dépôt l'explique, section « Télécharger et installer l'application mobile » ([D-228](../07-decisions.md#d-228)) |
| Sécurité | un testeur pourrait compter sur NautiLink comme équipement de sécurité | rappel de l'avertissement bêta dans la section et dans le message long ; acceptation de l'avertissement à la création du compte ([RG-CPT-06](../02-regles-metier.md#rg-cpt-06)) |
| Données personnelles | e-mails des participants | gardés dans la boîte e-mail et le compte, jamais dans le dépôt ; politique de confidentialité du site (`#confidentialite`) |
| Plus de 20 demandes le même jour | contestation de l'ordre | ordre d'arrivée des e-mails (heure de réception), dit dans l'annonce |

## 11. Mesurer le résultat

Proposition (non validée) : à la fin de la bêta, pour les 20 testeurs : nombre de navigations et heures naviguées (espace administrateur), nombre de problèmes signalés (e-mails, demandes GitHub), problèmes corrigés ; ces chiffres guident la sortie de bêta.

## 12. Reste à faire

- [ ] Vérifier que `contact@nautilink.org` reçoit (e-mail d'essai depuis une autre boîte, [D-230](../07-decisions.md#d-230)) ; créer la boîte d'envoi `nautilink@nautilink.org` chez OVH et la régler dans l'espace administrateur (TODO-7.6).
- [ ] Relire les messages (§ 8) et remplacer « [votre prénom] ».
- [ ] Choisir les canaux (§ 5) et publier.
- [ ] Traiter les demandes au fil de l'eau (§ 6), suivre les places (§ 7).
- [ ] Fermer l'offre à la 20e place (§ 9).
