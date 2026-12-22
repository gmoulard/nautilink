# TODO-6.2 — Page d'une navigation : carte, journal, photos, notes vocales, mise à jour en direct (cahier des charges 6.2)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-12
- **Dépend de** : TODO-6.1

## Références

Citées dans le texte de l'action : RG-JRN-03, RG-JRN-09, RG-JRN-10, RG-NAV-16, RG-NAV-20, RG-NAV-22, RG-NAV-27, RG-NAV-29, RG-NAV-31, RG-PAR-06, RG-PAR-08.

## Objectif

Page d'une navigation : carte, journal, photos, notes vocales, mise à jour en direct (cahier des charges 6.2).

## Critères d'acceptation

une position envoyée par Android apparaît sans recharger la page.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : page `<chemin>/navigations/{id}` (`server/web_navigation.go`, `server/web/navigation.html`) pour le navigateur et ses suiveurs : informations (RG-NAV-16, personnes à bord RG-NAV-27, fréquence, clôture automatique), carte SVG avec dalles OpenStreetMap et OpenSeaMap et leurs mentions de source (RG-NAV-29), tracé sans les positions masquées (RG-NAV-22), départ, arrivée ou dernière position, événements situés et alertes SOS (RG-NAV-31, TS-NAV-33), alertes SOS de la navigation, journal chronologique avec lieux (RG-JRN-03, RG-JRN-10), photos ouvertes en grand et notes vocales à écouter (RG-JRN-09), fiche du bateau, suiveurs et contacts SOS (RG-PAR-08) ; pour le navigateur : « Retirer de cette navigation » (RG-PAR-06) et « Supprimer » avec case de confirmation (RG-NAV-20) ; mise à jour en direct toutes les 30 secondes par `server/web/static/navigation.js` et `<chemin>/navigations/{id}/direct` (204 sans changement) ; choix techniques dans [08-architecture.md §7](../../08-architecture.md#7-application-web--carte-mise-à-jour-en-direct-pdf) ; essais Go sans base (carte, journal, rendu, politique de sécurité) et avec PostgreSQL (réussis le 2026-11-26 avec PostgreSQL 16). Reste : météo (TODO-4.10, pas encore relevée) ; carte fixe, sans zoom ; constat du critère avec un vrai téléphone Android et un vrai navigateur Internet ; essai avec PostgreSQL.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
