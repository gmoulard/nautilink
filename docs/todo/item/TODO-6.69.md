# TODO-6.69 — Boutons identiques entre l'Application web et les applications mobiles : même organisation (mêmes boutons, ordre, regroupements, place) et, sur une même ligne, même largeur pour tous les boutons …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-85
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-392, RG-WEB-22.

## Objectif

Boutons identiques entre l'Application web et les applications mobiles : même organisation (mêmes boutons, ordre, regroupements, place) et, sur une même ligne, même largeur pour tous les boutons ; règle et décision à écrire, écrans existants à relever et à aligner. Demande de l'utilisateur du 2026-12-17, déjà dans `CLAUDE.md` (« Boutons de l'interface »).

## Critères d'acceptation

règle `RG-…` et `D-nn` écrites ; liste des écarts Web / mobile relevés et corrigés ; largeurs égales par ligne (CSS et Flutter) ; essais Go et Flutter ; pages et écrans regardés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constaté en local (2026-12-17) : boutons de la page de navigation et de l'export du log : largeurs égales par ligne à 1280 et 390 px ; défaut corrigé : « YAML » sur deux lignes (serveur 0.2.141) ; comparaison avec l'application mobile non faite ici.
- Audit partiel (2026-12-17, écran de navigation en cours) : écarts relevés : (1) Web « Envoyer position » + « Vitesse & cap » + « Polaire en direct » sur une ligne, mobile « Vitesse & cap » + « Polaire en direct » puis « Position », « Note », « Photo », « Vocal » ; (2) libellé « Envoyer position » / « Position » ; (3) « Vitesse & cap » et « Polaire en direct » bleus sur mobile seulement. Corrigés côté Web (serveur 0.2.132 : `server/web/navigation.html`, `style.css`, `conduite.js`, lignes en grille de colonnes égales) ; le code Dart (`navigation_reel.dart`) avait déjà cet ordre, rien changé ; `flutter analyze` et `flutter test` n'ont pas tourné (Flutter non installé). Décision validée (2026-12-17) : [RG-WEB-22](../../02-regles-metier.md#rg-web-22), [D-392](../../07-decisions.md#d-392). Audit des autres écrans fait : bateaux, compte, paramètres, fin de navigation = un bouton par ligne ; seules les lignes d'export (log de nav, compte) avaient des largeurs inégales : égales côté Web (`style.css`, serveur 0.2.135) et côté Dart (`BarreExports` en `Row` + `Expanded`, application 0.6.35, non compilé : Flutter absent). Reste : `flutter analyze` / `flutter test`, regarder les pages et écrans.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
