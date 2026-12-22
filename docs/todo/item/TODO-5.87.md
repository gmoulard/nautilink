# TODO-5.87 — Signalement du 2026-12-16 (D-361, RG-SMS-08, RG-NOT-03) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-79
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-361, RG-NOT-03, RG-NOT-06, RG-SMS-08.

## Objectif

Signalement du 2026-12-16 ([D-361](../../07-decisions.md#d-361), [RG-SMS-08](../../02-regles-metier.md#rg-sms-08), [RG-NOT-03](../../02-regles-metier.md#rg-not-03), [RG-NOT-06](../../02-regles-metier.md#rg-not-06)) : un SMS part encore quand « SMS » est décoché.

## Critères d'acceptation

TS-SMS-20 sur un téléphone Android ; TS-NOT-18 ; essais Go et Flutter.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16) : copie au navigateur seulement si un ami reçoit le message : `SmsNavigation.destinataires` et `ordinaire` (`app/lib/reel/sms_navigation.dart`), `amisParEmail` (`server/trace.go`), `envoyerAuxAmisDuDebut` (`server/sos.go`) ; textes du profil, de « Comment se désabonner » et du site ; essais `TestAucunAmiCocheEmail` et « sans ami coché « SMS » : aucun SMS ». Serveur 0.2.110, application 0.6.19, site 0.0.42. Reste : essais Flutter lancés par GitHub à la publication ; constat sur le téléphone, en regardant quel numéro reçoit un SMS s'il en part encore un.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
