# TODO-10.12 — Soumission à l'App Store par un workflow GitHub dédié (D-269)

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-16
- **Dépend de** : TODO-10.9

## Références

Citées dans le texte de l'action : D-269, D-273, D-275, D-278.

## Objectif

Soumission à l'App Store par un workflow GitHub dédié ([D-269](../../07-decisions.md#d-269)).

## Critères d'acceptation

un lancement manuel (D-278, qui remplace l'étiquette `app-v<version>`) crée la version dans App Store Connect avec ses nouveautés et son build et la soumet, sans passer par la page ; lancement manuel sans soumission constaté.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : `.github/workflows/AppStoreSoumission.yml` et `.github/scripts/soumettre-app-store.py` (API App Store Connect, jeton ES256 de la clé d'API des secrets) ; nouveautés tirées du tableau « Versions » du `README.md`, sans fichier à écrire (D-273, 2026-12-08, qui remplace les textes `docs/textes/app-store-nouveautes/`) ; script essayé contre une fausse API (nouvelle version, version en préparation reprise, autre version en vérification, version déjà publiée, build refusé) ; guide § 7. Constaté (2026-12-08) : premier lancement réel sans soumettre ([exécution 48077084335](https://github.com/gmoulard/nautilink/actions/runs/48077084335)) : clé d'API acceptée, build 583 de la 0.5.51 trouvé, arrêt sans rien changer parce que la 0.5.51 est en vérification (WAITING_FOR_REVIEW). Changé (2026-12-08, D-275, D-278) : lancement manuel seulement, dernier build envoyé à App Store Connect, plus d'étiquette ; version en vérification ou déjà publiée : rien soumis, sans échec. Reste : première soumission réelle, à la version qui suit la 0.5.51.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
