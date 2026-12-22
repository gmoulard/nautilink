# TODO-5.6 — Fin de navigation et reprise (RG-NAV-12 à RG-NAV-14)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-11
- **Dépend de** : TODO-5.2, TODO-1.9

## Références

Citées dans le texte de l'action : D-140, D-51, RG-COM-03, RG-COM-06, RG-NAV-12, RG-NAV-13, RG-NAV-14, RG-SMS-03.

## Objectif

Fin de navigation et reprise (RG-NAV-12 à RG-NAV-14).

## Critères d'acceptation

fin hors connexion transmise plus tard avec l'heure réelle ; reprise après redémarrage du téléphone conforme à la décision TODO-1.9.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) : vraie application (`app/lib/reel/conduite.dart`, `app/lib/reel/depot_reel.dart`, `app/lib/screens/navigation_reel.dart`) : « Terminer la navigation » avec confirmation (RG-NAV-13), fin enregistrée avec son heure réelle et sa position, positions automatiques arrêtées, fin envoyée par la file d'attente et transmise plus tard sans Internet (RG-NAV-14), résultat affiché (RG-COM-03), puis ouverture de la page détaillée de la navigation sur l'Application web ; hors connexion, « La page de la navigation sera disponible au retour de la connexion. » (RG-COM-06) ; « Reprendre la dernière navigation » de l'accueil rouvre l'écran de la navigation en cours, gardée sur le téléphone après une fermeture forcée ou un redémarrage, positions automatiques reprises à la réouverture (RG-NAV-12) ; navigation en cours inconnue du téléphone reprise d'après le serveur, navigation terminée ailleurs close sur le téléphone (D-140) ; essais avec le faux serveur (fin hors connexion avec l'heure réelle, reprise). Reste : SMS de fin (RG-NAV-13, avec le circuit SMS de TODO-5.4) ; notification après un redémarrage du téléphone (RG-NAV-12, D-51 : `RECEIVE_BOOT_COMPLETED`) ; adresse de la page rendue par le serveur (`adressePage`) au lieu de l'adresse construite par l'application ; essai sur un vrai téléphone (redémarrage, fermeture forcée).
- Fait (2026-11-26) : SMS de fin prérempli avec la position de fin (RG-NAV-13, RG-SMS-03) ; notification après un redémarrage (voir TODO-5.3).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
