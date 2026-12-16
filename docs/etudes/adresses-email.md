# Notice : adresses e-mail de `nautilink.org`

**Statut : boîtes `info@`, `admin@`, `guillaume@` et `contact@` créées chez OVH ; `nautilink@` à créer ([domaine-nautilink.md](domaine-nautilink.md) § 6, TODO-7.6) ; rôles de `contact@` et `nautilink@` décidés ([D-230](../07-decisions.md#d-230)) ; rôles de `admin@`, `guillaume@` et `info@` : proposition (non validée).**

## 1. Quelle adresse pour quoi

| Adresse | Rôle | Publiée ? | Qui la lit |
|---------|------|-----------|------------|
| `contact@nautilink.org` | Adresse publique : offre bêta (objet « Offre bêta », [offre-beta.md](offre-beta.md)), questions, problèmes et idées signalés ([D-230](../07-decisions.md#d-230)) | oui : site de présentation, messages d'annonce, fiches des magasins d'applications | l'administrateur |
| `nautilink@nautilink.org` | Expéditeur des e-mails envoyés par le serveur : invitations, vérification des adresses, SOS, début de navigation, incidents, copies au navigateur ([D-205](../07-decisions.md#d-205), [RG-ADM-11](../02-regles-metier.md#rg-adm-11)) | oui, comme expéditeur seulement : on ne l'annonce pas pour écrire | personne en temps normal (réponses et e-mails non distribués à surveiller) |
| `admin@nautilink.org` | Proposition (non validée) : comptes techniques du projet : OVH, GitHub, Apple (App Store Connect), Google Play Console, Météo-France, adresse de l'administrateur dans NautiLink | non | l'administrateur |
| `guillaume@nautilink.org` | Proposition (non validée) : adresse personnelle du porteur du projet, pour les échanges nominatifs (partenaires, presse) | non, sauf choix contraire pour la section « À propos » | Guillaume |
| `info@nautilink.org` | Proposition (non validée) : pas de rôle propre ; renvoyée vers `contact@nautilink.org`, pour qui la devine | non | via `contact@` |

Règle simple : **on écrit au public depuis `contact@`, le serveur écrit depuis `nautilink@`, les comptes techniques sont sur `admin@`.**

## 2. Les réglages à faire chez OVH

1. **Créer `nautilink@nautilink.org`** et la régler comme serveur d'envoi dans l'espace administrateur : voir [domaine-nautilink.md](domaine-nautilink.md) § 6 (DKIM, `ssl0.ovh.net`, port 465, e-mail d'essai).
2. **Réponse automatique sur `nautilink@`** (proposition, non validée) : « Cette adresse n'est pas lue. Écrivez à contact@nautilink.org. », pour qu'un ami qui répond à une invitation ou à un SOS ne soit pas sans réponse.
3. **Renvoi de `info@` vers `contact@`** (proposition, non validée) : Web Cloud → E-mails → `nautilink.org` → « Redirection ».
4. **Essai de chaque boîte** : envoyer un e-mail depuis une autre adresse (Gmail, par exemple) et vérifier qu'il arrive hors des indésirables.

## 3. Où chaque adresse est écrite

| Adresse | Endroits |
|---------|----------|
| `contact@` | `site/index.html` (section `#offre-beta`), [offre-beta.md](offre-beta.md) (parcours et messages d'annonce), assistance de l'application mobile ([RG-COM-09](../02-regles-metier.md#rg-com-09), `app/lib/screens/compte.dart`), `server/web/racine/security.txt` |
| `nautilink@` | écran « Réglages » de l'espace administrateur (`server/web/admin/admin-reglages.html`), [domaine-nautilink.md](domaine-nautilink.md) § 6, [08-architecture.md](../08-architecture.md), essais du serveur |

Changer le rôle d'une adresse : décision `D-nn`, puis mettre à jour ce tableau et les endroits listés.
