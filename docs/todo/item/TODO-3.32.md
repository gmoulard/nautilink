# TODO-3.32 — Relecture du 2026-12-16 : autres documents en retard sur les règles

- **Section du TODO** : 3. Préparation du développement
- **Lot** : LOT-45
- **Dépend de** : TODO-3.31

## Références

Citées dans le texte de l'action : D-115, D-156, D-179, D-203, D-259, D-290, D-303, D-313, D-351, D-357, D-92, Q-12, RG-ADM-10, RG-ADM-15, RG-DON-02, RG-ECO-01, RG-ECO-09, RG-NAV-23, RG-PAR-15, RG-SMS-03, RG-WEB-12.

## Objectif

Relecture du 2026-12-16 : autres documents en retard sur les règles.

## Critères d'acceptation

chaque point ci-dessous corrigé ; liens internes tous valables.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- [Glossaire](../../00-glossaire.md) : « SMS ordinaire » (prérempli sur Android, sauf la position automatique : contraire à [RG-SMS-03](../../02-regles-metier.md#rg-sms-03)), « Circuit SMS » (« sans prestataire externe »), « Alerte SOS » (SMS « Android seulement »), « Événement » (sans « paramètres de la navigation »).
- [Cahier des charges](../../01-cahier-des-charges.md) : §3 exclut un prestataire de SMS ([D-313](../../07-decisions.md#d-313)) ; §4 adresse `nautilink.moulard.org` (au lieu de `app.nautilink.org`, [D-203](../../07-decisions.md#d-203)) ; §5.6 iPhone « aucun SMS » et « SOS par Internet uniquement » ([D-303](../../07-decisions.md#d-303)) ; §6.1 garde la description « avant D-156 » ; §7 ne cite pas RG-ADM-10 à RG-ADM-15.
- [Parcours](../../03-parcours-utilisateur.md) : §3.8 iPhone sans SMS ; §5.3 « Supprimer » sur la page de la navigation (il est sur « Modification », [RG-WEB-12](../../02-regles-metier.md#rg-web-12)) ; §5.5 heure de retour des minutes, retirée par [D-179](../../07-decisions.md#d-179).
- [Modèle économique](../../04-modele-economique.md) : « RG-ECO-01 à RG-ECO-09 » (il y en a 12). [Questions ouvertes](../../06-questions-ouvertes.md) : Q-12 et [D-351](../../07-decisions.md#d-351) parlent encore des SMS de position automatique ; l'ancienne question 30 (maquettes) n'existe plus dans les questions ouvertes ([D-357](../../07-decisions.md#d-357)).
- [Architecture](../../08-architecture.md) : SMS « sans prestataire », contenu des notifications Android « non décidé » (décidé, [D-92](../../07-decisions.md#d-92)), journaux d'administration « 3 ans » (une semaine, [RG-DON-02](../../02-regles-metier.md#rg-don-02)), liens des SMS « jamais un accès sans compte » (lien public, [RG-PAR-15](../../02-regles-metier.md#rg-par-15)), workflow « Serveur » (« webSite »), date du 2026-11-25.
- [Versions](../../09-versions.md) §1 et §2 : noms `nautilink.apk` et `nautilink-ios-non-signe.ipa` (au lieu de `nautilink-android.apk` et `nautilink-iphone.ipa`, D-290), pied de page vers `gmoulard.github.io`, date du 2026-12-05.
- `README.md` et `README.en.md` : serveur « squelette, TODO-3.7 », API « proposition non validée » (validée par D-115), « un scénario au moins par règle » (faux, TODO-3.33). `app/README.md` : « aucun SMS sur iPhone », « Navigations enregistrées », « Contacts », menu « Mon compte », rappel de RG-NAV-23 abandonnée. `server/README.md` : workflow « Serveur ».
- Ancres cassées : `#61-tableau-de-bord` et `#15-identite-graphique-du-2026-11-26` (`07-decisions.md`, `Todo-done.md`), `#3-matrice-de-compatibilite` (`09-versions.md`) ; fichier vide `docs/tmp/toto.md` à supprimer.
- Fait (2026-12-16) : points ci-dessus vérifiés et corrigés, ancienne question 30 close le 2026-12-16 ([D-357](../../07-decisions.md#d-357)), confirmé par l'utilisateur le 2026-12-17 ; contrôle des liens et ancres de tous les fichiers Markdown sans erreur. Corrigés au passage, même sujet : schémas du cahier des charges et de l'architecture (SMS de l'iPhone et du serveur), application iPhone publiée (D-259), jetons dans le trousseau, `app/README.md` (points « restent » déjà réalisés). Reste : [D-357](../../07-decisions.md#d-357), à clore ou à garder, au choix de l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
