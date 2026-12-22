# TODO-3.31 — Relecture du 2026-12-16 : contradictions et restes d'anciennes décisions dans les règles métier

- **Section du TODO** : 3. Préparation du développement
- **Lot** : LOT-45
- **Dépend de** : TODO-1.29 pour la ligne sur les SMS refusés

## Références

Citées dans le texte de l'action : D-230, D-265, D-298, D-303, D-313, D-342, D-346, D-347, RG-COM-01, RG-COM-09, RG-CPT-11, RG-CPT-12, RG-CPT-14, RG-CPT-19, RG-CPT-23, RG-CPT-24, RG-ECO-07, RG-JRN-11, RG-NAV-25, RG-NAV-26, RG-NAV-46, RG-NOT-07, RG-PAR-05, RG-PAR-11, RG-SMS-01, RG-SMS-07, RG-SMS-10, RG-SMS-11, RG-SMS-12, RG-SOS-04, RG-SOS-05, RG-SOS-14, RG-SOS-16, RG-SOS-23, RG-WEB-01, RG-WEB-02, RG-WEB-19.

## Objectif

Relecture du 2026-12-16 : contradictions et restes d'anciennes décisions dans les [règles métier](../../02-regles-metier.md).

## Critères d'acceptation

aucune règle n'en contredit une autre sur les points ci-dessous ; contrôle des identifiants de `CLAUDE.md` vide.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- SMS de position automatique, supprimés par [D-342](../../07-decisions.md#d-342), encore cités : [RG-SMS-07](../../02-regles-metier.md#rg-sms-07) (« positions, début… »), [RG-SMS-10](../../02-regles-metier.md#rg-sms-10) (« comme les positions automatiques »), [RG-SOS-16](../../02-regles-metier.md#rg-sos-16) (« comme les SMS de positions automatiques », demande de permission).
- SOS à tous les amis, cochés ou non ([D-298](../../07-decisions.md#d-298), [RG-SOS-05](../../02-regles-metier.md#rg-sos-05)) : [RG-SOS-14](../../02-regles-metier.md#rg-sos-14) (« dès qu'au moins un ami coché « SMS » a un numéro ») et [RG-SOS-23](../../02-regles-metier.md#rg-sos-23) (« aux amis cochés ayant un numéro ») disent le contraire ; case « Alerte seulement » supprimée encore citée par [RG-JRN-11](../../02-regles-metier.md#rg-jrn-11).
- SMS du serveur ([D-313](../../07-decisions.md#d-313)) : [RG-COM-01](../../02-regles-metier.md#rg-com-01) dit « sans prestataire externe » ; [RG-WEB-01](../../02-regles-metier.md#rg-web-01) et [RG-WEB-02](../../02-regles-metier.md#rg-web-02) disent « aucun SMS » et des réglages SMS sans effet, alors que [RG-SMS-11](../../02-regles-metier.md#rg-sms-11), [RG-SMS-12](../../02-regles-metier.md#rg-sms-12) et [RG-NAV-25](../../02-regles-metier.md#rg-nav-25) font partir le SOS, le début et la fin d'une navigation du Web.
- SMS préremplis de l'iPhone ([D-303](../../07-decisions.md#d-303)) : [RG-SOS-04](../../02-regles-metier.md#rg-sos-04) (« Android seulement »), [RG-PAR-05](../../02-regles-metier.md#rg-par-05) et [RG-PAR-11](../../02-regles-metier.md#rg-par-11) (« seul « Copier le lien » » sur iPhone) ; le code ouvre bien le SMS d'invitation prérempli.
- [RG-SMS-11](../../02-regles-metier.md#rg-sms-11) prive du SMS SOS un ami qui a refusé les SMS ordinaires, contrairement à [RG-SOS-05](../../02-regles-metier.md#rg-sos-05) et [RG-SMS-01](../../02-regles-metier.md#rg-sms-01) : fait avec TODO-1.29 ([D-347](../../07-decisions.md#d-347)).
- « Météo » n'est plus une page ouverte depuis l'écran de navigation ([D-346](../../07-decisions.md#d-346)) : la retirer des pages en mode nuit de [RG-NAV-46](../../02-regles-metier.md#rg-nav-46).
- [RG-CPT-12](../../02-regles-metier.md#rg-cpt-12) (« sans chiffrement matériel ») ne dit pas que l'iPhone garde aussi les jetons dans le trousseau ([RG-CPT-19](../../02-regles-metier.md#rg-cpt-19), `app/lib/reel/stockage_session.dart`).
- Renvois faux de [RG-WEB-19](../../02-regles-metier.md#rg-web-19) : suppression du compte = RG-CPT-14 (et non RG-CPT-11), fusion = RG-CPT-24 (et non RG-CPT-23) ; « {D} » resté dans [RG-ECO-07](../../02-regles-metier.md#rg-eco-07) (D-265 attendue).
- [RG-NAV-26](../../02-regles-metier.md#rg-nav-26) : « une page « Ajouter une personne » » vaut pour l'application mobile ; l'Application web a « Ajouter un ami », sans quitter la page (`server/web/demarrer.html`).
- [RG-COM-09](../../02-regles-metier.md#rg-com-09) : « tant qu'aucune adresse e-mail de l'équipe n'est choisie », alors que `contact@nautilink.org` est l'adresse publique ([D-230](../../07-decisions.md#d-230)) ; l'assistance mobile ouvre toujours GitHub (`assistanceUrl` de `app/lib/screens/compte.dart`) : mettre à jour la règle et l'application.
- Fait (2026-12-16) : points ci-dessus corrigés dans les règles, constats tous vérifiés (RG-SMS-11 : fait avec TODO-1.29, [D-347](../../07-decisions.md#d-347)) ; même reste corrigé dans [RG-NOT-07](../../02-regles-metier.md#rg-not-07) (« aucun SMS » sur iPhone). Application mobile : « Écrire à l'équipe NautiLink » ouvre un e-mail à `contact@nautilink.org` (textes français et anglais, schéma `mailto` déclaré sur Android, rien à déclarer sur iPhone), essai ajouté dans `app/test/compte_test.dart`. Reste : essais Flutter non lancés (Flutter absent de l'environnement) ; ouverture de l'e-mail à constater sur un téléphone ; assistance de l'Application web et e-mail de suppression du compte : lien vers GitHub gardé (`adresseEquipe` de `server/web_alertes.go`), à confirmer par l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
