# TODO-6.82 — Compte par défaut de l'Application web comme sur l'iPhone (DIF-09, DIF-14) …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-60
- **Dépend de** : TODO-1.39

## Références

Citées dans le texte de l'action : DIF-09, DIF-14, DIF-15, DIF-16, RG-CPT-18, RG-CPT-22, RG-CPT-24.

## Objectif

Compte par défaut de l'Application web comme sur l'iPhone ([DIF-09](../../etudes/differences-web-iphone-android.md#dif-09), [DIF-14](../../etudes/differences-web-iphone-android.md#dif-14), [DIF-15](../../etudes/differences-web-iphone-android.md#dif-15), [DIF-16](../../etudes/differences-web-iphone-android.md#dif-16)) : créé d'office à la première ouverture, une fois l'avertissement bêta accepté, sans page « Avant de commencer » ; pas de « Se déconnecter » pour un compte par défaut, « Se connecter » à la place ; bandeau « Protéger mon compte » dans « Paramètres » seulement ; à la connexion à un autre compte, compte par défaut vide gardé de côté, sinon « Fusionner » ou « Garder sur cet appareil » (repris quand l'autre compte est quitté).

## Critères d'acceptation

règles du compte par défaut ([RG-CPT-18](../../02-regles-metier.md#rg-cpt-18), [RG-CPT-22](../../02-regles-metier.md#rg-cpt-22) à [RG-CPT-24](../../02-regles-metier.md#rg-cpt-24)) vérifiées par des essais Go ; défi anti-robot gardé (TODO-1.39) ; pages regardées sur un téléphone et sur un ordinateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-12-18) : accueil hors session (base prête) renvoyé vers la page « Avertissement » (ancienne « Avant de commencer », `sans-compte.html`, défi anti-robot gardé), qui crée le compte par défaut ; « Se connecter » à la place de « Se déconnecter » pour un compte par défaut (`cadre.html`) ; bandeau « Protéger mon compte » sur « Paramètres » seulement ; à la connexion (e-mail, Google, Apple) : compte par défaut mis de côté (cookie `nautilink_garde`), vide sans question, sinon page « Fusionner » / « Garder sur cet appareil » (`/compte-par-defaut`, `absorber`) ; repris à « Se déconnecter » et quand la session de l'autre compte est perdue. Constaté : `TestCompteParDefautWebGarde` et `TestPagesWebCompteParDefaut` réussis avec PostgreSQL jetable local. Reste : pages regardées sur un téléphone et sur un ordinateur ; retour d'Apple en POST d'un autre site (cookie SameSite=Lax non envoyé : compte par défaut non mis de côté) à constater ; reprise après « Supprimer mon compte » (TODO-6.85) ; les pages protégées ouvertes hors session (liens des e-mails) mènent encore à « Se connecter ».

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
