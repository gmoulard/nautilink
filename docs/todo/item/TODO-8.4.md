# TODO-8.4 — Publication sur Google Play

- **Section du TODO** : 8. Lancement
- **Lot** : LOT-15
- **Dépend de** : TODO-2.1, TODO-5.1 à TODO-5.8, TODO-8.3

## Références

Citées dans le texte de l'action : D-244, D-268, D-272, D-274, D-277, D-278.

## Objectif

Publication sur Google Play.

## Critères d'acceptation

application acceptée par Google Play avec les autorisations SMS et localisation en arrière-plan.

## Notes de l'ancien format

- Fait (2026-11-29) : mode d'emploi de la publication, partie 2 du [guide](../../etudes/app-store.md#partie-2--google-play-android) (compte, clé de signature et AAB, déclarations, fiche, achat intégré et compte de service, essais et production), sommaire ajouté au guide. Reste : questions du § 20 du guide (type de compte, clé de signature, `SEND_SMS`, envoi par le workflow), puis toute la publication.
- Fait (2026-12-06, D-244) : compte personnel et application en brouillon constatés dans la Play Console ; toutes les déclarations de « Contenu de l'application » enregistrées (classification, public 16 ans et plus, sécurité des données, identifiant publicitaire, applis gouvernementales, finance, santé), détail au § 11 du [guide](../../etudes/app-store.md#11-ce-qui-est-en-place-et-ce-qui-manque). Captures de la fiche prêtes dans `docs/assets/play-store/` (§ 16 du guide). Reste : catégorie et coordonnées, fiche Play Store (textes, icône, image de présentation, envoi des captures), compte marchand et achat intégré, testeurs du test interne, déclaration `SEND_SMS` et service de premier plan à l'envoi de l'AAB, clé de signature à vérifier (« Intégrité de l'appli »), essai fermé de 14 jours avec 12 testeurs, puis production.
- Fait (2026-12-07) : release 537 (0.5.42) publiée en test interne pour la liste « Testeurs pi-appliance » (6 testeurs) ; fiche Play Store par défaut enregistrée (textes, icône, image de présentation, 8 captures 9:16, icône et image de présentation signalées comme modifiées avec l'IA) ; catégorie « Cartes et navigation », coordonnées `contact@nautilink.org` et `nautilink.org` ; compte marchand créé (profil de paiement particulier) ; application gratuite ; test fermé « Alpha » (France, mêmes testeurs) avec la release 537 ; déclarations `SEND_SMS` et service de premier plan (avec vidéo) enregistrées (§ 15.2 du [guide](../../etudes/app-store.md#152-autorisation-denvoi-de-sms)) ; release du test fermé et 14 modifications acceptées et publiées le jour même (test fermé ouvert) ; vidéo de la déclaration `SEND_SMS` et déclaration de la position exacte envoyées ensemble à l'examen. Produit `nautilink_abonnement_10_ans` créé et actif (option `achat-unique` rétrocompatible, 15,00 € en France, § 17.1 du guide). Site : appel aux testeurs par e-mail (D-268, 2026-12-08), cartes iPhone et Android séparées avec les liens Google Play (D-272) ; release 583 (0.5.51) envoyée à l'examen le 2026-12-08. Reste : réponse de l'examen des déclarations SMS et position, mode de paiement (compte bancaire) du profil, testeurs de licence, compte de service du serveur (§ 17.2), 12 testeurs pendant 14 jours, puis production.
- Fait (2026-12-08, D-274) : workflow `.github/workflows/GooglePlaySoumission.yml` et script `.github/scripts/soumettre-google-play.py` (AAB construit avec la clé fixe, envoyé par l'API Google Play Developer sur la piste `alpha` par défaut, notes de version tirées du `README.md`), lancé par l'étiquette `app-v<version>` ou à la main ; script et notes essayés hors ligne. Reste (utilisateur) : compte de service invité dans la Play Console et secret `GOOGLE_PLAY_COMPTE_SERVICE` (§ 18.4 du [guide](../../etudes/app-store.md#184-envoi-par-github)), puis premier lancement constaté.
- Changé (2026-12-08, D-277, D-278) : « GooglePlaySoumission » se lance à la main et envoie l'AAB de la dernière exécution réussie de « AppAndroidAPK » sur `main` (artefact « aab-google-play ») ; plus d'étiquette ni de seconde construction. Reste : premier envoi réel constaté.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
