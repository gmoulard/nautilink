# TODO-6.58 — Polaire des vitesses et fréquence réglable dans l'Application web, et site de présentation (D-371, D-372, RG-NAV-51 à RG-NAV-54)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-49
- **Dépend de** : TODO-1.32 (tranché), TODO-4.53

## Références

Citées dans le texte de l'action : D-371, D-372, RG-NAV-51, RG-NAV-52, RG-NAV-54.

## Objectif

Polaire des vitesses et fréquence réglable dans l'Application web, et site de présentation ([D-371](../../07-decisions.md#d-371), [D-372](../../07-decisions.md#d-372), RG-NAV-51 à RG-NAV-54).

## Critères d'acceptation

polaire sous chaque « Log de nav de <navigateur> sur <bateau> », dessinée par le serveur en SVG sans bibliothèque, comme l'exemple de RG-NAV-52, mention des limites ; vitesse et route envoyées avec les positions automatiques de l'Application web quand le navigateur Internet les donne ; noms des allures dans les cinq langues ; essais Go ; page regardée sur le serveur déployé en largeur ordinateur et téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Ajouts de D-372 : fréquence dans « Paramètres » et « Paramètres navigation » ; boutons « Moteur », « Voilure » et « Vent » sur la page d'une navigation en cours ; voiles dans la fiche bateau ; polaire en cercle entier avec ses bascules (RG-NAV-52) ; « Polaire de la navigation » sur la page d'une navigation terminée ; « Polaire » dans « Export : » (RG-NAV-54) ; site de présentation (`site/index.html` et `site/en/index.html`, « toutes les 5 minutes ») mis à jour à la sortie de la fonction, avec sa version.
- Fait le 2026-12-17 (branche `polaire-d372`, serveur 0.2.126) : « Polaire du bateau » dépliable sous chaque log de nav (cadre `log/{bateau}/polaire`, sans JavaScript), « Polaire de la navigation » sur la page d'une navigation terminée, choix « Nœuds » / « % du vent », forces, voilure ; « Polaire » dans « Export : » ; boutons « Moteur », « Voilure », « Vent » sur la page d'une navigation en cours ; fréquence dans « Paramètres » et « Paramètres navigation », reprise au démarrage ; vitesse et route envoyées par `conduite.js` ; voiles dans la fiche bateau ; textes anglais ; essai Go `TestPolaireWeb`. Pages regardées en local (Chrome sans fenêtre, thème sombre). Reste : site de présentation à la sortie ; pages regardées sur le serveur déployé en largeur ordinateur et téléphone, et en thème clair.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
