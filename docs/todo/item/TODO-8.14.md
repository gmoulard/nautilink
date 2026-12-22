# TODO-8.14 — Relecture du 2026-12-16 : **priorité haute** : politique de confidentialité et textes du site en retard (`site/index.html` et `site/en/index.html`)

- **Section du TODO** : 8. Lancement
- **Lot** : LOT-44
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-230, D-303, D-313, RG-DON-02, RG-WEB-17, RG-WEB-21.

## Objectif

Relecture du 2026-12-16 : **priorité haute** : politique de confidentialité et textes du site en retard (`site/index.html` et `site/en/index.html`).

## Critères d'acceptation

textes français et anglais d'accord avec les règles et le serveur ; date de la politique mise à jour ; site en ligne vérifié ; relecture juridique : TODO-8.3.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Confidentialité : **Octopush n'est pas cité**, alors qu'il reçoit les numéros des amis et le texte des SMS, position comprise ([D-313](../../07-decisions.md#d-313), [étude](../../etudes/sms-serveur.md)) ; journal d'administration annoncé « 3 ans » au lieu d'une semaine, compteurs d'activité (1 an) et historique des actions (30 jours) non cités ([RG-DON-02](../../02-regles-metier.md#rg-don-02)) ; messages, photos et note du forum non cités ([RG-WEB-17](../../02-regles-metier.md#rg-web-17) à [RG-WEB-21](../../02-regles-metier.md#rg-web-21)) ; contact « en attendant une adresse e-mail dédiée » alors que `contact@nautilink.org` existe ([D-230](../../07-decisions.md#d-230)).
- iPhone « sans SMS » et « SOS par Internet seulement » (accueil, « Installer », question « L'iPhone envoie-t-il des SMS ? », « À propos ») : SMS préremplis depuis [D-303](../../07-decisions.md#d-303).
- « Installer » : « Pas encore ouverts : connexion par Google et Apple, notifications push, achat de l'abonnement » : à vérifier en production, puis corriger.
- Fait (2026-12-16) : `site/index.html` et `site/en/index.html` : politique de confidentialité datée du 16 décembre 2026 : Octopush cité (numéros des amis et texte des SMS, position comprise), journal d'administration d'une semaine, compteurs d'activité (1 an), historique des actions (30 jours), forum (messages, photos sans métadonnées, note, copie à l'équipe), contact `contact@nautilink.org` ; iPhone : SMS préremplis (« Ce que fait cette version », question de la FAQ, « À propos ») ; « Pas encore ouverts » : connexion par Google retirée (bouton « Continuer avec Google » constaté sur `app.nautilink.org` le 2026-12-16), Apple sur l'Application web, push et achat gardés faute de pouvoir les constater. Reste : site en ligne à vérifier après le workflow « vitrine », relecture juridique (TODO-8.3). Site 0.0.40.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
