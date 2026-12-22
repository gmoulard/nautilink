# TODO-7.4 — Demande du 2026-11-30 (boîte de réception, D-202, point 6) : dans l'espace administrateur, historique sur 30 jours de la consommation du système : processeur (%) …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-29
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-202, RG-ADM-10.

## Objectif

Demande du 2026-11-30 (boîte de réception, [D-202](../../07-decisions.md#d-202), point 6) : dans l'espace administrateur, historique sur 30 jours de la consommation du système : processeur (%), mémoire et disque.

## Critères d'acceptation

règle RG-ADM écrite ; mesures relevées par le serveur et gardées 30 jours ; graphiques sur le tableau de bord de l'espace administrateur ; essais Go ; rendu regardé dans un navigateur Internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-30, serveur 0.2.30) : [RG-ADM-10](../../02-regles-metier.md#rg-adm-10) écrite ; relevé toutes les 5 minutes par les tâches de fond (`mesurerSysteme` de `server/systeme.go`) : processeur d'après `/proc/stat` (entre deux relevés), mémoire d'après `/proc/meminfo` (MemTotal et MemAvailable), disque d'après `statfs` (`server/systeme_linux.go`), chiffres de tout le Pi vus du conteneur ; migration 20 (table `mesures_systeme`), mesures de plus de 30 jours effacées ; tableau de bord de l'espace administrateur (`server/web/admin/admin-cadre.html`) : « Consommation du système sur 30 jours », une courbe SVG par mesure rendue par le serveur (moyennes horaires, de 0 à 100 %, trait de 2 px à la couleur d'action, grille discrète, valeur au survol par `title`, sans script), dernière mesure, « Tableau par jour » (moyenne et maximum, heures de Paris) ; scénario TS-ADM-09 ; essais Go `TestLectureSysteme`, `TestMesuresSysteme` (PostgreSQL 16) ; rendu regardé dans Edge sans interface à 1280 px (données d'essai). Constaté aussi : à 390 px, l'en-tête de l'espace administrateur déborde déjà avant ce changement (le titre est plus court sur un téléphone désormais) ; à reprendre. Reste : courbes regardées sur le Pi après quelques heures de mesures.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
