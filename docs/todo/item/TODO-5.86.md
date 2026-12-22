# TODO-5.86 — Application mobile en espagnol, italien et allemand (D-356)

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-46
- **Dépend de** : TODO-9.2

## Références

Citées dans le texte de l'action : D-356.

## Objectif

Application mobile en espagnol, italien et allemand ([D-356](../../07-decisions.md#d-356)).

## Critères d'acceptation

trois fichiers `app_es.arb`, `app_it.arb`, `app_de.arb` complets ; choix de la langue dans « Paramètres » et à la connexion ; mémo sécurité ; SMS et e-mails SOS relus ; aucun texte coupé sur un petit téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-16) : `app_es.arb`, `app_it.arb`, `app_de.arb` (toutes les clés de l'anglais, mêmes paramètres et pluriels) et fichiers Dart générés correspondants ; drapeaux espagnol, italien et allemand dans « Langue » (`app/lib/screens/langue.dart`), langue du téléphone par défaut si c'est l'une des cinq ; langue envoyée au compte à la création et au changement ; virgule décimale ; vent et état de la mer des SMS météo dans les trois langues (`directionVent`, `etatMerTraduit`) ; mémo sécurité : copie anglaise pour ces trois langues ; « Que faire maintenant » après un SOS cite aussi Salvamento Marítimo (900 202 202), la Guardia Costiera (1530) et la Seenotleitung Bremen (124 124) ; essais `langues_test.dart`, `langue_test.dart`, `amis_test.dart`, `sms_meteo_test.dart`. Application 0.6.21. Reste : flutter analyze et flutter test ; relecture par une personne de chaque langue ; constat sur téléphone ; mémo sécurité traduit.
- Fait (2026-12-21) : application 0.6.78, site 0.0.47 : mémo sécurité dans chaque langue, tiré des sections traduites de `site/es/index.html`, `site/it/index.html` et `site/de/index.html` par `app/outils/copier-memo.sh` : copies hors ligne `assets/memo/securite-es.html`, `-it`, `-de` et pages `site/<langue>/memo.html` ; « Mémo sécurité en mer » ouvre la copie et le lien de la langue de l'application (anglais pour une autre langue) ; essai `memo_test.dart` (copies à jour, choix selon la langue). Reste : relecture du mémo par une personne de chaque langue. Serveur 0.2.201 : lien « Mémo sécurité en mer » du pied de page de l'Application web, de « Assistance » et des e-mails vers le mémo de la langue (`adresseMemoDans`, essai `TestMemoDansLaLangue`) ; le PDF garde le lien français.
- Corrigé (2026-12-16) : `langue_test.dart` attendait encore l'anglais sur un téléphone en allemand ; il attend l'allemand, et l'anglais sur un téléphone en portugais.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
