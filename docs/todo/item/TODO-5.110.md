# TODO-5.110 — « Supprimer mon compte » sur l'iPhone et Android (DIF-17, RG-CPT-14) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-65
- **Dépend de** : TODO-1.39, TODO-4.67

## Références

Citées dans le texte de l'action : DIF-17, RG-CPT-14.

## Objectif

« Supprimer mon compte » sur l'iPhone et Android ([DIF-17](../../etudes/differences-web-iphone-android.md#dif-17), [RG-CPT-14](../../02-regles-metier.md#rg-cpt-14)) : compte créé par Google ou Apple supprimé sans nouvelle connexion au fournisseur ; après la suppression, aucun compte par défaut recréé d'office (écran de connexion, TODO-1.39).

## Critères d'acceptation

suppression d'un compte Google et d'un compte Apple sans reconnexion ; relancer l'application après la suppression ne crée pas de compte ; `flutter analyze` et `flutter test` sans erreur ; constaté sur un téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (application) : compte sans mot de passe (Google, Apple) supprimé par simple confirmation, sans nouvelle connexion au fournisseur ; mot de passe toujours demandé pour un compte qui en a un ; après la suppression, écran de connexion, aussi au lancement suivant (marque `supprime:` à la place de l'adresse du dernier compte), sans compte par défaut repris ni recréé d'office ; texte dans les cinq langues ; essais `test/depot_reel_test.dart`. Reste : constater sur un téléphone (compte Google et compte Apple).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
