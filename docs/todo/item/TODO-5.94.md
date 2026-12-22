# TODO-5.94 — « Réseau de mon téléphone » dans « Paramètres » de l'application mobile (RG-PRM-10, D-379) : valeur détectée proposée sur Android …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-54
- **Dépend de** : TODO-4.58

## Références

Citées dans le texte de l'action : D-379, D-395, RG-AND-07, RG-COM-04, RG-PRM-10.

## Objectif

« Réseau de mon téléphone » dans « Paramètres » de l'application mobile ([RG-PRM-10](../../02-regles-metier.md#rg-prm-10), [D-379](../../07-decisions.md#d-379)) : valeur détectée proposée sur Android (SIM des SMS, [RG-AND-07](../../02-regles-metier.md#rg-and-07)), choix sur iPhone, envoyé au serveur avec l'appareil ([étude § 3](../../etudes/couverture-reseau.md#3-lopérateur-du-téléphone)).

## Critères d'acceptation

opérateur détecté juste sur un Android à une SIM et à deux SIM ; aucune autorisation nouvelle sans décision ; choix gardé hors connexion et envoyé au retour ([RG-COM-04](../../02-regles-metier.md#rg-com-04)) ; scénario TS-PRM-13 ; textes dans les cinq langues ; `flutter analyze` et `flutter test`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-17), application 0.6.31 : « Réseau de mon téléphone » dans « Paramètres » (`app/lib/screens/reseau_reglages.dart`, `app/lib/reel/reseau_telephone.dart`) : « Orange », « SFR », « Bouygues Telecom », « Free », « Je ne sais pas » ; Android : opérateur de la carte SIM des SMS (`operateurSim` du canal `fr.nautilink/telephone`, sans autorisation nouvelle ; deux SIM : celle des SMS, RG-AND-07) proposé d'office une seule fois ; iPhone : rien de choisi tant que le navigateur ne l'a pas fait ; choix gardé sur le téléphone (`StockageSession.reseauTelephone`) et envoyé avec l'appareil (`operateur` de `PUT /v1/appareils/{id}`), renvoyé au retour du réseau tant qu'il n'est pas parti (RG-COM-04) ; textes dans les cinq langues (fichiers de `lib/l10n` écrits à la main) ; essais `app/test/reseau_telephone_test.dart`. `flutter analyze` et `flutter test` non lancés (Flutter absent de l'environnement de l'agent). Reste : lancer les deux commandes, constater l'opérateur sur un Android à une et à deux SIM et le choix sur un iPhone.
- Fait (2026-12-17, application 0.6.39, [D-395](../../07-decisions.md#d-395)) : « Réseau de mon téléphone » propose les réseaux d'outre-mer de l'Arcep (`ReseauTelephone`, MCC+MNC comme le serveur) ; `flutter analyze` et `flutter test` non lancés (Flutter absent), à constater au CI.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
