# TODO-4.48 — Relecture du 2026-12-16 : `docs/api/openapi.yaml` en retard sur le serveur

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-45
- **Dépend de** : TODO-4.47

## Références

Citées dans le texte de l'action : D-115, D-227, RG-BAT-05, RG-NOT-06, RG-NOT-10.

## Objectif

Relecture du 2026-12-16 : `docs/api/openapi.yaml` en retard sur le serveur.

## Critères d'acceptation

codes d'erreur, champs et règles complets ; contrôle refait sans écart.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- 20 codes d'erreur rendus et absents de `Erreur.code` : `achat_deja_utilise`, `achat_non_configure`, `ami_avec_compte`, `choix_requis`, `compte_a_proteger`, `confirmation_requise`, `email_deja_utilise_lien_envoye`, `invitation_expiree`, `lien_public_invalide`, `limite_compte_par_defaut`, `limite_forum`, `navigation_corbeille`, `navigation_terminee`, `nom_requis`, `non_disponible`, `paiement_indisponible`, `paiement_non_confirme`, `position_actuelle`, `sans_invitation`, `trop_de_comptes` ; deux codes que le serveur ne rend plus : `contact_sos_sans_telephone`, `deja_abonne`.
- Champ `adressePage` de `Navigation` non décrit ; langue des e-mails (celle du destinataire, [D-227](../../07-decisions.md#d-227)) ; 59 règles absentes des trois listes où [l'architecture](../../08-architecture.md) §4 dit qu'elles figurent toutes ; version encore dite « proposition » dans la [matrice](../../09-versions.md).
- Fait (2026-12-16) : `docs/api/openapi.yaml` 0.2.32 : `Erreur.code` d'accord avec les codes rendus par `server/` (21 ajoutés, dont `telephone_inconnu` trouvé au contrôle ; `contact_sos_sans_telephone` et `deja_abonne` retirés) ; `adressePage` de `Navigation` décrit ; e-mails dans la langue du destinataire (D-227) ; les 48 règles encore absentes rangées dans `x-regles` (RG-BAT-05), `x-traitements` (nouveaux traitements « SMS du serveur », « Purge des comptes par défaut », « Pages de l'Application web et de l'espace administrateur » ; RG-NOT-06 et RG-NOT-10 aux e-mails) ou `x-regles-sans-serveur` ; contrôle refait : aucune règle absente. Matrice : ligne de l'API 0.2.32 sans « proposition » (API validée, D-115) ; README : API 0.2.32. Exports de TODO-4.47 décrits.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
