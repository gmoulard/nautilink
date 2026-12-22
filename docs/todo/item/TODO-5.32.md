# TODO-5.32 — Demande du 2026-12-03 (conversation) : sur l'écran de navigation de l'application mobile, l'incident devient un bouton rouge « PAN - Incident » à côté du bouton SOS, renommé « SOS - Mayday » …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-37
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-165, D-225, RG-JRN-11, RG-SOS-01, RG-SOS-02, RG-WEB-12.

## Objectif

Demande du 2026-12-03 (conversation) : sur l'écran de navigation de l'application mobile, l'incident devient un bouton rouge « PAN - Incident » à côté du bouton SOS, renommé « SOS - Mayday » (choix de l'utilisateur du 2026-12-03, [D-225](../../07-decisions.md#d-225)). Aujourd'hui l'incident se crée par le choix « Incident - avarie » de la fenêtre « NOTE » (RG-JRN-11, [D-165](../../07-decisions.md#d-165)) et le bouton s'appelle « Envoyer un SOS » (RG-SOS-01).

## Critères d'acceptation

`D-nn`, RG-JRN-11 et RG-SOS-01 modifiées ; bouton « PAN - Incident » rouge (`#D94343`, [05-identite-marque.md](../../05-identite-marque.md)) qui ouvre la saisie de l'incident (texte prérempli de RG-JRN-11, photo ou note vocale) ; libellés français et anglais ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Tranché le 2026-12-03 ([D-225](../../07-decisions.md#d-225)) : le choix « Incident - avarie » de la fenêtre « NOTE » est retiré (un seul chemin, le bouton rouge « PAN - Incident ») ; « PAN - Incident » seulement pendant une navigation, pas sur l'accueil ; « SOS - Mayday » remplace « Envoyer un SOS » sur tous les boutons (accueil, écran de navigation, Application web), boîte de confirmation « Envoyer un SOS - Mayday ? ». Règles écrites : RG-SOS-01, RG-SOS-02, RG-JRN-11, RG-WEB-12. Scénarios à revoir : TS-SOS-02, TS-SOS-23, TS-JRN-11, TS-WEB-02, TS-WEB-18.
- Fait (2026-12-03, application 0.5.21) : boutons rouges « PAN - Incident » et « SOS - Mayday » côte à côte sur l'écran de navigation, « SOS - Mayday » seul sur l'accueil ; confirmation « Envoyer un SOS - Mayday ? » ; « PAN - Incident » ouvre la saisie de l'incident (titre « PAN - Incident », texte prérempli « Avarie sur <bateau> : », pièce jointe photo ou note vocale) ; choix « Incident - avarie » retiré de la fenêtre « NOTE » ; libellés anglais (« SOS - Mayday », « PAN - Incident », « Send an SOS - Mayday? ») ; essais Flutter ; TS-SOS-01, TS-SOS-02, TS-SOS-23 et TS-JRN-11 revus (TS-WEB-02 et TS-WEB-18, propres à l'Application web, restent à TODO-6.34). Reste : écran regardé sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
