# TODO-6.30 — Demande du 2026-12-02 (boîte de réception, D-211) : textes modèles de l'Application web : « Problème rencontré » de la page `/sos` prérempli avec « Détresse sur <bateau> » …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-33
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-211, RG-JRN-11, RG-SOS-02.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-211](../../07-decisions.md#d-211)) : textes modèles de l'Application web : « Problème rencontré » de la page `/sos` prérempli avec « Détresse sur <bateau> : » ([RG-SOS-02](../../02-regles-metier.md#rg-sos-02)), texte d'un incident ou d'une avarie du formulaire de note prérempli avec « Avarie sur <bateau> : » ([RG-JRN-11](../../02-regles-metier.md#rg-jrn-11)), curseur à la fin, modèle seul compté comme vide (par le serveur aussi, pour l'API).

## Critères d'acceptation

SOS envoyé sans « Problème rencontré » avec le modèle tel quel ; incident refusé avec le modèle seul ; essais Go ; pages regardées dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : « Problème rencontré » de `/sos` prérempli avec « Détresse sur <bateau> : » (bateau de la navigation, sinon le bateau choisi, mis à jour au changement de bateau), « Incident - avarie » du formulaire de note qui pose « Avarie sur <bateau> : » (JavaScript), curseur à la fin (`static/conduite.js`) ; le serveur compte le modèle seul comme vide pour le Web et l'API (`sansModele`, SOS sans problème rencontré, incident refusé à l'envoi et à la modification) ; TS-WEB-18, essai `TestTextesModeles` ; serveur 0.2.41. Reste : pages regardées dans un navigateur Internet (curseur à la fin, changement de bateau et de type) ; sans JavaScript, le modèle de l'avarie n'est pas posé (même zone de texte que la note).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
