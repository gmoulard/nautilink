# TODO-4.1 — Comptes et connexion par e-mail, Google et Apple (RG-CPT-01 à RG-CPT-03, RG-CPT-09 à RG-CPT-11)

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-8
- **Dépend de** : TODO-3.2 (levée par l'utilisateur le 2026-11-25 pour lancer la plateforme ; validation d'ensemble de l'API encore attendue)

## Références

Citées dans le texte de l'action : D-263, D-318, RG-CPT-01, RG-CPT-03, RG-CPT-06, RG-CPT-08, RG-CPT-09, RG-CPT-10, RG-CPT-11, RG-CPT-27, RG-NOT-04, RG-PRM-03.

## Objectif

Comptes et connexion par e-mail, Google et Apple (RG-CPT-01 à RG-CPT-03, RG-CPT-09 à RG-CPT-11).

## Critères d'acceptation

création de compte et connexion par les trois moyens, sur le Web et Android.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-25) : serveur ([`server/`](../../../server/README.md)) : création de compte par e-mail avec acceptation de l'avertissement bêta (RG-CPT-06), vérification de l'adresse par un lien envoyé par e-mail, valable 7 jours (RG-CPT-09), connexion, mot de passe oublié (lien valable 1 heure, à usage unique, toutes les sessions fermées, page Web « Mot de passe oublié ? », RG-CPT-10), sessions de 90 jours sans usage (RG-CPT-08), renouvellement, déconnexion, profil (téléphone, « Recevoir les SMS », langue, désinscriptions RG-NOT-04), mots de passe hachés, protection contre les essais répétés, migrations de la base au démarrage ; pages Web : inscription, connexion, déconnexion, « Mon compte » ; Google et Apple prêts côté serveur (vérification du jeton d'identité ; l'adresse d'un compte existant y est rattachée si le fournisseur la garantit vérifiée, sinon refusée, RG-CPT-11), désactivés tant que leurs identifiants clients ne sont pas réglés ; essais Go avec PostgreSQL (`NAUTILINK_BASE_TEST`, service PostgreSQL ajouté au workflow « Serveur »). Reste : identifiants clients OAuth Google et Apple (`NAUTILINK_GOOGLE_CLIENTS`, `NAUTILINK_APPLE_CLIENTS`, compte développeur Apple), boutons Google et Apple sur le Web et dans l'application Android ; écran « Mot de passe oublié ? » de l'application Android (TODO-5.x) ; rattachement Google ou Apple à constater avec de vrais identifiants clients ; textes en anglais (RG-PRM-03) ; essai sur le Pi (création d'un compte, e-mail reçu dans une vraie boîte, connexion depuis un téléphone) ; connexion depuis Android (TODO-5.x).
- Fait (2026-12-08, [D-263](../../07-decisions.md#d-263)) : « Continuer avec Apple » aussi sur Android (page d'Apple avec le Services ID, retour `POST /connexion/apple/android` du serveur renvoyé à l'application, essai Go `TestRetourAppleAndroid`) ; identifiants donnés aux workflows Android et iPhone par les variables du dépôt `NAUTILINK_GOOGLE_SERVEUR`, `NAUTILINK_GOOGLE_IOS`, `NAUTILINK_APPLE`, `NAUTILINK_APPLE_SERVICE`, schéma d'URL de Google ajouté à `Info.plist` par le workflow (`app/README.md`). Fait (2026-12-08) : écran de consentement Google (audience « Externe », en test) et clients OAuth du projet Google Cloud « NautiLink » : Web (redirections `…/connexion/google/retour` sur `app.nautilink.org` et `vdl.moulard.org`), iOS (`org.moulard.nautilink`), trois Android (`fr.nautilink.nautilink`, une empreinte SHA-1 chacun : clé de signature Google Play, sa clé post-quantique, clé d'importation qui signe l'APK du site) ; « Sign In with Apple » déjà coché sur `org.moulard.nautilink` ; Services ID `org.moulard.nautilink.web` (domaines `vdl.moulard.org` et `app.nautilink.org`, retours Web et Android) ; variables du dépôt `NAUTILINK_GOOGLE_SERVEUR`, `NAUTILINK_GOOGLE_IOS`, `NAUTILINK_APPLE=1`, `NAUTILINK_APPLE_SERVICE` posées, application 0.5.56 construite avec. Reste : publier l'application dans Google Auth Platform > Audience (sinon seuls les utilisateurs de test se connectent par Google) ; sur le Pi, `NAUTILINK_GOOGLE_CLIENTS` (clients Web et iOS), `NAUTILINK_GOOGLE_WEB_CLIENT`, `NAUTILINK_GOOGLE_WEB_SECRET`, `NAUTILINK_APPLE_CLIENTS` (`org.moulard.nautilink,org.moulard.nautilink.web`), `NAUTILINK_APPLE_WEB_CLIENT` ; clé « Sign in with Apple » (`.p8`) pour l'Application web ; puis constater la connexion sur un téléphone Android et un iPhone.
- Fait (2026-11-26) : application : « Continuer avec Google » (Android et iPhone) et « Continuer avec Apple » (iPhone), avec l'acceptation de l'avertissement pour un premier compte (428), actifs avec leurs identifiants clients (`app/lib/reel/identites.dart`, `app/README.md`). Reste : identifiants clients et essai réel.
- Fait (2026-12-13, [D-318](../../07-decisions.md#d-318), [RG-CPT-27](../../02-regles-metier.md#rg-cpt-27)) : un utilisateur de test revenait sur la connexion sans message après le choix de son compte Google (Android), sans trace au serveur. Serveur 0.2.90 : chaque essai Google ou Apple (mobile et Web) écrit dans le journal, raison précise d'un jeton refusé, contenu du jeton ; `POST /v1/sessions/echecs-fournisseur` ; essai Go `TestJournalConnexionExterne`. Application 0.5.69 : erreur de Google (« annulé » compris) affichée avec son code et sa description, envoyée au serveur. Reste : constater sur le téléphone de l'utilisateur la raison écrite dans le journal (`docker logs pi-nautilink-nautilink-1 | grep connexion`), puis corriger la cause.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
