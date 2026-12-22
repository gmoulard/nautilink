# TODO-6.12 — Demande du 2026-11-26 : écrans de connexion, de création du compte et de mot de passe oublié de l'Application web à l'image de l'écran de connexion du téléphone de l'étude …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-82
- **Dépend de** : TODO-3.20

## Références

Citées dans le texte de l'action : D-157, D-160, RG-PRM-05.

## Objectif

Demande du 2026-11-26 : écrans de connexion, de création du compte et de mot de passe oublié de l'Application web à l'image de l'écran de connexion du téléphone de l'étude [Nautilinkimages261126.png](../../etudes/Nautilinkimages261126.png) (identité graphique [D-157](../../07-decisions.md#d-157), TODO-3.20).

## Critères d'acceptation

haut de page ciel et mer avec voilier, logo, « NautiLink » et la signature, vague, titre et sous-titre, champs avec icônes et « œil » du mot de passe, bouton turquoise en pilule, liens « Mot de passe oublié ? » et de création du compte, vagues en bas ; libellés de l'existant ; utilisable sur un téléphone (RG-PRM-05) ; essais de rendu.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : gabarits communs `server/web/acces.html` (décor SVG dans la page, sans image d'Internet ni style en ligne, conforme à la politique de sécurité du contenu), `connexion.html`, `inscription.html`, `mot-de-passe-oublie.html`, bloc « Écrans d'accès » de `server/web/static/style.css` (couleurs du §15 de l'identité, thèmes clair et sombre), `server/web/static/acces.js` (« œil » : bouton nommé « Afficher le mot de passe » / « Masquer le mot de passe », état annoncé, caché sans JavaScript) ; libellés gardés : « Se connecter », « Créer un compte », « Rester connecté » (D-160) ; pas de « Continuer avec Google » ni « avec Apple » ni de séparateur « ou » : ces connexions n'existent pas encore sur le Web ; essai `TestRenduAcces` ; rendu vérifié dans le navigateur intégré, largeur d'un téléphone (375 px) en thèmes clair et sombre, et largeur d'ordinateur. Reste : relecture par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
