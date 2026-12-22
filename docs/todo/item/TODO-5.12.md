# TODO-5.12 — Demande du 2026-11-26 (boîte de réception) : modifier l'application Android selon les remarques du document de relecture `docs/tmp/levite-guillaumeMoulard-26Oct2026.pdf` (supprimé) …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-75
- **Dépend de** : TODO-5.1 à TODO-5.6 ; [D-166](../../07-decisions.md#d-166) pour les remarques qui changent une règle ; TODO-3.19 pour le pied de page (D-149)

## Références

Citées dans le texte de l'action : D-144, D-149, D-166, D-167, RG-JRN-04, RG-NAV-37, RG-SOS-22.

## Objectif

Demande du 2026-11-26 (boîte de réception) : modifier l'application Android selon les remarques du document de relecture `docs/tmp/levite-guillaumeMoulard-26Oct2026.pdf` (supprimé) (captures d'écran de la version 0.0.1 commentées), puis supprimer ce document.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Critères d'acceptation (une remarque par point, essais de l'application et comparaison aux captures) :
- accueil : un lien vers les règles de sécurité (mémo sécurité en mer, RG-SOS-22) près du rappel « En cas de détresse… » sous « Envoyer un SOS » ;
- connexion et autres écrans : le pied de page n'est plus fixé en bas de l'écran, il suit le contenu de la page, sous les boutons ;
- écran de démarrage : pour chaque personne alertée, un choix e-mail et un choix SMS, tous cochés au départ ; plus de distinction de rôle dans la liste ; bouton « Début de navigation » qui envoie l'information et démarre la navigation (D-166) ;
- écran de navigation : les deux chronomètres dans la même zone, le grand pour « Depuis le début », le second titré « Depuis le dernier envoi position » ; lien vers la page de la météo ; bouton « Envoyer position » ; « NOTE », « Photo » et « Vocal » de la même couleur que « Envoyer position » (D-166, RG-NAV-37) ;
- mémo sécurité en mer accessible depuis toutes les pages, comme le pied de page (D-166, RG-SOS-22) ;
- boîte de confirmation du SOS : champ « Problème rencontré » sur 3 lignes ;
- enregistrement d'une note vocale : plus de mention de la limite d'une minute (D-166, RG-JRN-04) ;
- fin de navigation : pendant l'envoi, le message « Navigation terminée, en cours d'envoi » ;
- puis supprimer `docs/tmp/levite-guillaumeMoulard-26Oct2026.pdf`.
- Fait (2026-11-26) : application 0.2.0, propositions de l'ancienne question 102, validées depuis par [D-166](../../07-decisions.md#d-166), appliquées dans la vraie application (démonstration V0 figée, D-144) : « Règles de sécurité en mer » sous le rappel de l'accueil ; pied de page intégré à la fin de chaque page avec « Mémo sécurité en mer » et le lien « NautiLink » (`app/lib/screens/pied.dart`), sponsor intégré à la page de connexion ; démarrage : sélecteurs « E-mail » (alertes du serveur, possible avec une adresse ou un compte) et « SMS » (possible avec un numéro, absent sur iPhone) par personne, cochés, sans la mention suiveur ou contact SOS, bouton « Début de navigation » ; navigation : chronomètres réunis, « Depuis le dernier envoi position », lien « Météo marine » (<https://meteofrance.com/meteo-marine>), « Envoyer position », « NOTE », « Photo », « Vocal » en boutons pleins ; SOS : champ « Problème rencontré » sur 3 lignes ; note vocale : mention de la limite retirée, limite d'une minute gardée ; fin : « Navigation terminée, en cours d'envoi ». Essai : `app/test/navigation_reel_widget_test.dart`. PDF supprimé. Reste : relecture sur un téléphone ; lien météo sur la position actuelle ([D-167](../../07-decisions.md#d-167)).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
