# TODO-5.33 — Demande du 2026-12-03 (conversation) : après un SOS dans l'application mobile, informer le navigateur de ce qu'il doit faire …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-37
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-226, RG-COM-03, RG-SOS-07, RG-SOS-22, RG-SOS-24.

## Objectif

Demande du 2026-12-03 (conversation) : après un SOS dans l'application mobile, informer le navigateur de ce qu'il doit faire, d'après la page d'Ocean Signal sur les appels de détresse et le Mayday en mer (<https://oceansignal.com/fr/news/gestion-des-urgences-guide-des-appels-de-detresse-et-des-alertes-mayday-en-mer/>).

## Critères d'acceptation

texte validé par l'utilisateur ; `D-nn` et règle écrite (RG-SOS-…) ; affiché après chaque SOS, même sans Internet ; français et anglais ; essais Flutter ; `flutter analyze` et `flutter test` sans erreur ; écran regardé sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-03) : texte court rédigé en nos propres mots, validé par l'utilisateur et écrit dans [`docs/textes/conduite-apres-sos.md`](../../textes/conduite-apres-sos.md), avec sa traduction anglaise ; le mémo sécurité (RG-SOS-22) et la procédure de RG-SOS-07 restent la référence pour éviter deux textes qui se contredisent.
- Tranché le 2026-12-03 ([D-226](../../07-decisions.md#d-226)) : écran à part « Que faire maintenant », après le résultat de l'envoi (RG-COM-03), qui ne se ferme pas seul ; texte inclus dans l'application, lisible hors connexion ; Android, iPhone et page de résultat du SOS de l'Application web. Règles écrites : nouvelle [RG-SOS-24](../../02-regles-metier.md#rg-sos-24), RG-COM-03 modifiée. Nouveau scénario `TS-SOS-…` à écrire.
- Fait (2026-12-03, application 0.5.22) : écran « Que faire maintenant » sur Android et iPhone (même code Flutter), ouvert en quittant le résultat du SOS (bouton « Que faire maintenant » ou retour du téléphone), depuis l'accueil comme depuis l'écran de navigation ; texte de `conduite-apres-sos.md` inclus dans l'application (lisible hors connexion), « ici <bateau> » remplacé par le nom du bateau de l'alerte, « ici le nom de votre bateau » sans bateau connu ; ne se ferme pas seul ; « J'ai compris » ramène à l'écran d'où le SOS est parti ; français et anglais ; essais Flutter ; nouveau scénario TS-SOS-24. La page « Que faire maintenant » de l'Application web est faite par TODO-6.34 (a81aaf9). Reste : écran regardé sur un téléphone.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
