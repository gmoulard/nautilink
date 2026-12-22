# TODO-6.22 — Demande du 2026-11-30 (note sur l'Application web) : « Se connecter » avec Google et avec Apple sur l'Application web (RG-CPT-02 le prévoit déjà ; RG-CPT-11 pour le rattachement à un compte existant)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-27
- **Dépend de** : TODO-4.1

## Références

Citées dans le texte de l'action : RG-CPT-02, RG-CPT-06, RG-CPT-11.

## Objectif

Demande du 2026-11-30 (note sur l'Application web) : « Se connecter » avec Google et avec Apple sur l'Application web (RG-CPT-02 le prévoit déjà ; RG-CPT-11 pour le rattachement à un compte existant).

## Critères d'acceptation

boutons « Continuer avec Google » et « Continuer avec Apple » sur les écrans d'accès (TODO-6.12) ; OpenID Connect côté serveur (identifiants Google et « Services ID » d'Apple à créer par l'utilisateur, notés dans `server/README.md`) ; essais Go avec de faux fournisseurs ; connexion réelle constatée sur le Pi.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.18) : `server/web_identites.go` : « Continuer avec Google » et « Continuer avec Apple », puis « ou », en tête des écrans « Se connecter » et « Créer un compte » (`fournisseurs` de `server/web/acces.html`), seulement quand le fournisseur est configuré ; départ vers le fournisseur avec état et nonce (cookie de 10 minutes, `SameSite=None` pour le retour d'Apple par formulaire), échange du code contre le jeton d'identité (secret Google ; pour Apple, secret JWT ES256 signé avec la clé `.p8`), jeton vérifié comme sur l'application mobile (nonce compris), puis `connexionExterne` (RG-CPT-11) ; premier compte : page « Continuer avec … » avec l'avertissement à accepter (`server/web/connexion-externe.html`, RG-CPT-06) ; nom donné par Apple repris ; erreurs (état ou nonce faux, connexion annulée) affichées sans session ; variables et création des identifiants chez Google et Apple dans `server/README.md`, `server/compose.yaml` ; scénario TS-CPT-14 ; essais Go `TestRenduFournisseursWeb`, `TestConnexionWebFournisseurs` (faux fournisseurs, avec PostgreSQL) ; écran « Se connecter » regardé dans Edge sans interface à 1280 et 390 px. Reste : identifiants à créer par l'utilisateur chez Google et Apple et à poser sur le Pi ; connexion réelle constatée sur le Pi.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
