# TODO-6.53 — Relecture du 2026-12-16 : **priorité haute** : textes faux de l'Application web sur le SOS et les SMS (RG-SOS-05, RG-SMS-11) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-44
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-280, D-301, D-313, D-359, RG-NAV-25, RG-NAV-27, RG-SMS-11, RG-SOS-05.

## Objectif

Relecture du 2026-12-16 : **priorité haute** : textes faux de l'Application web sur le SOS et les SMS ([RG-SOS-05](../../02-regles-metier.md#rg-sos-05), [RG-SMS-11](../../02-regles-metier.md#rg-sms-11), [RG-NAV-25](../../02-regles-metier.md#rg-nav-25)).

## Critères d'acceptation

pages « Démarrer navigation », « SOS », résultat du SOS, navigation et incident d'accord avec les règles, en français et en anglais ; essais Go.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- « Aucun ami coché : personne ne recevra votre alerte SOS. » (`server/web/demarrer.html`, `conduite.js`) : faux, le SOS part à tous les amis, cochés ou non ; l'avertissement devait disparaître (D-280). À garder seulement pour un navigateur sans aucun ami, si l'utilisateur le veut.
- « Aucun SMS ne part de l'Application web », « les réglages des SMS n'ont pas d'effet », « Aucun SMS n'est envoyé » après un SOS : le serveur envoie le SOS, le début et la fin par SMS, selon ces réglages pour le début et la fin (D-313). L'alerte de retard part à tous les amis, pas aux seuls cochés « E-mail » (D-301).
- Personnes à bord de « Démarrer navigation » : champ libre jusqu'à 999 (`max="999"`) au lieu du menu déroulant de 1 à 100 ([RG-NAV-27](../../02-regles-metier.md#rg-nav-27)), que « Paramètres navigation » a déjà.
- Fait (2026-12-16) : « Démarrer navigation », « SOS », résultat du SOS, page de la navigation et incident : textes français et anglais d'accord avec [RG-NAV-25](../../02-regles-metier.md#rg-nav-25), [RG-SMS-11](../../02-regles-metier.md#rg-sms-11) (SOS, alerte de retard, début et fin envoyés par SMS par NautiLink ; positions, notes et incidents jamais) ; avertissement « Aucun ami coché » retiré (D-280), pas gardé pour un navigateur sans ami en attendant la réponse de l'utilisateur ; personnes à bord en menu déroulant de 1 à 100 ; essais Go (`web_demarrage_test.go`). Serveur 0.2.103.
- Fait (2026-12-16) : même avertissement sur « Démarrer navigation » de l'application mobile quand la liste d'amis est vide, en rouge ([D-359](../../07-decisions.md#d-359)) ; application 0.6.18, essai dans `app/test/navigation_reel_widget_test.dart`.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
