# TODO-4.12 — Demande du 2026-11-27 : utiliser ARPEGE en secours d'AROME pour le vent et la pression, pour que la météo soit relevée partout dans le monde : AROME dans son domaine (37,5° à 55,4° N, 12° O à 16° E) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-19
- **Dépend de** : TODO-4.10, TODO-7.2 (clé d'API qui couvre ARPEGE)

## Références

Citées dans le texte de l'action : D-168, D-169, D-181, RG-NAV-28.

## Objectif

Demande du 2026-11-27 : utiliser ARPEGE en secours d'AROME pour le vent et la pression, pour que la météo soit relevée partout dans le monde : AROME dans son domaine (37,5° à 55,4° N, 12° O à 16° E, `dansArome` de `server/meteo.go`), sinon ARPEGE Europe à 0,1° (`MF-NWP-GLOBAL-ARPEGE-01-EUROPE-WCS`), sinon ARPEGE Globe à 0,25° (`MF-NWP-GLOBAL-ARPEGE-025-GLOBE-WCS`), même service WCS ([étude Météo-France](../../etudes/meteofrance-connexion.md) § 9.1 ; [RG-NAV-28](../../02-regles-metier.md#rg-nav-28), [D-168](../../07-decisions.md#d-168), [D-169](../../07-decisions.md#d-169) à compléter par une décision et la règle mise à jour). Vérifier aussi la couverture de la grille MFWAM à 0,1° hors des côtes françaises (état de la mer dans le monde). Garder la souscription « Modèle ARPEGE » sur le portail (l'étude § 10 la disait retirable).

## Critères d'acceptation

vent et pression relevés pour un point en Méditerranée orientale (ARPEGE Europe) et pour un point aux Antilles (ARPEGE Globe), noms des couvertures et heures de calcul d'ARPEGE constatés et notés dans l'étude ; essais Go avec un faux Météo-France pour les trois domaines ; état de la mer hors de France constaté, ou absence notée ; une navigation d'essai hors de la zone d'AROME affiche sa météo.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-27) : décision [D-181](../../07-decisions.md#d-181), [RG-NAV-28](../../02-regles-metier.md#rg-nav-28) et étude (§ 9.1, § 10 : souscription « Modèle ARPEGE » gardée) mises à jour ; serveur : `modeleVent` et `valeurWCS` de `server/meteo.go` (AROME, sinon ARPEGE Europe à 0,1°, sinon ARPEGE Globe à 0,25° ; zone de 1,5 pas de grille autour du point ; calculs d'ARPEGE toutes les 6 heures), `server/README.md` ; essais `TestReleverMeteoTroisDomaines` (Lorient, Méditerranée orientale, Antilles) et `TestReleverMeteo` avec un faux Météo-France, réussis. Reste, avec la clé (TODO-4.10, TODO-7.2) : constater vent et pression d'ARPEGE Europe et Globe, noms des couvertures, domaine d'ARPEGE Europe (20° à 72° N, 32° O à 42° E supposé) et heures de calcul, et les noter dans l'étude ; couverture de MFWAM à 0,1° hors de France ; navigation d'essai hors de la zone d'AROME.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
