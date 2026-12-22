# TODO-5.93 — Élément « Météo » du journal de bord sur l'application mobile, Android et iPhone (D-377, RG-NAV-57)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-52
- **Dépend de** : TODO-4.56. Remplace, pour le journal, le vent sur chaque position de TODO-5.92

## Références

Citées dans le texte de l'action : D-377, RG-NAV-57.

## Objectif

Élément « Météo » du journal de bord sur l'application mobile, Android et iPhone ([D-377](../../07-decisions.md#d-377), [RG-NAV-57](../../02-regles-metier.md#rg-nav-57)).

## Critères d'acceptation

éléments `meteo` relus du serveur et rangés à leur heure dans le journal de l'écran de navigation ; affichés aussi dans la vue d'un ami et l'écran de détail (« Météo », « Vent 12 nœuds, rafales 18 nœuds, 250° — Météo-France ») ; textes dans les cinq langues ; `flutter analyze` et `flutter test` ; constaté sur un téléphone Android et un iPhone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait le 2026-12-17 (application 0.6.27) : `EvenementLocal.vent`, `EvenementSuivi.vent`, `journalServeur` (types `parametres` et `meteo`), `texteMeteoJournal`, textes `eventWeather`, `weatherLogWind`, `weatherLogWindNoGusts` (fichiers de `lib/l10n` écrits à la main). `flutter analyze` et `flutter test` non lancés (Flutter non téléchargeable dans l'environnement de l'agent).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
