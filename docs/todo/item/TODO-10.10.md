# TODO-10.10 — Avant la soumission à l'App Store (D-195) : iPhone seulement (`TARGETED_DEVICE_FAMILY` 1) ; politique de confidentialité en section `#confidentialite` du site …

- **Section du TODO** : 10. Étape 5 — iPhone (16)
- **Lot** : LOT-16
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-195, RG-CPT-14.

## Objectif

Avant la soumission à l'App Store ([D-195](../../07-decisions.md#d-195)) : iPhone seulement (`TARGETED_DEVICE_FAMILY` 1) ; politique de confidentialité en section `#confidentialite` du site (à faire relire, TODO-8.3) et son adresse dans le guide ; « Supprimer mon compte » (nouvelle règle RG-CPT, serveur, Application web, application mobile, essais) ; préparation du compte de relecture d'Apple (ce qu'il doit contenir, comment le créer).

## Critères d'acceptation

règle écrite ; suppression essayée (Go avec PostgreSQL, Flutter) : plus aucune donnée du compte en base ni de fichier ; section de confidentialité en ligne ; application iPhone seulement ; guide `docs/etudes/app-store.md` à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-28) : iPhone seulement (`TARGETED_DEVICE_FAMILY = 1` dans toutes les configurations, orientations iPad retirées de `Info.plist`, guide sans captures iPad) ; « Supprimer mon compte » : règle [RG-CPT-14](../../02-regles-metier.md#rg-cpt-14), route `POST /v1/compte/suppression` (mot de passe, ou jeton d'une nouvelle connexion Google ou Apple pour un compte sans mot de passe ; e-mail de confirmation), « Mon compte » de l'Application web, écran « Assistance » de l'application (retour à la connexion, données du téléphone effacées, file comprise), essais Go avec PostgreSQL (plus aucune ligne du compte dans aucune table, plus de fichier, ami sans accès) et Flutter (TS-CPT-13) ; politique de confidentialité en section `#confidentialite` du site (menu, pied de page ; liens « Confidentialité » dans l'application et l'Application web ; adresse dans le guide), rendu vérifié dans Chromium (1280 et 390 px, clair et sombre) ; guide : compte pour la relecture d'Apple (§ 6.8 : création par l'utilisateur, contenu d'essai, « Informations de connexion », notes de relecture) ; serveur 0.2.5, application 0.5.7, API 0.2.1, site 0.0.8. Reste : relecture par un juriste (TODO-8.3), section en ligne après la publication du site, compte de relecture créé par l'utilisateur, essai sur un vrai iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
