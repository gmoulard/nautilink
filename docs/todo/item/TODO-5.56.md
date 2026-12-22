# TODO-5.56 — Demande du 2026-12-08 (conversation, D-265, RG-CPT-18 à RG-CPT-25) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-43
- **Dépend de** : TODO-4.37

## Références

Citées dans le texte de l'action : D-265, D-266, D-267, D-279, D-282, RG-CPT-18, RG-CPT-25.

## Objectif

Demande du 2026-12-08 (conversation, [D-265](../../07-decisions.md#d-265), [RG-CPT-18](../../02-regles-metier.md#rg-cpt-18) à [RG-CPT-25](../../02-regles-metier.md#rg-cpt-25)) : application mobile du compte par défaut.

## Critères d'acceptation

premier lancement : avertissement bêta puis compte créé d'office, lien « Se connecter » ; sans Internet, application ouverte, file d'attente, « Ajouter un ami » indisponible jusqu'au retour du réseau ([D-266](../../07-decisions.md#d-266)) ; champ « Votre nom » dans la boîte du SOS d'un compte sans nom ; session dans le trousseau sur iPhone (retrouvée après réinstallation) ; libellé sous « Mon compte » ; nom demandé avant le premier envoi, téléphone facultatif ; bandeau « Compte sans mot de passe : perdu si vous changez de téléphone. Protéger mon compte » sur l'accueil et dans « Paramètres » ; message de limite atteinte avec « Protéger mon compte » ; « Protéger mon compte » par e-mail, Google ou Apple ; choix fusionner ou abandonner à la connexion à un autre compte (compte vide supprimé sans question) ; « S'abonner » demande de protéger le compte ; suppression sans mot de passe ; `flutter analyze` et `flutter test` sans erreur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-08) : application 0.5.48. Premier lancement : avertissement à accepter, compte créé d'office (`POST /v1/comptes/par-defaut`), « Se connecter » en haut de l'écran (`app/lib/screens/compte_par_defaut.dart`) ; un téléphone qui a déjà porté un compte revient à l'écran de connexion. Sans Internet : application ouverte, compte créé au retour du réseau, file d'attente retenue jusque-là, « Ajouter un ami » indisponible avec « Ajout d'un ami possible au retour de la connexion. ». Jetons aussi dans le trousseau sur iPhone (`flutter_secure_storage`), relus après une réinstallation. Libellé `anonyme_…` sous « Mon compte ». Nom demandé (téléphone facultatif) avant « Démarrer navigation » et l'ajout d'un ami ; « Votre nom (facultatif) » dans la boîte du SOS, envoyé en `nomNavigateur`. Bandeau sur l'accueil et dans « Paramètres » ; « Protéger mon compte » par e-mail et mot de passe, Google ou Apple (adresse déjà prise : message du lien de fusion) ; limite de 2 amis et « S'abonner » expliqués avec « Protéger mon compte ». Connexion à un autre compte : `POST /v1/compte/absorption`, choix « Fusionner » ou « Abandonner » avec avertissement. Suppression sans mot de passe. Essais : `app/test/compte_par_defaut_test.dart` ; `flutter analyze` et `flutter test` sans erreur. Puis (2026-12-08, D-267, application 0.5.49, serveur 0.2.69) : sans Internet au premier lancement, « Mon bateau » est créé sur le téléphone avec un identifiant repris par le serveur (`bateauId` de `POST /v1/comptes/par-defaut`) : navigation et SOS partent par la file avant le compte. Puis (2026-12-08, application 0.5.50, serveur 0.2.70) : limite des 20 e-mails par jour signalée dans le bandeau, avec « Protéger mon compte » (`emailsRestants` du profil) ; « Les SMS partent toujours. » seulement sur Android (0.5.51). Reste : essais sur de vrais téléphones (trousseau de l'iPhone, Google et Apple). Puis (2026-12-08, [D-279](../../07-decisions.md#d-279), application 0.5.52) : sans session, avertissement bêta tant qu'aucun compte protégé n'a été ouvert sur le téléphone (compte par défaut perdu compris) ; « Continuer sans mot de passe » sur l'écran de connexion ; essais dans `app/test/compte_par_defaut_test.dart` (vérifiés par la CI : Flutter absent du poste). Puis (D-282, application 0.5.55) : bouton « Continuer sans compte » à la place de ce lien.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
