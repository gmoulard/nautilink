# TODO-5.16 — Demandes du 2026-11-28 (deuxième atelier du look, D-190) : retirer le décor « Isobares » de l'application mobile (`Isobares` de `app/lib/theme.dart`) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-24
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-190, RG-NAV-13.

## Objectif

Demandes du 2026-11-28 (deuxième atelier du look, [D-190](../../07-decisions.md#d-190)) : retirer le décor « Isobares » de l'application mobile (`Isobares` de `app/lib/theme.dart`) ; après « Terminer la navigation », rester dans l'application et afficher le récapitulatif de la navigation (fiche, durée, distance, carte, journal de bord) avec un bouton « Retour à l'accueil », au lieu d'ouvrir la page de l'Application web (RG-NAV-13 à réécrire, `_terminer` de `app/lib/screens/navigation_reel.dart`).

## Critères d'acceptation

plus d'isobares sur aucun écran ; après la fin, récapitulatif dans l'application, sans navigateur Internet, et « Retour à l'accueil » ramène à l'accueil ; fin hors connexion : récapitulatif avec les données du téléphone ; essais `flutter test` ; essai sur le téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-28, application 0.5.2) : décor « Isobares » retiré (`app/lib/theme.dart`, fond uni des pages) ; après « Terminer la navigation » et le message d'envoi, écran de récapitulatif dans l'application (`app/lib/screens/recapitulatif_reel.dart`) : titre « bateau — destination », fiche (bateau, personnes à bord, chef de bord, départ, lieu de départ, météo au départ et à l'arrivée si connues, durée, distance), carte du tracé avec sa mention (`CarteSuivi` de la vue ami) et journal de bord lus sur le serveur ; fin non reçue : données du téléphone (fiche, journal local, tracé de ses positions, sans carte s'il n'y en a aucune) ; « Retour à l'accueil » vide la pile jusqu'à l'accueil ; plus aucune page Web ouverte ; RG-NAV-13 réécrite ; essais widget (fin reçue, fin sans Internet). Reste : essai sur le téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
