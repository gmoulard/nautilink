# Atelier du look de l'application mobile (après la 0.5.23)

Comment travailler le look de l'application à partir de cette étude, jusqu'à une décision `D-nn` puis au code. Troisième atelier du look, après ceux du 2026-11-27 ([D-178](../../07-decisions.md#d-178)) et du 2026-11-28 ([D-190](../../07-decisions.md#d-190)). Premier résultat : [D-232](../../07-decisions.md#d-232) (2026-12-05, thème clair), complété le même jour par [D-235](../../07-decisions.md#d-235) (thème sombre).

## 1. L'outil : `atelier.html`

Ouvrir [`atelier.html`](atelier.html) dans un navigateur (Chrome, Firefox, Safari), depuis une copie du dépôt : la page lit la photo, le logo et les polices dans `app/assets/` et `docs/assets/`.

- **Look de départ** : actuel 0.5.23, proposition 0 (évolution) ou une des 10 propositions. Le lien « Retravailler dans l'atelier » de la planche ouvre l'atelier sur la proposition.
- **Réglages** : 13 couleurs (code ou pipette), taille du texte, arrondis, forme et hauteur des boutons, polices des titres et des chiffres, ombres, fond des pages, bandeau de l'accueil, disposition de la navigation en cours, aspect de « Terminer la navigation », de « PAN - Incident », de « Reprendre la dernière navigation », icônes du menu ⋮.
- **Aperçu en direct** de cinq écrans : accueil, menu ⋮, « Démarrer navigation », navigation en cours, récapitulatif. Case « Comparer avec le look actuel » pour voir la 0.5.23 en dessous.
- **Contrastes** calculés en direct (WCAG, niveau AA de [RG-PRM-05](../../02-regles-metier.md#rg-prm-05) : 4,5:1), en rouge quand ils ne passent pas.
- **Avis** sur chacune des 10 propositions (« J'aime », « En partie », « Non ») et **notes écran par écran**, avec ses mots.
- **Copier ma demande** : texte qui commence par « Modifier le look de l'application mobile NautiLink 0.5.23 : », avec le look de départ, les retouches (« au lieu de… »), les contrastes insuffisants, les avis et les notes. À coller dans la conversation ou dans `docs/todo/Todo-ithem-for-todo.md`.
- **Copier les couleurs pour theme.dart** (`NlColors`) et **les réglages (JSON)** : pour le développement, une fois le choix fait.
- Brouillon gardé dans le navigateur (clé `nautilink-atelier-look-2dec`) ; « Effacer le brouillon » repart de zéro.

Les maquettes sont des dessins HTML, pas l'application : elles montrent les couleurs, les formes et la disposition, pas les détails exacts de Flutter.

## 2. Déroulé proposé

| Étape | Quoi | Qui | Résultat |
|-------|------|-----|----------|
| 1. Regarder | Parcourir la [planche](index.html) : captures 0.5.23, proposition 0, 10 propositions. Lire le [diagnostic](evolution-0.5.23.md). | Utilisateur | Première impression |
| 2. Trier | Dans l'atelier, donner un avis sur chaque proposition. Garder 2 ou 3 favoris. | Utilisateur | Avis dans la demande |
| 3. Mélanger | Partir du favori, emprunter aux autres (ex. : couleurs de « Lagon », disposition de « Tableau de bord », boutons hauts de « Ciré jaune »). | Utilisateur | Un look retouché |
| 4. Annoter | Notes écran par écran, y compris les écrans absents des maquettes (« Paramètres », fenêtres). | Utilisateur | Notes dans la demande |
| 5. Envoyer | « Copier ma demande », coller dans la conversation. | Utilisateur | Demande |
| 6. Trancher | Les points qui reviennent sur une décision (D-185, D-207…) ou une règle (RG-NAV-29…) sont posés en questions (skill `clarify-request`). | Claude, avec l'utilisateur | Décision `D-nn` datée, §15 de [05-identite-marque.md](../../05-identite-marque.md) mis à jour |
| 7. Construire | Action du TODO : `app/lib/theme.dart` et écrans ; captures à 360 et 390 px, thème clair et sombre ; `flutter analyze`, `flutter test`. | Claude (agent `todo`) | Nouvelle version de l'application |
| 8. Essayer à bord | APK sur le téléphone : plein soleil, nuit, doigts mouillés ou gants, une main. | Utilisateur | Retours, nouvel atelier si besoin |

## 3. Critères pour choisir

À noter de 1 à 5 pour chaque favori :

1. **Lisible en plein soleil** sur le pont (contraste, taille, pas d'image sous le texte).
2. **Lisible la nuit** sans éblouir (thème sombre, [D-235](../../07-decisions.md#d-235)).
3. **SOS évident** et **impossible à confondre** avec une autre action.
4. **Utilisable au doigt mouillé ou avec des gants** (boutons de 48 px au moins).
5. **Fidèle à la marque** : bleu marine, turquoise, « Your sea, your safety, your story. » ([05-identite-marque.md](../../05-identite-marque.md)).
6. **Cohérent avec l'Application web et le site** (même palette depuis D-207, reprise partout par D-232 et D-235), ou prêt à y être reporté.
7. **Coût de développement** : couleurs seules (faible), formes et fond (moyen), nouvelle disposition comme la barre du bas (fort, touche aussi [03-parcours-utilisateur.md](../../03-parcours-utilisateur.md)).

## 4. Ce que l'atelier ne décide pas

- Le logo et ses couleurs (validés, [D-98](../../07-decisions.md#d-98), [D-117](../../07-decisions.md#d-117)).
- Le guidon du sponsor, qui ne se recolore pas (§13).
- Le rouge : réservé au SOS et aux alertes (§6), sauf les textes du thème sombre ([D-235](../../07-decisions.md#d-235)) ; l'orange au repère GPS du logo.
- Les textes et libellés : un changement de libellé est une règle ou une décision à part.
