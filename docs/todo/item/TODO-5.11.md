# TODO-5.11 — Demande du 2026-11-26 (boîte de réception) : consigner un « Incident - avarie » dans les applications mobiles (RG-JRN-11, RG-SMS-02, D-154 : texte, photo et note vocale facultatives) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-18
- **Dépend de** : serveur (nouveau type d'événement) et Application web (journal, carte)

## Références

Citées dans le texte de l'action : D-154, D-165, RG-JRN-11, RG-SMS-02.

## Objectif

Demande du 2026-11-26 (boîte de réception) : consigner un « Incident - avarie » dans les applications mobiles (RG-JRN-11, RG-SMS-02, D-154 : texte, photo et note vocale facultatives, SMS selon le type « Incidents - avaries », modifiable comme une note). Décision : [D-165](../../07-decisions.md#d-165) (choix « Incident - avarie » dans la fenêtre de « NOTE », une seule pièce jointe).

## Critères d'acceptation

un incident ou une avarie saisi pendant la navigation figure dans le journal de bord, part selon la décision, et s'affiche sur la page de la navigation ; essais de l'application et du serveur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-27) : application mobile : choix « Note » / « Incident - avarie » dans la fenêtre de « NOTE » (D-165), texte obligatoire, pièce jointe facultative « Aucune », « Photo » ou « Note vocale » ; événement `incident` envoyé au serveur (déjà accepté par lui et affiché par l'Application web) ; SMS ordinaire du type « Incidents - avaries » (préférence ajoutée aux paramètres généraux et aux réglages de la navigation) avec le texte et le lien « Détails : » vers l'événement ; incident mis en évidence en rouge dans le journal, modifiable et supprimable comme une note (`app/lib/screens/navigation_reel.dart`, `app/lib/reel/conduite.dart`, `app/lib/reel/sms_navigation.dart`) ; essai « Incident - avarie » de `app/test/navigation_reel_widget_test.dart`. Reste : essai sur un vrai téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
