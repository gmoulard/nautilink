# TODO-5.91 — Polaire des vitesses et fréquence réglable dans l'application mobile, Android et iPhone (D-371, D-372, RG-NAV-51 à RG-NAV-54)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-49
- **Dépend de** : TODO-1.32 (tranché), TODO-4.53

## Références

Citées dans le texte de l'action : D-371, D-372, RG-GPS-06, RG-GPS-07, RG-NAV-05, RG-NAV-51, RG-NAV-52, RG-NAV-53, RG-NAV-54, RG-PRM-12.

## Objectif

Polaire des vitesses et fréquence réglable dans l'application mobile, Android et iPhone ([D-371](../../07-decisions.md#d-371), [D-372](../../07-decisions.md#d-372), RG-NAV-51 à RG-NAV-54).

## Critères d'acceptation

vitesse et route du GPS envoyées avec chaque position automatique, aussi quand elles partent plus tard (file d'attente) ; polaire sous chaque log de nav, lue dans l'API, dessinée comme l'exemple de RG-NAV-52 (cercle entier depuis D-372, vent réel en haut, cercles en nœuds, rayons des allures nommés, une courbe par force de vent avec légende), mention des limites ; noms des allures dans les cinq langues ; `flutter analyze` et `flutter test` ; constaté sur un téléphone Android et sur un iPhone, en thème de jour et de nuit.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Ajouts de D-372 : fréquence dans « Paramètres » et « Paramètres navigation », GPS allumé en continu sous 2 min (RG-NAV-05, RG-GPS-06, RG-GPS-07, RG-PRM-12), batterie mesurée à 30 s sur 2 heures ; vitesse et route aussi avec les positions manuelles ; boutons « Moteur », « Voilure » et « Vent » sur l'écran de navigation, en mode jour et nuit (RG-NAV-53) ; voiles dans la fiche bateau ; polaire en cercle entier, bascules « Nœuds » / « % du vent », « Forces classiques » / « Forces de la navigation », voilure (RG-NAV-52) ; « Polaire de la navigation » sur l'écran de détail ; « Polaire » dans « Export : » (RG-NAV-54).
- Fait (application 0.6.28, branche `polaire-d372`) : vitesse et route du GPS avec chaque position (`vitesseEtRoute`), gardées dans la file d'attente ; fréquence de 30 s, 1, 2 ou 5 min dans « Paramètres » et « Paramètres navigation », reprise de l'Application web ; « Moteur », « Voilure » (voiles de la fiche et « Autre voile ») et « Vent » (force et direction, valable 1 heure), cachés sur une navigation rejointe ; voiles dans la fiche bateau ; « Polaire du bateau » repliée sous chaque log de nav, « Polaire de la navigation » sur le détail d'une navigation terminée, avec les trois choix ; « Polaire » dans « Export : » ; textes dans les cinq langues ; `flutter analyze` sans erreur, `flutter test` vert sauf l'essai déjà rouge sur `main` (exports de l'écran de détail, bouton retour iPhone). Reste à constater sur un téléphone Android et sur un iPhone, de jour et de nuit, et la batterie à 30 s sur 2 heures. Le GPS suit déjà la navigation en continu (flux de positions à la fréquence choisie).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
