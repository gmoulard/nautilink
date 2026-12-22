# TODO-10.8 — Reprendre la construction de l'IPA iPhone (`nautilink-ios-non-signe.ipa`) par le workflow « Site GitHub Pages », suspendue le 2026-11-26 (D-155) …

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-16
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-155, D-191.

## Objectif

Reprendre la construction de l'IPA iPhone (`nautilink-ios-non-signe.ipa`) par le workflow « Site GitHub Pages », suspendue le 2026-11-26 ([D-155](../../07-decisions.md#d-155)), reprise demandée le 2026-11-28 ([D-191](../../07-decisions.md#d-191)).

## Critères d'acceptation

IPA reconstruite à chaque changement de `app/` sur `main`, case « iphone » cochée par défaut ; version, build et commit à jour sur la page « Télécharger ».

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-28) : `.github/workflows/pages.yml` : IPA de la vraie application (`NAUTILINK_MODE=reel`, mêmes définitions que l'APK de production) reconstruite dans les mêmes cas que l'APK (push qui touche `app/`, `site/securite.html` ou le workflow), case « iphone » cochée par défaut, publiée dans `downloads/` avec sa ligne de `COMMITS.txt` ; plus d'IPA de démonstration (retirée du site). Page « Télécharger » (`#iphone`) : téléchargement, version, build et commit, installation avec Sideloadly ou AltStore et un identifiant Apple gratuit, « Faire confiance » dans Réglages, Général, VPN et gestion de l'appareil, renouvellement tous les 7 jours, App Store plus tard ; site 0.0.4. Reste : première construction réussie sur macOS (exécution du workflow à suivre) et installation sur un vrai iPhone.
- Constaté (2026-11-28) : première IPA de la vraie application 0.5.2 (build 73, commit a8fe1d9) construite sur macOS par l'[exécution n° 73](https://github.com/gmoulard/NautiLink/actions/runs/46126567485) (job « ios » en 7 minutes) et publiée avec le site dans `downloads/nautilink-ios-non-signe.ipa`, avec sa ligne dans `COMMITS.txt`. Reste : installation et essai sur un vrai iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
