# TODO-5.24 — Demande du 2026-12-02 (boîte de réception, D-211, D-210, point 3) : textes modèles de l'application mobile …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-34
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-210, D-211, D-217, RG-JRN-11, RG-SOS-02, RG-SOS-07.

## Objectif

Demande du 2026-12-02 (boîte de réception, [D-211](../../07-decisions.md#d-211), [D-210](../../07-decisions.md#d-210), point 3) : textes modèles de l'application mobile : « Problème rencontré » prérempli avec « Détresse sur <bateau> : » ([RG-SOS-02](../../02-regles-metier.md#rg-sos-02)), texte d'un incident ou d'une avarie prérempli avec « Avarie sur <bateau> : » ([RG-JRN-11](../../02-regles-metier.md#rg-jrn-11)), curseur à la fin, modèle seul compté comme vide ; procédure à suivre à la fin du premier SMS SOS, avec le nom et le numéro du navigateur ([RG-SOS-07](../../02-regles-metier.md#rg-sos-07), [D-217](../../07-decisions.md#d-217)).

## Critères d'acceptation

SOS sans retard avec le modèle laissé tel quel, sans « Problème rencontré » dans le SMS ni l'alerte ; textes en français et en anglais ; essais Flutter (texte du SMS SOS, modèle compté comme vide) ; `flutter analyze` et `flutter test` sans erreur ; boîte de confirmation et fenêtre de note regardées sur un téléphone ; SMS SOS d'essai reçu.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-02) : « Problème rencontré » de la boîte de confirmation du SOS prérempli avec « Détresse sur <bateau> : » (bateau de la navigation en cours ou du SOS depuis l'accueil), curseur à la fin (`SosDialog`, `lib/screens/navigation.dart`) ; texte d'un « Incident - avarie » de la fenêtre de « NOTE » prérempli avec « Avarie sur <bateau> : » au choix d'« Incident - avarie », retiré au retour à « Note » ; modèle seul compté comme vide (SOS sans problème rencontré, incident non validé) ; procédure à la fin du premier SMS SOS, avec le nom et le numéro du profil du navigateur, sans numéro s'il n'est pas connu (`lib/screens/navigation_reel.dart`) ; textes français et anglais ; TS-SOS-23 ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur. Reste : boîte de confirmation et fenêtre de note regardées sur un téléphone ; SMS SOS d'essai reçu. Le premier SMS SOS ne porte toujours pas le chef de bord de RG-SOS-07 (hors de cette action).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
