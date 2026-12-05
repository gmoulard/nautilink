# Look de l'application 0.5.23 : diagnostic et proposition d'évolution

Étude du 2026-12-05, d'après les captures du téléphone de l'utilisateur (Android, application 0.5.23, vraie application) rangées dans [`captures-0.5.23/`](captures-0.5.23/). Look en vigueur : [05-identite-marque.md §15](../../05-identite-marque.md) ([D-157](../../07-decisions.md#d-157), [D-178](../../07-decisions.md#d-178), [D-190](../../07-decisions.md#d-190), [D-207](../../07-decisions.md#d-207)).

Statut : **proposition, non retenue pour l'instant** : l'utilisateur a choisi une autre retouche du look actuel ([D-232](../../07-decisions.md#d-232)). Les constats restent valables pour un prochain atelier.

Suite donnée (2026-12-05) : le point 12 (icônes du menu ⋮, filet avant « Se déconnecter ») a été repris par [D-232](../../07-decisions.md#d-232) (application 0.5.24), puis retiré avec le thème clair de l'atelier ([D-243](../../07-decisions.md#d-243), application 0.5.37) ; le format des nombres du point 9 (« 0,0 milles » au lieu de « 0.0 ») est corrigé dans l'application 0.5.31 (récapitulatif, suivi et détail d'une navigation), et la barre de titre du récapitulatif, qui avait déjà le titre de la navigation, a sa flèche retour vers l'accueil depuis la 0.5.32 ; les points 1 et 2 sont corrigés par [D-240](../../07-decisions.md#d-240) (application 0.5.34) : variante de la proposition 0 qui garde l'image de fond sous un voile opaque à 95 %, et écrans au-dessus de la barre du téléphone ; les points 4 et 5 sont corrigés par [D-242](../../07-decisions.md#d-242) (application 0.5.36) : icône d'alerte sans texte devant « SOS - Mayday », « Note » ; les autres points ne sont repris ni par D-232 ni par [D-235](../../07-decisions.md#d-235), et restent ouverts.

## 1. Ce qui marche

- **Bandeau photo de l'accueil** (D-178) : le voilier sur le ciel, le logo et « NautiLink » se lisent bien ; c'est l'image de marque.
- **Palette unique des boutons** (D-207) : turquoise foncé pour les actions, rouge pour le SOS ; contrastes AA (4,8:1).
- **Écran « Navigation en cours »** : chronomètre lisible, « Dernier envoi 07:52, prochain prévu 08:22 » clair, journal de bord sous les actions.
- **Récapitulatif** dans l'application (D-190) : fiche, carte avec sa mention, journal.
- **Fenêtre « Note »** : simple, champ arrondi, « Valider l'envoi » explicite.

## 2. Ce qui gêne

| # | Écran | Constat sur les captures | Effet | Priorité |
|---|-------|--------------------------|-------|----------|
| 1 | Tous sauf l'accueil | Le fond d'eau (`canette-mer.jpg` sous un voile) passe **sous le texte** : reflets et vaguelettes derrière « Paramètres », « Bateau : Canette », la fiche du récapitulatif. | Lecture fatigante en plein soleil ; contraste réel variable, sous AA par endroits (RG-PRM-05). | P1 |
| 2 | Paramètres, Démarrer, Navigation, Récapitulatif | Le contenu passe **sous la barre de navigation du téléphone** (« Joindre la photo en… », « Ajouter une personne », « 07:52 · paramètres » coupés en bas). | Dernière ligne illisible, impression d'écran inachevé. | P1 |
| 3 | Navigation en cours | « Terminer la navigation » a **le même aspect** que « Envoyer position » (D-185) ; « PAN - Incident » a **le même rouge plein** que « SOS - Mayday ». | Risque de toucher la mauvaise action, au doigt mouillé ; le SOS perd de sa force. | P1 |
| 4 | Navigation en cours | Bouton SOS : l'icône « SOS » suivie du texte « SOS - Mayday » donne **« SOS SOS - Mayday »**. | Doublon visible, peu soigné. | P2 |
| 5 | Navigation en cours | « NOTE » en capitales, « Photo » et « Vocal » en minuscules. | Incohérence. | P2 |
| 6 | Accueil | « Reprendre la dernière navigation » **grisé** sur deux lignes quand il n'y a rien à reprendre. | Bouton mort qui prend la place d'un vrai bouton. | P2 |
| 7 | Paramètres, Démarrer | Étiquettes des listes (« Langue », « Fréquence par défaut », « Personnes à bord ») **à cheval sur le bord** du champ, sur un fond blanc qui déborde. | Effet de collage, pas d'alignement. | P2 |
| 8 | Paramètres | Longue liste d'interrupteurs **posés sur l'eau**, sans regroupement. | Difficile de voir ce qui va ensemble (SMS, contenus). | P2 |
| 9 | Récapitulatif | Pas de barre de titre ni de flèche retour ; « Distance : 0.0 milles » avec un **point décimal** (en français : « 0,0 »). | Navigation moins claire ; format de nombre non français. | P2 |
| 10 | Récapitulatif | La mention de la carte (« Fond de carte © … ») couvre **un cinquième de la carte**. | Carte réduite. | P3 |
| 11 | Démarrer | En-tête de colonne « Alerte seulement » sur deux lignes, plus large que les cases. | Tableau déséquilibré. | P3 |
| 12 | Menu ⋮ | Liste sans icônes, sans séparation entre « Se déconnecter » et le reste. | Plus long à parcourir ; déconnexion à portée d'un mauvais geste. | P3 |
| 13 | Démarrer | « Début de navigation » (bouton) et « Démarrer navigation » (titre) : deux mots pour la même action. | Petite confusion de vocabulaire. | P3 |

## 3. Proposition 0 : faire évoluer sans changer de look

Montrée dans la [planche](index.html#look-evolution) et prête à charger dans l'[atelier](atelier.html#evolution).

1. **Fond** : dégradé ciel uni (`#CFE6F7` vers `#F4FAFE`) sous le contenu ; la photo et l'eau restent dans le bandeau de l'accueil et de la connexion (corrige 1). Variante à essayer dans l'atelier : garder l'eau, mais avec un voile plus opaque (80 %) et le contenu dans des cartes blanches.
2. **Marge du bas** égale à la barre du téléphone sur tous les écrans qui défilent (corrige 2 ; `SafeArea`/`MediaQuery.padding.bottom` dans Flutter).
3. **Hiérarchie des actions** de la navigation en cours (corrige 3) :
   - « SOS - Mayday » : rouge plein, seul ;
   - « PAN - Incident » : contour rouge et texte rouge foncé (`#B3261E`) ;
   - « Terminer la navigation » : contour turquoise foncé (revient sur [D-185](../../07-decisions.md#d-185)).
4. **Libellés** : « SOS - Mayday » sans icône texte « SOS » ; « Note », « Photo », « Vocal » écrits pareil (corrige 4 et 5).
5. **Accueil** : « Reprendre la dernière navigation » masqué quand il n'y a rien à reprendre, « Navigations enregistrées » en bouton non choisi (turquoise clair, D-207) pour que « Démarrer navigation » ressorte (corrige 6).
6. **Champs** : étiquette au-dessus du champ, dans la carte, plus à cheval (corrige 7) ; **Paramètres** en cartes blanches par groupe : « Général », « SMS », « Contenus envoyés » (corrige 8).
7. **Récapitulatif** : barre de titre avec flèche retour ; durée et distance en tuiles ; nombres au format français « 0,0 M » ; mention de la carte réduite à « © OpenStreetMap · © OpenSeaMap » sur une ligne (RG-NAV-29 à vérifier) (corrige 9 et 10).
8. **Menu ⋮** : une icône par entrée, filet avant « Se déconnecter » (corrige 12).
9. **Démarrer** : en-tête « Alerte seule » ou icône 🔔 avec explication au toucher ; bouton « Démarrer » ou titre « Début de navigation » : un seul mot (corrige 11 et 13, à trancher).

Points qui demandent une décision (à poser à l'utilisateur, skill `clarify-request`) : 3 (revient sur D-185 et sur l'aspect du PAN de D-207), 7 (texte de la mention de carte, RG-NAV-29), 9 (libellés).

## 4. Et ensuite

- Les 10 propositions de look plus franches sont dans la [planche](index.html) ; chacune peut être reprise et mélangée dans l'[atelier](atelier.html).
- Démarche de l'atelier : [atelier.md](atelier.md).
