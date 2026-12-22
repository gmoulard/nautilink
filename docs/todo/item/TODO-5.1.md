# TODO-5.1 — Connexion (RG-CPT-02, RG-CPT-08, RG-CPT-12), association du téléphone, écran d'accueil avec les trois boutons et le SOS (cahier des charges 5.1, 5.2, RG-SOS-15), mémo sécurité en mer intégré …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-10
- **Dépend de** : TODO-4.2, TODO-3.3

## Références

Citées dans le texte de l'action : D-107, D-127, D-129, D-132, D-133, D-135, RG-ADM-06, RG-BAT-04, RG-COM-05, RG-COM-06, RG-COM-07, RG-CPT-02, RG-CPT-06, RG-CPT-07, RG-CPT-08, RG-CPT-09, RG-CPT-10, RG-CPT-12, RG-PRM-03, RG-PRM-04, RG-SOS-15, RG-SOS-22.

## Objectif

Connexion (RG-CPT-02, RG-CPT-08, RG-CPT-12), association du téléphone, écran d'accueil avec les trois boutons et le SOS (cahier des charges 5.1, 5.2, RG-SOS-15), mémo sécurité en mer intégré (RG-SOS-22).

## Critères d'acceptation

essai sur un vrai téléphone, écran conforme à la maquette.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) (`app/`, D-127) : socle de la vraie application dans le projet du prototype, mode choisi à la construction (`--dart-define=NAUTILINK_MODE=demo|reel`, démonstration par défaut ; le workflow du site construit les deux, D-129) et adresse du serveur (`NAUTILINK_API`) ; dépôt de données commun (`lib/depot/`) avec une implémentation de démonstration (données d'exemple de `lib/data.dart`, prototype inchangé) et une réelle (`lib/reel/`) ; client de l'API avec jeton porteur, renouvellement unique sur 401 et erreurs JSON, jetons et identifiant du téléphone dans les préférences (RG-CPT-12) ; base locale SQLite et file d'attente (RG-COM-05 : enregistrement d'abord, UUID v4, `numeroOrdre`, SOS d'abord, lots de 200, fichiers après leur événement, sortie sur 200 ou 201, délais croissants) ; écran de connexion par e-mail et mot de passe, création du compte avec l'avertissement à cocher (RG-CPT-06) et nouvelle version acceptée sur 428 (RG-CPT-07), « Mot de passe oublié ? » (RG-CPT-10), « Recevoir un nouveau lien » (RG-CPT-09), « Version bêta », déconnexion qui garde la file (RG-CPT-08) ; téléphone enregistré (`PUT /v1/appareils/{id}`) et associé aux bateaux sans téléphone (D-132) ; accueil branché sur le serveur (navigation en cours, quota avec l'heure du dernier état reçu, « Navigations enregistrées ») et hors connexion selon RG-COM-06 (D-133, D-135) ; mémo sécurité en mer copié de `site/securite.html` à chaque construction et ouvert dans l'application sur Android et iPhone (RG-SOS-22) ; essais unitaires avec un faux serveur, essai de bout en bout contre `server/` et PostgreSQL réussi.
- Reste : connexion par Google et Apple (boutons présents mais désactivés : identifiants clients OAuth Google et Apple à créer, paquets de connexion à ajouter) ; relance de la file au changement de réseau (paquet de suivi de la connectivité) ; serveur : un téléphone déjà enregistré par un autre compte est refusé (403) au lieu de passer au nouveau compte (RG-BAT-04) ; essai sur un vrai téléphone (pas de SDK Android ici : APK non construit) et comparaison à la maquette.
- Fait (2026-11-26) : serveur : téléphone enregistré par un autre compte repris par le compte qui s'y connecte, retiré des bateaux du premier compte, prévenu par e-mail (RG-BAT-04, D-107) ; file relancée et accueil relu au retour du réseau (paquet `connectivity_plus`, RG-COM-07) ; annonces de l'administrateur en bandeau de l'accueil, fermables (RG-ADM-06) ; langue du téléphone par défaut, choix dans « Paramètres », gardée par le compte pour les messages (RG-PRM-03, RG-PRM-04). Reste : connexion par Google et Apple (identifiants clients) ; essai sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
