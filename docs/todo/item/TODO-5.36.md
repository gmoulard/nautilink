# TODO-5.36 — Demande du 2026-12-03 (conversation) : l'utilisateur ne voit pas de changement de langue dans l'application mobile

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-40
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-238, D-239, D-241, RG-CPT-15.

## Objectif

Demande du 2026-12-03 (conversation) : l'utilisateur ne voit pas de changement de langue dans l'application mobile. Le choix « Langue » existe depuis la version 0.5.19 du 2026-12-02 (menu ⋮ de l'accueil → « Paramètres », premier champ, `SettingsScreen` de `lib/screens/compte.dart`, vraie application seulement).

## Critères d'acceptation

choix constaté par l'utilisateur sur Android et sur iPhone avec la version publiée ; s'il n'y est pas, cause trouvée et corrigée ; s'il est trop caché, `Q-nn` sur son emplacement.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Constat (2026-12-05) : choix présent dans toutes les versions publiées depuis le 2026-12-03 (0.5.22 et suivantes, vraie application : APK et IPA construits avec `NAUTILINK_MODE=reel`, sans `NAUTILINK_LANG`), premier champ de « Paramètres » une fois connecté ; essai `test/langue_test.dart` réussi ; aucune cause de disparition trouvée. Absent de l'écran de connexion et de « Mon compte » : ancienne question 103 sur son emplacement (tranchée par D-238 et [D-239](../../07-decisions.md#d-239)).
- Fait (2026-12-05, application 0.5.30, [D-238](../../07-decisions.md#d-238)) : widget `ChoixLangue` (`lib/screens/langue.dart`), même réglage dans « Paramètres » et sur l'écran de connexion (`login-language`) ; choisi avant la connexion, gardé sur le téléphone puis envoyé au compte à l'ouverture de la session (`DepotReel._envoyerLangueChoisie`) ; essai `test/langue_test.dart` ; `flutter analyze` et `flutter test` réussis. « Langue » dans « Mon compte » : ancienne question 103, tranchée par [D-239](../../07-decisions.md#d-239).
- Fait (2026-12-05, application 0.5.33, [D-239](../../07-decisions.md#d-239), [RG-CPT-15](../../02-regles-metier.md#rg-cpt-15)) : écran « Mon compte » de l'application mobile (`MonCompteScreen`, `lib/screens/mon_compte.dart`), entrée « Mon compte » / « My account » du menu ⋮ de l'accueil avant « Assistance » : adresse e-mail affichée (non modifiable par l'API), nom modifiable (`DepotReel.modifierNom`, `PATCH /v1/compte`), `ChoixLangue`, case du lien public, « Supprimer mon compte » (qui reste aussi dans « Assistance ») ; essai `test/mon_compte_test.dart` ; `flutter analyze` et `flutter test` réussis. Autres réglages de l'écran web : ancienne question 104, tranchée par [D-241](../../07-decisions.md#d-241).
- Fait (2026-12-05, application 0.5.35, [D-241](../../07-decisions.md#d-241)) : « Mon compte » de l'application mobile reçoit « Téléphone » (enregistré avec le nom), « Recevoir les SMS des navigations que je suis », « E-mail au début d'une navigation » et les notifications (début, fin, nouvelle photo ; même réglage que dans « Paramètres ») ; `ProfilNl.recevoirSms` et `emailsDebut`, `DepotReel.modifierCompte` ; essai `test/mon_compte_test.dart` complété ; `flutter analyze` et `flutter test` réussis. Reste : choix de la langue et écran « Mon compte » constatés par l'utilisateur sur Android et sur iPhone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
