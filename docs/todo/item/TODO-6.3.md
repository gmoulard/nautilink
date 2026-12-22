# TODO-6.3 — Compléter et corriger le journal, renommer (RG-JRN-05, RG-JRN-06, RG-NAV-17)

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-12
- **Dépend de** : TODO-6.2, TODO-1.7

## Références

Citées dans le texte de l'action : D-151, D-152, D-40, RG-JRN-04, RG-JRN-05, RG-JRN-06, RG-JRN-07, RG-JRN-08, RG-NAV-17, RG-NAV-22, RG-PRM-07.

## Objectif

Compléter et corriger le journal, renommer (RG-JRN-05, RG-JRN-06, RG-NAV-17).

## Critères d'acceptation

ajouts, modifications et suppressions autorisés ; positions et SOS non modifiables.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-26) : formulaires du navigateur sur la page de la navigation, hors corbeille (`server/web_journal.go`, `server/web/navigation.html`) : « Modifier la navigation » (nom à tout moment, RG-NAV-17 ; destination, bateau parmi les siens et heures de début et de fin une fois terminée, RG-NAV-22 ; seuls les champs changés partent, une heure laissée telle quelle garde ses secondes) ; dans le journal, « Modifier ou supprimer » sur les notes, photos, notes vocales et ajouts, quelle que soit leur origine (RG-JRN-06), jamais sur le début, la fin, les positions ni les SOS (RG-JRN-07, refus 403) ; « Ajouter au journal » d'une navigation terminée : texte, photo JPEG ou note vocale AAC d'une minute au plus (durée lue dans le fichier), 20 photos au plus (RG-JRN-05, RG-JRN-08, RG-JRN-04), heure choisie entre le début et la fin, préremplie avec la fin (remplacée par l'heure de l'ajout, D-152) ; heures saisies dans le fuseau du téléphone au début (RG-PRM-07, D-151) ; API et Web passent par les mêmes fonctions (`modifierTexteEvenement`, `supprimerEvenement`) ; essais Go sans base (durée AAC, fichiers, heures, champs changés, rendu) et avec PostgreSQL (réussis le 2026-11-26 avec PostgreSQL 16). Reste : pas de compression des photos ajoutées depuis le Web (RG-JRN-08 : « environ 1 Mo », 5 Mo acceptés) ; essai avec PostgreSQL et dans un vrai navigateur Internet.
- Fait (2026-11-26) : heure de l'ajout selon D-152 : l'ajout prend l'heure à laquelle il est fait (champ d'heure retiré du formulaire), se range à la fin du journal et n'est plus marqué « en dehors des heures affichées » (`server/web_journal.go`, `server/navigations.go`) ; corbeille alignée sur RG-PRM-07 (D-151 : début en heure locale du téléphone puis UTC, date de suppression définitive dans le même fuseau, au lieu de l'heure de Paris) ; essais Go mis à jour (`TestJournalWeb`, `TestCorbeilleWeb` avec PostgreSQL, non exécutés sur ce poste). Reste : essai dans un vrai navigateur Internet.
- Fait (2026-12-21, serveur 0.2.196) : photo envoyée depuis l'Application web (ajout au journal et note pendant la navigation) compressée à 1 Mo au plus (RG-JRN-08, D-40) : redressée selon l'EXIF, réduite à 2048 pixels de côté, qualité puis taille abaissées tant qu'elle dépasse (`compresserPhoto`, `server/web_journal.go`) ; essai `TestPhotoWebCompressee`.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
