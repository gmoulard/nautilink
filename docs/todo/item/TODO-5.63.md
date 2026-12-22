# TODO-5.63 — Demande du 2026-12-09 (conversation, D-287, RG-CPT-26) : nom du navigateur à la place de l'identifiant du compte dans le pied de page

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-77
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-287, RG-CPT-26.

## Objectif

Demande du 2026-12-09 (conversation, [D-287](../../07-decisions.md#d-287), [RG-CPT-26](../../02-regles-metier.md#rg-cpt-26)) : nom du navigateur à la place de l'identifiant du compte dans le pied de page.

## Critères d'acceptation

pied de page de l'application mobile avec « Navigateur : <nom> », sans « Compte : <identifiant> » ; rien pour un compte sans nom ; `flutter analyze`, `flutter test` sans erreur.

## Notes de l'ancien format

- Fait (2026-12-09) : application 0.5.59 (`app/lib/screens/pied.dart`, textes, essais dans `app/test/navigation_reel_widget_test.dart` et `app/test/compte_par_defaut_test.dart`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
