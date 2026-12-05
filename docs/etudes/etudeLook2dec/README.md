# Étude du look de l'application mobile — décembre 2026

Étude demandée le 2026-12-05 à partir des captures de l'application **0.5.23**. Statut : **tranché le 2026-12-05** ([D-232](../../07-decisions.md#d-232)) : l'utilisateur est parti du look actuel et l'a retouché dans l'atelier (palette bleue du thème clair), puis a demandé la version sombre de cette palette avec les textes en rouge ([D-235](../../07-decisions.md#d-235)) ; le même jour, l'utilisateur a annulé ce thème clair sur l'application, l'Application web et le site ([D-243](../../07-decisions.md#d-243)) : retour au thème clair de la 0.5.23, thème sombre de D-235 gardé ; les propositions restent pour les ateliers suivants. Look en vigueur : [05-identite-marque.md §15](../../05-identite-marque.md).

| Fichier | Contenu |
|---------|---------|
| [`index.html`](index.html) | **Planche** : captures 0.5.23, look actuel redessiné, proposition 0 (évolution) et **10 propositions** de look, chacune sur trois écrans (accueil, navigation en cours, récapitulatif) avec idée, rapport à la charte, pour, contre, couleurs et contrastes. |
| [`evolution-0.5.23.md`](evolution-0.5.23.md) | **Diagnostic** de la 0.5.23 (13 points, par priorité) et **proposition 0** : faire évoluer le look actuel sans en changer. |
| [`atelier.html`](atelier.html) | **Atelier** interactif : partir d'un look, retoucher couleurs, formes et mise en page, voir cinq écrans en direct, vérifier les contrastes, noter, puis « Copier ma demande ». |
| [`atelier.md`](atelier.md) | Déroulé de l'atelier, critères de choix, ce que l'atelier ne décide pas. |
| `look.css`, `look.js` | Styles et dessin des maquettes, communs à la planche et à l'atelier ; la liste des looks est `LOOKS` dans `look.js`. |
| `captures-0.5.23/` | Captures du téléphone de l'utilisateur (Android, 2026-12-05), réduites à 540 px. |

Ouvrir les pages HTML depuis une copie du dépôt (elles lisent `app/assets/` et `docs/assets/`).

## Les 10 propositions

| N° | Nom | En une phrase |
|----|-----|---------------|
| 0 | Évolution du look actuel | Même identité ; fond uni sous le texte, actions hiérarchisées, contenu hors de la barre du téléphone. |
| 1 | Passerelle | Sombre, grands chiffres d'instrument, pour la nuit. |
| 2 | Carte marine | Papier crème quadrillé, encre marine, titres à empattements. |
| 3 | Pavillons | Aplats bleu, jaune, blanc du code des signaux, tuiles carrées. |
| 4 | Grand large | Photo de mer sur tout l'écran, contenu sur verre dépoli. |
| 5 | Ciré jaune | Contraste maximal, boutons de 60 px pour les gants. |
| 6 | Épure | Blanc, filets fins, une seule couleur d'action. |
| 7 | Tableau de bord | Tuiles de chiffres, barre du bas avec le SOS au centre. |
| 8 | Journal de bord | Papier ligné, met en avant le journal (« your story »). |
| 9 | Lagon | Dégradés turquoise et aqua, formes très rondes. |
| 10 | Guidon SRT | Bleu SRT et jaune du sponsor (proposition 11 de la [planche de designs](../../../site/designs/index.html), TODO-3.9). |

## Suite

Atelier ([atelier.md](atelier.md)) → demande de l'utilisateur → décision `D-nn` → §15 de l'identité → action du TODO. Premier passage : [D-232](../../07-decisions.md#d-232), mis en œuvre par TODO-5.38 (application 0.5.24) ; thème sombre : [D-235](../../07-decisions.md#d-235), TODO-5.41 (application 0.5.26).
